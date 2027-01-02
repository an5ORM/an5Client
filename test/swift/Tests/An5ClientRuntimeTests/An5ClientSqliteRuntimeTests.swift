import XCTest
import An5Adapters
import An5Client

final class An5ClientSqliteRuntimeTests: XCTestCase {

    func testGeneratedClientCrudFiltersGroupingAndTransactions() throws {
        let db = try An5Db(path: ":memory:")
        try db.execute("""
            CREATE TABLE users (
                id TEXT PRIMARY KEY,
                email TEXT NOT NULL UNIQUE,
                name TEXT,
                createdAt TEXT NOT NULL DEFAULT '2026-01-01T00:00:00Z'
            )
        """)
        try db.execute("""
            CREATE TABLE orders (
                id TEXT PRIMARY KEY,
                userId TEXT NOT NULL,
                total INTEGER NOT NULL,
                createdAt TEXT
            )
        """)
        try db.execute("CREATE VIEW active_users AS SELECT id, email, name FROM users WHERE name IS NOT NULL")

        let alice = try db.user.create(User(id: "u1", email: "alice@example.com", name: "Alice"))
        XCTAssertEqual(alice.email, "alice@example.com")

        let batchCount = try db.user.createMany([
            User(id: "u2", email: "bob@example.com", name: "Bob"),
            User(id: "u3", email: "carol@example.com")
        ])
        XCTAssertEqual(batchCount, 2)
        XCTAssertEqual(try db.user.count(), 3)

        var ciWhere = An5Orm.UserWhere()
        ciWhere.name = An5Orm.StringFilter.has("ALI").insensitive()
        let ciMatches = try db.user.findMany(filter: ciWhere.build())
        XCTAssertEqual(ciMatches.map(\.email), ["alice@example.com"])

        // Empty OR matches no rows; NOT excludes branches.
        XCTAssertEqual(try db.user.findMany(filter: Query.or()).count, 0)
        let nonAlice = try db.user.findMany(Query(
            filter: Query.not(Query.equals("id", "u1")),
            orderBy: [["id": "asc"]]
        ))
        XCTAssertEqual(nonAlice.compactMap(\.id), ["u2", "u3"])

        // findUnique + partial update + upsert
        let bob = try db.user.findUnique(filter: ["email": "bob@example.com"])
        XCTAssertEqual(bob?.id, "u2")

        let updatedBob = try db.user.update(filter: ["id": "u2"], data: User(name: "Robert"))
        XCTAssertEqual(updatedBob?.email, "bob@example.com")
        XCTAssertEqual(updatedBob?.name, "Robert")

        let upsertedExisting = try db.user.upsert(
            filter: ["id": "u2"],
            create: User(id: "u2", email: "ignored@example.com", name: "Ignored"),
            update: User(name: "Bob Upserted")
        )
        XCTAssertEqual(upsertedExisting.name, "Bob Upserted")

        let upsertedNew = try db.user.upsert(
            filter: ["id": "u4"],
            create: User(id: "u4", email: "dave@example.com", name: "Dave"),
            update: User(name: "Dave Updated")
        )
        XCTAssertEqual(upsertedNew.email, "dave@example.com")

        // View client read
        XCTAssertEqual(try db.view("active_users").findMany().count, 3)

        // Orders for aggregate + typed OrderGroupBy + OrderAggregateHaving
        try db.order.createMany([
            Order(id: "o1", userId: "u1", total: 60, createdAt: Date(timeIntervalSince1970: 1_767_225_600)),
            Order(id: "o2", userId: "u1", total: 90),
            Order(id: "o3", userId: "u2", total: 40, createdAt: Date(timeIntervalSince1970: 1_767_312_000)),
            Order(id: "o4", userId: "u3", total: 200, createdAt: Date(timeIntervalSince1970: 1_767_398_400))
        ])

        var aggSpec = Aggregate()
        aggSpec.count = true
        aggSpec.sum = ["total"]
        aggSpec.minimum = ["total"]
        aggSpec.maximum = ["total"]
        let agg = try db.order.aggregate(aggSpec)
        XCTAssertEqual((agg["_count"] as? NSNumber)?.intValue, 4)
        XCTAssertEqual((agg["_sum_total"] as? NSNumber)?.intValue, 390)
        XCTAssertEqual((agg["_min_total"] as? NSNumber)?.intValue, 40)
        XCTAssertEqual((agg["_max_total"] as? NSNumber)?.intValue, 200)

        var countFilter = An5Orm.OrderCountAggregateFilter()
        countFilter._all = An5Orm.NumberFilter.atLeast(2)
        var sumFilter = An5Orm.OrderNumericAggregateFilter()
        sumFilter.total = An5Orm.NumberFilter.atLeast(150)
        var branchA = An5Orm.OrderAggregateHaving()
        branchA._count = countFilter
        branchA._sum = sumFilter

        var branchB = An5Orm.OrderAggregateHaving()
        branchB.userId = An5Orm.StringFilter.is("u3")

        let grouped = try db.order.groupBy(
            An5Orm.OrderGroupBy()
                .by("userId")
                .having(An5Orm.OrderAggregateHaving().or(branchA, branchB))
                .orderBy(An5Orm.OrderOrderBy().asc("userId"))
                .count("_all", "createdAt")
                .sum("total")
        )
        XCTAssertEqual(grouped.count, 2)
        XCTAssertEqual(grouped[0]["userId"] as? String, "u1")
        XCTAssertEqual((grouped[0]["_count"] as? NSNumber)?.intValue, 2)
        XCTAssertEqual((grouped[0]["_sum_total"] as? NSNumber)?.intValue, 150)
        XCTAssertEqual(grouped[1]["userId"] as? String, "u3")

        let paged = try db.order.groupBy(
            An5Orm.OrderGroupBy()
                .by("userId")
                .orderBy([["userId": "asc"]])
                .skip(1)
        )
        XCTAssertEqual(paged.count, 2)
        XCTAssertEqual(paged[0]["userId"] as? String, "u2")

        // Transaction rollback + nested rejection
        struct RollbackError: Error {}
        XCTAssertThrowsError(try db.transaction { tx in
            _ = try tx.table("User").delete(filter: ["id": "u4"])
            throw RollbackError()
        })
        XCTAssertEqual(try db.user.count(["id": "u4"]), 1)

        XCTAssertThrowsError(try db.transaction { tx in
            try tx.transaction { _ in }
        })

        // SQL parity checks: NULL-safe in/notIn, LIKE escaping, SortOrderInput nulls, and take(0).
        _ = try db.user.create(User(id: "u_esc", email: "esc@example.com", name: "100%_!x literal"))
        let inWithNull = try db.user.findMany(filter: ["name": ["in": ["alice", nil] as [Any?], "mode": "insensitive"]])
        XCTAssertEqual(inWithNull.count, 2)
        let notInWithNull = try db.user.findMany(filter: ["name": ["notIn": ["alice", nil] as [Any?], "mode": "insensitive"]])
        XCTAssertEqual(notInWithNull.count, 3)
        let onlyNullIn = try db.user.findMany(filter: ["name": ["in": [nil] as [Any?]]])
        XCTAssertEqual(onlyNullIn.count, 1)
        let likeEscaped = try db.user.findMany(filter: ["name": ["contains": "100%_!x"]])
        XCTAssertEqual(likeEscaped.count, 1)
        var nullsLast = Query()
        nullsLast.orderBy("name", .desc, nulls: .last)
        let lastRows = try db.user.findMany(nullsLast)
        XCTAssertNil(lastRows.last?.name)
        var nullsFirst = Query()
        nullsFirst.orderBy("name", .asc, nulls: .first)
        let firstRows = try db.user.findMany(nullsFirst)
        XCTAssertNil(firstRows.first?.name)
        XCTAssertEqual(try db.user.findMany(Query(skip: 1, take: 0)).count, 0)
        var grpTakeZero = Aggregate()
        grpTakeZero.by = ["userId"]
        grpTakeZero.skip = 1
        grpTakeZero.take = 0
        XCTAssertEqual(try db.order.groupBy(grpTakeZero).count, 0)
        _ = try db.user.delete(filter: ["id": "u_esc"])

        // Strict query validation
        XCTAssertThrowsError(try db.user.findMany(filter: ["nonexistent": "x"]))
        XCTAssertThrowsError(try db.user.findMany(filter: ["email": ["bogusOp": "x"]]))
        var badMode = An5Orm.UserWhere()
        badMode.name = An5Orm.StringFilter.is("Alice").mode("bogus")
        XCTAssertThrowsError(try db.user.findMany(filter: badMode.build()))

        var badHaving = An5Orm.OrderAggregateHaving()
        badHaving.total = An5Orm.NumberFilter.atLeast(10)
        XCTAssertThrowsError(try db.order.groupBy(
            An5Orm.OrderGroupBy().by("userId").having(badHaving)
        ))

        // delete / deleteMany + upsert/delete projection overloads
        let upsertedProjected = try db.user.upsert(
            filter: ["id": "u4"],
            create: User(id: "u4", email: "dave@example.com", name: "Dave"),
            update: User(name: "Dave Projected"),
            query: Query(select: ["id", "name"])
        )
        XCTAssertEqual(upsertedProjected.name, "Dave Projected")
        XCTAssertNil(upsertedProjected.email)

        XCTAssertThrowsError(try db.user.delete(filter: [:]))
        let deleted = try db.user.delete(
            filter: ["id": "u4"],
            query: Query(select: ["id", "email"])
        )
        XCTAssertEqual(deleted?.id, "u4")
        XCTAssertEqual(deleted?.email, "dave@example.com")
        XCTAssertNil(deleted?.name)
        XCTAssertEqual(try db.user.deleteMany(), 3)
        XCTAssertEqual(try db.user.count(), 0)

        for connStr in ["Data Source=:memory:;Mode=Memory", "sqlite:///:memory:?cache=shared", "SQLITE::MEMORY:"] {
            let connDb = try An5Db(connectionString: connStr)
            XCTAssertEqual(connDb.dialect, .sqlite)
            try connDb.execute("CREATE TABLE probe (id INTEGER PRIMARY KEY)")
            try connDb.execute("INSERT INTO probe (id) VALUES (?)", [1])
            let rows = try connDb.query("SELECT id FROM probe")
            XCTAssertEqual(rows.count, 1)
        }

        // Generated Swift client external VectorStore parity
        let recorded = LockBox()
        let transport: VectorHttpTransport = { method, url, _, body, _ in
            let bodyStr = body.flatMap { String(data: $0, encoding: .utf8) } ?? ""
            recorded.append("\(method) \(url) \(bodyStr)")
            if url.hasSuffix("/health") {
                return (200, Data("{\"status\":\"ok\"}".utf8))
            }
            if url.hasSuffix("/api/collections") {
                return (200, Data("{\"collections\":[{\"name\":\"col_swift\"},{\"name\":\"kb_swift\"}]}".utf8))
            }
            if url.hasSuffix("/search/text") {
                return (200, Data("{\"results\":[{\"id\":\"User:su1\",\"distance\":0.08,\"metadata\":{\"an5Id\":\"su1\",\"an5Model\":\"User\"}}]}".utf8))
            }
            if url.hasSuffix("/search/hybrid") {
                return (200, Data("{\"results\":[{\"id\":\"User:su2\",\"distance\":0.01,\"metadata\":{\"an5Id\":\"su2\",\"an5Model\":\"User\"}},{\"id\":\"User:su1\",\"distance\":0.05,\"metadata\":{\"an5Id\":\"su1\",\"an5Model\":\"User\"}}]}".utf8))
            }
            if url.hasSuffix("/search") {
                return (200, Data("{\"results\":[{\"id\":\"User:su2\",\"distance\":0.01,\"metadata\":{\"an5Id\":\"su2\",\"an5Model\":\"User\"}},{\"id\":\"User:su1\",\"distance\":0.25,\"metadata\":{\"an5Id\":\"su1\",\"an5Model\":\"User\"}}]}".utf8))
            }
            return (200, Data("{\"added\":2}".utf8))
        }
        let store = try HttpVectorStoreClient.fromConnectionString("nbase://mock:1307?collection=base_swift", transport: transport)
        try db.execute("ALTER TABLE users ADD COLUMN embedding TEXT")
        try db.execute("INSERT INTO users (id, email, name, embedding) VALUES ('su1', 'su1@example.com', 'SwOne', '[1,0]'), ('su2', 'su2@example.com', 'SwTwo', '[0,1]')")
        db.withVectorStore(store)
        XCTAssertFalse(db.isVectorStoreOnly)
        XCTAssertEqual(db.vectorHealth()["ok"] as? Bool, true)
        XCTAssertEqual(try db.listVectorCollections(), ["col_swift", "kb_swift"])
        XCTAssertEqual(try db.user.indexVectors(vectorField: "embedding", collection: "col_swift", namespace: "ns_swift", textField: "name"), 2)
        XCTAssertTrue(recorded.snapshot().contains(where: { $0.contains("SwOne") }))
        let swiftHits = try db.user.vectorSearch([0.0, 1.0], take: 2, vectorField: "embedding", collection: "col_swift", namespace: "ns_swift")
        XCTAssertEqual(swiftHits.map(\.id), ["su2", "su1"])
        XCTAssertTrue(recorded.snapshot().contains(where: { $0.contains("/col_swift/search") }))

        let swiftTextHits = try db.user.vectorSearch(take: 2, collection: "col_swift", text: "SwOne", rerank: true, includeText: true)
        XCTAssertEqual(swiftTextHits.map(\.id), ["su1"])
        let swiftHybHits = try db.user.vectorSearch([0.0, 1.0], take: 2, collection: "col_swift", text: "SwTwo", alpha: 0.7, rrfK: 60, rerank: true, includeText: true)
        XCTAssertEqual(swiftHybHits.map(\.id), ["su2", "su1"])
        XCTAssertTrue(recorded.snapshot().last?.contains("0.7") == true)

        let autoVec = try An5Db(connectionString: "nbase://localhost:1307?collection=docs_v2")
        XCTAssertTrue(autoVec.isVectorStoreOnly)
    }
}

private final class LockBox: @unchecked Sendable {
    private let lock = NSLock()
    private var items: [String] = []
    func append(_ value: String) {
        lock.lock()
        defer { lock.unlock() }
        items.append(value)
    }
    func snapshot() -> [String] {
        lock.lock()
        defer { lock.unlock() }
        return items
    }
}
