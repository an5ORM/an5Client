# Changelog

## [Unreleased]

### Added
- **Generated Go client SQL parity test coverage (`test/golang-runtime/client_test.go`)**: Added `TestGeneratedGoClientSqlParity` verifying literal `LIKE` wildcard escaping (`100%_!x`, both default and `Mode: "insensitive"`) and `Skip: 1` + `Take: 0` short-circuiting on `FindMany` and `GroupBy`.
- **Regenerated Rust client with `take: Some(0)` short-circuiting (`rust/src/client.rs`) & SQL parity test coverage (`test/rust-runtime/tests/sqlite_client.rs`)**: Regenerated `rust/src/client.rs` from `@an5/orm` so `find_many` and `group_by` return `Ok(Vec::new())` when `args.take == Some(0)` instead of passing `0` ("no limit") to `an5-adapters`, and added `generated_rust_client_sql_parity` verifying NULL-safe `in`/`notIn` (with `null` and `mode: "insensitive"`), literal `LIKE` wildcard escaping (`100%_!x`), `SortOrderInput` (`nulls: "first" | "last"`), and `skip: 1` + `take: Some(0)` short-circuiting on `find_many` and `group_by`.
- **Generated Swift client SQL parity test coverage (`test/swift/Tests/An5ClientRuntimeTests/An5ClientSqliteRuntimeTests.swift`)**: Added SQLite runtime assertions verifying NULL-safe `in`/`notIn` (with `nil` and `mode: "insensitive"`), literal `LIKE` wildcard escaping (`100%_!x`), `NullsOrder` (`orderBy(_:_:nulls:)`), and `skip: 1` + `take: 0` short-circuiting on `findMany` and `groupBy`.
- **Generated Java & Kotlin client SQL parity test coverage (`test/java/An5ClientSqliteRuntime.java`, `test/kotlin/An5ClientSqliteRuntime.kt`)**: Added SQLite runtime assertions verifying NULL-safe `in`/`notIn` (with `null` and `mode: "insensitive"`), literal `LIKE` wildcard escaping (`100%_!x`), `SortOrderInput` (`orderBy(..., nulls)` / `Nulls.FIRST` & `Nulls.LAST`), and `skip(1)` + `take(0)` short-circuiting on `findMany` and `groupBy`.
- **Generated Python client contract & SQL parity test coverage (`test/python-sqlite-runtime.py`)**: Added `GeneratedClientContractParityTest` verifying `CONTRACT_VERSION` matches `typescript/an5-ir.json`, NULL-safe `StringFilter(in_/not_in=[..., None], mode="insensitive")`, literal `LIKE` wildcard escaping (`contains="100%_!x"`), `SortOrderInput` (`nulls: "first" | "last"`), and `take=0` short-circuiting on `find_many`/`group_by`.
- **Regenerated TypeScript & Python clients with `$use`/`$on`/`$off` and `use`/`on`/`off` middleware/event hooks (`typescript/{base.*,index.*}`, `python/an5_client.py`, `test/{smoke.test.js,python-sqlite-runtime.py}`)**: Regenerated generated TS declarations/exports (`An5.An5Middleware`, `An5.An5MiddlewareParams`, `An5.An5QueryEvent`, `An5.An5ErrorEvent`, `An5Client.$use/$on/$off/$emit`) and Python `An5Client.use/on/off/emit`, and verified Python runtime middleware transformation, fluent chaining, query/error telemetry, and listener removal in `test/python-sqlite-runtime.py`.
- **Regenerated Python client with `An5DatabaseError` re-export (`python/{an5_client.py,__init__.py}`, `test/python-sqlite-runtime.py`)**: Regenerated Python client package from `@an5/orm` to export `An5DatabaseError` and verified `P2002` duplicate-key error normalization in `test/python-sqlite-runtime.py`.
- **Regenerated TypeScript & Python clients with `TransactionIsolationLevel` / `TransactionOptions` and `transaction` options (`typescript/{base.*,index.*}`, `python/an5_client.py`, `test/python-sqlite-runtime.py`)**: Regenerated generated TS declarations/exports (`An5.TransactionIsolationLevel`, `An5.TransactionOptions`, `$begin`) and Python `An5Client.transaction(..., isolation_level=None, timeout=None)`, and verified runtime `isolation_level="ReadUncommitted"` / `"Serializable"` and `timeout` handling in `test/python-sqlite-runtime.py`.
- **Regenerated TypeScript & Python clients with `createManyAndReturn` / `updateManyAndReturn` typing (`typescript/`, `python/{an5_orm_types.py,__init__.py}`, `test/python-sqlite-runtime.py`)**: Regenerated TS `TableClient` interfaces plus `<Model>CreateManyArgs`/`<Model>CreateManyAndReturnArgs`/`<Model>UpdateManyArgs`/`<Model>UpdateManyAndReturnArgs` and Python `CreateManyAndReturnArgs`/`UpdateManyAndReturnArgs` dataclasses, and verified `OrderCreateManyAndReturnArgs` (`skip_duplicates=True`, `omit`) and `OrderUpdateManyAndReturnArgs` (`select`) in `test/python-sqlite-runtime.py`.
- **Regenerated TypeScript & Python clients with `cursor` pagination args (`typescript/`, `python/an5_orm_types.py`, `test/python-sqlite-runtime.py`)**: Regenerated TS model `FindManyArgs`/`FindFirstArgs` and Python `an5_orm_types.py` dataclasses with `cursor` support, and verified forward and backward (`take=-2`) cursor paging in `test/python-sqlite-runtime.py`.
- **Regenerated TypeScript & Python clients with `findFirstOrThrow` / `findUniqueOrThrow` and `An5NotFoundError` (`typescript/base.*`, `python/{an5_client.py,__init__.py}`, `test/python-sqlite-runtime.py`)**: Regenerated TS `TableClient`/`ViewClient` non-null `findFirstOrThrow`/`findUniqueOrThrow` types and Python `An5NotFoundError` re-export, and verified `find_unique_or_throw` and `find_first_or_throw` (`code == "P2025"`) in `test/python-sqlite-runtime.py`.
- **Regenerated TypeScript & Python clients with `<Model>Omit` and `omit` query/write typing (`typescript/`, `python/{an5_orm_types.py,__init__.py}`, `test/python-sqlite-runtime.py`)**: Regenerated TS model/index definitions (`Omit` types and `omit` args across `Find*`/`Create`/`Update`/`Upsert`/`Delete`) and Python `Omit` dataclasses / `Find*Args` fields, and verified runtime `UserOmit` exclusion in `test/python-sqlite-runtime.py`.
- **Regenerated TypeScript & Python clients with `distinct` `FindManyArgs` / `FindFirstArgs` typing (`typescript/`, `python/an5_orm_types.py`, `test/python-sqlite-runtime.py`)**: Regenerated TS model args (`ScalarFieldEnum | ScalarFieldEnum[]`) and Python `FindManyArgs`/`FindFirstArgs` dataclasses with `distinct` support, and verified runtime `distinct` deduplication in `test/python-sqlite-runtime.py`.
- **Regenerated Python `An5Client` with pool and vector options (`python/an5_client.py`, `test/python-sqlite-runtime.py`)**: Regenerated `python/an5_client.py` from `@an5/orm` so `An5Client.__init__()` accepts and forwards `sqlite_vec`, `vector_strategy`, `pool_min`, `pool_max`, and `connection_timeout` to `create_an5_adapter()`, and added runtime validation in `test/python-sqlite-runtime.py`.
- **Regenerated Python `An5Client` with context-manager lifecycle and `view()` parity (`python/an5_client.py`, `test/python-sqlite-runtime.py`)**: Regenerated `python/an5_client.py` from `@an5/orm` to import `ViewClient` unconditionally and expose `view(name)`, `close()`, `__enter__()`, and `__exit__()`, and added SQLite `:memory:` `with An5Client(...)` and `client.view(...)` runtime tests in `test/python-sqlite-runtime.py`.
- **End-to-end schema IR contract regression tests (`test/contract.test.js`, `package.json`, `test/smoke.test.js`)**: Verified `an5-ir.json` matches `@an5/orm`'s `an5-ir.schema.json` contract (`schemaVersion: "1.0.0"`), TS/Python generated metadata (`contractVersion` / `CONTRACT_VERSION`) stay in sync, and `@an5/adapters` `assertCompatibleContractVersion` / `setAdapterMetadata` reject mismatched major versions and malformed values.
- **npm provenance attestation in release workflow (`.github/workflows/ci-release.yml`)**: Enabled `permissions: { contents: read, id-token: write }` and `npm publish --provenance --access public` on the `publish-npm` job for supply-chain verification on future npm releases.
- **Regenerated TypeScript & Python clients with versioned schema IR (`typescript/an5-ir.json`) and `contractVersion` / `CONTRACT_VERSION` metadata**: Regenerated clients from `@an5/orm` to emit `an5-ir.json` (`schemaVersion: "1.0.0"`), `export const contractVersion = "1.0.0"`, and `CONTRACT_VERSION = "1.0.0"` (forwarded to `set_adapter_metadata({"contract_version": CONTRACT_VERSION})`).
- **Regenerated Go and .NET clients with 6-provider external `VectorStore` parity (`golang/client.go`, `dotnet/An5DbContext.cs`, `test/`)** — regenerated standalone Go and .NET clients from `@an5/orm` to expose `HttpVectorStoreClient` (`CreateVectorStore` / `An5Provider.CreateVectorStore`, `NewHttpVectorStore` / `HttpVectorStoreClient.FromConnectionString`) across Qdrant, Chroma, Pinecone, Weaviate, and Milvus alongside `NBaseVectorClient` (`VectorHealth`, `ListVectorCollections`, `IndexVectors`, and `VectorSearch` hydration); verified across all five additional providers in `test/smoke.test.js`, `test/golang-runtime/client_test.go`, and `test/dotnet/Program.cs`.
- **Regenerated all 8 generated clients with `listVectorCollections` collection discovery parity (`typescript/`, `python/`, `dotnet/`, `golang/`, `rust/`, `java/`, `kotlin/`, `swift/`, `test/`)** — regenerated every client package from `@an5/orm` to expose `$listVectorCollections()` (TypeScript), `list_vector_collections()` (Python & Rust), `IVectorCollectionLister`/`ListVectorCollectionsAsync()`/`ListVectorCollections()` (.NET), `VectorCollectionLister`/`NBaseVectorClient.ListCollections()`/`ListVectorCollections()` (Go), `listVectorCollections()` (Java `An5DbContext` & Kotlin `An5Db`), and `listVectorCollections() throws -> [String]` (Swift `An5Db`); verified across `test/smoke.test.js`, `test/python-sqlite-runtime.py`, `test/dotnet/Program.cs`, `test/golang-runtime/client_test.go`, `test/rust-runtime/tests/sqlite_client.rs`, `test/java/An5ClientSqliteRuntime.java`, `test/kotlin/An5ClientSqliteRuntime.kt`, and `test/swift/Tests/An5ClientRuntimeTests/An5ClientSqliteRuntimeTests.swift`.
- **Regenerated Go and .NET clients with external `VectorStore`, `IndexVectors`, & NBase BM25/hybrid `VectorSearch` parity (`golang/`, `dotnet/`, `test/`)** — regenerated Go (`client.go`) and .NET (`An5DbContext.cs`) clients from `@an5/orm` to expose pluggable `VectorStoreProvider` / `IVectorStoreProvider` interfaces, standalone `NBaseVectorClient` (`nbase://` collection scoping, FNV-1a uint64 ID hashing, `/api/vectors`, `/api/search`, `/api/search/text`, `/api/search/hybrid`), vector-only `An5DbContext` modes with SQL guards, `SetVectorStore`/`WithVectorStore`/`VectorHealth`, `TableClient.IndexVectors(..., TextField)`, and rank-preserving sidecar & NBase BM25/hybrid `VectorSearch` (`Collection`, `Namespace`, `Text`, `Alpha`, `RrfK`, `Rerank`, `IncludeText`) across `TableClient` and `ViewClient`; verified in `test/smoke.test.js`, `test/golang-runtime/client_test.go`, and `test/dotnet/Program.cs`.
- **Regenerated Python, Rust, Java, Kotlin, and Swift clients with NBase BM25/hybrid `vectorSearch` & `textField` `indexVectors` parity (`python/`, `rust/`, `java/`, `kotlin/`, `swift/`, `test/`)** — regenerated client packages from updated `@an5/orm` generators to expose `An5Client.set_vector_store()` in Python, `<Model>HybridVectorSearchArgs` / `vector_search_hybrid()` / `index_vectors_with_text()` in Rust, 7-arg `indexVectors(..., textField, ...)` and 12-arg hybrid `vectorSearch` overloads in Java, and defaulted `textField` / `text` / `alpha` / `rrfK` / `rerank` / `includeText` parameters in Kotlin and Swift; verified across `test/smoke.test.js`, `test/python-sqlite-runtime.py`, `test/rust-runtime/tests/sqlite_client.rs`, `test/java/An5ClientSqliteRuntime.java`, `test/kotlin/An5ClientSqliteRuntime.kt`, and `test/swift/Tests/An5ClientRuntimeTests/An5ClientSqliteRuntimeTests.swift`.
- **Regenerated TypeScript, Python, Rust, Java, Kotlin, and Swift clients with external `VectorStore` parity (`typescript/`, `python/`, `rust/`, `java/`, `kotlin/`, `swift/`, `test/`)** — regenerated all generated client packages from updated `@an5/orm` generators to expose external `VectorStore` lifecycle helpers (`vectorHealth`/`$vectorHealth`/`vector_health`/`vector_health()`, `setVectorStore`/`withVectorStore`/`from_vector_store`/`connect_vector`), table `indexVectors`/`index_vectors`, and `collection`/`namespace`-scoped `vectorSearch`/`vector_search` on typed model and read-only view clients (excluding `indexVectors`/`index_vectors` from read-only view clients); verified across `test/smoke.test.js`, `test/python-sqlite-runtime.py`, `test/rust-runtime/tests/sqlite_client.rs`, `test/java/An5ClientSqliteRuntime.java`, `test/kotlin/An5ClientSqliteRuntime.kt`, and `test/swift/Tests/An5ClientRuntimeTests/An5ClientSqliteRuntimeTests.swift`.

### Fixed
- **Regenerated Rust client `delete()` safety & projections plus `create_with_projections()`, `upsert_with_projections()`, and `create_many_skip_duplicates()` (`rust/src/client.rs`, `test/rust-runtime/`)** — regenerated `rust/src/client.rs` so typed table `delete(&FindUniqueArgs)` delegates to `TableClient::delete(&DeleteArgs)` (returning `Result<Option<Model>>`, forwarding `include`/`select`, and rejecting missing or empty `where_` filters), and exposes `create_with_projections()`, `upsert_with_projections()`, and `create_many_skip_duplicates()`; verified in `test/rust-runtime/tests/sqlite_client.rs` and `test/rust-runtime/tests/live_client.rs`.
- **Regenerated Java, Kotlin, and Swift clients `delete()` & `upsert()` projection overloads (`java/ModelClient.java`, `kotlin/An5Db.kt`, `swift/Sources/An5Client/An5Db.swift`)** — added `An5Query` (`delete(where, query)`, `delete(query)`, `upsert(where, create, update, query)`), Kotlin `QueryBuilder` (`delete(filter, block)`, `upsert(filter, create, update, block)`), and Swift `Query` (`delete(filter:query:)`, `upsert(filter:create:update:query:)`) overloads to generated `ModelClient` classes, and verified `include`/`select` projection resolution and empty-`delete` rejection in `smoke.test.js`, `An5ClientSqliteRuntime.java`, `An5ClientSqliteRuntime.kt`, and `An5ClientSqliteRuntimeTests.swift`.
- **Regenerated Go, Rust, and Swift clients connection dialect detection & SQLite DSN parity (`golang/client.go`, `rust/src/filters.rs`, `swift/Sources/An5Client/An5Db.swift`)** — regenerated generated clients with full ADO/URI parity (`Data Source=:memory:` / `.db`/`.sqlite`/`.sqlite3`, query-trimmed file suffixes, MySQL `AllowPublicKeyRetrieval`/`AllowUserVariables`, PostgreSQL `Host=...` ADO/libpq detection, `mssql://`/`sqlserver://` scheme precedence, and Swift `An5Db.path()` ADO/URI normalization), and added runtime parity checks in `test/golang-runtime/client_test.go`, `test/rust-runtime/tests/sqlite_client.rs`, and `test/swift/Tests/An5ClientRuntimeTests/An5ClientSqliteRuntimeTests.swift`.
- **Regenerated `.NET` client `TableClient<T>.Create()` DB-generated / auto-increment PK & default-insert parity (`dotnet/An5DbContext.cs`, `test/dotnet/Program.cs`)** — regenerated `An5DbContext.cs` with `ModelPrimaryKeys`, `ModelPrimaryKeyIsString`, `IsUnsetNonStringId()`, `ExecuteInsert()`, `DEFAULT VALUES` / `() VALUES ()` empty inserts, `RETURNING *` / `OUTPUT INSERTED.*` (with trigger-table fallback) / `LastInsertedId` / `ORDER BY <id> DESC` key retrieval, and `[Key]`-aware `FindUnique`/`Update`/`Delete`/`Upsert`; added SQLite auto-increment, empty default, blob-safe fallback, keyed `Upsert`, string auto-UUID, and live DB checks in `test/dotnet/Program.cs`.
- **Regenerated Go client `TableClient[T].Create()`, `Delete()`, and `Upsert()` DB-generated / auto-increment PK parity (`golang/`, `test/golang-runtime/client_test.go`)** — regenerated the Go models (`pk:"true"` struct tags), `metadata.go` (`ModelPrimaryKeyIsString`), and `client.go` so `Create()` generates UUIDs for omitted string keys, supports `DEFAULT VALUES` / `() VALUES ()` inserts, retrieves DB-generated keys and server defaults via `RETURNING *` / `OUTPUT INSERTED.*` (with trigger-table fallback) / `LastInsertId()` / `ORDER BY <id> DESC` fallback, and `Upsert()` queries by resolved primary key rather than `FindUnique(ctx, nil)`; added SQLite, `database/sql/driver` dialect contract, and live PostgreSQL/MySQL/SQL Server tests in `test/golang-runtime/client_test.go`.
- **Regenerated `.NET` client `An5Provider.Detect()` SQL Server `Data Source=...` parity (`dotnet/An5DbContext.cs`, `test/dotnet/Program.cs`)** — regenerated the `.NET` client with `IsSqliteDataSource()` so SQL Server `Data Source=sqlhost,1433;Initial Catalog=app` strings resolve to `An5Dialect.Mssql` rather than `Sqlite`, alongside `file:...?` and PostgreSQL `Port=5432` detection.

### Added
- **Regenerated `.NET` client MySQL 8.4 support & live MySQL 8.4 integration (`dotnet/`, `test:integration:live:dotnet`)** — regenerated `dotnet/An5DbContext.cs` with `An5Dialect.Mysql`, `An5Provider.NormalizeMysql()`, `MySqlConnector` (`2.6.2`) connection opening, backtick quoting, `dbo.` prefix normalization, `LIMIT 18446744073709551615 OFFSET` skip-only pagination, and MySQL-safe `VectorSearch` fallback, updated `test/dotnet-compile-check.js` and `test/dotnet-sqlite-smoke.js`, and extended `test/dotnet/Program.cs` (`MYSQL_DATABASE_URL` with `VARCHAR(191)`/`DATETIME` DDL) to verify compiled `.NET` CRUD, `StringFilter` `Mode = "insensitive"`, `GroupBy` + `Having`, `Skip`-only pagination, and transactions against live MySQL 8.4 in CI alongside PostgreSQL and SQL Server.
- **Python live MySQL 8.4 generated client integration (`test:integration:live:python`)** — added `LiveClientMysqlTest` in `test/python-sqlite-runtime.py` (with MySQL `VARCHAR(191)`/`DATETIME` DDL and backtick quoting) verifying `An5Client(MYSQL_DATABASE_URL)` CRUD, `StringFilter(mode="insensitive")`, `skip`-only pagination, `OrderGroupByArgs` + `Having`, `ViewClient`, and `transaction()` commit/rollback against live MySQL 8.4 in CI alongside PostgreSQL and SQL Server.
- **Java & Kotlin live MySQL 8.4 generated client integration (`test:integration:live:java`, `test:integration:live:kotlin`)** — extended `test/client-compile-check.js` (`mysql-connector-j` download & `MYSQL_DATABASE_URL` wiring), `test/java/An5ClientSqliteRuntime.java`, and `test/kotlin/An5ClientSqliteRuntime.kt` to verify compiled Java (`An5DbContext`) and Kotlin (`An5Db`) CRUD, `StringFilter.insensitive()`, `ViewClient`, `aggregate`, `groupBy` + `HAVING` + `skip(1)`, and `transaction` commit/rollback against live MySQL 8.4 in CI alongside PostgreSQL and SQL Server.
- **Regenerated Go client MySQL support & live MySQL 8.4 integration (`golang/client.go`, `test:integration:live:go`)** — regenerated `golang/client.go` with `DialectMysql`, `NormalizeMysqlDsn`, backtick identifier/table quoting, `LIMIT 18446744073709551615 OFFSET` skip-only pagination, and MySQL-safe `VectorSearch` fallback (while keeping `golang/go.mod` zero-dependency), added `github.com/go-sql-driver/mysql` to the isolated `test/golang-runtime/` module, and extended `test/golang-runtime/client_test.go` to verify CRUD, `StringFilter{Mode: "insensitive"}`, `Aggregate`, `GroupBy` `Having` (`OR` + `Skip`), `ViewClient`, and `Transaction()` commit/rollback against live MySQL 8.4 in CI alongside PostgreSQL and SQL Server.
- **Regenerated Rust client MySQL support & live MySQL 8.4 integration (`test:integration:live:rust`)** — regenerated `rust/src/filters.rs` with `Dialect::Mysql` detection and backtick quoting, enabled `mysql` in `test/rust-runtime/Cargo.toml`, accepted `MYSQL_DATABASE_URL` in `test/rust-compile-check.js`, and parameterized `test/rust-runtime/tests/live_client.rs` to verify CRUD, `update_many`, `upsert`, `mode: "insensitive"`, `skip`-only pagination, `Aggregate`/`GroupBy` `Having`, `ViewClient`, and `transaction()` commit/rollback against both live PostgreSQL and MySQL 8.4 in CI.
- **Live SQL Server ODBC Python client integration (`test:integration:live:python`)** — generalized `test/python-sqlite-runtime.py` (`_run_live_generated_client_suite`, `LiveClientMssqlTest`) alongside `LiveClientPostgresTest` and enabled `--live-only` to verify `An5Client(MSSQL_DATABASE_URL)` CRUD, `update`, `StringFilter(mode="insensitive")`, `skip`-only pagination, `OrderGroupByArgs` + `having`, view reads, and `transaction()` commit/rollback over `pyodbc` + `msodbcsql18` against live SQL Server in CI.
- **Live PostgreSQL & SQL Server compiled Kotlin client integration (`test:integration:live:kotlin`)** — extended `test/kotlin/An5ClientSqliteRuntime.kt` and `test/client-compile-check.js` (`--live-only --kotlin-only`) verifying compiled Kotlin `An5Db` URIs (`postgres://` / `sqlserver://`), `User`/`Order` CRUD, `An5Orm.UserWhere` / `StringFilter.insensitive()`, `update`, `upsert`, `ViewClient`, `aggregate`, `An5Orm.OrderGroupBy` + `An5Orm.OrderAggregateHaving`, `skip(1)` pagination, and `transaction {}` commit/rollback against live PostgreSQL and SQL Server in CI.
- **Live PostgreSQL compiled Rust client integration (`test:integration:live:rust`)** — enabled `postgres` in `test/rust-runtime/Cargo.toml` (`sqlx` features), added `test/rust-runtime/tests/live_client.rs`, and added `--live-only` support to `test/rust-compile-check.js` verifying `An5Client::connect` CRUD, `update_many`, `upsert`, `StringFilter` `mode: "insensitive"`, `skip`-only pagination, `OrderAggregateArgs` (`_avg` float decoding), `OrderGroupByArgs` (`_count`, `_sum`, `_avg`, `OrderAggregateHavingInput`), `ViewClient` reads, and `transaction()` commit/rollback against live PostgreSQL in CI.
- **Live PostgreSQL Python client integration (`test:integration:live:python`)** — added `LiveClientPostgresTest` in `test/python-sqlite-runtime.py` and `--live-only` support in `test/python-tests.js` verifying `An5Client(POSTGRES_DATABASE_URL)` CRUD persistence (via Python adapter autocommit fix), typed `UserWhereInput`/`StringFilter(mode="insensitive")`, `skip`-only pagination, `OrderGroupByArgs` (`_count`, `_sum`, `OrderAggregateHavingInput`), view reads, and `transaction()` commit/rollback against live PostgreSQL in CI.
- **Regenerated Go client (`golang/client.go`) with DSN normalization and live PostgreSQL & SQL Server integration (`test:integration:live:go`)** — added `NormalizeDsn`, `NormalizePostgresDsn`, `NormalizeMssqlDsn`, and `NormalizeSqliteDsn` to generated Go clients and extended `test/golang-runtime/` (`pgx/v5` + `go-mssqldb` in test module dependencies while keeping `golang/go.mod` zero-dependency) to verify compiled Go `An5DbContext` CRUD, `StringFilter{Mode: "insensitive"}`, `Aggregate`, `GroupBy` `Having` (`OR` + `Skip`), `ViewClient`, and `Transaction()` commit/rollback against live PostgreSQL and SQL Server instances in CI.
- **Live PostgreSQL & SQL Server compiled Java client integration (`test:integration:live:java`)** — extended `test/java/An5ClientSqliteRuntime.java` and `test/client-compile-check.js` (`--live-only` + `POSTGRES_DATABASE_URL` / `MSSQL_DATABASE_URL` with `pgjdbc` / `mssql-jdbc`) to verify compiled Java `An5DbContext` execution (raw `postgres://` / `sqlserver://` URIs, CRUD, `StringFilter.insensitive()`, `aggregate`, `OrderGroupBy` + `HAVING`, `view()` reads, and `transaction()` commit/rollback) against live PostgreSQL and SQL Server instances in CI.
- **Regenerated `.NET` client (`dotnet/An5DbContext.cs`) with URI connection normalization and quoted PostgreSQL/MSSQL CRUD** — accepts `postgres://`/`postgresql://` and `sqlserver://`/`mssql://` URIs directly in `An5DbContext` (`An5Provider.NormalizePostgres` / `An5Provider.NormalizeMssql`) and quotes table and resolved column identifiers consistently across `FindMany`, `FindFirst`, `FindUnique`, `Create`, `Update`, `Delete`, `Count`, `UpdateMany`, `DeleteMany`, `Aggregate`, and `GroupBy`.
- **Live PostgreSQL & SQL Server compiled `.NET` client integration (`test:integration:live:dotnet`)** — extended `test/dotnet/Program.cs` and `test/dotnet-sqlite-smoke.js` (`--live-only` + `POSTGRES_DATABASE_URL` / `MSSQL_DATABASE_URL`) to verify compiled `.NET` CRUD, case-insensitive `StringFilter` (`Contains`/`In`), `GroupBy` + `Having`, `Skip`-only pagination, and transaction commit/rollback against live PostgreSQL and SQL Server instances in CI.

## [0.2.1] - 2026-12-14

### Added
- **Java, Kotlin, and Swift SQLite runtime test suites (`test:java`)** — `test/client-compile-check.js` now runs end-to-end in-memory SQLite verification against the generated `java/`, `kotlin/` (supporting both `kotlinc` and Gradle), and `swift/` clients (`test/java/An5ClientSqliteRuntime.java`, `test/kotlin/An5ClientSqliteRuntime.kt`, and `test/swift/`), covering CRUD, partial updates, `upsert`, `StringFilter` case-insensitive matching, `aggregate`, typed `groupBy` + `HAVING` filters, `view()` reads, transaction rollback, and strict query validation.
- **Java `ModelClient` and `ViewClient` convenience overloads** — regenerated `java/ModelClient.java` and `java/ViewClient.java` with `findMany(Map<String, Object> where)`, no-arg `findFirst()`, and no-arg `count()` (plus `createMany(List<T>)` and no-arg `deleteMany()` on `ModelClient`).

## [0.2.0] - 2026-11-28

### Added
- Regenerated the TypeScript, Python, .NET, Go, Rust, Java, Kotlin and Swift clients from `@an5/orm` 1.4.0 with typed relation filters (`some`/`none`/`every`, `is`/`isNot`), case-insensitive `mode`, `GroupByArgs.having`, per-field `_count`, eager `include` types, and read-only `ViewClient` parity.
- `findUnique` query overloads and relation-count accessors in the Java, Kotlin and Swift clients.
- Expanded SQLite runtime tests for relation filters, HAVING, include pagination and `_count` in every generated client.

### Changed
- Java and Kotlin filter builders expose `.insensitive()` and Swift exposes `StringFilter.insensitive()`; the Go and Rust `StringFilter` types carry `Mode`/`mode`.
- `_count` results keep their selected fields and are hydrated on nested includes.

## [0.1.8] - 2026-11-07

### Added
- Synchronized generated .NET, Go, and Python clients with complete query capabilities (Aggregate, GroupBy, where input handling).
- Synchronized Python TypedDict `_<Model>Required` and `<Model>Row` definitions to include all model fields for static type checkers.

## [0.1.7] - 2026-10-21

### Fixed
- Regenerated the .NET (`dotnet/An5DbContext.cs`), Go (`golang/client.go`) and Java (`java/An5Values.java`) clients from the `an5Orm` 1.3.2 generator:
  - The .NET `TableClient<T>` now binds `float[]`/`double[]` vectors as JSON arrays via `An5Provider.Bindable`, decodes stored vector columns (`float[]`, `byte[]` float32 BLOBs and JSON text) through `DecodeVectorColumn`, and scores `float[]` properties across `cosine`, `euclidean` and `dot` metrics in `VectorSearch`.
  - The Go `TableClient[T]` skips the SQL Server `VECTOR_DISTANCE` query on SQLite and encodes/decodes float32 vector slices on write and read.
  - The Java `An5Values.asVector` delegates to `an5.adapters.base.SqliteVectors.decodeVector`.

## [0.1.6] - 2026-10-10

### Fixed
- Regenerated the Java and Python clients from the corrected generator. The checked-in `An5DbContext.java` javadoc example used `Filters.eq("name", "Ada")`, which does not compile because `Filters.eq` takes the filter value alone, and the Python `an5_client.py` and `an5_orm_types.py` docstrings showed an `order_by` on `created_at` where the column is `createdAt`, plus a `UserWhereInput(...)` query argument the Python adapter does not accept.

## [0.1.5] - 2026-10-08

### Added
- regenerate the Rust client with vector_search (8da4eb4)
- The generated Rust client exposes `vector_search` and a typed `<Model>VectorSearchArgs`, so
  `db.embeddingConfig().vector_search(..)` ranks a `VECTOR(n)` column the way the other seven
  clients do. Regenerated from the an5Orm generator.
- Runtime tests for the generated clients: the Go client against real SQLite (create,
  filter, transaction rollback verified through `Count`, `UpdateMany`, `DeleteMany`), the
  Rust client over `sqlx`, and the Python client. `test:go` and `test:rust` now run them,
  and `test:python` executes the client instead of only compiling it.

### Changed
- Update `rust/src/client.rs`.
- Update `pyproject.toml`.

### Fixed
- **The Go client treated SQLite as SQL Server** — the bare connection string `"sqlite"`
  now selects `DialectSqlite` instead of silently defaulting to SQL Server.
- **The Go client kept the `dbo.` schema prefix under SQLite** — the prefix is stripped
  for SQLite, which has no `dbo` schema.
- **`OR: []`, an empty `OR` branch and `NOT: {}` did not build a constraint** — they now
  produce `1=0` / `1=1` as the ORM does, instead of silently matching every row.
  **This changes results.** A filter that used `OR: []` to mean "no restriction" now
  matches nothing.

## [0.1.4] - 2026-10-04

### Added
- Add the generated Java, Kotlin and Swift clients alongside the existing TypeScript, Python, .NET, Go and Rust artifacts.
- Regenerate TypeScript metadata with isId primary-key markers, allowing adapters to use schema IDs instead of field-name guesses.

## [0.1.3] - 2026-10-03

- Align SQLite query semantics and empty filter branches across generated runtimes.

## [0.1.2] - 2026-10-02

### Fixed
- **`Order.total` was generated as a Go `string` and a Rust `i64`** — the column is
  `INT`. The generators read the collapsed TypeScript type, which is `number` for
  `INT`, `FLOAT` and `DECIMAL` alike, and the Go type table matched none of them. Now
  `int` and `i32`.

  Breaking for Rust and Go consumers of this package: the Go type could not hold a
  number at all, and the Rust one is narrower than it was.

### Note
- `0.1.1` was recorded here but never reached `package.json`, which stayed at `0.1.0`.
  This release is `0.1.2` so the version and this file stay in step.

## [0.1.1] - 2026-08-19



## [0.1.1] - 2026-08-19

- chore: update build

## [0.1.0] - 2026-07-04

- Initial release
