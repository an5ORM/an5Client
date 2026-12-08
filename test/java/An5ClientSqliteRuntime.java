import java.sql.SQLException;
import java.util.Arrays;
import java.util.Collections;
import java.util.LinkedHashMap;
import java.util.List;
import java.util.Map;

import an5.adapters.An5Aggregate;
import an5.adapters.An5Query;
import an5.client.An5DbContext;
import an5.client.An5OrmTypes;
import an5.client.Order;
import an5.client.User;

/**
 * Runtime SQLite integration test for the generated Java client in {@code an5Client/java}.
 *
 * <p>Exercises the generated {@link An5DbContext}, {@code ModelClient}, {@code An5OrmTypes},
 * {@code An5Metadata} (`dbo.` table stripping on SQLite), transactions, aggregates,
 * {@code groupBy} + {@code HAVING}, and strict query validation against an in-memory SQLite DB.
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

      // delete / deleteMany()
      User deleted = db.getUser().delete(Collections.singletonMap("id", "u4"));
      checkEquals("delete returns removed user", deleted.getId(), "u4");
      checkEquals("deleteMany() clears remaining users", db.getUser().deleteMany(), 3);
      checkEquals("count() after deleteMany()", db.getUser().count(), 0L);
    } catch (SQLException e) {
      throw new RuntimeException(e);
    }

    if (failures > 0) {
      System.err.println("An5ClientSqliteRuntime failed with " + failures + " failure(s).");
      System.exit(1);
    }
    System.out.println("an5Client Java SQLite runtime tests passed");
  }
}
