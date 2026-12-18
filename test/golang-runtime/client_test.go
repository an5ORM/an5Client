package runtime_test

import (
	an5 "an5client"
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"errors"
	"fmt"
	_ "github.com/go-sql-driver/mysql"
	_ "github.com/jackc/pgx/v5/stdlib"
	_ "github.com/microsoft/go-mssqldb"
	_ "modernc.org/sqlite"
	"os"
	"strings"
	"testing"
	"time"
)

func TestGeneratedClientSQLite(t *testing.T) {
	db, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	db.SetMaxOpenConns(1)
	_, err = db.Exec("CREATE TABLE users (id TEXT PRIMARY KEY, email TEXT UNIQUE NOT NULL, name TEXT, created_at DATETIME NOT NULL)")
	if err != nil {
		t.Fatal(err)
	}
	client := an5.NewAn5DbContextWithConnStr(db, "sqlite")
	ctx := context.Background()
	for _, id := range []string{"1", "2", "3"} {
		_, err := client.User.Create(ctx, &an5.User{Id: id, Email: id + "@example.com", CreatedAt: time.Now().UTC()})
		if err != nil {
			t.Fatal(err)
		}
	}
	for _, c := range []struct {
		name  string
		where an5.UserWhereInput
		count int
	}{
		{"empty OR", an5.UserWhereInput{OR: []an5.UserWhereInput{}}, 0},
		{"empty OR branch", an5.UserWhereInput{OR: []an5.UserWhereInput{{}}}, 3},
		{"NOT empty object", an5.UserWhereInput{NOT: &an5.UserWhereInput{}}, 0},
	} {
		t.Run(c.name, func(t *testing.T) {
			got, err := client.User.FindMany(ctx, &an5.UserFindManyArgs{Where: &c.where})
			if err != nil {
				t.Fatal(err)
			}
			if len(got) != c.count {
				t.Fatalf("got %d rows, want %d", len(got), c.count)
			}
		})
	}
	err = client.User.Transaction(ctx, func(tx *sql.Tx) error {
		if _, err := tx.Exec("DELETE FROM users"); err != nil {
			return err
		}
		return errors.New("rollback test")
	})
	if err == nil {
		t.Fatal("transaction should propagate callback failure")
	}
	count, err := client.User.Count(ctx, nil)
	if err != nil || count != 3 {
		t.Fatalf("rollback count=%d err=%v", count, err)
	}
	if _, err := client.User.UpdateMany(ctx, nil, map[string]interface{}{"name": "updated"}); err != nil {
		t.Fatal(err)
	}
	if _, err := client.User.DeleteMany(ctx, nil); err != nil {
		t.Fatal(err)
	}
	count, err = client.User.Count(ctx, nil)
	if err != nil || count != 0 {
		t.Fatalf("cleanup count=%d err=%v", count, err)
	}
}

func TestGeneratedClientMetadataAndFilters(t *testing.T) {
	if _, ok := an5.ModelFields["User"]["email"]; !ok {
		t.Fatalf("expected ModelFields[User][email] to be registered")
	}
	if an5.RelationMap == nil {
		t.Fatalf("expected RelationMap to be non-nil")
	}

	db, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		t.Fatalf("open sqlite: %v", err)
	}
	defer db.Close()

	_, err = db.Exec(`CREATE TABLE users (
		id TEXT PRIMARY KEY,
		email TEXT UNIQUE NOT NULL,
		name TEXT,
		created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
	)`)
	if err != nil {
		t.Fatalf("create table: %v", err)
	}

	ctx := context.Background()
	client := an5.NewAn5DbContextWithConnStr(db, "sqlite://:memory:")

	if _, err := client.User.CreateMany(ctx, []*an5.User{
		{Id: "u1", Email: "alice@example.com", Name: an5.StringPtr("Alice")},
		{Id: "u2", Email: "bob@example.com", Name: an5.StringPtr("Bob")},
	}); err != nil {
		t.Fatalf("CreateMany: %v", err)
	}

	notBob, err := client.User.FindMany(ctx, &an5.UserFindManyArgs{
		Where: &an5.UserWhereInput{
			Email: &an5.StringFilter{NotIn: []string{"bob@example.com"}},
		},
	})
	if err != nil {
		t.Fatalf("FindMany NotIn: %v", err)
	}
	if len(notBob) != 1 || notBob[0].Email != "alice@example.com" {
		t.Fatalf("NotIn filter got %+v, want alice only", notBob)
	}

	emptyIn, err := client.User.FindMany(ctx, &an5.UserFindManyArgs{
		Where: &an5.UserWhereInput{
			Email: &an5.StringFilter{In: []string{}},
		},
	})
	if err != nil || len(emptyIn) != 0 {
		t.Fatalf("empty In filter got len=%d err=%v, want 0 rows", len(emptyIn), err)
	}

	emptyNotIn, err := client.User.FindMany(ctx, &an5.UserFindManyArgs{
		Where: &an5.UserWhereInput{
			Email: &an5.StringFilter{NotIn: []string{}},
		},
	})
	if err != nil || len(emptyNotIn) != 2 {
		t.Fatalf("empty NotIn filter got len=%d err=%v, want 2 rows", len(emptyNotIn), err)
	}

	if _, err := client.User.FindMany(ctx, "invalid-non-struct"); err == nil {
		t.Fatalf("FindMany with non-struct args should return an error")
	}

	// Case-insensitive StringFilter (Contains, In, invalid Mode).
	ciUsers, err := client.User.FindMany(ctx, &an5.UserFindManyArgs{
		Where: &an5.UserWhereInput{
			Name: &an5.StringFilter{Contains: an5.StringPtr("ALICE"), Mode: "insensitive"},
		},
	})
	if err != nil || len(ciUsers) != 1 || ciUsers[0].Id != "u1" {
		t.Fatalf("insensitive Contains got %+v err=%v, want [u1]", ciUsers, err)
	}
	if _, err := client.User.FindMany(ctx, &an5.UserFindManyArgs{
		Where: &an5.UserWhereInput{
			Email: &an5.StringFilter{Equals: an5.StringPtr("a"), Mode: "bogus"},
		},
	}); err == nil {
		t.Fatalf("invalid StringFilter Mode should return an error")
	}

	// GroupBy with HAVING, per-field _count, and offset-only SQLite pagination.
	_, err = db.Exec(`CREATE TABLE orders (
		id TEXT PRIMARY KEY,
		user_id TEXT NOT NULL,
		total INTEGER NOT NULL,
		created_at TEXT
	)`)
	if err != nil {
		t.Fatalf("create orders: %v", err)
	}
	if _, err := db.Exec(`INSERT INTO orders (id, user_id, total, created_at) VALUES
		('o1', 'u1', 60, '2026-01-01'),
		('o2', 'u1', 90, NULL),
		('o3', 'u2', 40, '2026-01-02'),
		('o4', 'u3', 200, '2026-01-03')`); err != nil {
		t.Fatalf("seed orders: %v", err)
	}

	grouped, err := client.Order.GroupBy(ctx, &an5.OrderGroupByArgs{
		By: []string{"user_id"},
		Having: &an5.OrderAggregateHavingInput{
			OR: []an5.OrderAggregateHavingInput{
				{
					Count: &an5.OrderCountAggregateFilter{All: &an5.IntFilter{Gte: an5.IntPtr(2)}},
					Sum:   &an5.OrderNumericAggregateFilter{Total: &an5.NumberFilter{Gte: an5.Float64Ptr(150)}},
				},
				{
					UserId: &an5.StringFilter{Equals: an5.StringPtr("u3")},
				},
			},
		},
		Count:   []string{"_all", "created_at"},
		Sum:     []string{"total"},
		OrderBy: &an5.OrderOrderByInput{UserId: an5.SortOrderPtr(an5.SortOrderAsc)},
	})
	if err != nil {
		t.Fatalf("GroupBy with OrderAggregateHavingInput failed: %v", err)
	}
	if len(grouped) != 2 || grouped[0]["user_id"] != "u1" || grouped[1]["user_id"] != "u3" {
		t.Fatalf("unexpected grouped rows: %#v", grouped)
	}
	if grouped[0]["_count"] != int64(2) || grouped[0]["_count_created_at"] != int64(1) || grouped[0]["_sum_total"] != int64(150) {
		t.Fatalf("unexpected per-field count / sum for u1: %#v", grouped[0])
	}

	paged, err := client.Order.GroupBy(ctx, &an5.OrderGroupByArgs{
		By:      []string{"user_id"},
		OrderBy: &an5.OrderOrderByInput{UserId: an5.SortOrderPtr(an5.SortOrderAsc)},
		Skip:    an5.IntPtr(1),
	})
	if err != nil {
		t.Fatalf("GroupBy offset-only pagination failed: %v", err)
	}
	if len(paged) != 2 || paged[0]["user_id"] != "u2" || paged[1]["user_id"] != "u3" {
		t.Fatalf("unexpected offset-only paged rows: %#v", paged)
	}

	// Reject ungrouped scalar field in Having before executing query.
	if _, err := client.Order.GroupBy(ctx, &an5.OrderGroupByArgs{
		By:     []string{"user_id"},
		Having: &an5.OrderAggregateHavingInput{Total: &an5.IntFilter{Gt: an5.IntPtr(10)}},
	}); err == nil {
		t.Fatalf("expected error for ungrouped scalar field Total in Having")
	}
}

func TestGeneratedClientIncludeValidationAndFindUniqueSelect(t *testing.T) {
	db, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	db.SetMaxOpenConns(1)

	_, err = db.Exec("CREATE TABLE users (id TEXT PRIMARY KEY, email TEXT UNIQUE NOT NULL, name TEXT, created_at DATETIME NOT NULL)")
	if err != nil {
		t.Fatal(err)
	}
	client := an5.NewAn5DbContextWithConnStr(db, "sqlite")
	ctx := context.Background()

	if _, err := client.User.Create(ctx, &an5.User{
		Id:        "u1",
		Email:     "alice@example.com",
		Name:      an5.StringPtr("Alice"),
		CreatedAt: time.Now().UTC(),
	}); err != nil {
		t.Fatal(err)
	}

	// FindUnique with Select and empty Include._count on model with no many relations.
	picked, err := client.User.FindUnique(ctx, &an5.UserFindUniqueArgs{
		Where:   &an5.UserWhereInput{Id: &an5.StringFilter{Equals: an5.StringPtr("u1")}},
		Select:  []string{"email"},
		Include: &an5.UserInclude{Count: true},
	})
	if err != nil {
		t.Fatalf("FindUnique with Select+Include failed: %v", err)
	}
	if picked == nil || picked.Email != "alice@example.com" || picked.Id != "" {
		t.Fatalf("expected email-only projection with stripped Id, got %+v", picked)
	}

	// Take: 0 returns empty slice without error.
	zeroRows, err := client.User.FindMany(ctx, &an5.UserFindManyArgs{
		Take: an5.IntPtr(0),
	})
	if err != nil {
		t.Fatalf("FindMany with Take=0 failed: %v", err)
	}
	if len(zeroRows) != 0 {
		t.Fatalf("expected 0 rows with Take=0, got %d", len(zeroRows))
	}

	// Reject negative Take / Skip, unknown Select columns, unknown relations, and invalid Include payloads.
	if _, err := client.User.FindMany(ctx, &an5.UserFindManyArgs{Take: an5.IntPtr(-1)}); err == nil {
		t.Fatalf("expected error for negative Take")
	}
	if _, err := client.User.FindMany(ctx, &an5.UserFindManyArgs{Skip: an5.IntPtr(-2)}); err == nil {
		t.Fatalf("expected error for negative Skip")
	}
	if _, err := client.User.FindMany(ctx, &an5.UserFindManyArgs{Select: []string{"non_existent"}}); err == nil {
		t.Fatalf("expected error for unknown Select column")
	}
	if _, err := client.User.FindMany(ctx, &an5.UserFindManyArgs{
		Where:   &an5.UserWhereInput{Id: &an5.StringFilter{Equals: an5.StringPtr("missing")}},
		Include: map[string]interface{}{"orders": true},
	}); err == nil {
		t.Fatalf("expected error for unknown relation in Include even when parent matches 0 rows")
	}
	if _, err := client.User.FindMany(ctx, &an5.UserFindManyArgs{
		Include: &an5.UserInclude{Count: map[string]interface{}{"select": map[string]interface{}{"orders": true}}},
	}); err == nil {
		t.Fatalf("expected error for unknown relation in _count")
	}
	if _, err := client.User.FindMany(ctx, &an5.UserFindManyArgs{Include: "bogus"}); err == nil {
		t.Fatalf("expected error for invalid Include payload type")
	}
}

func TestGeneratedClientDsnNormalization(t *testing.T) {
	if got := an5.NormalizeSqliteDsn("sqlite:///:memory:"); got != ":memory:" {
		t.Fatalf("NormalizeSqliteDsn(sqlite:///:memory:) = %q", got)
	}
	if got := an5.NormalizePostgresDsn("postgresql://alice:s%40cret@db.internal:5433/app?sslmode=require"); got != "postgres://alice:s%40cret@db.internal:5433/app?sslmode=require" {
		t.Fatalf("NormalizePostgresDsn = %q", got)
	}
	gotMssql, dialect := an5.NormalizeDsn("sqlserver://localhost:1433;database=tempdb;user=sa;password=An5_ci_Passw0rd!;encrypt=false;trustServerCertificate=true")
	if dialect != an5.DialectMssql {
		t.Fatalf("NormalizeDsn dialect = %v, want mssql", dialect)
	}
	wantMssql := "sqlserver://sa:An5_ci_Passw0rd%21@localhost:1433?TrustServerCertificate=true&database=tempdb&encrypt=disable"
	if gotMssql != wantMssql {
		t.Fatalf("NormalizeMssqlDsn = %q, want %q", gotMssql, wantMssql)
	}
	if got := an5.NormalizeMssqlDsn("mssql://sa:p%40ss@sql.internal:1435/app?encrypt=false"); got != "sqlserver://sa:p%40ss@sql.internal:1435?TrustServerCertificate=true&database=app&encrypt=disable" {
		t.Fatalf("NormalizeMssqlDsn RFC = %q", got)
	}
	gotMysql, mysqlDialect := an5.NormalizeDsn("mysql://root:an5_ci_mysql@localhost:3306/an5_ci")
	if mysqlDialect != an5.DialectMysql {
		t.Fatalf("NormalizeDsn mysql dialect = %v, want mysql", mysqlDialect)
	}
	if gotMysql != "root:an5_ci_mysql@tcp(localhost:3306)/an5_ci?parseTime=true" {
		t.Fatalf("NormalizeDsn(mysql) = %q", gotMysql)
	}
	if got := an5.NormalizeMysqlDsn("mariadb://alice:s%40cret@db.internal:3307/app?charset=utf8mb4"); got != "alice:s@cret@tcp(db.internal:3307)/app?charset=utf8mb4&parseTime=true" {
		t.Fatalf("NormalizeMysqlDsn(mariadb) = %q", got)
	}
	if got := an5.NormalizeMysqlDsn("root:pw@tcp(localhost:3306)/app"); got != "root:pw@tcp(localhost:3306)/app?parseTime=true" {
		t.Fatalf("NormalizeMysqlDsn(native) = %q", got)
	}
	if got := an5.NormalizeMysqlDsn("Server=db.internal;Port=3306;Database=app;Uid=root;Pwd=pw;"); got != "root:pw@tcp(db.internal:3306)/app?parseTime=true" {
		t.Fatalf("NormalizeMysqlDsn(ADO) = %q", got)
	}
}

func liveRandomHex(n int) string {
	b := make([]byte, n)
	if _, err := rand.Read(b); err != nil {
		return "fallback01"
	}
	return hex.EncodeToString(b)
}

func liveIntVal(v interface{}) int64 {
	switch x := v.(type) {
	case int64:
		return x
	case int32:
		return int64(x)
	case int:
		return int64(x)
	case float64:
		return int64(x)
	case []byte:
		var out int64
		_, _ = fmt.Sscanf(string(x), "%d", &out)
		return out
	case string:
		var out int64
		_, _ = fmt.Sscanf(x, "%d", &out)
		return out
	default:
		return 0
	}
}

func liveStrVal(v interface{}) string {
	switch x := v.(type) {
	case string:
		return x
	case []byte:
		return string(x)
	case nil:
		return ""
	default:
		return fmt.Sprintf("%v", x)
	}
}

func TestGeneratedClientLiveDatabases(t *testing.T) {
	requireLive := os.Getenv("REQUIRE_LIVE_DB") == "1"
	pgUrl := strings.TrimSpace(os.Getenv("POSTGRES_DATABASE_URL"))
	mysqlUrl := strings.TrimSpace(os.Getenv("MYSQL_DATABASE_URL"))
	mssqlUrl := strings.TrimSpace(os.Getenv("MSSQL_DATABASE_URL"))

	if pgUrl == "" && mysqlUrl == "" && mssqlUrl == "" && !requireLive {
		t.Skip("POSTGRES_DATABASE_URL / MYSQL_DATABASE_URL / MSSQL_DATABASE_URL not set")
	}

	if pgUrl != "" {
		t.Run("PostgreSQL", func(t *testing.T) {
			runLiveClientSuite(t, "PostgreSQL", pgUrl, an5.DialectPostgres, "pgx")
		})
	} else if requireLive {
		t.Fatal("POSTGRES_DATABASE_URL is required when REQUIRE_LIVE_DB=1")
	}

	if mysqlUrl != "" {
		t.Run("MySQL", func(t *testing.T) {
			runLiveClientSuite(t, "MySQL", mysqlUrl, an5.DialectMysql, "mysql")
		})
	} else if requireLive {
		t.Fatal("MYSQL_DATABASE_URL is required when REQUIRE_LIVE_DB=1")
	}

	if mssqlUrl != "" {
		t.Run("SQLServer", func(t *testing.T) {
			runLiveClientSuite(t, "SQL Server", mssqlUrl, an5.DialectMssql, "sqlserver")
		})
	} else if requireLive {
		t.Fatal("MSSQL_DATABASE_URL is required when REQUIRE_LIVE_DB=1")
	}
}

func runLiveClientSuite(t *testing.T, label, connStr string, expectedDialect an5.Dialect, driverName string) {
	t.Helper()
	ctx := context.Background()

	dsn, dialect := an5.NormalizeDsn(connStr)
	if dialect != expectedDialect {
		t.Fatalf("%s: NormalizeDsn dialect=%v, want %v", label, dialect, expectedDialect)
	}

	db, err := sql.Open(driverName, dsn)
	if err != nil {
		t.Fatalf("%s: sql.Open(%s): %v", label, driverName, err)
	}
	defer db.Close()
	if err := db.PingContext(ctx); err != nil {
		t.Fatalf("%s: PingContext: %v", label, err)
	}

	suffix := liveRandomHex(6)
	usersTbl := "an5_go_cli_users_" + suffix
	ordersTbl := "an5_go_cli_orders_" + suffix
	activeView := "an5_go_cli_active_" + suffix

	q := func(ident string) string {
		if dialect == an5.DialectMssql {
			return "[" + strings.ReplaceAll(ident, "]", "]]") + "]"
		}
		if dialect == an5.DialectMysql {
			return "`" + strings.ReplaceAll(ident, "`", "``") + "`"
		}
		return `"` + strings.ReplaceAll(ident, `"`, `""`) + `"`
	}
	qUsers, qOrders, qView := q(usersTbl), q(ordersTbl), q(activeView)

	prevUsers := an5.ModelToTable["User"]
	prevOrders := an5.ModelToTable["Order"]
	an5.ModelToTable["User"] = usersTbl
	an5.ModelToTable["Order"] = ordersTbl

	t.Cleanup(func() {
		an5.ModelToTable["User"] = prevUsers
		an5.ModelToTable["Order"] = prevOrders
		if dialect == an5.DialectMssql {
			_, _ = db.ExecContext(ctx, fmt.Sprintf("IF OBJECT_ID('%s', 'V') IS NOT NULL DROP VIEW %s", activeView, qView))
			_, _ = db.ExecContext(ctx, fmt.Sprintf("IF OBJECT_ID('%s', 'U') IS NOT NULL DROP TABLE %s", ordersTbl, qOrders))
			_, _ = db.ExecContext(ctx, fmt.Sprintf("IF OBJECT_ID('%s', 'U') IS NOT NULL DROP TABLE %s", usersTbl, qUsers))
		} else {
			_, _ = db.ExecContext(ctx, "DROP VIEW IF EXISTS "+qView)
			_, _ = db.ExecContext(ctx, "DROP TABLE IF EXISTS "+qOrders)
			_, _ = db.ExecContext(ctx, "DROP TABLE IF EXISTS "+qUsers)
		}
	})

	strCol, dtCol, dtDefault := "TEXT", "TIMESTAMP", "CURRENT_TIMESTAMP"
	if dialect == an5.DialectMssql {
		strCol, dtCol, dtDefault = "NVARCHAR(255)", "DATETIME2", "GETUTCDATE()"
	} else if dialect == an5.DialectMysql {
		strCol, dtCol, dtDefault = "VARCHAR(191)", "DATETIME", "CURRENT_TIMESTAMP"
	}
	if _, err := db.ExecContext(ctx, fmt.Sprintf(
		"CREATE TABLE %s (%s %s PRIMARY KEY, %s %s NOT NULL UNIQUE, %s %s, %s %s NOT NULL DEFAULT %s)",
		qUsers, q("id"), strCol, q("email"), strCol, q("name"), strCol, q("created_at"), dtCol, dtDefault,
	)); err != nil {
		t.Fatalf("%s create users: %v", label, err)
	}
	if _, err := db.ExecContext(ctx, fmt.Sprintf(
		"CREATE TABLE %s (%s %s PRIMARY KEY, %s %s NOT NULL, %s INT NOT NULL, %s %s NOT NULL DEFAULT %s)",
		qOrders, q("id"), strCol, q("user_id"), strCol, q("total"), q("created_at"), dtCol, dtDefault,
	)); err != nil {
		t.Fatalf("%s create orders: %v", label, err)
	}
	if _, err := db.ExecContext(ctx, fmt.Sprintf(
		"CREATE VIEW %s AS SELECT %s, %s, %s, %s FROM %s WHERE %s IS NOT NULL",
		qView, q("id"), q("email"), q("name"), q("created_at"), qUsers, q("name"),
	)); err != nil {
		t.Fatalf("%s create view: %v", label, err)
	}

	client := an5.NewAn5DbContextWithConnStr(db, connStr)
	client.User.TableName = usersTbl
	client.Users.TableName = usersTbl
	client.Order.TableName = ordersTbl
	client.Orders.TableName = ordersTbl

	if _, err := client.User.Create(ctx, &an5.User{
		Id:        "u1",
		Email:     "alice@example.com",
		Name:      an5.StringPtr("Alice"),
		CreatedAt: time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC),
	}); err != nil {
		t.Fatalf("%s Create user: %v", label, err)
	}
	if _, err := client.User.CreateMany(ctx, []*an5.User{
		{Id: "u2", Email: "bob@example.com", Name: an5.StringPtr("Bob"), CreatedAt: time.Date(2026, 1, 2, 0, 0, 0, 0, time.UTC)},
		{Id: "u3", Email: "carol@example.com", CreatedAt: time.Date(2026, 1, 3, 0, 0, 0, 0, time.UTC)},
	}); err != nil {
		t.Fatalf("%s CreateMany users: %v", label, err)
	}
	if cnt, err := client.User.Count(ctx, nil); err != nil || cnt != 3 {
		t.Fatalf("%s Count=%d err=%v, want 3", label, cnt, err)
	}

	ciUsers, err := client.User.FindMany(ctx, &an5.UserFindManyArgs{
		Where: &an5.UserWhereInput{
			Name: &an5.StringFilter{Contains: an5.StringPtr("ALI"), Mode: "insensitive"},
		},
	})
	if err != nil || len(ciUsers) != 1 || ciUsers[0].Id != "u1" {
		t.Fatalf("%s insensitive FindMany=%+v err=%v", label, ciUsers, err)
	}

	if _, err := client.User.Update(ctx, &an5.User{Id: "u2", Name: an5.StringPtr("Robert")}); err != nil {
		t.Fatalf("%s Update user: %v", label, err)
	}
	bob, err := client.User.FindUnique(ctx, &an5.UserFindUniqueArgs{
		Where: &an5.UserWhereInput{Id: &an5.StringFilter{Equals: an5.StringPtr("u2")}},
	})
	if err != nil || bob == nil || bob.Name == nil || *bob.Name != "Robert" || bob.Email != "bob@example.com" {
		t.Fatalf("%s FindUnique after Update=%+v err=%v", label, bob, err)
	}

	viewClient := an5.NewViewClient[an5.User](db, activeView, dialect)
	viewRows, err := viewClient.FindMany(ctx, nil)
	if err != nil || len(viewRows) != 2 {
		t.Fatalf("%s ViewClient FindMany len=%d err=%v, want 2", label, len(viewRows), err)
	}

	if _, err := client.Order.CreateMany(ctx, []*an5.Order{
		{Id: "o1", UserId: "u1", Total: 60, CreatedAt: time.Date(2026, 2, 1, 0, 0, 0, 0, time.UTC)},
		{Id: "o2", UserId: "u1", Total: 90, CreatedAt: time.Date(2026, 2, 2, 0, 0, 0, 0, time.UTC)},
		{Id: "o3", UserId: "u2", Total: 40, CreatedAt: time.Date(2026, 2, 3, 0, 0, 0, 0, time.UTC)},
		{Id: "o4", UserId: "u3", Total: 200, CreatedAt: time.Date(2026, 2, 4, 0, 0, 0, 0, time.UTC)},
	}); err != nil {
		t.Fatalf("%s CreateMany orders: %v", label, err)
	}

	agg, err := client.Order.Aggregate(ctx, an5.AggregateArgs{Count: true, Sum: []string{"total"}})
	if err != nil || liveIntVal(agg["_count"]) != 4 || liveIntVal(agg["_sum_total"]) != 390 {
		t.Fatalf("%s Aggregate=%#v err=%v", label, agg, err)
	}

	grouped, err := client.Order.GroupBy(ctx, &an5.OrderGroupByArgs{
		By: []string{"user_id"},
		Having: &an5.OrderAggregateHavingInput{
			OR: []an5.OrderAggregateHavingInput{
				{
					Count: &an5.OrderCountAggregateFilter{All: &an5.IntFilter{Gte: an5.IntPtr(2)}},
					Sum:   &an5.OrderNumericAggregateFilter{Total: &an5.NumberFilter{Gte: an5.Float64Ptr(150)}},
				},
				{
					UserId: &an5.StringFilter{Equals: an5.StringPtr("u3")},
				},
			},
		},
		Count:   []string{"_all", "created_at"},
		Sum:     []string{"total"},
		OrderBy: &an5.OrderOrderByInput{UserId: an5.SortOrderPtr(an5.SortOrderAsc)},
	})
	if err != nil || len(grouped) != 2 || liveStrVal(grouped[0]["user_id"]) != "u1" || liveIntVal(grouped[0]["_sum_total"]) != 150 {
		t.Fatalf("%s GroupBy=%#v err=%v", label, grouped, err)
	}

	paged, err := client.Order.GroupBy(ctx, &an5.OrderGroupByArgs{
		By:      []string{"user_id"},
		OrderBy: &an5.OrderOrderByInput{UserId: an5.SortOrderPtr(an5.SortOrderAsc)},
		Skip:    an5.IntPtr(1),
	})
	if err != nil || len(paged) != 2 || liveStrVal(paged[0]["user_id"]) != "u2" {
		t.Fatalf("%s GroupBy Skip=%#v err=%v", label, paged, err)
	}

	ph := func(n int) string {
		if dialect == an5.DialectPostgres {
			return fmt.Sprintf("$%d", n)
		}
		if dialect == an5.DialectMssql {
			return fmt.Sprintf("@p%d", n)
		}
		return "?"
	}
	txInsert := fmt.Sprintf("INSERT INTO %s (%s, %s, %s) VALUES (%s, %s, %s)", qUsers, q("id"), q("email"), q("name"), ph(1), ph(2), ph(3))
	if err := client.User.Transaction(ctx, func(tx *sql.Tx) error {
		_, err := tx.ExecContext(ctx, txInsert, "u_tx_ok", "tx@example.com", "TxUser")
		return err
	}); err != nil {
		t.Fatalf("%s tx commit: %v", label, err)
	}
	if cnt, err := client.User.Count(ctx, nil); err != nil || cnt != 4 {
		t.Fatalf("%s count after tx commit=%d err=%v", label, cnt, err)
	}

	if err := client.User.Transaction(ctx, func(tx *sql.Tx) error {
		if _, err := tx.ExecContext(ctx, fmt.Sprintf("DELETE FROM %s WHERE %s = %s", qUsers, q("id"), ph(1)), "u_tx_ok"); err != nil {
			return err
		}
		return errors.New("force rollback")
	}); err == nil {
		t.Fatalf("%s expected rollback error", label)
	}
	if cnt, err := client.User.Count(ctx, nil); err != nil || cnt != 4 {
		t.Fatalf("%s count after tx rollback=%d err=%v", label, cnt, err)
	}

	if deleted, err := client.Order.DeleteMany(ctx, nil); err != nil || deleted != 4 {
		t.Fatalf("%s DeleteMany orders=%d err=%v", label, deleted, err)
	}
	if ok, err := client.User.Delete(ctx, "u_tx_ok"); err != nil || !ok {
		t.Fatalf("%s Delete user ok=%v err=%v", label, ok, err)
	}
	if deleted, err := client.User.DeleteMany(ctx, nil); err != nil || deleted != 3 {
		t.Fatalf("%s DeleteMany users=%d err=%v", label, deleted, err)
	}
}
