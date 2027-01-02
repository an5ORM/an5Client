package runtime_test

import (
	an5 "an5client"
	"context"
	"crypto/rand"
	"database/sql"
	"database/sql/driver"
	"encoding/hex"
	"errors"
	"fmt"
	_ "github.com/go-sql-driver/mysql"
	_ "github.com/jackc/pgx/v5/stdlib"
	_ "github.com/microsoft/go-mssqldb"
	_ "modernc.org/sqlite"
	"io"
	"net/http"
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
	if gotDsn, gotDialect := an5.NormalizeDsn("Data Source=:memory:"); gotDialect != an5.DialectSqlite || gotDsn != ":memory:" {
		t.Fatalf("NormalizeDsn(Data Source=:memory:) = (%q, %v)", gotDsn, gotDialect)
	}
	if gotDsn, gotDialect := an5.NormalizeDsn("Data Source=./app.db;Mode=ReadWrite"); gotDialect != an5.DialectSqlite || gotDsn != "./app.db" {
		t.Fatalf("NormalizeDsn(Data Source=./app.db) = (%q, %v)", gotDsn, gotDialect)
	}
	if gotDsn, gotDialect := an5.NormalizeDsn("app.sqlite3?cache=shared"); gotDialect != an5.DialectSqlite || gotDsn != "app.sqlite3?cache=shared" {
		t.Fatalf("NormalizeDsn(app.sqlite3?cache=shared) = (%q, %v)", gotDsn, gotDialect)
	}
	if _, gotDialect := an5.NormalizeDsn("Data Source=sqlhost,1433;Initial Catalog=app"); gotDialect != an5.DialectMssql {
		t.Fatalf("Data Source=sqlhost dialect = %v, want mssql", gotDialect)
	}
	if gotDsn, gotDialect := an5.NormalizeDsn("Host=pg.internal;Database=app;SSL Mode=Require"); gotDialect != an5.DialectPostgres || gotDsn != "postgres://pg.internal/app?sslmode=require" {
		t.Fatalf("NormalizeDsn(PG ADO) = (%q, %v)", gotDsn, gotDialect)
	}
	if gotDsn, gotDialect := an5.NormalizeDsn("Server=my.internal;Database=app;Uid=root;Pwd=pw;AllowPublicKeyRetrieval=True"); gotDialect != an5.DialectMysql || gotDsn != "root:pw@tcp(my.internal:3306)/app?AllowPublicKeyRetrieval=True&parseTime=true" {
		t.Fatalf("NormalizeDsn(MySQL ADO) = (%q, %v)", gotDsn, gotDialect)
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

	// Verify DB-generated auto-increment PK and empty DEFAULT VALUES inserts live across dialects.
	autoTbl := "an5_go_cli_auto_" + suffix
	qAuto := q(autoTbl)
	autoPKDef := "seq SERIAL PRIMARY KEY"
	autoColDef := "label VARCHAR(64) NOT NULL DEFAULT 'anon'"
	if dialect == an5.DialectMysql {
		autoPKDef = "seq INT AUTO_INCREMENT PRIMARY KEY"
	} else if dialect == an5.DialectMssql {
		autoPKDef = "seq INT IDENTITY(1,1) PRIMARY KEY"
		autoColDef = "label NVARCHAR(64) NOT NULL DEFAULT 'anon'"
	}
	if _, err := db.ExecContext(ctx, fmt.Sprintf("CREATE TABLE %s (%s, %s)", qAuto, autoPKDef, autoColDef)); err != nil {
		t.Fatalf("%s create auto table: %v", label, err)
	}
	defer func() {
		if dialect == an5.DialectMssql {
			_, _ = db.ExecContext(ctx, fmt.Sprintf("IF OBJECT_ID('%s', 'U') IS NOT NULL DROP TABLE %s", autoTbl, qAuto))
		} else {
			_, _ = db.ExecContext(ctx, "DROP TABLE IF EXISTS "+qAuto)
		}
	}()
	type LiveAutoItem struct {
		Seq   int    `db:"seq" pk:"true"`
		Label string `db:"label"`
	}
	autoClient := an5.NewTableClient[LiveAutoItem](db, autoTbl, dialect)
	emptyAuto, err := autoClient.Create(ctx, &LiveAutoItem{})
	if err != nil || emptyAuto == nil || emptyAuto.Seq != 1 || emptyAuto.Label != "anon" {
		t.Fatalf("%s live empty auto create=%+v err=%v", label, emptyAuto, err)
	}
	repeat1, err := autoClient.Create(ctx, &LiveAutoItem{Label: "Repeat"})
	if err != nil || repeat1 == nil || repeat1.Seq != 2 {
		t.Fatalf("%s live repeat1 auto create=%+v err=%v", label, repeat1, err)
	}
	repeat2, err := autoClient.Create(ctx, &LiveAutoItem{Label: "Repeat"})
	if err != nil || repeat2 == nil || repeat2.Seq != 3 || repeat2.Label != "Repeat" {
		t.Fatalf("%s live repeat2 auto create=%+v err=%v", label, repeat2, err)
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

func TestGeneratedClientAutoIncrementAndDefaultCreateSQLite(t *testing.T) {
	db, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	db.SetMaxOpenConns(1)

	if _, err := db.Exec(`
		CREATE TABLE auto_items (
			seq INTEGER PRIMARY KEY AUTOINCREMENT,
			label TEXT NOT NULL DEFAULT 'anon',
			payload BLOB
		);
		CREATE TABLE users (
			id TEXT PRIMARY KEY,
			email TEXT UNIQUE NOT NULL,
			name TEXT,
			created_at DATETIME NOT NULL
		);
	`); err != nil {
		t.Fatal(err)
	}

	type AutoItem struct {
		Seq     int    `db:"seq" pk:"true"`
		Label   string `db:"label"`
		Payload []byte `db:"payload"`
	}

	items := an5.NewTableClient[AutoItem](db, "auto_items", an5.DialectSqlite)
	ctx := context.Background()

	emptyIn := AutoItem{}
	created1, err := items.Create(ctx, &emptyIn)
	if err != nil {
		t.Fatalf("empty default Create failed: %v", err)
	}
	if created1.Seq != 1 || emptyIn.Seq != 1 || created1.Label != "anon" {
		t.Fatalf("unexpected first auto item: created=%+v in=%+v", created1, emptyIn)
	}

	created2, err := items.Create(ctx, &AutoItem{Label: "Repeat"})
	if err != nil || created2.Seq != 2 || created2.Label != "Repeat" {
		t.Fatalf("unexpected second auto item: created=%+v err=%v", created2, err)
	}

	created3, err := items.Create(ctx, &AutoItem{Label: "Repeat", Payload: []byte{1, 2, 3}})
	if err != nil || created3.Seq != 3 || created3.Label != "Repeat" || len(created3.Payload) != 3 {
		t.Fatalf("unexpected third auto item: created=%+v err=%v", created3, err)
	}

	explicit, err := items.Create(ctx, &AutoItem{Seq: 99, Label: "Explicit"})
	if err != nil || explicit.Seq != 99 || explicit.Label != "Explicit" {
		t.Fatalf("unexpected explicit id item: created=%+v err=%v", explicit, err)
	}

	afterExplicit, err := items.Create(ctx, &AutoItem{Label: "AfterExplicit"})
	if err != nil || afterExplicit.Seq != 100 {
		t.Fatalf("unexpected post-explicit item: created=%+v err=%v", afterExplicit, err)
	}

	client := an5.NewAn5DbContextWithConnStr(db, "sqlite")
	now := time.Now().UTC()
	autoUUIDUser := an5.User{Email: "auto-uuid@example.com", CreatedAt: now}
	createdUser, err := client.User.Create(ctx, &autoUUIDUser)
	if err != nil {
		t.Fatalf("string auto-UUID Create failed: %v", err)
	}
	if createdUser.Id == "" || autoUUIDUser.Id != createdUser.Id || len(createdUser.Id) < 32 {
		t.Fatalf("expected generated UUID id, got created=%+v input=%+v", createdUser, autoUUIDUser)
	}

	// Verify keyed Upsert updates only the matching primary key rather than row 1.
	u1, err := client.User.Create(ctx, &an5.User{Id: "u_up1", Email: "up1@example.com", Name: an5.StringPtr("First"), CreatedAt: now})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := client.User.Create(ctx, &an5.User{Id: "u_up2", Email: "up2@example.com", Name: an5.StringPtr("Second"), CreatedAt: now}); err != nil {
		t.Fatal(err)
	}
	upserted, err := client.User.Upsert(ctx, &an5.User{Id: "u_up2", Email: "up2@example.com", Name: an5.StringPtr("Updated2"), CreatedAt: now})
	if err != nil || upserted == nil || upserted.Name == nil || *upserted.Name != "Updated2" {
		t.Fatalf("Upsert update=%+v err=%v", upserted, err)
	}
	firstStill, err := client.User.FindUnique(ctx, &an5.UserFindUniqueArgs{Where: &an5.UserWhereInput{Id: &an5.StringFilter{Equals: an5.StringPtr(u1.Id)}}})
	if err != nil || firstStill == nil || firstStill.Name == nil || *firstStill.Name != "First" {
		t.Fatalf("Upsert touched unrelated row: got=%+v err=%v", firstStill, err)
	}
}

type mockExecRecord struct {
	sql  string
	args []driver.Value
}

type mockSqlState struct {
	records   []mockExecRecord
	onQuery   func(sql string, args []driver.Value) ([]string, [][]driver.Value, error)
	onExec    func(sql string, args []driver.Value) (driver.Result, error)
}

type mockSqlConnector struct{ state *mockSqlState }

func (c mockSqlConnector) Connect(context.Context) (driver.Conn, error) {
	return &mockSqlConn{state: c.state}, nil
}
func (c mockSqlConnector) Driver() driver.Driver { return nil }

type mockSqlConn struct{ state *mockSqlState }

func (c *mockSqlConn) Prepare(string) (driver.Stmt, error) { return nil, errors.New("unused") }
func (c *mockSqlConn) Close() error                       { return nil }
func (c *mockSqlConn) Begin() (driver.Tx, error)          { return nil, errors.New("unused") }
func (c *mockSqlConn) QueryContext(_ context.Context, query string, args []driver.NamedValue) (driver.Rows, error) {
	vals := make([]driver.Value, len(args))
	for i, a := range args {
		vals[i] = a.Value
	}
	c.state.records = append(c.state.records, mockExecRecord{sql: query, args: vals})
	cols, rows, err := c.state.onQuery(query, vals)
	if err != nil {
		return nil, err
	}
	return &mockSqlRows{cols: cols, rows: rows}, nil
}
func (c *mockSqlConn) ExecContext(_ context.Context, query string, args []driver.NamedValue) (driver.Result, error) {
	vals := make([]driver.Value, len(args))
	for i, a := range args {
		vals[i] = a.Value
	}
	c.state.records = append(c.state.records, mockExecRecord{sql: query, args: vals})
	if c.state.onExec != nil {
		return c.state.onExec(query, vals)
	}
	return driver.RowsAffected(1), nil
}

type mockSqlRows struct {
	cols []string
	rows [][]driver.Value
	idx  int
}

func (r *mockSqlRows) Columns() []string { return r.cols }
func (r *mockSqlRows) Close() error      { return nil }
func (r *mockSqlRows) Next(dest []driver.Value) error {
	if r.idx >= len(r.rows) {
		return io.EOF
	}
	copy(dest, r.rows[r.idx])
	r.idx++
	return nil
}

type mockInsertResult struct{ lastID int64 }

func (r mockInsertResult) LastInsertId() (int64, error) { return r.lastID, nil }
func (r mockInsertResult) RowsAffected() (int64, error) { return 1, nil }

func TestGeneratedClientCreateDialectContracts(t *testing.T) {
	type MockAutoItem struct {
		Seq   int    `db:"seq" pk:"true"`
		Label string `db:"label"`
	}
	ctx := context.Background()

	// 1. PostgreSQL: DEFAULT VALUES + RETURNING *
	pgState := &mockSqlState{
		onQuery: func(q string, _ []driver.Value) ([]string, [][]driver.Value, error) {
			if strings.Contains(q, "DEFAULT VALUES RETURNING *") {
				return []string{"seq", "label"}, [][]driver.Value{{int64(16), "anon"}}, nil
			}
			return []string{"seq", "label"}, [][]driver.Value{{int64(17), "Ada"}}, nil
		},
	}
	pgDB := sql.OpenDB(mockSqlConnector{state: pgState})
	defer pgDB.Close()
	pgClient := an5.NewTableClient[MockAutoItem](pgDB, "auto_items", an5.DialectPostgres)

	pgEmpty, err := pgClient.Create(ctx, &MockAutoItem{})
	if err != nil || pgEmpty.Seq != 16 {
		t.Fatalf("pg empty create=%+v err=%v", pgEmpty, err)
	}
	if pgState.records[0].sql != `INSERT INTO "auto_items" DEFAULT VALUES RETURNING *` {
		t.Fatalf("unexpected pg empty sql: %s", pgState.records[0].sql)
	}
	pgNamed, err := pgClient.Create(ctx, &MockAutoItem{Label: "Ada"})
	if err != nil || pgNamed.Seq != 17 {
		t.Fatalf("pg named create=%+v err=%v", pgNamed, err)
	}
	if pgState.records[1].sql != `INSERT INTO "auto_items" ("label") VALUES ($1) RETURNING *` {
		t.Fatalf("unexpected pg named sql: %s", pgState.records[1].sql)
	}

	// 2. MSSQL: OUTPUT INSERTED.* and trigger-table fallback
	mssqlState := &mockSqlState{
		onQuery: func(q string, _ []driver.Value) ([]string, [][]driver.Value, error) {
			if strings.Contains(q, "OUTPUT INSERTED.*") && strings.Contains(q, "DEFAULT VALUES") {
				return []string{"seq", "label"}, [][]driver.Value{{int64(41), "anon"}}, nil
			}
			if strings.Contains(q, "OUTPUT INSERTED.*") {
				return nil, nil, errors.New("The target table 'auto_items' cannot have any enabled triggers if the statement contains an OUTPUT clause without an into clause.")
			}
			return []string{"seq", "label"}, [][]driver.Value{{int64(77), "TriggerUser"}}, nil
		},
	}
	mssqlDB := sql.OpenDB(mockSqlConnector{state: mssqlState})
	defer mssqlDB.Close()
	mssqlClient := an5.NewTableClient[MockAutoItem](mssqlDB, "auto_items", an5.DialectMssql)

	mssqlEmpty, err := mssqlClient.Create(ctx, &MockAutoItem{})
	if err != nil || mssqlEmpty.Seq != 41 {
		t.Fatalf("mssql empty create=%+v err=%v", mssqlEmpty, err)
	}
	if mssqlState.records[0].sql != `INSERT INTO [auto_items] OUTPUT INSERTED.* DEFAULT VALUES` {
		t.Fatalf("unexpected mssql empty sql: %s", mssqlState.records[0].sql)
	}
	mssqlTrigger, err := mssqlClient.Create(ctx, &MockAutoItem{Label: "TriggerUser"})
	if err != nil || mssqlTrigger.Seq != 77 {
		t.Fatalf("mssql trigger fallback create=%+v err=%v", mssqlTrigger, err)
	}
	if mssqlState.records[2].sql != `INSERT INTO [auto_items] ([label]) VALUES (@p1)` {
		t.Fatalf("unexpected mssql fallback exec sql: %s", mssqlState.records[2].sql)
	}
	if mssqlState.records[3].sql != `SELECT TOP (1) * FROM [auto_items] WHERE [label] = @p1 ORDER BY [seq] DESC` {
		t.Fatalf("unexpected mssql fallback select sql: %s", mssqlState.records[3].sql)
	}

	// Non-trigger MSSQL errors must propagate instead of falling back.
	errState := &mockSqlState{
		onQuery: func(string, []driver.Value) ([]string, [][]driver.Value, error) {
			return nil, nil, errors.New("Violation of UNIQUE KEY constraint")
		},
	}
	errDB := sql.OpenDB(mockSqlConnector{state: errState})
	defer errDB.Close()
	if _, err := an5.NewTableClient[MockAutoItem](errDB, "auto_items", an5.DialectMssql).Create(ctx, &MockAutoItem{Label: "Dup"}); err == nil {
		t.Fatal("expected non-trigger MSSQL error to propagate")
	}

	// 3. MySQL: () VALUES () and LastInsertId lookup
	mysqlState := &mockSqlState{
		onExec: func(q string, _ []driver.Value) (driver.Result, error) {
			if strings.Contains(q, "() VALUES ()") {
				return mockInsertResult{lastID: 0}, nil
			}
			return mockInsertResult{lastID: 88}, nil
		},
		onQuery: func(q string, args []driver.Value) ([]string, [][]driver.Value, error) {
			if len(args) == 1 && args[0] == int64(88) {
				return []string{"seq", "label"}, [][]driver.Value{{int64(88), "Grace"}}, nil
			}
			return []string{"seq", "label"}, [][]driver.Value{{int64(5), "anon"}}, nil
		},
	}
	mysqlDB := sql.OpenDB(mockSqlConnector{state: mysqlState})
	defer mysqlDB.Close()
	mysqlClient := an5.NewTableClient[MockAutoItem](mysqlDB, "auto_items", an5.DialectMysql)

	mysqlEmpty, err := mysqlClient.Create(ctx, &MockAutoItem{})
	if err != nil || mysqlEmpty.Seq != 5 {
		t.Fatalf("mysql empty create=%+v err=%v", mysqlEmpty, err)
	}
	if mysqlState.records[0].sql != "INSERT INTO `auto_items` () VALUES ()" ||
		mysqlState.records[1].sql != "SELECT * FROM `auto_items` ORDER BY `seq` DESC LIMIT 1" {
		t.Fatalf("unexpected mysql empty queries: %+v", mysqlState.records)
	}
	mysqlNamed, err := mysqlClient.Create(ctx, &MockAutoItem{Label: "Grace"})
	if err != nil || mysqlNamed.Seq != 88 {
		t.Fatalf("mysql named create=%+v err=%v", mysqlNamed, err)
	}
	if mysqlState.records[3].sql != "SELECT * FROM `auto_items` WHERE `seq` = ? LIMIT 1" {
		t.Fatalf("unexpected mysql lastInsertId query: %s", mysqlState.records[3].sql)
	}
}

type recordedHttpCall struct {
	Method string
	URL    string
	Auth   string
	Body   string
}

type mockVectorHTTPDoer struct {
	Calls []recordedHttpCall
	DoFn  func(req *http.Request, body string) (int, string, error)
}

func (m *mockVectorHTTPDoer) Do(req *http.Request) (*http.Response, error) {
	var bodyStr string
	if req.Body != nil {
		b, _ := io.ReadAll(req.Body)
		bodyStr = string(b)
	}
	m.Calls = append(m.Calls, recordedHttpCall{
		Method: req.Method,
		URL:    req.URL.String(),
		Auth:   req.Header.Get("Authorization"),
		Body:   bodyStr,
	})
	status, respBody, err := m.DoFn(req, bodyStr)
	if err != nil {
		return nil, err
	}
	return &http.Response{
		StatusCode: status,
		Body:       io.NopCloser(strings.NewReader(respBody)),
		Header:     make(http.Header),
	}, nil
}

func TestGeneratedClientExternalVectorAndNBaseHybrid(t *testing.T) {
	ctx := context.Background()

	// 1. Vector-only client via nbase:// connection URI + BM25 text + hybrid search.
	doer := &mockVectorHTTPDoer{
		DoFn: func(req *http.Request, body string) (int, string, error) {
			switch req.URL.Path {
			case "/health":
				return 200, `{"status":"ok"}`, nil
			case "/api/collections":
				return 200, `{"collections":[{"name":"docs"},{"name":"kb_go"}]}`, nil
			case "/api/collections/docs/search/text":
				return 200, `{"results":[{"id":"999","distance":0.12,"metadata":{"an5Id":"vu1","an5Model":"User","email":"vu1@example.com","name":"GoOne"}}]}`, nil
			case "/api/collections/custom_go/search/hybrid":
				return 200, `{"results":[{"id":"888","distance":0.04,"metadata":{"an5Id":"vu2","an5Model":"User","email":"vu2@example.com","name":"GoTwo"}},{"id":"999","distance":0.18,"metadata":{"an5Id":"vu1","an5Model":"User","email":"vu1@example.com","name":"GoOne"}}]}`, nil
			default:
				return 404, `{"error":"unexpected path"}`, nil
			}
		},
	}

	vecCtx, err := an5.NewAn5DbContextVector("nbase://nbase.test:1307/docs?token=tok-go", doer)
	if err != nil {
		t.Fatalf("NewAn5DbContextVector failed: %v", err)
	}
	if !vecCtx.VectorStoreOnly {
		t.Fatal("expected VectorStoreOnly=true")
	}
	health, err := vecCtx.VectorHealth(ctx)
	if err != nil || health["ok"] != true || doer.Calls[0].Auth != "Bearer tok-go" {
		t.Fatalf("unexpected VectorHealth=%+v err=%v calls=%+v", health, err, doer.Calls)
	}
	cols, err := vecCtx.ListVectorCollections(ctx)
	if err != nil || len(cols) != 2 || cols[0] != "docs" || cols[1] != "kb_go" {
		t.Fatalf("unexpected ListVectorCollections=%+v err=%v", cols, err)
	}
	if _, err := vecCtx.User.Count(ctx, nil); err == nil {
		t.Fatal("expected vector-only Count to fail cleanly")
	}
	if _, err := vecCtx.User.IndexVectors(ctx); err == nil {
		t.Fatal("expected vector-only IndexVectors to fail cleanly")
	}

	txtHits, err := vecCtx.Users.VectorSearch(ctx, nil, an5.VectorSearchOptions{
		Text:        "GoOne",
		Take:        2,
		Rerank:      an5.BoolPtr(true),
		IncludeText: true,
	})
	if err != nil || len(txtHits) != 1 || txtHits[0].Id != "vu1" || txtHits[0].Email != "vu1@example.com" {
		t.Fatalf("vector-only text search unexpected: hits=%+v err=%v", txtHits, err)
	}

	hybHits, err := vecCtx.User.VectorSearch(ctx, []float64{0, 1}, an5.VectorSearchOptions{
		Collection:  "custom_go",
		Text:        "GoTwo",
		Take:        2,
		Alpha:       an5.Float64Ptr(0.7),
		RrfK:        an5.IntPtr(60),
		Rerank:      an5.BoolPtr(true),
		IncludeText: true,
	})
	if err != nil || len(hybHits) != 2 || hybHits[0].Id != "vu2" || hybHits[1].Id != "vu1" {
		t.Fatalf("vector-only hybrid search unexpected: hits=%+v err=%v", hybHits, err)
	}
	lastCall := doer.Calls[len(doer.Calls)-1]
	if !strings.Contains(lastCall.Body, `"alpha":0.7`) || !strings.Contains(lastCall.Body, `"rrfK":60`) || !strings.Contains(lastCall.Body, `"includeText":true`) {
		t.Fatalf("expected hybrid payload parameters, got: %s", lastCall.Body)
	}

	// 2. Sidecar SQLite + SetVectorStore: IndexVectors(TextField) + rank-preserving hydration + dense fallback.
	db, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if _, err := db.Exec("CREATE TABLE side_docs (id TEXT PRIMARY KEY, name TEXT NOT NULL, embedding TEXT NOT NULL)"); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec("INSERT INTO side_docs (id, name, embedding) VALUES ('sd1', 'AlphaDoc', '[1, 0]'), ('sd2', 'BetaDoc', '[0, 1]')"); err != nil {
		t.Fatal(err)
	}

	type SideDoc struct {
		Id        string    `db:"id" pk:"true"`
		Name      string    `db:"name"`
		Embedding []float32 `db:"embedding"`
		Distance  float64   `db:"distance"`
	}

	failVectors := false
	sideDoer := &mockVectorHTTPDoer{
		DoFn: func(req *http.Request, body string) (int, string, error) {
			if failVectors {
				return 503, `{"error":"nbase unavailable"}`, nil
			}
			switch req.URL.Path {
			case "/api/collections/side_go/vectors":
				return 200, `{"added":2}`, nil
			case "/api/collections/side_go/search":
				return 200, `{"results":[{"id":"1","distance":0.03,"metadata":{"an5Id":"sd2","an5Model":"SideDoc"}}]}`, nil
			case "/api/collections/side_go/search/text":
				return 200, `{"results":[{"id":"2","distance":0.09,"metadata":{"an5Id":"sd1","an5Model":"SideDoc"}}]}`, nil
			case "/api/collections/side_go/search/hybrid":
				return 200, `{"results":[{"id":"1","distance":0.02,"metadata":{"an5Id":"sd2","an5Model":"SideDoc"}},{"id":"2","distance":0.25,"metadata":{"an5Id":"sd1","an5Model":"SideDoc"}}]}`, nil
			default:
				return 404, `{"error":"unexpected path"}`, nil
			}
		},
	}
	nbaseStore, err := an5.NewNBaseVectorStore("nbase://nbase.test:1307?collection=side_go", sideDoer)
	if err != nil {
		t.Fatal(err)
	}
	sideDocs := an5.NewTableClient[SideDoc](db, "side_docs", an5.DialectSqlite).WithVectorStore(nbaseStore)
	indexed, err := sideDocs.IndexVectors(ctx, an5.IndexVectorsOptions{
		VectorField: "embedding",
		TextField:   "name",
		BatchSize:   10,
	})
	if err != nil || indexed != 2 {
		t.Fatalf("sidecar IndexVectors got indexed=%d err=%v", indexed, err)
	}
	if !strings.Contains(sideDoer.Calls[0].Body, `"text":"AlphaDoc"`) || !strings.Contains(sideDoer.Calls[0].Body, `"an5Id":"sd1"`) {
		t.Fatalf("expected IndexVectors to forward text and an5Id metadata, got: %s", sideDoer.Calls[0].Body)
	}

	denseRes, err := sideDocs.VectorSearch(ctx, []float64{0, 1}, an5.VectorSearchOptions{Take: 2})
	if err != nil || len(denseRes) != 1 || denseRes[0].Id != "sd2" || denseRes[0].Name != "BetaDoc" {
		t.Fatalf("sidecar dense VectorSearch failed: res=%+v err=%v", denseRes, err)
	}
	textRes, err := sideDocs.VectorSearch(ctx, nil, an5.VectorSearchOptions{Text: "AlphaDoc", Take: 2})
	if err != nil || len(textRes) != 1 || textRes[0].Id != "sd1" {
		t.Fatalf("sidecar text VectorSearch failed: res=%+v err=%v", textRes, err)
	}
	hybRes, err := sideDocs.VectorSearch(ctx, []float64{0, 1}, an5.VectorSearchOptions{
		Text:  "BetaDoc",
		Take:  2,
		Alpha: an5.Float64Ptr(0.6),
		RrfK:  an5.IntPtr(50),
	})
	if err != nil || len(hybRes) != 2 || hybRes[0].Id != "sd2" || hybRes[1].Id != "sd1" {
		t.Fatalf("sidecar hybrid VectorSearch failed: res=%+v err=%v", hybRes, err)
	}

	// Verify graceful dense fallback on HTTP 503 and error propagation for text-only search.
	failVectors = true
	fallbackRes, err := sideDocs.VectorSearch(ctx, []float64{1, 0}, an5.VectorSearchOptions{Take: 2})
	if err != nil || len(fallbackRes) != 2 || fallbackRes[0].Id != "sd1" {
		t.Fatalf("expected dense fallback to SQLite in-memory on 503, got res=%+v err=%v", fallbackRes, err)
	}
	if _, err := sideDocs.VectorSearch(ctx, nil, an5.VectorSearchOptions{Text: "AlphaDoc"}); err == nil {
		t.Fatal("expected text-only VectorSearch error when NBase returns 503")
	}

	// Verify Qdrant, Chroma, Pinecone, Weaviate, and Milvus external vector store parity.
	providerCases := []struct {
		name      string
		connStr   string
		expectedC string
		handler   func(req *http.Request, body string) (int, string, error)
	}{
		{
			name:      "qdrant",
			connStr:   "qdrant://qdrant.local:6333/q_docs?apiKey=qk",
			expectedC: "q1,q2",
			handler: func(req *http.Request, body string) (int, string, error) {
				if req.Header.Get("api-key") != "qk" {
					return 401, `{"error":"missing key"}`, nil
				}
				switch req.URL.Path {
				case "/healthz":
					return 200, `{"status":"ok"}`, nil
				case "/collections":
					return 200, `{"result":{"collections":[{"name":"q1"},{"name":"q2"}]}}`, nil
				case "/collections/q_docs/points/search":
					return 200, `{"result":[{"id":"rec1","score":0.9,"payload":{"an5Id":"u_q","email":"q@example.com"}}]}`, nil
				default:
					return 404, `{}`, nil
				}
			},
		},
		{
			name:      "chroma",
			connStr:   "chroma://chroma.local:8000/c_docs?token=ctok",
			expectedC: "c1,c2",
			handler: func(req *http.Request, body string) (int, string, error) {
				if req.Header.Get("Authorization") != "Bearer ctok" {
					return 401, `{}`, nil
				}
				switch req.URL.Path {
				case "/api/v2/heartbeat":
					return 200, `{}`, nil
				case "/api/v2/tenants/default_tenant/databases/default_database/collections":
					return 200, `[{"name":"c1"},{"name":"c2"}]`, nil
				case "/api/v2/tenants/default_tenant/databases/default_database/collections/c_docs":
					return 200, `{"id":"cid_c_docs"}`, nil
				case "/api/v2/tenants/default_tenant/databases/default_database/collections/cid_c_docs/query":
					return 200, `{"ids":[["User:u_c"]],"distances":[[0.12]],"metadatas":[[{"an5Id":"u_c","email":"c@example.com"}]]}`, nil
				default:
					return 404, `{}`, nil
				}
			},
		},
		{
			name:      "pinecone",
			connStr:   "pinecone://idx.svc.pinecone.io/ns_go?apiKey=pk",
			expectedC: "ns1,ns2",
			handler: func(req *http.Request, body string) (int, string, error) {
				switch req.URL.Path {
				case "/describe_index_stats":
					return 200, `{"namespaces":{"ns1":{},"ns2":{}}}`, nil
				case "/query":
					return 200, `{"matches":[{"id":"User:u_p","score":0.85,"metadata":{"an5Id":"u_p","email":"p@example.com"}}]}`, nil
				default:
					return 404, `{}`, nil
				}
			},
		},
		{
			name:      "weaviate",
			connStr:   "weaviate://weaviate.local:8080/Article",
			expectedC: "Article,Chunk",
			handler: func(req *http.Request, body string) (int, string, error) {
				switch req.URL.Path {
				case "/v1/.well-known/ready":
					return 200, `{}`, nil
				case "/v1/schema":
					return 200, `{"classes":[{"class":"Article"},{"class":"Chunk"}]}`, nil
				case "/v1/graphql":
					return 200, `{"data":{"Get":{"Article":[{"an5Id":"u_w","_additional":{"id":"wid1","distance":0.07}}]}}}`, nil
				default:
					return 404, `{}`, nil
				}
			},
		},
		{
			name:      "milvus",
			connStr:   "milvus://milvus.local:19530/m_docs?dbName=db1",
			expectedC: "m1,m2",
			handler: func(req *http.Request, body string) (int, string, error) {
				switch req.URL.Path {
				case "/v2/vectordb/collections/list":
					return 200, `{"code":0,"data":["m1",{"collectionName":"m2"}]}`, nil
				case "/v2/vectordb/entities/search":
					return 200, `{"code":0,"data":[{"id":"User:u_m","distance":0.09,"an5Id":"u_m","email":"m@example.com"}]}`, nil
				default:
					return 404, `{}`, nil
				}
			},
		},
	}

	for _, tc := range providerCases {
		pDoer := &mockVectorHTTPDoer{DoFn: tc.handler}
		pCtx, err := an5.NewAn5DbContextVector(tc.connStr, pDoer)
		if err != nil {
			t.Fatalf("%s NewAn5DbContextVector failed: %v", tc.name, err)
		}
		pHealth, err := pCtx.VectorHealth(ctx)
		if err != nil || pHealth["ok"] != true {
			t.Fatalf("%s VectorHealth failed: %+v err=%v", tc.name, pHealth, err)
		}
		pCols, err := pCtx.ListVectorCollections(ctx)
		if err != nil || strings.Join(pCols, ",") != tc.expectedC {
			t.Fatalf("%s ListVectorCollections got %v (want %s) err=%v", tc.name, pCols, tc.expectedC, err)
		}
		pHits, err := pCtx.User.VectorSearch(ctx, []float64{0.1, 0.9}, an5.VectorSearchOptions{Take: 1})
		if err != nil || len(pHits) != 1 || pHits[0].Id == "" {
			t.Fatalf("%s VectorSearch failed: hits=%+v err=%v", tc.name, pHits, err)
		}
	}
}

func TestGeneratedGoClientSqlParity(t *testing.T) {
	db, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	db.SetMaxOpenConns(1)
	if _, err := db.Exec(`CREATE TABLE users (id TEXT PRIMARY KEY, email TEXT UNIQUE NOT NULL, name TEXT, created_at DATETIME NOT NULL)`); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`CREATE TABLE orders (id TEXT PRIMARY KEY, user_id TEXT NOT NULL, total INTEGER NOT NULL, created_at DATETIME)`); err != nil {
		t.Fatal(err)
	}
	client := an5.NewAn5DbContextWithConnStr(db, "sqlite")
	ctx := context.Background()
	now := time.Now().UTC()
	for _, u := range []*an5.User{
		{Id: "u1", Email: "alice@example.com", Name: an5.StringPtr("Alice"), CreatedAt: now},
		{Id: "u2", Email: "bob@example.com", Name: an5.StringPtr("Bob"), CreatedAt: now},
		{Id: "u3", Email: "carol@example.com", Name: nil, CreatedAt: now},
		{Id: "u4", Email: "esc@example.com", Name: an5.StringPtr("100%_!x literal"), CreatedAt: now},
	} {
		if _, err := client.User.Create(ctx, u); err != nil {
			t.Fatalf("Create %s: %v", u.Id, err)
		}
	}

	likeEsc, err := client.User.FindMany(ctx, &an5.UserFindManyArgs{
		Where: &an5.UserWhereInput{
			Name: &an5.StringFilter{Contains: an5.StringPtr("100%_!x")},
		},
	})
	if err != nil || len(likeEsc) != 1 || likeEsc[0].Id != "u4" {
		t.Fatalf("LIKE literal escaping got %+v err=%v, want [u4]", likeEsc, err)
	}

	likeCI, err := client.User.FindMany(ctx, &an5.UserFindManyArgs{
		Where: &an5.UserWhereInput{
			Name: &an5.StringFilter{Contains: an5.StringPtr("100%_!X"), Mode: "insensitive"},
		},
	})
	if err != nil || len(likeCI) != 1 || likeCI[0].Id != "u4" {
		t.Fatalf("LIKE insensitive escaping got %+v err=%v, want [u4]", likeCI, err)
	}

	skipOne := 1
	takeZero := 0
	zeroRows, err := client.User.FindMany(ctx, &an5.UserFindManyArgs{
		Skip: &skipOne,
		Take: &takeZero,
	})
	if err != nil || len(zeroRows) != 0 {
		t.Fatalf("FindMany skip=1 take=0 got len=%d err=%v, want 0", len(zeroRows), err)
	}
	zeroGroups, err := client.Order.GroupBy(ctx, &an5.OrderGroupByArgs{
		By:   []string{"userId"},
		Skip: &skipOne,
		Take: &takeZero,
	})
	if err != nil || len(zeroGroups) != 0 {
		t.Fatalf("GroupBy skip=1 take=0 got len=%d err=%v, want 0", len(zeroGroups), err)
	}
}
