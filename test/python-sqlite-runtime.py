"""Exercise the generated Python client through its real SQLite, PostgreSQL, and SQL Server adapters."""
from datetime import datetime, timezone
import json
import os
from pathlib import Path
import sys
import tempfile
import unittest
import uuid

root = Path(__file__).resolve().parents[1]
sys.path.insert(0, str(root / "python"))
adapter_source = root.parent / "an5Adapters" / "python"
if adapter_source.is_dir():
    sys.path.insert(0, str(adapter_source))
from an5_adapter import set_adapter_metadata
from an5_client import An5Client, An5DatabaseError, An5NotFoundError
from an5_metadata import CONTRACT_VERSION, MODEL_FIELDS, MODEL_TO_TABLE, RELATION_MAP
from an5_orm_types import (
    IntFilter,
    NumberFilter,
    OrderAggregateHavingInput,
    OrderCreateManyAndReturnArgs,
    OrderFindManyArgs,
    OrderGroupByArgs,
    OrderInclude,
    OrderOrderByInput,
    OrderUpdateManyAndReturnArgs,
    StringFilter,
    UserCreateInput,
    UserFindFirstArgs,
    UserFindManyArgs,
    UserFindUniqueArgs,
    UserInclude,
    UserOmit,
    UserOrderByInput,
    UserUpdateInput,
    UserWhereInput,
)

class GeneratedClientRuntime(unittest.TestCase):
    def test_sqlite_crud_and_boolean_filters(self):
        with tempfile.TemporaryDirectory(prefix="an5-client-python-") as directory:
            client = An5Client("sqlite:" + str(Path(directory) / "client.sqlite"))
            client.execute_raw("CREATE TABLE users (id TEXT PRIMARY KEY, email TEXT NOT NULL UNIQUE, name TEXT, created_at TEXT)")
            for number in range(1, 4):
                client.user.create({"id": str(number), "email": f"{number}@example.com", "name": "User"})
            self.assertEqual(client.user.count(), 3)
            self.assertEqual(client.user.find_many(where={"OR": []}), [])
            self.assertEqual([r["id"] for r in client.user.find_many(where={"NOT": [{"id": "1"}, {"id": "2"}]})], ["3"])
            self.assertEqual(client.user.update_many(None, {"name": "Updated"})["count"], 3)
            self.assertEqual(client.user.delete_many()["count"], 3)
            self.assertEqual(client.user.count(), 0)
            self.assertFalse(client.vector_store_only)
            self.assertEqual(client.vector_health()["ok"], False)
            self.assertEqual(client.list_vector_collections(), [])

            class _StubVec:
                def list_vector_collections(self):
                    return ["docs_py", "kb_py"]

                def health(self):
                    return {"ok": True, "provider": "mock"}

            client.set_vector_store(_StubVec())
            self.assertEqual(client.list_vector_collections(), ["docs_py", "kb_py"])
            client.set_vector_store(None)
            client.close()

        with An5Client("sqlite::memory:") as mem_client:
            mem_client.execute_raw("CREATE TABLE users (id TEXT PRIMARY KEY, email TEXT NOT NULL UNIQUE, name TEXT)")
            mem_client.execute_raw("CREATE VIEW user_view AS SELECT id, email, name FROM users")
            mem_client.user.create({"id": "m1", "email": "mem@example.com", "name": "Memory"})
            self.assertIsNotNone(mem_client.adapter._conn)
            view_rows = mem_client.view("user_view").find_many(order_by={"email": "asc"})
            self.assertEqual([r["email"] for r in view_rows], ["mem@example.com"])
            with self.assertRaises(Exception):
                mem_client.view("user_view").delete_many()
        self.assertIsNone(mem_client.adapter._conn)

        vec_only = An5Client("qdrant://localhost:6333/docs")
        self.assertTrue(vec_only.vector_store_only)
        with self.assertRaises(RuntimeError):
            vec_only.query_raw("SELECT 1")

        with An5Client(
            "sqlite::memory:",
            vector_strategy="memory",
            pool_min=2,
            pool_max=5,
            connection_timeout=15,
        ) as pooled_client:
            self.assertEqual(pooled_client.adapter.vector_strategy, "memory")
            self.assertEqual(pooled_client.adapter._pool_min, 2)
            self.assertEqual(pooled_client.adapter._pool_max, 5)
            self.assertEqual(pooled_client.adapter._connection_timeout, 15)

        with self.assertRaises(ValueError):
            An5Client("sqlite::memory:", pool_min=-1)

    def test_client_middleware_and_event_telemetry(self):
        with An5Client("sqlite::memory:") as mw_client:
            mw_client.execute_raw("CREATE TABLE users (id TEXT PRIMARY KEY, email TEXT NOT NULL UNIQUE, name TEXT)")
            mw_client.execute_raw("CREATE VIEW user_view AS SELECT id, email, name FROM users")

            trace = []
            query_events = []
            error_events = []

            def audit_middleware(params):
                trace.append(f"{params.get('model')}.{params['action']}")
                if params.get("model") == "User" and params["action"] == "create":
                    data = dict(params["args"].get("data") or {})
                    data["name"] = str(data.get("name") or "").strip()
                    return params["run"]({**params["args"], "data": data})
                res = params["run"](params["args"])
                if params.get("model") == "user_view" and params["action"] == "find_many":
                    return [{**r, "via_mw": True} for r in res]
                return res

            chained = mw_client.on("query", query_events.append).on("error", error_events.append).use(audit_middleware)
            self.assertIs(chained, mw_client)

            created = mw_client.user.create({"id": "mw1", "email": "mw@example.com", "name": "  Trimmed  "})
            self.assertEqual(created["name"], "Trimmed")
            view_rows = mw_client.view("user_view").find_many(order_by={"id": "asc"})
            self.assertEqual(len(view_rows), 1)
            self.assertTrue(view_rows[0]["via_mw"])
            mw_client.execute_raw("UPDATE users SET name = ? WHERE id = ?", "Updated", "mw1")

            self.assertEqual(trace, ["User.create", "user_view.find_many", "None.execute_raw"])
            self.assertTrue(any(ev.get("dialect") == "sqlite" and isinstance(ev.get("duration"), (int, float)) for ev in query_events))

            with self.assertRaises(An5DatabaseError) as err_ctx:
                mw_client.user.create({"id": "mw2", "email": "mw@example.com", "name": "Dup"})
            self.assertEqual(err_ctx.exception.code, "P2002")
            self.assertEqual(len(error_events), 1)
            self.assertEqual(error_events[0]["error"].code, "P2002")

            count_before = len(query_events)
            mw_client.off("query", query_events.append)
            self.assertEqual(mw_client.user.count(), 1)
            self.assertEqual(len(query_events), count_before)

    def test_typed_dataclasses_snake_case_keys_and_strict_validation(self):
        with tempfile.TemporaryDirectory(prefix="an5-client-python-") as directory:
            client = An5Client("sqlite:" + str(Path(directory) / "typed.sqlite"))
            client.execute_raw(
                'CREATE TABLE users (id TEXT PRIMARY KEY, email TEXT NOT NULL UNIQUE, name TEXT, createdAt TEXT NOT NULL DEFAULT \'2026-01-01T00:00:00Z\')'
            )

            created_a = client.user.create(UserCreateInput(email="alice@example.com", name="Alice"))
            created_b = client.user.create({"email": "bob@example.com", "name": "Bob", "created_at": "2026-01-02T00:00:00Z"})
            self.assertEqual(created_a["email"], "alice@example.com")
            self.assertEqual(created_b["createdAt"], "2026-01-02T00:00:00Z")

            updated = client.user.update(
                where=UserWhereInput(email=StringFilter(equals="alice@example.com")),
                data=UserUpdateInput(name="Alice Updated"),
            )
            self.assertEqual(updated["name"], "Alice Updated")

            found = client.user.find_many(
                UserFindManyArgs(
                    where=UserWhereInput(
                        name=StringFilter(starts_with="Alice"),
                        email=StringFilter(ends_with="@example.com"),
                    ),
                    order_by=UserOrderByInput(created_at="desc"),
                    take=5,
                    select=["id", "email", "created_at"],
                )
            )
            self.assertEqual(len(found), 1)
            self.assertEqual(set(found[0].keys()), {"id", "email", "createdAt"})

            first = client.user.find_first(
                UserFindFirstArgs(
                    where=UserWhereInput(email=StringFilter(not_="alice@example.com")),
                    order_by=UserOrderByInput(created_at="asc"),
                )
            )
            self.assertIsNotNone(first)
            self.assertEqual(first["email"], "bob@example.com")

            snake_rows = client.user.find_many(
                where={"created_at": "2026-01-02T00:00:00Z"},
                order_by={"created_at": "asc"},
            )
            self.assertEqual([r["email"] for r in snake_rows], ["bob@example.com"])

            ci_rows = client.user.find_many(
                where=UserWhereInput(name=StringFilter(contains="alice", mode="insensitive")),
            )
            self.assertEqual([r["email"] for r in ci_rows], ["alice@example.com"])

            client.execute_raw(
                "CREATE TABLE orders (id TEXT PRIMARY KEY, userId TEXT NOT NULL, total INTEGER NOT NULL, createdAt TEXT)"
            )
            client.execute_raw(
                "INSERT INTO orders (id, userId, total, createdAt) VALUES (?, ?, ?, ?), (?, ?, ?, ?), (?, ?, ?, ?)",
                "o1", created_a["id"], 60, "2026-01-01T00:00:00Z",
                "o2", created_a["id"], 90, None,
                "o3", created_b["id"], 40, "2026-01-02T00:00:00Z",
            )
            grouped = client.order.group_by(
                OrderGroupByArgs(
                    by=["user_id"],
                    having=OrderAggregateHavingInput(
                        _count={"_all": IntFilter(gte=2)},
                        _sum={"total": NumberFilter(gt=100)},
                    ),
                    _count={"_all": True, "created_at": True},
                    _sum={"total": True},
                )
            )
            self.assertEqual(len(grouped), 1)
            self.assertEqual(grouped[0]["userId"], created_a["id"])
            self.assertEqual(grouped[0]["_count"], {"_all": 2, "createdAt": 1})
            self.assertEqual(grouped[0]["_sum"]["total"], 150.0)

            distinct_orders = client.order.find_many(
                OrderFindManyArgs(distinct="user_id", order_by=OrderOrderByInput(total="desc"))
            )
            self.assertEqual([o["id"] for o in distinct_orders], ["o2", "o3"])

            omitted_alice = client.user.find_unique_or_throw(
                UserFindUniqueArgs(
                    where=UserWhereInput(id=StringFilter(equals=created_a["id"])),
                    omit=UserOmit(created_at=True),
                )
            )
            self.assertIsNotNone(omitted_alice)
            self.assertEqual(omitted_alice["email"], "alice@example.com")
            self.assertNotIn("createdAt", omitted_alice)
            with self.assertRaises(An5NotFoundError) as nf_ctx:
                client.user.find_first_or_throw(where=UserWhereInput(id=StringFilter(equals="nonexistent-id")))
            self.assertEqual(nf_ctx.exception.code, "P2025")

            cursor_orders = client.order.find_many(
                OrderFindManyArgs(
                    order_by=OrderOrderByInput(id="asc"),
                    cursor={"id": "o1"},
                    skip=1,
                    take=2,
                )
            )
            self.assertEqual([o["id"] for o in cursor_orders], ["o2", "o3"])
            cursor_back = client.order.find_many(
                OrderFindManyArgs(
                    order_by=OrderOrderByInput(id="asc"),
                    cursor={"id": "o3"},
                    skip=1,
                    take=-2,
                )
            )
            self.assertEqual([o["id"] for o in cursor_back], ["o1", "o2"])

            batch_created = client.order.create_many_and_return(
                OrderCreateManyAndReturnArgs(
                    data=[
                        {"id": "o1", "userId": created_a["id"], "total": 999},
                        {"id": "o4", "userId": created_b["id"], "total": 120, "createdAt": "2026-01-04T00:00:00Z"},
                        {"id": "o5", "userId": created_b["id"], "total": 140, "createdAt": "2026-01-05T00:00:00Z"},
                    ],
                    skip_duplicates=True,
                    omit={"created_at": True},
                )
            )
            self.assertEqual([o["id"] for o in batch_created], ["o4", "o5"])
            self.assertNotIn("createdAt", batch_created[0])

            batch_updated = client.order.update_many_and_return(
                OrderUpdateManyAndReturnArgs(
                    where={"user_id": created_b["id"]},
                    data={"total": 200},
                    select=["id", "total"],
                )
            )
            self.assertEqual(
                sorted(batch_updated, key=lambda o: o["id"]),
                [
                    {"id": "o3", "total": 200},
                    {"id": "o4", "total": 200},
                    {"id": "o5", "total": 200},
                ],
            )

            # Typed UserInclude, OrderInclude & UserFindUniqueArgs on generated an5Client schema
            self.assertTrue(UserInclude._an5_include)
            self.assertTrue(OrderInclude._an5_include)
            unique_bob = client.user.find_unique(
                UserFindUniqueArgs(
                    where=UserWhereInput(id=StringFilter(equals=created_b["id"])),
                    select=["email"],
                    include=UserInclude(_count=True),
                )
            )
            self.assertIsNotNone(unique_bob)
            self.assertEqual(unique_bob["email"], "bob@example.com")
            self.assertNotIn("id", unique_bob)
            self.assertEqual(unique_bob["_count"], {})

            with self.assertRaises(ValueError):
                client.user.find_many(
                    include=UserInclude(_count={"select": {"orders": True}}),
                )

            with self.assertRaises(ValueError):
                client.user.find_many(where={"non_existent_col": "x"})
            with self.assertRaises(ValueError):
                client.user.find_many(where={"email": {"bogus_op": "x"}})
            with self.assertRaises(ValueError):
                client.user.find_many(where=UserWhereInput(email=StringFilter(contains="a", mode="bogus")))
            with self.assertRaises(ValueError):
                client.order.group_by(by="user_id", having={"total": {"gt": 10}})

    def test_generated_client_hybrid_nbase_vector_search(self):
        from base.vector_providers import create_vector_store

        db_fd, db_path = tempfile.mkstemp(prefix="an5-py-hybrid-", suffix=".sqlite")
        os.close(db_fd)
        calls = []
        client = None
        try:
            vec_fields = {
                **MODEL_FIELDS,
                "user": list(MODEL_FIELDS["user"]) + [{"name": "embedding", "type": "vector", "sql": "TEXT"}],
            }
            client = An5Client(f"sqlite:{db_path}")
            set_adapter_metadata({"model_to_table": MODEL_TO_TABLE, "model_fields": vec_fields, "relation_map": RELATION_MAP})
            client.execute_raw("CREATE TABLE users (id TEXT PRIMARY KEY, email TEXT UNIQUE NOT NULL, name TEXT, embedding TEXT)")
            client.execute_raw("INSERT INTO users (id, email, name, embedding) VALUES ('pu1', 'pu1@example.com', 'PyNeural', '[1,0]')")
            client.execute_raw("INSERT INTO users (id, email, name, embedding) VALUES ('pu2', 'pu2@example.com', 'PyHybrid', '[0,1]')")

            def req(method, url, headers, body, timeout_s):
                path = "/" + url.split("://", 1)[1].split("/", 1)[1] if "://" in url else url
                calls.append({"method": method, "path": path, "body": body})
                if path == "/api/collections/docs_py/vectors":
                    return {"added": len(body["vectors"])}
                if path == "/api/collections/docs_py/search/text":
                    return {"results": [{"id": 1, "distance": 0.08, "metadata": {"an5Id": "pu1", "an5Model": "User"}}]}
                if path == "/api/collections/docs_py/search/hybrid":
                    return {"results": [{"id": 2, "distance": 0.02, "metadata": {"an5Id": "pu2", "an5Model": "User"}}]}
                return {}

            store = create_vector_store("nbase://localhost:1307?collection=docs_py", requester=req)
            client.set_vector_store(store)
            self.assertEqual(client.user.index_vectors(text_field="name", collection="docs_py")["indexed"], 2)
            self.assertEqual(calls[0]["body"]["vectors"][0]["text"], "PyNeural")
            txt = client.user.vector_search(text="PyNeural", take=2, rerank=True, include_text=True, collection="docs_py")
            self.assertEqual([r["id"] for r in txt], ["pu1"])
            hyb = client.user.vector_search(vector=[0.0, 1.0], text="PyHybrid", take=2, alpha=0.7, rrf_k=60, collection="docs_py")
            self.assertEqual([r["id"] for r in hyb], ["pu2"])
            self.assertEqual(calls[2]["body"]["alpha"], 0.7)
        finally:
            set_adapter_metadata({"model_to_table": MODEL_TO_TABLE, "model_fields": MODEL_FIELDS, "relation_map": RELATION_MAP})
            if client is not None:
                try:
                    client.adapter.close()
                except Exception:
                    pass
            if os.path.exists(db_path):
                os.unlink(db_path)

def _run_live_generated_client_suite(test_case: unittest.TestCase, dialect: str, db_url: str) -> None:
    suffix = uuid.uuid4().hex[:12]
    users_tbl = f"an5_py_cli_users_{suffix}"
    orders_tbl = f"an5_py_cli_orders_{suffix}"
    active_view = f"an5_py_cli_active_{suffix}"

    client = An5Client(db_url)
    live_tables = dict(MODEL_TO_TABLE)
    live_tables["User"] = users_tbl
    live_tables["Order"] = orders_tbl
    set_adapter_metadata({
        "model_to_table": live_tables,
        "model_fields": MODEL_FIELDS,
        "relation_map": RELATION_MAP,
    })

    if dialect == "mssql":
        ddl_statements = (
            f"CREATE TABLE [{users_tbl}] ([id] NVARCHAR(255) PRIMARY KEY, [email] NVARCHAR(255) NOT NULL UNIQUE, [name] NVARCHAR(255), [createdAt] DATETIME2 NOT NULL DEFAULT SYSUTCDATETIME())",
            f"CREATE TABLE [{orders_tbl}] ([id] NVARCHAR(255) PRIMARY KEY, [userId] NVARCHAR(255) NOT NULL, [total] INT NOT NULL, [createdAt] DATETIME2 NOT NULL DEFAULT SYSUTCDATETIME())",
            f"CREATE VIEW [{active_view}] AS SELECT [id], [email], [name] FROM [{users_tbl}] WHERE [name] IS NOT NULL",
        )
        drop_statements = (
            f"IF OBJECT_ID('{active_view}', 'V') IS NOT NULL DROP VIEW [{active_view}]",
            f"IF OBJECT_ID('{orders_tbl}', 'U') IS NOT NULL DROP TABLE [{orders_tbl}]",
            f"IF OBJECT_ID('{users_tbl}', 'U') IS NOT NULL DROP TABLE [{users_tbl}]",
        )
    elif dialect == "mysql":
        ddl_statements = (
            f"CREATE TABLE `{users_tbl}` (`id` VARCHAR(191) PRIMARY KEY, `email` VARCHAR(191) NOT NULL UNIQUE, `name` VARCHAR(191), `createdAt` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP)",
            f"CREATE TABLE `{orders_tbl}` (`id` VARCHAR(191) PRIMARY KEY, `userId` VARCHAR(191) NOT NULL, `total` INT NOT NULL, `createdAt` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP)",
            f"CREATE VIEW `{active_view}` AS SELECT `id`, `email`, `name` FROM `{users_tbl}` WHERE `name` IS NOT NULL",
        )
        drop_statements = (
            f"DROP VIEW IF EXISTS `{active_view}`",
            f"DROP TABLE IF EXISTS `{orders_tbl}`",
            f"DROP TABLE IF EXISTS `{users_tbl}`",
        )
    else:
        ddl_statements = (
            f'CREATE TABLE "{users_tbl}" ("id" TEXT PRIMARY KEY, "email" TEXT NOT NULL UNIQUE, "name" TEXT, "createdAt" TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP)',
            f'CREATE TABLE "{orders_tbl}" ("id" TEXT PRIMARY KEY, "userId" TEXT NOT NULL, "total" INT NOT NULL, "createdAt" TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP)',
            f'CREATE VIEW "{active_view}" AS SELECT "id", "email", "name" FROM "{users_tbl}" WHERE "name" IS NOT NULL',
        )
        drop_statements = (
            f'DROP VIEW IF EXISTS "{active_view}"',
            f'DROP TABLE IF EXISTS "{orders_tbl}"',
            f'DROP TABLE IF EXISTS "{users_tbl}"',
        )

    try:
        for stmt in ddl_statements:
            client.execute_raw(stmt)

        created_a = client.user.create(UserCreateInput(email="alice@example.com", name="Alice"))
        created_b = client.user.create({"email": "bob@example.com", "name": "Bob"})
        client.user.create({"email": "carol@example.com"})
        test_case.assertEqual(client.user.count(), 3)

        updated = client.user.update(
            where=UserWhereInput(email=StringFilter(equals="bob@example.com")),
            data=UserUpdateInput(name="Robert"),
        )
        test_case.assertEqual(updated["name"], "Robert")

        ci_rows = client.user.find_many(
            where=UserWhereInput(name=StringFilter(contains="alice", mode="insensitive")),
        )
        test_case.assertEqual([r["email"] for r in ci_rows], ["alice@example.com"])

        skipped = client.user.find_many(order_by=UserOrderByInput(email="asc"), skip=1)
        test_case.assertEqual([r["email"] for r in skipped], ["bob@example.com", "carol@example.com"])

        view_rows = client.view(active_view).find_many(order_by={"email": "asc"})
        test_case.assertEqual([r["email"] for r in view_rows], ["alice@example.com", "bob@example.com"])

        now = datetime(2026, 2, 1, 0, 0, tzinfo=timezone.utc)
        client.order.create_many([
            {"id": "o1", "userId": created_a["id"], "total": 60, "createdAt": now},
            {"id": "o2", "userId": created_a["id"], "total": 90},
            {"id": "o3", "userId": created_b["id"], "total": 40, "createdAt": now},
        ])
        grouped = client.order.group_by(
            OrderGroupByArgs(
                by=["user_id"],
                having=OrderAggregateHavingInput(
                    _count={"_all": IntFilter(gte=2)},
                    _sum={"total": NumberFilter(gt=100)},
                ),
                _count={"_all": True, "created_at": True},
                _sum={"total": True},
            )
        )
        test_case.assertEqual(len(grouped), 1)
        test_case.assertEqual(grouped[0]["userId"], created_a["id"])
        test_case.assertEqual(grouped[0]["_sum"]["total"], 150.0)

        client.transaction(lambda tx: tx.table("User").create({"id": "u_tx_ok", "email": "tx@example.com", "name": "TxOk"}))
        test_case.assertEqual(client.user.count(), 4)

        def _abort(tx):
            tx.table("User").create({"id": "u_tx_rb", "email": "rb@example.com", "name": "Rollback"})
            raise RuntimeError("force rollback")

        with test_case.assertRaises(RuntimeError):
            client.transaction(_abort)
        test_case.assertEqual(client.user.count(), 4)

        if dialect == "sqlite":
            iso_flag = client.transaction(
                lambda tx: next(iter(tx.adapter.query_raw("PRAGMA read_uncommitted")[0].values())),
                isolation_level="ReadUncommitted",
                timeout=2.0,
            )
            test_case.assertEqual(iso_flag, 1)
            test_case.assertEqual(next(iter(client.query_raw("PRAGMA read_uncommitted")[0].values())), 0)
        elif dialect == "postgresql":
            iso_name = client.transaction(
                lambda tx: tx.query_raw("SHOW transaction_isolation")[0]["transaction_isolation"],
                isolation_level="Serializable",
                timeout=2.0,
            )
            test_case.assertEqual(iso_name, "serializable")

        with test_case.assertRaises(An5DatabaseError) as dup_ctx:
            client.user.create({"id": "dup_test_id", "email": "tx@example.com", "name": "DupEmail"})
        test_case.assertEqual(dup_ctx.exception.code, "P2002")

        test_case.assertEqual(client.order.delete_many()["count"], 3)
        test_case.assertEqual(client.user.delete_many()["count"], 4)
    finally:
        for stmt in drop_statements:
            try:
                client.execute_raw(stmt)
            except Exception:
                pass
        try:
            client.close()
        except Exception:
            pass
        set_adapter_metadata({"model_to_table": MODEL_TO_TABLE, "model_fields": MODEL_FIELDS, "relation_map": RELATION_MAP})


class LiveClientPostgresTest(unittest.TestCase):
    def test_live_postgres_generated_client(self):
        pg_url = (os.getenv("POSTGRES_DATABASE_URL") or "").strip()
        require_live = os.getenv("REQUIRE_LIVE_DB") == "1"
        if not pg_url:
            if require_live:
                self.fail("POSTGRES_DATABASE_URL is required when REQUIRE_LIVE_DB=1")
            self.skipTest("POSTGRES_DATABASE_URL not set")
        _run_live_generated_client_suite(self, "postgresql", pg_url)


class LiveClientMysqlTest(unittest.TestCase):
    def test_live_mysql_generated_client(self):
        mysql_url = (os.getenv("MYSQL_DATABASE_URL") or "").strip()
        require_live = os.getenv("REQUIRE_LIVE_DB") == "1"
        if not mysql_url:
            if require_live:
                self.fail("MYSQL_DATABASE_URL is required when REQUIRE_LIVE_DB=1")
            self.skipTest("MYSQL_DATABASE_URL not set")
        _run_live_generated_client_suite(self, "mysql", mysql_url)


class LiveClientMssqlTest(unittest.TestCase):
    def test_live_mssql_generated_client(self):
        mssql_url = (os.getenv("MSSQL_DATABASE_URL") or "").strip()
        require_live = os.getenv("REQUIRE_LIVE_DB") == "1"
        require_mssql = os.getenv("REQUIRE_LIVE_PYTHON_MSSQL") == "1"
        if not mssql_url:
            if require_live or require_mssql:
                self.fail("MSSQL_DATABASE_URL is required when REQUIRE_LIVE_DB=1 or REQUIRE_LIVE_PYTHON_MSSQL=1")
            self.skipTest("MSSQL_DATABASE_URL not set")

        try:
            import pyodbc  # type: ignore

            has_driver = any("SQL Server" in d or "FreeTDS" in d for d in pyodbc.drivers())
        except Exception:
            has_driver = False

        if not has_driver and not require_mssql:
            self.skipTest("pyodbc + SQL Server ODBC driver not installed")

        _run_live_generated_client_suite(self, "mssql", mssql_url)


class GeneratedClientContractParityTest(unittest.TestCase):
    def test_contract_version_and_sql_parity_through_generated_python_client(self):
        ir_path = root / "typescript" / "an5-ir.json"
        ir = json.loads(ir_path.read_text(encoding="utf-8"))
        self.assertEqual(CONTRACT_VERSION, ir["schemaVersion"])

        with tempfile.TemporaryDirectory(prefix="an5-client-parity-") as directory:
            with An5Client("sqlite:" + str(Path(directory) / "parity.sqlite")) as client:
                client.execute_raw(
                    "CREATE TABLE users (id TEXT PRIMARY KEY, email TEXT NOT NULL UNIQUE, name TEXT, created_at TEXT)"
                )
                client.user.create({"id": "1", "email": "1@example.com", "name": "VIP"})
                client.user.create({"id": "2", "email": "2@example.com", "name": None})
                client.user.create({"id": "3", "email": "3@example.com", "name": "100%_!x"})
                client.user.create({"id": "4", "email": "4@example.com", "name": "alpha"})

                in_null = client.user.find_many(
                    UserFindManyArgs(
                        where=UserWhereInput(name=StringFilter(in_=["vip", None], mode="insensitive")),
                        order_by=UserOrderByInput(id="asc"),
                    )
                )
                self.assertEqual([r["id"] for r in in_null], ["1", "2"])

                not_in_null = client.user.find_many(
                    UserFindManyArgs(
                        where=UserWhereInput(name=StringFilter(not_in=["vip", None], mode="insensitive")),
                        order_by=UserOrderByInput(id="asc"),
                    )
                )
                self.assertEqual([r["id"] for r in not_in_null], ["3", "4"])

                only_null = client.user.find_many(
                    UserFindManyArgs(
                        where=UserWhereInput(name=StringFilter(in_=[None])),
                        order_by=UserOrderByInput(id="asc"),
                    )
                )
                self.assertEqual([r["id"] for r in only_null], ["2"])

                escaped = client.user.find_many(
                    UserFindManyArgs(
                        where=UserWhereInput(name=StringFilter(contains="100%_!x")),
                    )
                )
                self.assertEqual([r["id"] for r in escaped], ["3"])

                nulls_last = client.user.find_many(
                    UserFindManyArgs(order_by=UserOrderByInput(name={"sort": "desc", "nulls": "last"}))
                )
                self.assertEqual(nulls_last[-1]["id"], "2")

                nulls_first = client.user.find_many(
                    UserFindManyArgs(order_by=UserOrderByInput(name={"sort": "asc", "nulls": "first"}))
                )
                self.assertEqual(nulls_first[0]["id"], "2")

                self.assertEqual(client.user.find_many(UserFindManyArgs(skip=1, take=0)), [])
                self.assertEqual(client.user.group_by(by=["name"], skip=1, take=0), [])


if __name__ == "__main__":
    live_only = "--live-only" in sys.argv
    if live_only:
        sys.argv = [a for a in sys.argv if a != "--live-only"]
        suite = unittest.TestSuite([
            unittest.defaultTestLoader.loadTestsFromTestCase(LiveClientPostgresTest),
            unittest.defaultTestLoader.loadTestsFromTestCase(LiveClientMysqlTest),
            unittest.defaultTestLoader.loadTestsFromTestCase(LiveClientMssqlTest),
        ])
        result = unittest.TextTestRunner(verbosity=2).run(suite)
        raise SystemExit(0 if result.wasSuccessful() else 1)
    unittest.main()
