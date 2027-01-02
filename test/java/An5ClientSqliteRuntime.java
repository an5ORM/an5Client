import java.sql.SQLException;
import java.util.Arrays;
import java.util.Collections;
import java.util.LinkedHashMap;
import java.util.List;
import java.util.Map;
import java.util.UUID;

import an5.adapters.An5Aggregate;
import an5.adapters.An5Query;
import an5.adapters.base.Dialect;
import an5.adapters.base.Metadata;
import an5.adapters.vector.VectorStoreProvider;
import an5.client.An5DbContext;
import an5.client.An5Metadata;
import an5.client.An5OrmTypes;
import an5.client.Order;
import an5.client.User;

/**
 * Runtime SQLite and live PostgreSQL / SQL Server integration test for the generated Java client in
 * {@code an5Client/java}.
 *
 * <p>Exercises the generated {@link An5DbContext}, {@code ModelClient}, {@code An5OrmTypes},
 * {@code An5Metadata}, transactions, aggregates, {@code groupBy} + {@code HAVING}, and strict
 * query validation.
 */
public final class An5ClientSqliteRuntime {

  private static int failures = 0;

  private static void check(String label, boolean condition) {
    if (!condition) {
      System.err.println("FAIL: " + label);
      failures++;
    }
  }

  private static void checkEquals(String label, Object actual, Object expected) {
    boolean ok = expected == null ? actual == null : expected.equals(actual);
    if (!ok) {
      System.err.println("FAIL: " + label + " (got " + actual + ", expected " + expected + ")");
      failures++;
    }
  }

  private static void checkThrowsIllegalArgument(String label, ThrowingWork work) {
    try {
      work.run();
      System.err.println("FAIL: " + label + " (expected IllegalArgumentException, none thrown)");
      failures++;
    } catch (IllegalArgumentException expected) {
      // Expected strict validation error.
    } catch (Exception other) {
      System.err.println("FAIL: " + label + " (unexpected " + other.getClass().getName() + ": " + other.getMessage() + ")");
      failures++;
    }
  }

  @FunctionalInterface
  private interface ThrowingWork {
    void run() throws Exception;
  }

  public static void main(String[] args) throws Exception {
    boolean liveOnly = false;
    if (args != null) {
      for (String arg : args) {
        if ("--live-only".equals(arg)) {
          liveOnly = true;
        }
      }
    }

    if (!liveOnly) {
      runSqliteSuite();
    }

    boolean requireLive = "1".equals(System.getenv("REQUIRE_LIVE_DB"));
    String pgUrl = System.getenv("POSTGRES_DATABASE_URL");
    String mysqlUrl = System.getenv("MYSQL_DATABASE_URL");
    String mssqlUrl = System.getenv("MSSQL_DATABASE_URL");

    if (pgUrl != null && !pgUrl.trim().isEmpty()) {
      runLiveClientSuite("PostgreSQL", pgUrl.trim(), Dialect.POSTGRES);
    } else if (requireLive) {
      System.err.println("FAIL: POSTGRES_DATABASE_URL is required when REQUIRE_LIVE_DB=1");
      failures++;
    }

    if (mysqlUrl != null && !mysqlUrl.trim().isEmpty()) {
      runLiveClientSuite("MySQL", mysqlUrl.trim(), Dialect.MYSQL);
    } else if (requireLive) {
      System.err.println("FAIL: MYSQL_DATABASE_URL is required when REQUIRE_LIVE_DB=1");
      failures++;
    }

    if (mssqlUrl != null && !mssqlUrl.trim().isEmpty()) {
      runLiveClientSuite("SQL Server", mssqlUrl.trim(), Dialect.MSSQL);
    } else if (requireLive) {
      System.err.println("FAIL: MSSQL_DATABASE_URL is required when REQUIRE_LIVE_DB=1");
      failures++;
    }

    if (failures > 0) {
      System.err.println("An5ClientSqliteRuntime failed with " + failures + " failure(s).");
      System.exit(1);
    }
    System.out.println("an5Client Java " + (liveOnly ? "live DB" : "SQLite") + " runtime tests passed");
  }

  private static void runSqliteSuite() {
    try (An5DbContext db = new An5DbContext("sqlite::memory:")) {
      db.executeRaw(
          "CREATE TABLE users ("
              + "id TEXT PRIMARY KEY, "
              + "email TEXT NOT NULL UNIQUE, "
              + "name TEXT, "
              + "createdAt TEXT NOT NULL DEFAULT '2026-01-01T00:00:00'"
              + ")");
      db.executeRaw(
          "CREATE TABLE orders ("
              + "id TEXT PRIMARY KEY, "
              + "userId TEXT NOT NULL, "
              + "total INTEGER NOT NULL, "
              + "createdAt TEXT"
              + ")");
      db.executeRaw(
          "CREATE VIEW active_users AS SELECT id, email, name FROM users WHERE name IS NOT NULL");

      User alice = db.getUser().create(new User().withId("u1").withEmail("alice@example.com").withName("Alice"));
      check("create returns persisted user", alice != null && "alice@example.com".equals(alice.getEmail()));

      int batchCreated = db.getUser().createMany(
          Arrays.asList(
              new User().withId("u2").withEmail("bob@example.com").withName("Bob"),
              new User().withId("u3").withEmail("carol@example.com")));
      checkEquals("createMany(List) count", batchCreated, 2);
      checkEquals("count() all users", db.getUser().count(), 3L);

      // Case-insensitive StringFilter and findMany(Map) overload.
      An5OrmTypes.UserWhere ciWhere = new An5OrmTypes.UserWhere();
      ciWhere.Name = An5OrmTypes.StringFilter.has("ALI").insensitive();
      List<User> ciMatches = db.getUser().findMany(ciWhere.toMap());
      checkEquals("findMany(Map) insensitive count", ciMatches.size(), 1);
      checkEquals("findMany(Map) insensitive email", ciMatches.get(0).getEmail(), "alice@example.com");

      // Empty OR matches nothing; NOT excludes branches.
      checkEquals("empty OR matches no rows", db.getUser().findMany(An5OrmTypes.Filters.or()).size(), 0);
      List<User> notAlice = db.getUser().findMany(
          new An5Query()
              .where(An5OrmTypes.Filters.not(Collections.singletonMap("id", "u1")))
              .orderBy("id", "asc"));
      checkEquals("NOT excludes u1", notAlice.size(), 2);
      checkEquals("NOT first remaining user", notAlice.get(0).getId(), "u2");

      // findFirst() / findFirst(Map) / findUnique(Map)
      User firstAny = db.getUser().findFirst();
      check("findFirst() returns a user", firstAny != null);
      User uniqueBob = db.getUser().findUnique(Collections.singletonMap("email", "bob@example.com"));
      check("findUnique(Map) finds bob", uniqueBob != null && "u2".equals(uniqueBob.getId()));

      // Partial update leaves untouched fields unchanged.
      User updatedBob = db.getUser().update(
          Collections.singletonMap("id", "u2"),
          new User().withName("Robert"));
      checkEquals("update preserves email", updatedBob.getEmail(), "bob@example.com");
      checkEquals("update changes name", updatedBob.getName(), "Robert");

      // Upsert updates existing and inserts missing.
      User upsertedExisting = db.getUser().upsert(
          Collections.singletonMap("id", "u2"),
          new User().withId("u2").withEmail("ignored@example.com").withName("Ignored"),
          new User().withName("Bob Upserted"));
      checkEquals("upsert existing updates name", upsertedExisting.getName(), "Bob Upserted");

      User upsertedNew = db.getUser().upsert(
          Collections.singletonMap("id", "u4"),
          new User().withId("u4").withEmail("dave@example.com").withName("Dave"),
          new User().withName("Dave Updated"));
      checkEquals("upsert new inserts row", upsertedNew.getEmail(), "dave@example.com");

      // View read via An5ViewClient.
      List<Map<String, Object>> activeViewRows = db.view("active_users").findMany();
      checkEquals("active_users view skips null name u3", activeViewRows.size(), 3);

      // Orders for aggregate + groupBy + HAVING.
      db.getOrder().createMany(Arrays.asList(
          new Order().withId("o1").withUserId("u1").withTotal(60).withCreatedAt(java.time.LocalDateTime.of(2026, 1, 1, 0, 0)),
          new Order().withId("o2").withUserId("u1").withTotal(90),
          new Order().withId("o3").withUserId("u2").withTotal(40).withCreatedAt(java.time.LocalDateTime.of(2026, 1, 2, 0, 0)),
          new Order().withId("o4").withUserId("u3").withTotal(200).withCreatedAt(java.time.LocalDateTime.of(2026, 1, 3, 0, 0))));

      Map<String, Object> agg = db.getOrder().aggregate(
          new An5Aggregate().count().sum("total").min("total").max("total"));
      checkEquals("aggregate _count", ((Number) agg.get("_count")).intValue(), 4);
      checkEquals("aggregate _sum_total", ((Number) agg.get("_sum_total")).intValue(), 390);
      checkEquals("aggregate _min_total", ((Number) agg.get("_min_total")).intValue(), 40);
      checkEquals("aggregate _max_total", ((Number) agg.get("_max_total")).intValue(), 200);

      An5OrmTypes.OrderAggregateHaving highCountOrSum = new An5OrmTypes.OrderAggregateHaving();
      highCountOrSum._count = new An5OrmTypes.OrderCountAggregateFilter();
      highCountOrSum._count._all = An5OrmTypes.NumberFilter.atLeast(2);
      highCountOrSum._sum = new An5OrmTypes.OrderNumericAggregateFilter();
      highCountOrSum._sum.Total = An5OrmTypes.NumberFilter.atLeast(150);

      An5OrmTypes.OrderAggregateHaving byU3 = new An5OrmTypes.OrderAggregateHaving();
      byU3.UserId = An5OrmTypes.StringFilter.is("u3");

      An5OrmTypes.OrderAggregateHaving having = new An5OrmTypes.OrderAggregateHaving()
          .or(highCountOrSum, byU3);

      List<Map<String, Object>> grouped = db.getOrder().groupBy(
          new An5OrmTypes.OrderGroupBy()
              .by("userId")
              .having(having)
              .orderBy(new An5OrmTypes.OrderOrderBy().by("userId"))
              .count("_all", "createdAt")
              .sum("total"));
      checkEquals("groupBy having rows", grouped.size(), 2);
      checkEquals("groupBy row 0 userId", grouped.get(0).get("userId"), "u1");
      checkEquals("groupBy row 0 _count", ((Number) grouped.get(0).get("_count")).intValue(), 2);
      checkEquals("groupBy row 0 _sum_total", ((Number) grouped.get(0).get("_sum_total")).intValue(), 150);
      checkEquals("groupBy row 1 userId", grouped.get(1).get("userId"), "u3");

      // Offset-only pagination in groupBy on SQLite.
      List<Map<String, Object>> pagedGroups = db.getOrder().groupBy(
          new An5OrmTypes.OrderGroupBy()
              .by("userId")
              .orderBy("userId", "asc")
              .skip(1));
      checkEquals("groupBy skip(1) count", pagedGroups.size(), 2);
      checkEquals("groupBy skip(1) first userId", pagedGroups.get(0).get("userId"), "u2");

      // SQL parity checks: NULL-safe in/notIn, LIKE escaping, SortOrderInput nulls, and take(0).
      db.getUser().create(new User().withId("u_esc").withEmail("esc@example.com").withName("100%_!x literal"));
      Map<String, Object> inNullFilter = new LinkedHashMap<String, Object>();
      inNullFilter.put("in", Arrays.asList("alice", null));
      inNullFilter.put("mode", "insensitive");
      List<User> inWithNull = db.getUser().findMany(Collections.singletonMap("name", inNullFilter));
      checkEquals("in with null + insensitive count", inWithNull.size(), 2);
      Map<String, Object> notInNullFilter = new LinkedHashMap<String, Object>();
      notInNullFilter.put("notIn", Arrays.asList("alice", null));
      notInNullFilter.put("mode", "insensitive");
      List<User> notInWithNull = db.getUser().findMany(Collections.singletonMap("name", notInNullFilter));
      checkEquals("notIn with null + insensitive count", notInWithNull.size(), 3);
      List<User> onlyNullIn = db.getUser().findMany(
          Collections.singletonMap("name", Collections.singletonMap("in", Collections.singletonList(null))));
      checkEquals("in [null] matches carol", onlyNullIn.size(), 1);
      List<User> likeEscaped = db.getUser().findMany(
          Collections.singletonMap("name", An5OrmTypes.StringFilter.has("100%_!x").toMap()));
      checkEquals("LIKE literal escaping matches u_esc", likeEscaped.size(), 1);
      List<User> nameNullsLast = db.getUser().findMany(new An5Query().orderBy("name", "desc", "last"));
      check("orderBy desc nulls last puts null last", nameNullsLast.get(nameNullsLast.size() - 1).getName() == null);
      List<User> nameNullsFirst = db.getUser().findMany(new An5Query().orderBy("name", "asc", "first"));
      check("orderBy asc nulls first puts null first", nameNullsFirst.get(0).getName() == null);
      List<Map<String, Object>> grpNullsFirst = db.getUser().groupBy(
          new an5.adapters.An5GroupBy().by("name").count().orderBy("name", "asc", "first"));
      check("groupBy orderBy asc nulls first puts null first", grpNullsFirst.get(0).get("name") == null);
      checkEquals("findMany skip(1) take(0) empty", db.getUser().findMany(new An5Query().skip(1).take(0)).size(), 0);
      checkEquals("groupBy skip(1) take(0) empty", db.getOrder().groupBy(new An5OrmTypes.OrderGroupBy().by("userId").skip(1).take(0)).size(), 0);
      db.getUser().delete(Collections.singletonMap("id", "u_esc"));

      // Transaction rollback restores prior state.
      try {
        db.transaction(tx -> {
          tx.table("User").delete(Collections.singletonMap("id", "u4"));
          throw new RuntimeException("force rollback");
        });
        check("transaction should have thrown", false);
      } catch (RuntimeException expected) {
        check("transaction rollback message", "force rollback".equals(expected.getMessage()));
      }
      checkEquals("u4 remains after transaction rollback", db.getUser().count(Collections.singletonMap("id", "u4")), 1L);

      // Strict query validation rejects unknown fields, operators, modes, and ungrouped HAVING fields.
      checkThrowsIllegalArgument("unknown where field", () ->
          db.getUser().findMany(Collections.singletonMap("nonexistent", "x")));
      checkThrowsIllegalArgument("unknown filter operator", () -> {
        Map<String, Object> badOp = new LinkedHashMap<String, Object>();
        badOp.put("bogusOp", "x");
        db.getUser().findMany(Collections.singletonMap("email", badOp));
      });
      checkThrowsIllegalArgument("invalid StringFilter mode", () -> {
        An5OrmTypes.UserWhere badMode = new An5OrmTypes.UserWhere();
        badMode.Name = An5OrmTypes.StringFilter.is("Alice").mode("bogus");
        db.getUser().findMany(badMode.toMap());
      });
      checkThrowsIllegalArgument("ungrouped scalar field in having", () -> {
        An5OrmTypes.OrderAggregateHaving invalidHaving = new An5OrmTypes.OrderAggregateHaving();
        invalidHaving.Total = An5OrmTypes.NumberFilter.atLeast(10);
        db.getOrder().groupBy(new An5OrmTypes.OrderGroupBy().by("userId").having(invalidHaving));
      });

      // delete / deleteMany() + upsert/delete projection overloads
      User upsertedProjected = db.getUser().upsert(
          Collections.singletonMap("id", "u4"),
          new User().withId("u4").withEmail("dave@example.com").withName("Dave"),
          new User().withName("Dave Projected"),
          new An5Query().select("id", "name"));
      checkEquals("upsert with select sets name", upsertedProjected.getName(), "Dave Projected");
      check("upsert with select omits unselected email", upsertedProjected.getEmail() == null);

      checkThrowsIllegalArgument("empty delete filter rejected", () -> {
        db.getUser().delete(Collections.emptyMap());
      });
      User deleted = db.getUser().delete(
          Collections.singletonMap("id", "u4"),
          new An5Query().select("id", "email"));
      checkEquals("delete returns removed user", deleted.getId(), "u4");
      checkEquals("delete with select preserves selected email", deleted.getEmail(), "dave@example.com");
      check("delete with select omits unselected name", deleted.getName() == null);
      checkEquals("deleteMany() clears remaining users", db.getUser().deleteMany(), 3);
      checkEquals("count() after deleteMany()", db.getUser().count(), 0L);

      // Generated client external VectorStore parity (sidecar + collection/namespace + vector-only)
      db.executeRaw("ALTER TABLE users ADD COLUMN embedding TEXT");
      db.executeRaw(
          "INSERT INTO users (id, email, name, embedding) VALUES ('vu1', 'vu1@example.com', 'VecOne', '[1,0]'), ('vu2', 'vu2@example.com', 'VecTwo', '[0,1]')");
      final java.util.List<String> vecUrls = new java.util.ArrayList<String>();
      VectorStoreProvider sidecarStore = VectorStoreProvider.fromConnectionString(
          "nbase://mock:1307?collection=base_users",
          (method, url, headers, body, timeout) -> {
            vecUrls.add(method + " " + url + " " + (body == null ? "" : body));
            if (url.endsWith("/health")) return "{\"status\":\"ok\"}";
            if (url.endsWith("/api/collections")) return "{\"collections\":[{\"name\":\"col_java\"},{\"name\":\"kb_java\"}]}";
            if (url.endsWith("/search/text")) {
              return "{\"results\":[{\"id\":\"User:vu1\",\"distance\":0.09,\"metadata\":{\"an5Id\":\"vu1\",\"an5Model\":\"User\"}}]}";
            }
            if (url.endsWith("/search/hybrid")) {
              return "{\"results\":[{\"id\":\"User:vu2\",\"distance\":0.01,\"metadata\":{\"an5Id\":\"vu2\",\"an5Model\":\"User\"}},{\"id\":\"User:vu1\",\"distance\":0.07,\"metadata\":{\"an5Id\":\"vu1\",\"an5Model\":\"User\"}}]}";
            }
            if (url.endsWith("/search")) {
              return "{\"results\":[{\"id\":\"User:vu2\",\"distance\":0.02,\"metadata\":{\"an5Id\":\"vu2\",\"an5Model\":\"User\"}},{\"id\":\"User:vu1\",\"distance\":0.19,\"metadata\":{\"an5Id\":\"vu1\",\"an5Model\":\"User\"}}]}";
            }
            return "{\"added\":2}";
          });
      db.withVectorStore(sidecarStore);
      checkEquals("sidecar vectorHealth ok", Boolean.TRUE, db.vectorHealth().get("ok"));
      checkEquals("generated listVectorCollections", List.of("col_java", "kb_java"), db.listVectorCollections());
      checkEquals("sidecar isVectorStoreOnly false", false, db.isVectorStoreOnly());
      int indexedCount = db.getUser().indexVectors("embedding", "name", null, 10, 50, "col_java", "ns_java");
      checkEquals("generated ModelClient.indexVectors count", indexedCount, 2);
      check("generated ModelClient.indexVectors forwarded textField",
          vecUrls.stream().anyMatch(u -> u.contains("\"text\":\"VecOne\"")));
      List<User> vecHits = db.getUser().vectorSearch(
          new double[] {0.0, 1.0}, 2, null, "embedding", "cosine", "col_java", "ns_java");
      checkEquals("generated ModelClient.vectorSearch hydrated count", vecHits.size(), 2);
      checkEquals("generated ModelClient.vectorSearch rank 0", vecHits.get(0).getId(), "vu2");
      checkEquals("generated ModelClient.vectorSearch rank 1", vecHits.get(1).getId(), "vu1");
      check("generated vectorSearch forwarded collection override",
          vecUrls.stream().anyMatch(u -> u.contains("/col_java/search")));

      List<User> textHits = db.getUser().vectorSearch(
          null, "VecOne", 2, null, "embedding", "cosine", "col_java", null, null, null, Boolean.TRUE, Boolean.TRUE);
      checkEquals("generated text vectorSearch hydrated vu1", textHits.get(0).getId(), "vu1");
      List<User> hybHits = db.getUser().vectorSearch(
          new double[] {0.0, 1.0}, "VecTwo", 2, null, "embedding", "cosine", "col_java", null, Double.valueOf(0.7), Integer.valueOf(60), Boolean.TRUE, Boolean.TRUE);
      checkEquals("generated hybrid vectorSearch rank 0", hybHits.get(0).getId(), "vu2");
      check("generated hybrid vectorSearch sends alpha",
          vecUrls.get(vecUrls.size() - 1).contains("\"alpha\":0.7"));

      try (An5DbContext vecOnly = An5DbContext.createVector("qdrant://localhost:6333/docs")) {
        checkEquals("An5DbContext.createVector vectorStoreOnly", true, vecOnly.isVectorStoreOnly());
      }
    } catch (Exception e) {
      throw new RuntimeException(e);
    }
  }

  private static void runLiveClientSuite(String label, String connectionString, Dialect dialect)
      throws Exception {
    String suffix = UUID.randomUUID().toString().replace("-", "").substring(0, 12);
    String usersTbl = "an5_java_cli_users_" + suffix;
    String ordersTbl = "an5_java_cli_orders_" + suffix;
    String activeView = "an5_java_cli_active_" + suffix;

    String qUsers = dialect.quoteIdentifier(usersTbl);
    String qOrders = dialect.quoteIdentifier(ordersTbl);
    String qView = dialect.quoteIdentifier(activeView);
    String qId = dialect.quoteIdentifier("id");
    String qEmail = dialect.quoteIdentifier("email");
    String qName = dialect.quoteIdentifier("name");
    String qCreatedAt = dialect.quoteIdentifier("createdAt");
    String qUserId = dialect.quoteIdentifier("userId");
    String qTotal = dialect.quoteIdentifier("total");

    String strCol =
        dialect == Dialect.MSSQL
            ? "NVARCHAR(255)"
            : dialect == Dialect.MYSQL ? "VARCHAR(191)" : "TEXT";
    String dtCol =
        dialect == Dialect.MSSQL
            ? "DATETIME2"
            : dialect == Dialect.MYSQL ? "DATETIME" : "TIMESTAMP";
    String dtDefault = dialect == Dialect.MSSQL ? "GETUTCDATE()" : "CURRENT_TIMESTAMP";

    try (An5DbContext db = new An5DbContext(connectionString)) {
      checkEquals("live " + label + " dialect", Dialect.detect(connectionString), dialect);

      Map<String, String> liveTables = new LinkedHashMap<String, String>(An5Metadata.MODEL_TO_TABLE);
      liveTables.put("User", usersTbl);
      liveTables.put("Order", ordersTbl);
      Map<String, Object> overrideMeta = new LinkedHashMap<String, Object>();
      overrideMeta.put("modelToTable", liveTables);
      overrideMeta.put("modelFields", An5Metadata.MODEL_FIELDS);
      overrideMeta.put("relationMap", An5Metadata.RELATION_MAP);
      Metadata.setAdapterMetadata(overrideMeta);

      try {
        db.executeRaw(
            "CREATE TABLE "
                + qUsers
                + " ("
                + qId
                + " "
                + strCol
                + " PRIMARY KEY, "
                + qEmail
                + " "
                + strCol
                + " NOT NULL UNIQUE, "
                + qName
                + " "
                + strCol
                + ", "
                + qCreatedAt
                + " "
                + dtCol
                + " NOT NULL DEFAULT "
                + dtDefault
                + ")");
        db.executeRaw(
            "CREATE TABLE "
                + qOrders
                + " ("
                + qId
                + " "
                + strCol
                + " PRIMARY KEY, "
                + qUserId
                + " "
                + strCol
                + " NOT NULL, "
                + qTotal
                + " INT NOT NULL, "
                + qCreatedAt
                + " "
                + dtCol
                + ")");
        db.executeRaw(
            "CREATE VIEW "
                + qView
                + " AS SELECT "
                + qId
                + ", "
                + qEmail
                + ", "
                + qName
                + " FROM "
                + qUsers
                + " WHERE "
                + qName
                + " IS NOT NULL");

        User alice = db.getUser().create(new User().withId("u1").withEmail("alice@example.com").withName("Alice"));
        check("live " + label + " create returns user", alice != null && "alice@example.com".equals(alice.getEmail()));

        int batchCreated = db.getUser().createMany(
            Arrays.asList(
                new User().withId("u2").withEmail("bob@example.com").withName("Bob"),
                new User().withId("u3").withEmail("carol@example.com")));
        checkEquals("live " + label + " createMany count", batchCreated, 2);
        checkEquals("live " + label + " count()", db.getUser().count(), 3L);

        An5OrmTypes.UserWhere ciWhere = new An5OrmTypes.UserWhere();
        ciWhere.Name = An5OrmTypes.StringFilter.has("ALI").insensitive();
        List<User> ciMatches = db.getUser().findMany(ciWhere.toMap());
        checkEquals("live " + label + " insensitive count", ciMatches.size(), 1);
        checkEquals("live " + label + " insensitive email", ciMatches.get(0).getEmail(), "alice@example.com");

        User updatedBob = db.getUser().update(
            Collections.singletonMap("id", "u2"),
            new User().withName("Robert"));
        checkEquals("live " + label + " update preserves email", updatedBob.getEmail(), "bob@example.com");
        checkEquals("live " + label + " update changes name", updatedBob.getName(), "Robert");

        User upsertedNew = db.getUser().upsert(
            Collections.singletonMap("id", "u4"),
            new User().withId("u4").withEmail("dave@example.com").withName("Dave"),
            new User().withName("Dave Updated"));
        checkEquals("live " + label + " upsert inserts row", upsertedNew.getEmail(), "dave@example.com");

        List<Map<String, Object>> activeViewRows = db.view(activeView).findMany();
        checkEquals("live " + label + " view skips null name", activeViewRows.size(), 3);

        db.getOrder().createMany(Arrays.asList(
            new Order().withId("o1").withUserId("u1").withTotal(60).withCreatedAt(java.time.LocalDateTime.of(2026, 1, 1, 0, 0)),
            new Order().withId("o2").withUserId("u1").withTotal(90),
            new Order().withId("o3").withUserId("u2").withTotal(40).withCreatedAt(java.time.LocalDateTime.of(2026, 1, 2, 0, 0)),
            new Order().withId("o4").withUserId("u3").withTotal(200).withCreatedAt(java.time.LocalDateTime.of(2026, 1, 3, 0, 0))));

        Map<String, Object> agg = db.getOrder().aggregate(
            new An5Aggregate().count().sum("total").min("total").max("total"));
        checkEquals("live " + label + " aggregate _count", ((Number) agg.get("_count")).intValue(), 4);
        checkEquals("live " + label + " aggregate _sum_total", ((Number) agg.get("_sum_total")).intValue(), 390);

        An5OrmTypes.OrderAggregateHaving highCountOrSum = new An5OrmTypes.OrderAggregateHaving();
        highCountOrSum._count = new An5OrmTypes.OrderCountAggregateFilter();
        highCountOrSum._count._all = An5OrmTypes.NumberFilter.atLeast(2);
        highCountOrSum._sum = new An5OrmTypes.OrderNumericAggregateFilter();
        highCountOrSum._sum.Total = An5OrmTypes.NumberFilter.atLeast(150);

        An5OrmTypes.OrderAggregateHaving byU3 = new An5OrmTypes.OrderAggregateHaving();
        byU3.UserId = An5OrmTypes.StringFilter.is("u3");

        An5OrmTypes.OrderAggregateHaving having = new An5OrmTypes.OrderAggregateHaving()
            .or(highCountOrSum, byU3);

        List<Map<String, Object>> grouped = db.getOrder().groupBy(
            new An5OrmTypes.OrderGroupBy()
                .by("userId")
                .having(having)
                .orderBy(new An5OrmTypes.OrderOrderBy().by("userId"))
                .count("_all", "createdAt")
                .sum("total"));
        checkEquals("live " + label + " groupBy having rows", grouped.size(), 2);
        checkEquals("live " + label + " groupBy row 0 userId", grouped.get(0).get("userId"), "u1");
        checkEquals("live " + label + " groupBy row 0 _sum_total", ((Number) grouped.get(0).get("_sum_total")).intValue(), 150);

        List<Map<String, Object>> pagedGroups = db.getOrder().groupBy(
            new An5OrmTypes.OrderGroupBy()
                .by("userId")
                .orderBy("userId", "asc")
                .skip(1));
        checkEquals("live " + label + " groupBy skip(1) count", pagedGroups.size(), 2);

        // Transaction commit and rollback on the same live connection.
        db.transaction(tx -> {
          Map<String, Object> txUser = new LinkedHashMap<String, Object>();
          txUser.put("id", "u5");
          txUser.put("email", "tx-commit@example.com");
          txUser.put("name", "TxCommit");
          tx.table("User").create(txUser);
          return null;
        });
        checkEquals("live " + label + " transaction commit count", db.getUser().count(), 5L);

        try {
          db.transaction(tx -> {
            tx.table("User").delete(Collections.singletonMap("id", "u5"));
            throw new RuntimeException("force rollback");
          });
          check("live " + label + " transaction rollback should throw", false);
        } catch (RuntimeException expected) {
          check("live " + label + " transaction rollback message", "force rollback".equals(expected.getMessage()));
        }
        checkEquals("live " + label + " u5 remains after rollback", db.getUser().count(Collections.singletonMap("id", "u5")), 1L);

        checkEquals("live " + label + " deleteMany orders", db.getOrder().deleteMany(), 4);
        User deleted = db.getUser().delete(Collections.singletonMap("id", "u5"));
        checkEquals("live " + label + " delete returns removed user", deleted.getId(), "u5");
        checkEquals("live " + label + " deleteMany users", db.getUser().deleteMany(), 4);
      } finally {
        String dropView = dialect == Dialect.MSSQL
            ? "IF OBJECT_ID('" + activeView + "', 'V') IS NOT NULL DROP VIEW " + qView
            : "DROP VIEW IF EXISTS " + qView;
        try {
          db.executeRaw(dropView);
        } catch (Exception ignored) {
        }
        for (String tbl : new String[] {ordersTbl, usersTbl}) {
          String qt = dialect.quoteIdentifier(tbl);
          String dropTbl = dialect == Dialect.MSSQL
              ? "IF OBJECT_ID('" + tbl + "', 'U') IS NOT NULL DROP TABLE " + qt
              : "DROP TABLE IF EXISTS " + qt;
          try {
            db.executeRaw(dropTbl);
          } catch (Exception ignored) {
          }
        }
        An5Metadata.register();
      }
    }
  }
}
