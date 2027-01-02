package an5.client.test

import an5.adapters.Dialect
import an5.adapters.Sort
import an5.adapters.base.Metadata
import an5.adapters.vector.VectorStoreProvider
import an5.adapters.eq
import an5.adapters.notOf
import an5.adapters.orOf
import an5.client.An5Db
import an5.client.An5Metadata
import an5.client.An5Orm
import an5.client.Order
import an5.client.User
import java.time.LocalDateTime
import java.util.UUID

/**
 * Runtime SQLite integration test for the generated Kotlin client in `an5Client/kotlin`.
 */
object An5ClientSqliteRuntime {
    private var failures = 0

    private fun check(label: String, condition: Boolean) {
        if (!condition) {
            System.err.println("FAIL: $label")
            failures++
        }
    }

    private fun checkEquals(label: String, actual: Any?, expected: Any?) {
        if (actual != expected) {
            System.err.println("FAIL: $label (got $actual, expected $expected)")
            failures++
        }
    }

    private inline fun checkThrowsIllegalArgument(label: String, block: () -> Unit) {
        try {
            block()
            System.err.println("FAIL: $label (expected IllegalArgumentException, none thrown)")
            failures++
        } catch (_: IllegalArgumentException) {
            // Expected strict validation error.
        } catch (other: Throwable) {
            System.err.println("FAIL: $label (unexpected ${other::class.simpleName}: ${other.message})")
            failures++
        }
    }

    @JvmStatic
    fun main(args: Array<String>) {
        val liveOnly = args.contains("--live-only")
        if (!liveOnly) {
            runSqliteSuite()
        }
        runLiveDatabases(liveOnly)

        if (failures > 0) {
            System.err.println("An5ClientSqliteRuntime failed with $failures failure(s).")
            System.exit(1)
        }
        println(
            if (liveOnly) {
                "an5Client Kotlin live DB runtime tests passed"
            } else {
                "an5Client Kotlin SQLite runtime tests passed"
            },
        )
    }

    private fun runSqliteSuite() {
        An5Db("sqlite::memory:").use { db ->
            db.execute(
                """
                CREATE TABLE users (
                    id TEXT PRIMARY KEY,
                    email TEXT NOT NULL UNIQUE,
                    name TEXT,
                    createdAt TEXT NOT NULL DEFAULT '2026-01-01T00:00:00'
                )
                """.trimIndent(),
            )
            db.execute(
                """
                CREATE TABLE orders (
                    id TEXT PRIMARY KEY,
                    userId TEXT NOT NULL,
                    total INTEGER NOT NULL,
                    createdAt TEXT
                )
                """.trimIndent(),
            )
            db.execute("CREATE VIEW active_users AS SELECT id, email, name FROM users WHERE name IS NOT NULL")

            val alice = db.user.create(User(id = "u1", email = "alice@example.com", name = "Alice"))
            check("create returns persisted user", alice.email == "alice@example.com")

            val createdCount = db.user.createMany(
                listOf(
                    User(id = "u2", email = "bob@example.com", name = "Bob"),
                    User(id = "u3", email = "carol@example.com"),
                ),
            )
            checkEquals("createMany count", createdCount, 2)
            checkEquals("count all users", db.user.count(), 3L)

            // Typed An5Orm.UserWhere + case-insensitive StringFilter
            val ciWhere = An5Orm.UserWhere(
                name = An5Orm.StringFilter.has("ALI").insensitive(),
            ).build()
            val ciUsers = db.user.findMany(ciWhere)
            checkEquals("insensitive StringFilter count", ciUsers.size, 1)
            checkEquals("insensitive StringFilter email", ciUsers[0].email, "alice@example.com")

            // Empty OR / NOT + query builder
            checkEquals("empty OR matches no rows", db.user.findMany(orOf()).size, 0)
            val nonAlice = db.user.findMany {
                where(notOf("id" eq "u1"))
                orderBy("id", Sort.ASC)
            }
            checkEquals("notOf excludes u1", nonAlice.mapNotNull { it.id }, listOf("u2", "u3"))

            // findFirst / findUnique / partial update / upsert
            val bob = db.user.findUnique(mapOf("email" to "bob@example.com"))
            check("findUnique finds bob", bob?.id == "u2")

            val updatedBob = db.user.update(mapOf("id" to "u2"), User(name = "Robert"))
            checkEquals("partial update preserves email", updatedBob?.email, "bob@example.com")
            checkEquals("partial update sets name", updatedBob?.name, "Robert")

            val upsertedExisting = db.user.upsert(
                mapOf("id" to "u2"),
                User(id = "u2", email = "ignored@example.com", name = "Ignored"),
                User(name = "Bob Upserted"),
            )
            checkEquals("upsert existing updates name", upsertedExisting.name, "Bob Upserted")

            val upsertedNew = db.user.upsert(
                mapOf("id" to "u4"),
                User(id = "u4", email = "dave@example.com", name = "Dave"),
                User(name = "Dave Updated"),
            )
            checkEquals("upsert new inserts row", upsertedNew.email, "dave@example.com")

            // View client read
            checkEquals("active_users view row count", db.view("active_users").findMany().size, 3)

            // Orders for aggregate + typed OrderGroupBy + OrderAggregateHaving
            db.order.createMany(
                listOf(
                    Order(id = "o1", userId = "u1", total = 60, createdAt = LocalDateTime.of(2026, 1, 1, 0, 0)),
                    Order(id = "o2", userId = "u1", total = 90),
                    Order(id = "o3", userId = "u2", total = 40, createdAt = LocalDateTime.of(2026, 1, 2, 0, 0)),
                    Order(id = "o4", userId = "u3", total = 200, createdAt = LocalDateTime.of(2026, 1, 3, 0, 0)),
                ),
            )

            val agg = db.order.aggregate {
                count()
                sum("total")
                min("total")
                max("total")
            }
            checkEquals("aggregate _count", (agg["_count"] as Number).toInt(), 4)
            checkEquals("aggregate _sum_total", (agg["_sum_total"] as Number).toInt(), 390)
            checkEquals("aggregate _min_total", (agg["_min_total"] as Number).toInt(), 40)
            checkEquals("aggregate _max_total", (agg["_max_total"] as Number).toInt(), 200)

            val grouped = db.order.groupBy(
                An5Orm.OrderGroupBy()
                    .by("userId")
                    .having(
                        An5Orm.OrderAggregateHaving.orOf(
                            An5Orm.OrderAggregateHaving(
                                _count = An5Orm.OrderCountAggregateFilter(_all = An5Orm.NumberFilter.atLeast(2)),
                                _sum = An5Orm.OrderNumericAggregateFilter(total = An5Orm.NumberFilter.atLeast(150)),
                            ),
                            An5Orm.OrderAggregateHaving(userId = An5Orm.StringFilter.`is`("u3")),
                        ),
                    )
                    .orderBy(An5Orm.OrderOrderBy().asc("userId"))
                    .count("_all", "createdAt")
                    .sum("total"),
            )
            checkEquals("groupBy having rows", grouped.size, 2)
            checkEquals("groupBy row 0 userId", grouped[0]["userId"], "u1")
            checkEquals("groupBy row 0 _count", (grouped[0]["_count"] as Number).toInt(), 2)
            checkEquals("groupBy row 0 _sum_total", (grouped[0]["_sum_total"] as Number).toInt(), 150)
            checkEquals("groupBy row 1 userId", grouped[1]["userId"], "u3")

            val paged = db.order.groupBy(
                An5Orm.OrderGroupBy()
                    .by("userId")
                    .orderBy("userId", Sort.ASC)
                    .skip(1),
            )
            checkEquals("groupBy skip(1) count", paged.size, 2)
            checkEquals("groupBy skip(1) first userId", paged[0]["userId"], "u2")

            // SQL parity checks: NULL-safe in/notIn, LIKE escaping, SortOrderInput nulls, and take(0).
            db.user.create(User(id = "u_esc", email = "esc@example.com", name = "100%_!x literal"))
            val inWithNull = db.user.findMany(
                mapOf("name" to mapOf("in" to listOf("alice", null), "mode" to "insensitive")),
            )
            checkEquals("in with null + insensitive count", inWithNull.size, 2)
            val notInWithNull = db.user.findMany(
                mapOf("name" to mapOf("notIn" to listOf("alice", null), "mode" to "insensitive")),
            )
            checkEquals("notIn with null + insensitive count", notInWithNull.size, 3)
            val onlyNullIn = db.user.findMany(mapOf("name" to mapOf("in" to listOf(null))))
            checkEquals("in [null] matches carol", onlyNullIn.size, 1)
            val likeEscaped = db.user.findMany(
                An5Orm.UserWhere(name = An5Orm.StringFilter.has("100%_!x")).build(),
            )
            checkEquals("LIKE literal escaping matches u_esc", likeEscaped.size, 1)
            val nameNullsLast = db.user.findMany {
                orderBy("name", Sort.DESC, an5.adapters.Nulls.LAST)
            }
            check("orderBy desc nulls last puts null last", nameNullsLast.last().name == null)
            val nameNullsFirst = db.user.findMany {
                orderBy("name", Sort.ASC, an5.adapters.Nulls.FIRST)
            }
            check("orderBy asc nulls first puts null first", nameNullsFirst.first().name == null)
            val grpTakeZero = db.order.groupBy(
                An5Orm.OrderGroupBy().by("userId").skip(1).take(0),
            )
            checkEquals("groupBy skip(1) take(0) empty", grpTakeZero.size, 0)
            checkEquals("findMany skip(1) take(0) empty", db.user.findMany { skip(1); take(0) }.size, 0)
            db.user.delete(mapOf("id" to "u_esc"))

            // Transaction rollback and nested transaction rejection
            var rolledBack = false
            try {
                db.transaction { tx ->
                    tx.table("User").delete(mapOf("id" to "u4"))
                    throw IllegalStateException("force rollback")
                }
            } catch (_: IllegalStateException) {
                rolledBack = true
            }
            check("transaction rollback threw", rolledBack)
            checkEquals("u4 persists after rollback", db.user.count(mapOf("id" to "u4")), 1L)

            var nestedRejected = false
            try {
                db.transaction { tx ->
                    tx.transaction { _ -> }
                }
            } catch (_: IllegalStateException) {
                nestedRejected = true
            }
            check("nested transaction rejected", nestedRejected)

            // Strict validation
            checkThrowsIllegalArgument("unknown field") {
                db.user.findMany(mapOf("nonexistent" to "x"))
            }
            checkThrowsIllegalArgument("unknown operator") {
                db.user.findMany(mapOf("email" to mapOf("bogusOp" to "x")))
            }
            checkThrowsIllegalArgument("invalid StringFilter mode") {
                db.user.findMany(
                    An5Orm.UserWhere(name = An5Orm.StringFilter.`is`("Alice").mode("bogus")).build(),
                )
            }
            checkThrowsIllegalArgument("ungrouped field in HAVING") {
                db.order.groupBy(
                    An5Orm.OrderGroupBy()
                        .by("userId")
                        .having(An5Orm.OrderAggregateHaving(total = An5Orm.NumberFilter.atLeast(10))),
                )
            }

            // delete / deleteMany + upsert/delete projection overloads
            val upsertedProjected = db.user.upsert(
                mapOf("id" to "u4"),
                User(id = "u4", email = "dave@example.com", name = "Dave"),
                User(name = "Dave Projected"),
            ) {
                select("id", "name")
            }
            checkEquals("upsert with select sets name", upsertedProjected.name, "Dave Projected")
            check("upsert with select omits unselected email", upsertedProjected.email == null)

            checkThrowsIllegalArgument("empty delete filter rejected") {
                db.user.delete(emptyMap())
            }
            val deleted = db.user.delete(mapOf("id" to "u4")) {
                select("id", "email")
            }
            checkEquals("delete returns removed user", deleted?.id, "u4")
            checkEquals("delete with select preserves email", deleted?.email, "dave@example.com")
            check("delete with select omits name", deleted?.name == null)
            checkEquals("deleteMany clears remaining users", db.user.deleteMany(), 3)
            checkEquals("count after deleteMany", db.user.count(), 0L)

            // Generated Kotlin client external VectorStore parity
            db.execute("ALTER TABLE users ADD COLUMN embedding TEXT")
            db.execute(
                "INSERT INTO users (id, email, name, embedding) VALUES ('ku1', 'ku1@example.com', 'KtOne', '[1,0]'), ('ku2', 'ku2@example.com', 'KtTwo', '[0,1]')",
            )
            val vecCalls = mutableListOf<String>()
            val sidecarStore = VectorStoreProvider.fromConnectionString("nbase://mock:1307?collection=base_kt") { method, url, _, body, _ ->
                vecCalls.add("$method $url ${body ?: ""}")
                when {
                    url.endsWith("/health") -> "{\"status\":\"ok\"}"
                    url.endsWith("/api/collections") -> "{\"collections\":[{\"name\":\"col_kt\"},{\"name\":\"kb_kt\"}]}"
                    url.endsWith("/search/text") -> "{\"results\":[{\"id\":\"User:ku1\",\"distance\":0.09,\"metadata\":{\"an5Id\":\"ku1\",\"an5Model\":\"User\"}}]}"
                    url.endsWith("/search/hybrid") -> "{\"results\":[{\"id\":\"User:ku2\",\"distance\":0.01,\"metadata\":{\"an5Id\":\"ku2\",\"an5Model\":\"User\"}},{\"id\":\"User:ku1\",\"distance\":0.07,\"metadata\":{\"an5Id\":\"ku1\",\"an5Model\":\"User\"}}]}"
                    url.endsWith("/search") -> "{\"results\":[{\"id\":\"User:ku2\",\"distance\":0.01,\"metadata\":{\"an5Id\":\"ku2\",\"an5Model\":\"User\"}},{\"id\":\"User:ku1\",\"distance\":0.22,\"metadata\":{\"an5Id\":\"ku1\",\"an5Model\":\"User\"}}]}"
                    else -> "{\"added\":2}"
                }
            }
            db.withVectorStore(sidecarStore)
            checkEquals("kotlin vectorHealth ok", db.vectorHealth()["ok"], true)
            checkEquals("kotlin listVectorCollections", db.listVectorCollections(), listOf("col_kt", "kb_kt"))
            checkEquals("kotlin isVectorStoreOnly false", db.isVectorStoreOnly, false)
            checkEquals(
                "kotlin ModelClient.indexVectors",
                db.user.indexVectors(vectorField = "embedding", collection = "col_kt", namespace = "ns_kt", textField = "name"),
                2,
            )
            check("kotlin ModelClient.indexVectors sent textField", vecCalls.any { it.contains("\"text\":\"KtOne\"") })
            val vecHits = db.user.vectorSearch(
                doubleArrayOf(0.0, 1.0),
                take = 2,
                vectorField = "embedding",
                collection = "col_kt",
                namespace = "ns_kt",
            )
            checkEquals("kotlin vectorSearch hydrated count", vecHits.size, 2)
            checkEquals("kotlin vectorSearch rank 0", vecHits[0].id, "ku2")
            checkEquals("kotlin vectorSearch rank 1", vecHits[1].id, "ku1")
            check("kotlin forwarded collection override", vecCalls.any { it.contains("/col_kt/search") })

            val textHits = db.user.vectorSearch(text = "KtOne", take = 2, collection = "col_kt", rerank = true, includeText = true)
            checkEquals("kotlin text vectorSearch hydrated ku1", textHits.first().id, "ku1")
            val hybHits = db.user.vectorSearch(
                doubleArrayOf(0.0, 1.0),
                take = 2,
                collection = "col_kt",
                text = "KtTwo",
                alpha = 0.7,
                rrfK = 60,
                rerank = true,
                includeText = true,
            )
            checkEquals("kotlin hybrid vectorSearch rank 0", hybHits[0].id, "ku2")
            check("kotlin hybrid vectorSearch sends alpha", vecCalls.last().contains("\"alpha\":0.7"))

            An5Db(sidecarStore).use { vecOnly ->
                checkEquals("kotlin An5Db(store) vectorStoreOnly", vecOnly.isVectorStoreOnly, true)
            }
        }
    }

    private fun runLiveDatabases(liveOnly: Boolean) {
        val pgUrl = System.getenv("POSTGRES_DATABASE_URL")?.trim().orEmpty()
        val mysqlUrl = System.getenv("MYSQL_DATABASE_URL")?.trim().orEmpty()
        val mssqlUrl = System.getenv("MSSQL_DATABASE_URL")?.trim().orEmpty()
        val requireLive = System.getenv("REQUIRE_LIVE_DB") == "1"

        if (pgUrl.isEmpty() && mysqlUrl.isEmpty() && mssqlUrl.isEmpty()) {
            if (requireLive || liveOnly) {
                if (requireLive) {
                    throw IllegalStateException("REQUIRE_LIVE_DB=1 requires POSTGRES_DATABASE_URL, MYSQL_DATABASE_URL, or MSSQL_DATABASE_URL")
                }
                println("An5ClientSqliteRuntime: no live database URLs configured, skipping")
            }
            return
        }

        if (pgUrl.isNotEmpty()) {
            runLiveClientSuite("PostgreSQL", pgUrl, Dialect.POSTGRES)
        } else if (requireLive) {
            throw IllegalStateException("REQUIRE_LIVE_DB=1 requires POSTGRES_DATABASE_URL")
        }
        if (mysqlUrl.isNotEmpty()) {
            runLiveClientSuite("MySQL", mysqlUrl, Dialect.MYSQL)
        } else if (requireLive) {
            throw IllegalStateException("REQUIRE_LIVE_DB=1 requires MYSQL_DATABASE_URL")
        }
        if (mssqlUrl.isNotEmpty()) {
            runLiveClientSuite("SQL Server", mssqlUrl, Dialect.MSSQL)
        } else if (requireLive) {
            throw IllegalStateException("REQUIRE_LIVE_DB=1 requires MSSQL_DATABASE_URL")
        }
    }

    private fun runLiveClientSuite(label: String, connectionString: String, expectedDialect: Dialect) {
        val suffix = UUID.randomUUID().toString().replace("-", "").substring(0, 12)
        val usersTbl = "an5_kt_cli_users_$suffix"
        val ordersTbl = "an5_kt_cli_orders_$suffix"
        val activeView = "an5_kt_cli_active_$suffix"

        val strCol = when (expectedDialect) {
            Dialect.MSSQL -> "NVARCHAR(255)"
            Dialect.MYSQL -> "VARCHAR(191)"
            else -> "TEXT"
        }
        val dtCol = when (expectedDialect) {
            Dialect.MSSQL -> "DATETIME2"
            Dialect.MYSQL -> "DATETIME"
            else -> "TIMESTAMP"
        }
        val dtDefault = if (expectedDialect == Dialect.MSSQL) "GETUTCDATE()" else "CURRENT_TIMESTAMP"
        val q = { name: String -> expectedDialect.quoteIdentifier(name) }

        An5Db(connectionString).use { db ->
            checkEquals("live $label dialect", Dialect.detect(connectionString), expectedDialect)

            val liveTables = HashMap(An5Metadata.modelToTable)
            liveTables["User"] = usersTbl
            liveTables["Order"] = ordersTbl
            Metadata.setAdapterMetadata(
                linkedMapOf<String, Any?>(
                    "modelToTable" to liveTables,
                    "modelFields" to An5Metadata.modelFields,
                    "relationMap" to An5Metadata.relationMap,
                ),
            )

            try {
                db.execute(
                    "CREATE TABLE ${q(usersTbl)} (${q("id")} $strCol PRIMARY KEY, ${q("email")} $strCol NOT NULL UNIQUE, ${q("name")} $strCol, ${q("createdAt")} $dtCol NOT NULL DEFAULT $dtDefault)",
                )
                db.execute(
                    "CREATE TABLE ${q(ordersTbl)} (${q("id")} $strCol PRIMARY KEY, ${q("userId")} $strCol NOT NULL, ${q("total")} INT NOT NULL, ${q("createdAt")} $dtCol)",
                )
                db.execute(
                    "CREATE VIEW ${q(activeView)} AS SELECT ${q("id")}, ${q("email")}, ${q("name")} FROM ${q(usersTbl)} WHERE ${q("name")} IS NOT NULL",
                )

                val alice = db.user.create(User(id = "u1", email = "alice@example.com", name = "Alice"))
                check("live $label create returns user", alice.email == "alice@example.com")

                val batchCreated = db.user.createMany(
                    listOf(
                        User(id = "u2", email = "bob@example.com", name = "Bob"),
                        User(id = "u3", email = "carol@example.com"),
                    ),
                )
                checkEquals("live $label createMany count", batchCreated, 2)
                checkEquals("live $label count()", db.user.count(), 3L)

                val ciUsers = db.user.findMany(
                    An5Orm.UserWhere(name = An5Orm.StringFilter.has("ALI").insensitive()).build(),
                )
                checkEquals("live $label insensitive count", ciUsers.size, 1)
                checkEquals("live $label insensitive email", ciUsers[0].email, "alice@example.com")

                val updatedBob = db.user.update(mapOf("id" to "u2"), User(name = "Robert"))
                checkEquals("live $label update preserves email", updatedBob?.email, "bob@example.com")
                checkEquals("live $label update sets name", updatedBob?.name, "Robert")

                val upsertedNew = db.user.upsert(
                    mapOf("id" to "u4"),
                    User(id = "u4", email = "dave@example.com", name = "Dave"),
                    User(name = "Dave Updated"),
                )
                checkEquals("live $label upsert inserts row", upsertedNew.email, "dave@example.com")

                checkEquals("live $label activeView skips null name", db.view(activeView).findMany().size, 3)

                db.order.createMany(
                    listOf(
                        Order(id = "o1", userId = "u1", total = 60, createdAt = LocalDateTime.of(2026, 1, 1, 0, 0)),
                        Order(id = "o2", userId = "u1", total = 90),
                        Order(id = "o3", userId = "u2", total = 40, createdAt = LocalDateTime.of(2026, 1, 2, 0, 0)),
                        Order(id = "o4", userId = "u3", total = 200, createdAt = LocalDateTime.of(2026, 1, 3, 0, 0)),
                    ),
                )

                val agg = db.order.aggregate {
                    count()
                    sum("total")
                    min("total")
                    max("total")
                }
                checkEquals("live $label aggregate _count", (agg["_count"] as Number).toInt(), 4)
                checkEquals("live $label aggregate _sum_total", (agg["_sum_total"] as Number).toInt(), 390)

                val grouped = db.order.groupBy(
                    An5Orm.OrderGroupBy()
                        .by("userId")
                        .having(
                            An5Orm.OrderAggregateHaving.orOf(
                                An5Orm.OrderAggregateHaving(
                                    _count = An5Orm.OrderCountAggregateFilter(_all = An5Orm.NumberFilter.atLeast(2)),
                                    _sum = An5Orm.OrderNumericAggregateFilter(total = An5Orm.NumberFilter.atLeast(150)),
                                ),
                                An5Orm.OrderAggregateHaving(userId = An5Orm.StringFilter.`is`("u3")),
                            ),
                        )
                        .orderBy(An5Orm.OrderOrderBy().asc("userId"))
                        .count("_all", "createdAt")
                        .sum("total"),
                )
                checkEquals("live $label groupBy having rows", grouped.size, 2)
                checkEquals("live $label groupBy row 0 userId", grouped[0]["userId"], "u1")
                checkEquals("live $label groupBy row 0 _sum_total", (grouped[0]["_sum_total"] as Number).toInt(), 150)
                checkEquals("live $label groupBy row 1 userId", grouped[1]["userId"], "u3")

                val paged = db.order.groupBy(
                    An5Orm.OrderGroupBy()
                        .by("userId")
                        .orderBy("userId", Sort.ASC)
                        .skip(1),
                )
                checkEquals("live $label groupBy skip(1) count", paged.size, 2)
                checkEquals("live $label groupBy skip(1) first userId", paged[0]["userId"], "u2")

                var rolledBack = false
                try {
                    db.transaction { tx ->
                        tx.table("User").delete(mapOf("id" to "u4"))
                        throw IllegalStateException("force rollback")
                    }
                } catch (_: IllegalStateException) {
                    rolledBack = true
                }
                check("live $label transaction rollback threw", rolledBack)
                checkEquals("live $label u4 persists after rollback", db.user.count(mapOf("id" to "u4")), 1L)

                db.transaction { tx ->
                    tx.table("User").create(mapOf("id" to "u5", "email" to "eve@example.com", "name" to "Eve"))
                }
                checkEquals("live $label u5 persisted after commit", db.user.count(mapOf("id" to "u5")), 1L)

                checkThrowsIllegalArgument("live $label invalid mode") {
                    db.user.findMany(
                        An5Orm.UserWhere(name = An5Orm.StringFilter.`is`("Alice").mode("bogus")).build(),
                    )
                }

                println("an5Client live $label Kotlin suite passed")
            } finally {
                runCatching { db.execute("DROP VIEW IF EXISTS ${q(activeView)}") }
                runCatching { db.execute("DROP TABLE IF EXISTS ${q(ordersTbl)}") }
                runCatching { db.execute("DROP TABLE IF EXISTS ${q(usersTbl)}") }
            }
        }
    }
}
