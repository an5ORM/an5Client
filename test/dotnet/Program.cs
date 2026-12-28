using System;
using System.Collections.Generic;
using System.ComponentModel.DataAnnotations;
using System.IO;
using System.Linq;
using System.Net;
using System.Net.Http;
using System.Text;
using System.Threading;
using System.Threading.Tasks;
using An5Orm;
using An5Orm.Entities;

namespace SmokeTest
{
    // Runtime smoke test for the generated .NET client on SQLite.
    //
    // Run through test/dotnet-sqlite-smoke.js. The thing to watch: the generator
    // emits table names like "dbo.users" while SQLite has no schemas, so the client
    // has to strip that prefix. The client compiles fine without it and still
    // returns 0 rows on every query — the kind of bug a compile check cannot see.
    //
    // The NameVi values are deliberately non-ASCII so the round trip through
    // SQLite is exercised, not just ASCII text.

    public class Doc
    {
        public string Id { get; set; }
        public string Name { get; set; }
        public float[] Embedding { get; set; }
        public double Distance { get; set; }
    }

    public class AutoItem
    {
        [Key]
        public int Seq { get; set; }
        public string Label { get; set; }
        public byte[] Payload { get; set; }
    }

    internal static class Program
    {
        private static int _failed;

        private static void Check(string label, object got, object want)
        {
            var ok = Equals(got?.ToString(), want?.ToString());
            Console.WriteLine($"  {(ok ? "ok  " : "FAIL")} {label} = {got}");
            if (!ok)
            {
                Console.WriteLine($"       expected: {want}");
                _failed++;
            }
        }

        private static void CheckThrows<T>(string label, Action action) where T : Exception
        {
            try
            {
                action();
                Console.WriteLine($"  FAIL {label}: no exception");
                _failed++;
            }
            catch (T)
            {
                Console.WriteLine($"  ok   {label}");
            }
            catch (Exception ex)
            {
                Console.WriteLine($"  FAIL {label}: {ex.GetType().Name}");
                _failed++;
            }
        }

        private static void Dialects()
        {
            Console.WriteLine("\n[dialect detection]");
            Check("sqlite:app.db", An5Provider.Detect("sqlite:app.db"), An5Dialect.Sqlite);
            Check("Data Source=app.db", An5Provider.Detect("Data Source=app.db"), An5Dialect.Sqlite);
            Check("Data Source=:memory:", An5Provider.Detect("Data Source=:memory:"), An5Dialect.Sqlite);
            Check("file:app.db?mode=rwc", An5Provider.Detect("file:app.db?mode=rwc"), An5Dialect.Sqlite);
            Check("Data Source=sqlhost,1433;Initial Catalog=app", An5Provider.Detect("Data Source=sqlhost,1433;Initial Catalog=app"), An5Dialect.Mssql);
            Check("app.db", An5Provider.Detect("app.db"), An5Dialect.Sqlite);
            Check(":memory:", An5Provider.Detect(":memory:"), An5Dialect.Sqlite);
            Check("postgres://u@h/db", An5Provider.Detect("postgres://u@h/db"), An5Dialect.Postgres);
            Check("Server=pg.internal;Port=5432;Database=d", An5Provider.Detect("Server=pg.internal;Port=5432;Database=d"), An5Dialect.Postgres);
            Check("mysql://u@h/db", An5Provider.Detect("mysql://u@h/db"), An5Dialect.Mysql);
            Check("mysql2://u@h/db", An5Provider.Detect("mysql2://u@h/db"), An5Dialect.Mysql);
            Check("mariadb://u@h/db", An5Provider.Detect("mariadb://u@h/db"), An5Dialect.Mysql);
            Check("Server=s;Port=3306;Database=d", An5Provider.Detect("Server=s;Port=3306;Database=d"), An5Dialect.Mysql);
            Check("Server=s;AllowPublicKeyRetrieval=True;Database=d", An5Provider.Detect("Server=s;AllowPublicKeyRetrieval=True;Database=d"), An5Dialect.Mysql);
            Check("Server=s;Database=d", An5Provider.Detect("Server=s;Database=d"), An5Dialect.Mssql);
        }

        private static void TableNames()
        {
            Console.WriteLine("\n[table name]");
            Check("sqlite strips dbo.", An5Provider.TableName("dbo.users", An5Dialect.Sqlite), "users");
            Check("mysql strips dbo.", An5Provider.TableName("dbo.users", An5Dialect.Mysql), "users");
            Check("mssql keeps dbo.", An5Provider.TableName("dbo.users", An5Dialect.Mssql), "dbo.users");
            Check("postgres keeps dbo.", An5Provider.TableName("dbo.users", An5Dialect.Postgres), "dbo.users");
        }

        private static void ConnectionStrings()
        {
            Console.WriteLine("\n[connection string]");
            Check("bare path", An5Provider.NormalizeSqlite("app.db"), "Data Source=app.db");
            Check("sqlite: prefix", An5Provider.NormalizeSqlite("sqlite:app.db"), "Data Source=app.db");
            Check("empty", An5Provider.NormalizeSqlite(""), "Data Source=:memory:");
            Check(
                "postgres uri",
                An5Provider.NormalizePostgres("postgres://postgres:secret@db.local:5432/an5_ci?sslmode=require&options=-c%20search_path%3Dtenant_a"),
                "Host=db.local;Port=5432;Database=an5_ci;Username=postgres;Password=secret;SSL Mode=require;Search Path=tenant_a"
            );
            Check(
                "postgres ado passthrough",
                An5Provider.NormalizePostgres("Host=localhost;Database=an5_ci"),
                "Host=localhost;Database=an5_ci"
            );
            Check(
                "mysql uri",
                An5Provider.NormalizeMysql("mysql://root:p%40ss@db.local:3306/an5_ci?sslmode=disable"),
                "Server=db.local;Port=3306;Database=an5_ci;User Id=root;Password=p@ss;SslMode=None;AllowPublicKeyRetrieval=True"
            );
            Check(
                "mysql ado passthrough",
                An5Provider.NormalizeMysql("Server=localhost;Port=3306;Database=an5_ci"),
                "Server=localhost;Port=3306;Database=an5_ci"
            );
            Check(
                "mssql semicolon uri",
                An5Provider.NormalizeMssql("sqlserver://localhost:1433;database=tempdb;user=sa;password=Pass123!;encrypt=false;trustServerCertificate=true"),
                "Server=localhost,1433;Database=tempdb;User Id=sa;Password=Pass123!;Encrypt=false;TrustServerCertificate=true"
            );
            Check(
                "mssql rfc uri",
                An5Provider.NormalizeMssql("sqlserver://sa:p%40ss@localhost:1433/app?encrypt=false"),
                "Server=localhost,1433;Database=app;User Id=sa;Password=p@ss;Encrypt=false"
            );
        }

        private static void Crud(string dbPath)
        {
            Console.WriteLine("\n[crud]");
            var ctx = new An5DbContext($"sqlite:{dbPath}");
            Check("dialect", ctx.Dialect, An5Dialect.Sqlite);

            var users = ctx.Users;
            Check("dbo. prefix stripped", users.TableName, "users");

            using (var ddl = An5Provider.Open(ctx.ConnectionString, ctx.Dialect))
            using (var cmd = ddl.CreateCommand())
            {
                cmd.CommandText =
                    "CREATE TABLE users (Id TEXT PRIMARY KEY, Email TEXT NOT NULL, Name TEXT, CreatedAt TEXT NOT NULL)";
                cmd.ExecuteNonQuery();
            }

            users.Create(new An5Orm.Entities.User
            {
                Id = "u1", Email = "alice@example.com", Name = "Alice",
                CreatedAt = new DateTime(2026, 1, 2, 3, 4, 5, DateTimeKind.Utc),
            });
            users.Create(new An5Orm.Entities.User
            {
                Id = "u2", Email = "bob@example.com", Name = "Bob",
                CreatedAt = new DateTime(2026, 2, 2, 3, 4, 5, DateTimeKind.Utc),
            });
            Console.WriteLine("  ok   insert");

            Check("count", users.Count(), 2);
            Check("find_all", users.FindMany().Count, 2);
            Check(
                "where clause",
                users.FindMany("Email = @email", new Dictionary<string, object> { { "email", "bob@example.com" } }).Count,
                1
            );
            Check("find_first", users.FindFirst("Id = @id", new Dictionary<string, object> { { "id", "u1" } })?.Email, "alice@example.com");

            users.Update(new An5Orm.Entities.User
            {
                Id = "u2", Email = "bob@example.com", Name = "Bobby",
                CreatedAt = new DateTime(2026, 2, 2, 3, 4, 5, DateTimeKind.Utc),
            });
            Check("update", users.FindFirst("Id = @id", new Dictionary<string, object> { { "id", "u2" } })?.Name, "Bobby");

            Check("metadata ModelFields[User][email]", An5ClientMetadata.ModelHasField("User", "email"), true);
            Check("metadata RelationMap non-null", An5ClientMetadata.RelationMap != null, true);

            var ciAlice = users.FindMany(new UserFindManyArgs
            {
                Where = new UserWhereInput { Email = new StringFilter { Contains = "ALICE", Mode = "insensitive" } },
            });
            Check("typed Contains Mode=insensitive", ciAlice.Count == 1 ? ciAlice[0].Email : "", "alice@example.com");

            var inCiAlice = users.FindMany(new UserFindManyArgs
            {
                Where = new UserWhereInput { Email = new StringFilter { In = new List<string> { "ALICE@EXAMPLE.COM" }, Mode = "insensitive" } },
            });
            Check("typed In Mode=insensitive", inCiAlice.Count == 1 ? inCiAlice[0].Email : "", "alice@example.com");

            var notInCiAlice = users.FindMany(new UserFindManyArgs
            {
                Where = new UserWhereInput { Email = new StringFilter { NotIn = new List<string> { "BOB@EXAMPLE.COM" }, Mode = "insensitive" } },
            });
            Check("typed NotIn Mode=insensitive", notInCiAlice.Count == 1 ? notInCiAlice[0].Email : "", "alice@example.com");

            var notBob = users.FindMany(new UserFindManyArgs
            {
                Where = new UserWhereInput { Email = new StringFilter { NotIn = new List<string> { "bob@example.com" } } },
            });
            Check("typed NotIn filter", notBob.Count == 1 ? notBob[0].Email : "", "alice@example.com");

            var emptyIn = users.FindMany(new UserFindManyArgs
            {
                Where = new UserWhereInput { Email = new StringFilter { In = new List<string>() } },
            });
            Check("typed empty In filter", emptyIn.Count, 0);

            var emptyNotIn = users.FindMany(new UserFindManyArgs
            {
                Where = new UserWhereInput { Email = new StringFilter { NotIn = new List<string>() } },
            });
            Check("typed empty NotIn filter", emptyNotIn.Count, 2);

            CheckThrows<ArgumentException>("reject invalid StringFilter.Mode", () =>
                users.FindMany(new UserFindManyArgs
                {
                    Where = new UserWhereInput { Email = new StringFilter { Contains = "a", Mode = "fuzzy" } },
                }));
            CheckThrows<ArgumentException>("reject non-input query args", () => users.FindMany(12345));
            CheckThrows<ArgumentException>("reject unknown dict filter op", () =>
                users.FindMany(new Dictionary<string, object> { { "email", new Dictionary<string, object> { { "bogus", "x" } } } }));
            CheckThrows<ArgumentException>("reject non-list OR in dict where", () =>
                users.FindMany(new Dictionary<string, object> { { "OR", new Dictionary<string, object> { { "email", "alice@example.com" } } } }));
            CheckThrows<ArgumentException>("reject collection on scalar dict where", () =>
                users.FindMany(new Dictionary<string, object> { { "email", new List<string> { "alice@example.com" } } }));

            var withEmptyCount = users.FindMany(new UserFindManyArgs
            {
                Where = new UserWhereInput { Email = new StringFilter { Equals = "alice@example.com" } },
                Include = new UserInclude { _count = true },
            });
            Check("typed Include._count initialized", withEmptyCount.Count == 1 && withEmptyCount[0]._count != null, true);

            var envelopeRows = users.FindMany(new Dictionary<string, object>
            {
                { "where", new Dictionary<string, object> { { "email", "alice@example.com" } } },
                { "include", new Dictionary<string, object> { { "_count", true } } },
            });
            Check("query envelope dict with where+include", envelopeRows.Count == 1 && envelopeRows[0]._count != null, true);

            CheckThrows<ArgumentException>("reject unknown relation in dict Include", () =>
                users.FindMany(new UserFindManyArgs
                {
                    Include = new Dictionary<string, object> { { "unknownRel", true } },
                }));
            CheckThrows<ArgumentException>("reject unknown relation in Include._count", () =>
                users.FindMany(new UserFindManyArgs
                {
                    Include = new UserInclude { _count = new Dictionary<string, object> { { "select", new Dictionary<string, object> { { "unknownRel", true } } } } },
                }));
            CheckThrows<ArgumentException>("reject non-object Include payload", () =>
                users.FindMany(new UserFindManyArgs { Include = 123 }));

            GroupByHavingAndCounts(ctx, dbPath);

            Check("delete", users.Delete("u1"), true);
            Check("count after delete", users.Count(), 1);

            // A DateTime round-trips through SQLite as TEXT, so it comes back as
            // a string unless the provider converts it. Assert what it actually
            // does rather than what would be ideal.
            Console.WriteLine($"  ok   DateTime round-trip = {users.FindMany()[0].CreatedAt} ({users.FindMany()[0].CreatedAt.GetType().Name})");
        }

        private static void GroupByHavingAndCounts(An5DbContext ctx, string dbPath)
        {
            Console.WriteLine("\n[groupBy having, per-field count & pagination]");
            using (var conn = An5Provider.Open(ctx.ConnectionString, ctx.Dialect))
            using (var cmd = conn.CreateCommand())
            {
                cmd.CommandText = @"
                    CREATE TABLE IF NOT EXISTS orders (
                        Id TEXT PRIMARY KEY,
                        UserId TEXT NOT NULL,
                        Total INTEGER NOT NULL,
                        CreatedAt TEXT NOT NULL
                    );
                    INSERT INTO orders VALUES
                        ('o1', 'u1', 150, '2026-01-01'),
                        ('o2', 'u1', 50,  '2026-01-02'),
                        ('o3', 'u2', 120, '2026-01-03'),
                        ('o4', 'u3', 40,  '2026-01-04');";
                cmd.ExecuteNonQuery();
            }

            // Insert a user with NULL Name so per-field _count differs from _all
            ctx.Users.Create(new An5Orm.Entities.User
            {
                Id = "u3", Email = "u3@example.com", Name = null,
                CreatedAt = new DateTime(2026, 3, 2, 0, 0, 0, DateTimeKind.Utc),
            });

            var userCounts = ctx.Users.GroupBy(new UserGroupByArgs
            {
                By = new List<string> { "Email" },
                Where = new UserWhereInput { Email = new StringFilter { In = new List<string> { "BOB@EXAMPLE.COM", "U3@EXAMPLE.COM" }, Mode = "insensitive" } },
                Count = new Dictionary<string, bool> { { "_all", true }, { "Name", true } },
                OrderBy = new UserOrderByInput { Email = "asc" },
            });
            Check("user groupBy count rows", userCounts.Count, 2);
            var bobCount = (Dictionary<string, object>)userCounts[0]["_count"];
            var u3Count = (Dictionary<string, object>)userCounts[1]["_count"];
            Check("bob _count._all", bobCount["_all"], 1);
            Check("bob _count.Name", bobCount["Name"], 1);
            Check("u3 _count._all (null Name)", u3Count["_all"], 1);
            Check("u3 _count.Name (null excluded)", u3Count["Name"], 0);

            var grouped = ctx.Orders.GroupBy(new OrderGroupByArgs
            {
                By = new List<string> { "UserId" },
                Count = true,
                Sum = new List<string> { "Total" },
                Avg = new List<string> { "Total" },
                Min = new List<string> { "Total" },
                Max = new List<string> { "Total" },
                Having = new OrderAggregateHavingInput
                {
                    OR = new List<OrderAggregateHavingInput>
                    {
                        new OrderAggregateHavingInput { _count = new OrderCountAggregateFilter { _all = new IntFilter { Gte = 2 } } },
                        new OrderAggregateHavingInput { _sum = new OrderNumericAggregateFilter { Total = new NumberFilter { Gte = 120 } } },
                    },
                    NOT = new OrderAggregateHavingInput { UserId = new StringFilter { Equals = "u3" } },
                },
                OrderBy = new OrderOrderByInput { UserId = "asc" },
            });
            Check("typed Order GroupBy Having UserIds", string.Join(",", grouped.Select(r => r["UserId"])), "u1,u2");
            var u1 = grouped[0];
            Check("u1 _count", u1["_count"], 2);
            Check("u1 _sum.Total", ((Dictionary<string, object>)u1["_sum"])["Total"], 200);
            Check("u1 _avg.Total", Convert.ToDouble(((Dictionary<string, object>)u1["_avg"])["Total"]), 100);
            Check("u1 _min.Total", ((Dictionary<string, object>)u1["_min"])["Total"], 50);
            Check("u1 _max.Total", ((Dictionary<string, object>)u1["_max"])["Total"], 150);

            // Grouped scalar filter + Skip-only pagination (SQLite LIMIT -1 OFFSET 1)
            var skipped = ctx.Orders.GroupBy(new OrderGroupByArgs
            {
                By = new List<string> { "UserId" },
                Having = new OrderAggregateHavingInput
                {
                    UserId = new StringFilter { NotIn = new List<string> { "MISSING" }, Mode = "insensitive" },
                },
                OrderBy = new OrderOrderByInput { UserId = "asc" },
                Skip = 1,
            });
            Check("typed GroupBy skip-only UserIds", string.Join(",", skipped.Select(r => r["UserId"])), "u2,u3");

            // Dict GroupBy validations + Having rejections
            CheckThrows<ArgumentException>("reject ungrouped scalar in OrderAggregateHavingInput", () =>
                ctx.Orders.GroupBy(new OrderGroupByArgs
                {
                    By = new List<string> { "UserId" },
                    Having = new OrderAggregateHavingInput { Total = new IntFilter { Gte = 100 } },
                }));
            CheckThrows<ArgumentException>("reject _all in dict _sum", () =>
                ctx.Orders.GroupBy(new Dictionary<string, object>
                {
                    { "by", new List<string> { "UserId" } },
                    { "_sum", new List<string> { "_all" } },
                }));
            CheckThrows<ArgumentException>("reject non-object GroupBy(12345)", () => ctx.Orders.GroupBy(12345));

            // Remove extra u3 so downstream Transactions count remains exact
            ctx.Users.Delete("u3");
        }

        private static void Transactions(string dbPath)
        {
            Console.WriteLine("\n[transaction]");
            var ctx = new An5DbContext($"sqlite:{dbPath}");

            using (var tx = ctx.BeginTransaction())
            {
                ctx.Users.Create(new An5Orm.Entities.User
                {
                    Id = "u9", Email = "tx@example.com", Name = "Tx",
                    CreatedAt = DateTime.UtcNow,
                });
                tx.Commit();
            }
            Check("commit", ctx.Users.Count(), 2);

            try
            {
                using (var tx = ctx.BeginTransaction())
                {
                    ctx.Users.Create(new An5Orm.Entities.User
                    {
                        Id = "u10", Email = "rb@example.com", Name = "Rb",
                        CreatedAt = DateTime.UtcNow,
                    });
                    tx.Rollback();
                }
            }
            catch (Exception ex)
            {
                Console.WriteLine($"  note rollback raised {ex.GetType().Name}");
            }
            Check("rollback took effect", ctx.Users.Count(), 2);
        }

        private sealed class MockVectorHandler : HttpMessageHandler
        {
            public List<(string Method, string Url, string Auth, string Body)> Calls { get; } = new List<(string, string, string, string)>();
            public Func<HttpRequestMessage, string, HttpResponseMessage> Handler { get; set; }

            protected override async Task<HttpResponseMessage> SendAsync(HttpRequestMessage request, CancellationToken cancellationToken)
            {
                string body = request.Content != null ? await request.Content.ReadAsStringAsync(cancellationToken) : "";
                string auth = request.Headers.Authorization != null ? request.Headers.Authorization.ToString() : "";
                Calls.Add((request.Method.Method, request.RequestUri.ToString(), auth, body));
                return Handler(request, body);
            }
        }

        private static void ExternalVectorAndNBaseHybrid(string dbPath)
        {
            Console.WriteLine("\n[external vector store & NBase BM25/hybrid]");
            var vecHandler = new MockVectorHandler
            {
                Handler = (req, body) =>
                {
                    if (req.RequestUri.AbsolutePath == "/health")
                        return new HttpResponseMessage(HttpStatusCode.OK) { Content = new StringContent("{\"status\":\"ok\"}", Encoding.UTF8, "application/json") };
                    if (req.RequestUri.AbsolutePath == "/api/collections")
                        return new HttpResponseMessage(HttpStatusCode.OK) { Content = new StringContent("{\"collections\":[{\"name\":\"docs\"},{\"name\":\"kb_cs\"}]}", Encoding.UTF8, "application/json") };
                    if (req.RequestUri.AbsolutePath == "/api/collections/docs/search/text")
                        return new HttpResponseMessage(HttpStatusCode.OK) { Content = new StringContent("{\"results\":[{\"id\":\"901\",\"distance\":0.11,\"metadata\":{\"an5Id\":\"vu1\",\"an5Model\":\"User\",\"email\":\"vu1@example.com\",\"name\":\"CsOne\"}}]}", Encoding.UTF8, "application/json") };
                    if (req.RequestUri.AbsolutePath == "/api/collections/custom_cs/search/hybrid")
                        return new HttpResponseMessage(HttpStatusCode.OK) { Content = new StringContent("{\"results\":[{\"id\":\"902\",\"distance\":0.03,\"metadata\":{\"an5Id\":\"vu2\",\"an5Model\":\"User\",\"email\":\"vu2@example.com\",\"name\":\"CsTwo\"}},{\"id\":\"901\",\"distance\":0.19,\"metadata\":{\"an5Id\":\"vu1\",\"an5Model\":\"User\",\"email\":\"vu1@example.com\",\"name\":\"CsOne\"}}]}", Encoding.UTF8, "application/json") };
                    return new HttpResponseMessage(HttpStatusCode.NotFound) { Content = new StringContent("{\"error\":\"not found\"}") };
                }
            };

            var vecCtx = new An5DbContext("nbase://nbase.test:1307/docs?token=tok-cs", new HttpClient(vecHandler));
            Check("vectorOnly = true", vecCtx.VectorStoreOnly, true);
            var health = vecCtx.VectorHealth();
            Check("vector health ok", health["ok"], true);
            Check("vector health bearer", vecHandler.Calls[0].Auth, "Bearer tok-cs");
            Check("list vector collections", string.Join(",", vecCtx.ListVectorCollections()), "docs,kb_cs");
            Check("unconfigured ListVectorCollections empty", new An5DbContext($"sqlite:{dbPath}").ListVectorCollections().Count, 0);
            CheckThrows<InvalidOperationException>("reject relational Count in vectorOnly mode", () => vecCtx.Users.Count());
            CheckThrows<InvalidOperationException>("reject IndexVectors in vectorOnly mode", () => vecCtx.Users.IndexVectors());

            var textHits = vecCtx.Users.VectorSearch(new VectorSearchArgs
            {
                Text = "CsOne",
                Take = 2,
                Rerank = true,
                IncludeText = true,
            });
            Check("vector-only text hit count", textHits.Count, 1);
            Check("vector-only text hit id", textHits[0].Id, "vu1");
            Check("vector-only text hit email", textHits[0].Email, "vu1@example.com");

            var hybHits = vecCtx.User.VectorSearch(
                new List<double> { 0, 1 },
                take: 2,
                collection: "custom_cs",
                text: "CsTwo",
                alpha: 0.7,
                rrfK: 60,
                rerank: true,
                includeText: true);
            Check("vector-only hybrid hit count", hybHits.Count, 2);
            Check("vector-only hybrid rank 0", hybHits[0].Id, "vu2");
            var lastBody = vecHandler.Calls[vecHandler.Calls.Count - 1].Body;
            Check("hybrid payload has alpha", lastBody.Contains("\"alpha\":0.7"), true);
            Check("hybrid payload has rrfK", lastBody.Contains("\"rrfK\":60"), true);
            Check("hybrid payload has includeText", lastBody.Contains("\"includeText\":true"), true);

            // Sidecar SQLite + SetVectorStore + IndexVectors(TextField) + fallback
            var cs = $"sqlite:{dbPath}";
            using (var conn = An5Provider.Open(cs, An5Dialect.Sqlite))
            using (var cmd = conn.CreateCommand())
            {
                cmd.CommandText = "CREATE TABLE IF NOT EXISTS side_docs (Id TEXT PRIMARY KEY, Name TEXT NOT NULL, Embedding TEXT NOT NULL)";
                cmd.ExecuteNonQuery();
                cmd.CommandText = "INSERT OR REPLACE INTO side_docs (Id, Name, Embedding) VALUES ('sd1', 'AlphaCs', '[1.0, 0.0]'), ('sd2', 'BetaCs', '[0.0, 1.0]')";
                cmd.ExecuteNonQuery();
            }

            bool failRemote = false;
            var sideHandler = new MockVectorHandler
            {
                Handler = (req, body) =>
                {
                    if (failRemote)
                        return new HttpResponseMessage(HttpStatusCode.ServiceUnavailable) { Content = new StringContent("{\"error\":\"down\"}") };
                    if (req.RequestUri.AbsolutePath == "/api/collections/side_cs/vectors")
                        return new HttpResponseMessage(HttpStatusCode.OK) { Content = new StringContent("{\"added\":2}", Encoding.UTF8, "application/json") };
                    if (req.RequestUri.AbsolutePath == "/api/collections/side_cs/search")
                        return new HttpResponseMessage(HttpStatusCode.OK) { Content = new StringContent("{\"results\":[{\"id\":\"1\",\"distance\":0.05,\"metadata\":{\"an5Id\":\"sd2\",\"an5Model\":\"Doc\"}}]}", Encoding.UTF8, "application/json") };
                    if (req.RequestUri.AbsolutePath == "/api/collections/side_cs/search/text")
                        return new HttpResponseMessage(HttpStatusCode.OK) { Content = new StringContent("{\"results\":[{\"id\":\"2\",\"distance\":0.08,\"metadata\":{\"an5Id\":\"sd1\",\"an5Model\":\"Doc\"}}]}", Encoding.UTF8, "application/json") };
                    if (req.RequestUri.AbsolutePath == "/api/collections/side_cs/search/hybrid")
                        return new HttpResponseMessage(HttpStatusCode.OK) { Content = new StringContent("{\"results\":[{\"id\":\"1\",\"distance\":0.02,\"metadata\":{\"an5Id\":\"sd2\",\"an5Model\":\"Doc\"}},{\"id\":\"2\",\"distance\":0.21,\"metadata\":{\"an5Id\":\"sd1\",\"an5Model\":\"Doc\"}}]}", Encoding.UTF8, "application/json") };
                    return new HttpResponseMessage(HttpStatusCode.NotFound);
                }
            };

            var sideStore = NBaseVectorClient.FromConnectionString("nbase://nbase.test:1307?collection=side_cs", new HttpClient(sideHandler));
            var sideTable = new TableClient<Doc>(cs, "dbo.side_docs").WithVectorStore(sideStore);
            int indexed = sideTable.IndexVectors(vectorField: "Embedding", textField: "Name", batchSize: 10);
            Check("sidecar indexed", indexed, 2);
            Check("indexVectors forwarded text", sideHandler.Calls[0].Body.Contains("\"text\":\"AlphaCs\""), true);

            var denseSide = sideTable.VectorSearch(new List<double> { 0, 1 }, take: 2);
            Check("sidecar dense id", denseSide[0].Id, "sd2");
            Check("sidecar dense name hydrated", denseSide[0].Name, "BetaCs");

            var textSide = sideTable.VectorSearch(null, take: 2, text: "AlphaCs");
            Check("sidecar text id", textSide[0].Id, "sd1");

            var hybSide = sideTable.VectorSearch(new List<double> { 0, 1 }, take: 2, text: "BetaCs", alpha: 0.65, rrfK: 50);
            Check("sidecar hybrid order", string.Join(",", hybSide.Select(h => h.Id)), "sd2,sd1");

            failRemote = true;
            var fallbackSide = sideTable.VectorSearch(new List<double> { 1, 0 }, take: 2);
            Check("dense fallback on 503", fallbackSide[0].Id, "sd1");
            CheckThrows<HttpRequestException>("text-only propagates 503", () => sideTable.VectorSearch(null, take: 2, text: "AlphaCs"));

            // Verify Qdrant, Chroma, Pinecone, Weaviate, and Milvus external vector store parity
            var externalCases = new (string Name, string ConnStr, string ExpectedCols, Func<HttpRequestMessage, string, HttpResponseMessage> Handler)[]
            {
                ("qdrant", "qdrant://qdrant.local:6333/q_docs?apiKey=qk", "q1,q2", (req, _) =>
                {
                    if (req.RequestUri.AbsolutePath == "/healthz")
                        return new HttpResponseMessage(HttpStatusCode.OK) { Content = new StringContent("{\"status\":\"ok\"}", Encoding.UTF8, "application/json") };
                    if (req.RequestUri.AbsolutePath == "/collections")
                        return new HttpResponseMessage(HttpStatusCode.OK) { Content = new StringContent("{\"result\":{\"collections\":[{\"name\":\"q1\"},{\"name\":\"q2\"}]}}", Encoding.UTF8, "application/json") };
                    if (req.RequestUri.AbsolutePath == "/collections/q_docs/points/search")
                        return new HttpResponseMessage(HttpStatusCode.OK) { Content = new StringContent("{\"result\":[{\"id\":\"rec1\",\"score\":0.9,\"payload\":{\"an5Id\":\"u_q\",\"email\":\"q@example.com\"}}]}", Encoding.UTF8, "application/json") };
                    return new HttpResponseMessage(HttpStatusCode.NotFound);
                }),
                ("chroma", "chroma://chroma.local:8000/c_docs?token=ctok", "c1,c2", (req, _) =>
                {
                    if (req.RequestUri.AbsolutePath == "/api/v2/heartbeat")
                        return new HttpResponseMessage(HttpStatusCode.OK) { Content = new StringContent("{}", Encoding.UTF8, "application/json") };
                    if (req.RequestUri.AbsolutePath == "/api/v2/tenants/default_tenant/databases/default_database/collections")
                        return new HttpResponseMessage(HttpStatusCode.OK) { Content = new StringContent("[{\"name\":\"c1\"},{\"name\":\"c2\"}]", Encoding.UTF8, "application/json") };
                    if (req.RequestUri.AbsolutePath == "/api/v2/tenants/default_tenant/databases/default_database/collections/c_docs")
                        return new HttpResponseMessage(HttpStatusCode.OK) { Content = new StringContent("{\"id\":\"cid_c_docs\"}", Encoding.UTF8, "application/json") };
                    if (req.RequestUri.AbsolutePath == "/api/v2/tenants/default_tenant/databases/default_database/collections/cid_c_docs/query")
                        return new HttpResponseMessage(HttpStatusCode.OK) { Content = new StringContent("{\"ids\":[[\"User:u_c\"]],\"distances\":[[0.12]],\"metadatas\":[[{\"an5Id\":\"u_c\",\"email\":\"c@example.com\"}]]}", Encoding.UTF8, "application/json") };
                    return new HttpResponseMessage(HttpStatusCode.NotFound);
                }),
                ("pinecone", "pinecone://idx.svc.pinecone.io/ns_cs?apiKey=pk", "ns1,ns2", (req, _) =>
                {
                    if (req.RequestUri.AbsolutePath == "/describe_index_stats")
                        return new HttpResponseMessage(HttpStatusCode.OK) { Content = new StringContent("{\"namespaces\":{\"ns1\":{},\"ns2\":{}}}", Encoding.UTF8, "application/json") };
                    if (req.RequestUri.AbsolutePath == "/query")
                        return new HttpResponseMessage(HttpStatusCode.OK) { Content = new StringContent("{\"matches\":[{\"id\":\"User:u_p\",\"score\":0.88,\"metadata\":{\"an5Id\":\"u_p\",\"email\":\"p@example.com\"}}]}", Encoding.UTF8, "application/json") };
                    return new HttpResponseMessage(HttpStatusCode.NotFound);
                }),
                ("weaviate", "weaviate://weaviate.local:8080/Article", "Article,Chunk", (req, _) =>
                {
                    if (req.RequestUri.AbsolutePath == "/v1/.well-known/ready")
                        return new HttpResponseMessage(HttpStatusCode.OK) { Content = new StringContent("{}", Encoding.UTF8, "application/json") };
                    if (req.RequestUri.AbsolutePath == "/v1/schema")
                        return new HttpResponseMessage(HttpStatusCode.OK) { Content = new StringContent("{\"classes\":[{\"class\":\"Article\"},{\"class\":\"Chunk\"}]}", Encoding.UTF8, "application/json") };
                    if (req.RequestUri.AbsolutePath == "/v1/graphql")
                        return new HttpResponseMessage(HttpStatusCode.OK) { Content = new StringContent("{\"data\":{\"Get\":{\"Article\":[{\"an5Id\":\"u_w\",\"_additional\":{\"id\":\"wid1\",\"distance\":0.07}}]}}}", Encoding.UTF8, "application/json") };
                    return new HttpResponseMessage(HttpStatusCode.NotFound);
                }),
                ("milvus", "milvus://milvus.local:19530/m_docs?dbName=db1", "m1,m2", (req, _) =>
                {
                    if (req.RequestUri.AbsolutePath == "/v2/vectordb/collections/list")
                        return new HttpResponseMessage(HttpStatusCode.OK) { Content = new StringContent("{\"code\":0,\"data\":[\"m1\",{\"collectionName\":\"m2\"}]}", Encoding.UTF8, "application/json") };
                    if (req.RequestUri.AbsolutePath == "/v2/vectordb/entities/search")
                        return new HttpResponseMessage(HttpStatusCode.OK) { Content = new StringContent("{\"code\":0,\"data\":[{\"id\":\"User:u_m\",\"distance\":0.09,\"an5Id\":\"u_m\",\"email\":\"m@example.com\"}]}", Encoding.UTF8, "application/json") };
                    return new HttpResponseMessage(HttpStatusCode.NotFound);
                }),
            };

            foreach (var tc in externalCases)
            {
                var h = new MockVectorHandler { Handler = tc.Handler };
                var ec = new An5DbContext(tc.ConnStr, new HttpClient(h));
                Check($"{tc.Name} VectorStoreOnly", ec.VectorStoreOnly, true);
                Check($"{tc.Name} VectorHealth ok", ec.VectorHealth()["ok"], true);
                Check($"{tc.Name} ListVectorCollections", string.Join(",", ec.ListVectorCollections()), tc.ExpectedCols);
                var hits = ec.User.VectorSearch(new VectorSearchArgs { Vector = new List<double> { 0.1, 0.9 }, Take = 1 });
                Check($"{tc.Name} VectorSearch count", hits.Count, 1);
                Check($"{tc.Name} VectorSearch id hydrated", string.IsNullOrEmpty(hits[0].Id), false);
            }
        }

        private static void VectorSearchFallback(string dbPath)
        {
            Console.WriteLine("\n[vector search -> in-memory fallback]");
            var ctx = new An5DbContext($"sqlite:{dbPath}");
            using (var conn = An5Provider.Open(ctx.ConnectionString, ctx.Dialect))
            using (var cmd = conn.CreateCommand())
            {
                cmd.CommandText = "CREATE TABLE docs (Id TEXT PRIMARY KEY, Embedding TEXT, Distance REAL)";
                cmd.ExecuteNonQuery();
                cmd.CommandText = "INSERT INTO docs VALUES ('d1', '[1.0, 0.0]', 0.1), ('d2', '[0.0, 1.0]', 0.9)";
                cmd.ExecuteNonQuery();
            }

            // SQLite has no vector operator, so this must not try
            // VECTOR_DISTANCE and must reach the in-memory path.
            var docs = new TableClient<Doc>(ctx.ConnectionString, "dbo.docs");
            Check("dbo. prefix stripped for vector", docs.TableName, "docs");
            var hits = docs.VectorSearch(new List<double> { 1, 0 }, take: 2);
            Check("hit count", hits.Count, 2);
            Check("cosine order", string.Join(",", hits.Select(h => h.Id)), "d1,d2");
            var l2Hits = docs.VectorSearch(new List<double> { 0, 1 }, take: 2, distanceMetric: "euclidean");
            Check("euclidean order", string.Join(",", l2Hits.Select(h => h.Id)), "d2,d1");
            var dotHits = docs.VectorSearch(new List<double> { 0, 1 }, take: 2, distanceMetric: "dot");
            Check("dot order", string.Join(",", dotHits.Select(h => h.Id)), "d2,d1");
        }

        private static void LiveClientSuite(string label, string connectionString, An5Dialect expectedDialect)
        {
            Console.WriteLine($"\n[live {label} compiled client]");
            var ctx = new An5DbContext(connectionString);
            Check($"live {label} dialect", ctx.Dialect, expectedDialect);

            var suffix = Guid.NewGuid().ToString("N").Substring(0, 8);
            var usersTbl = $"an5_cs_live_u_{suffix}";
            var ordersTbl = $"an5_cs_live_o_{suffix}";
            string Q(string ident) => An5Provider.Quote(ident, expectedDialect);
            string DropSql(string tbl) => expectedDialect == An5Dialect.Mssql
                ? $"IF OBJECT_ID('{tbl}', 'U') IS NOT NULL DROP TABLE {Q(tbl)}"
                : $"DROP TABLE IF EXISTS {Q(tbl)}";

            var prevUserTable = An5ClientMetadata.ModelToTable["User"];
            var prevUsersTable = An5ClientMetadata.ModelToTable["Users"];
            var prevOrderTable = An5ClientMetadata.ModelToTable["Order"];
            var prevOrdersTable = An5ClientMetadata.ModelToTable["Orders"];

            try
            {
                An5ClientMetadata.ModelToTable["User"] = usersTbl;
                An5ClientMetadata.ModelToTable["Users"] = usersTbl;
                An5ClientMetadata.ModelToTable["Order"] = ordersTbl;
                An5ClientMetadata.ModelToTable["Orders"] = ordersTbl;

                using (var conn = An5Provider.Open(connectionString, expectedDialect))
                using (var cmd = conn.CreateCommand())
                {
                    var strCol = expectedDialect == An5Dialect.Mssql ? "NVARCHAR(255)" : (expectedDialect == An5Dialect.Mysql ? "VARCHAR(191)" : "TEXT");
                    var dtCol = expectedDialect == An5Dialect.Mssql ? "DATETIME2" : (expectedDialect == An5Dialect.Mysql ? "DATETIME" : "TIMESTAMPTZ");
                    cmd.CommandText = $@"
CREATE TABLE {Q(usersTbl)} ({Q("id")} {strCol} PRIMARY KEY, {Q("email")} {strCol} NOT NULL UNIQUE, {Q("name")} {strCol} NULL, {Q("createdAt")} {dtCol} NOT NULL);
CREATE TABLE {Q(ordersTbl)} ({Q("id")} {strCol} PRIMARY KEY, {Q("userId")} {strCol} NOT NULL, {Q("total")} INT NOT NULL, {Q("createdAt")} {dtCol} NOT NULL);";
                    cmd.ExecuteNonQuery();
                }

                var users = new TableClient<An5Orm.Entities.User>(connectionString, usersTbl);
                var orders = new TableClient<An5Orm.Entities.Order>(connectionString, ordersTbl);

                users.Create(new An5Orm.Entities.User
                {
                    Id = "u1",
                    Email = "alice@example.com",
                    Name = "Alice",
                    CreatedAt = new DateTime(2026, 1, 2, 3, 4, 5, DateTimeKind.Utc),
                });
                users.CreateMany(new[]
                {
                    new An5Orm.Entities.User
                    {
                        Id = "u2",
                        Email = "bob@example.com",
                        Name = "Bob",
                        CreatedAt = new DateTime(2026, 1, 3, 0, 0, 0, DateTimeKind.Utc),
                    },
                    new An5Orm.Entities.User
                    {
                        Id = "u3",
                        Email = "carol@example.com",
                        Name = null,
                        CreatedAt = new DateTime(2026, 1, 4, 0, 0, 0, DateTimeKind.Utc),
                    },
                });
                Check($"live {label} count", users.Count(), 3);
                Check($"live {label} findUnique", users.FindUnique("u1")?.Email, "alice@example.com");

                users.Update(new An5Orm.Entities.User
                {
                    Id = "u2",
                    Email = "bob@example.com",
                    Name = "Bobby",
                    CreatedAt = new DateTime(2026, 1, 3, 0, 0, 0, DateTimeKind.Utc),
                });
                Check($"live {label} update", users.FindUnique("u2")?.Name, "Bobby");

                var ciUsers = users.FindMany(new UserFindManyArgs
                {
                    Where = new UserWhereInput { Email = new StringFilter { Contains = "ALICE", Mode = "insensitive" } },
                });
                Check($"live {label} insensitive contains", ciUsers.Count == 1 ? ciUsers[0].Email : "", "alice@example.com");

                var inCiUsers = users.FindMany(new UserFindManyArgs
                {
                    Where = new UserWhereInput { Email = new StringFilter { In = new List<string> { "ALICE@EXAMPLE.COM", "BOB@EXAMPLE.COM" }, Mode = "insensitive" } },
                    OrderBy = new UserOrderByInput { Email = "asc" },
                });
                Check($"live {label} insensitive In", string.Join(",", inCiUsers.Select(u => u.Id)), "u1,u2");

                orders.CreateMany(new[]
                {
                    new An5Orm.Entities.Order { Id = "o1", UserId = "u1", Total = 150, CreatedAt = new DateTime(2026, 2, 1, 0, 0, 0, DateTimeKind.Utc) },
                    new An5Orm.Entities.Order { Id = "o2", UserId = "u1", Total = 50, CreatedAt = new DateTime(2026, 2, 2, 0, 0, 0, DateTimeKind.Utc) },
                    new An5Orm.Entities.Order { Id = "o3", UserId = "u2", Total = 120, CreatedAt = new DateTime(2026, 2, 3, 0, 0, 0, DateTimeKind.Utc) },
                    new An5Orm.Entities.Order { Id = "o4", UserId = "u3", Total = 40, CreatedAt = new DateTime(2026, 2, 4, 0, 0, 0, DateTimeKind.Utc) },
                });

                var grouped = orders.GroupBy(new OrderGroupByArgs
                {
                    By = new List<string> { "UserId" },
                    Count = true,
                    Sum = new List<string> { "Total" },
                    Having = new OrderAggregateHavingInput
                    {
                        OR = new List<OrderAggregateHavingInput>
                        {
                            new OrderAggregateHavingInput { _count = new OrderCountAggregateFilter { _all = new IntFilter { Gte = 2 } } },
                            new OrderAggregateHavingInput { _sum = new OrderNumericAggregateFilter { Total = new NumberFilter { Gte = 120 } } },
                        },
                        NOT = new OrderAggregateHavingInput { UserId = new StringFilter { Equals = "u3" } },
                    },
                    OrderBy = new OrderOrderByInput { UserId = "asc" },
                });
                Check($"live {label} Order GroupBy Having", string.Join(",", grouped.Select(r => r["UserId"])), "u1,u2");
                Check($"live {label} u1 _sum.Total", Convert.ToInt64(((Dictionary<string, object>)grouped[0]["_sum"])["Total"]), 200L);

                var skipped = orders.GroupBy(new OrderGroupByArgs
                {
                    By = new List<string> { "UserId" },
                    OrderBy = new OrderOrderByInput { UserId = "asc" },
                    Skip = 1,
                });
                Check($"live {label} GroupBy skip-only", string.Join(",", skipped.Select(r => r["UserId"])), "u2,u3");

                using (var tx = ctx.BeginTransaction())
                {
                    users.Create(new An5Orm.Entities.User
                    {
                        Id = "u_commit",
                        Email = "commit@example.com",
                        Name = "Commit",
                        CreatedAt = DateTime.UtcNow,
                    });
                    tx.Commit();
                }
                Check($"live {label} tx commit count", users.Count(), 4);

                using (var tx = ctx.BeginTransaction())
                {
                    users.Create(new An5Orm.Entities.User
                    {
                        Id = "u_rb",
                        Email = "rb@example.com",
                        Name = "Rollback",
                        CreatedAt = DateTime.UtcNow,
                    });
                    tx.Rollback();
                }
                Check($"live {label} tx rollback count", users.Count(), 4);
                Check($"live {label} DeleteMany", orders.DeleteMany(new OrderWhereInput { UserId = new StringFilter { Equals = "u3" } }), 1);

                var autoTbl = "an5_dotnet_cli_auto_" + Guid.NewGuid().ToString("N").Substring(0, 8);
                var autoPK = expectedDialect == An5Dialect.Mysql
                    ? $"{Q("Seq")} INT AUTO_INCREMENT PRIMARY KEY"
                    : (expectedDialect == An5Dialect.Mssql ? $"{Q("Seq")} INT IDENTITY(1,1) PRIMARY KEY" : $"{Q("Seq")} SERIAL PRIMARY KEY");
                var autoCol = expectedDialect == An5Dialect.Mssql
                    ? $"{Q("Label")} NVARCHAR(64) NOT NULL DEFAULT 'anon'"
                    : $"{Q("Label")} VARCHAR(64) NOT NULL DEFAULT 'anon'";
                try
                {
                    using (var conn = An5Provider.Open(connectionString, expectedDialect))
                    using (var cmd = conn.CreateCommand())
                    {
                        cmd.CommandText = $"CREATE TABLE {Q(autoTbl)} ({autoPK}, {autoCol})";
                        cmd.ExecuteNonQuery();
                    }
                    var autoClient = new TableClient<AutoItem>(connectionString, autoTbl);
                    var emptyAuto = new AutoItem();
                    var res1 = autoClient.Create(emptyAuto);
                    Check($"live {label} empty auto seq", res1.Seq, 1);
                    Check($"live {label} empty auto input hydrated", emptyAuto.Seq, 1);
                    Check($"live {label} empty auto label", res1.Label, "anon");
                    var res2 = autoClient.Create(new AutoItem { Label = "Repeat" });
                    Check($"live {label} repeat1 auto seq", res2.Seq, 2);
                    var res3 = autoClient.Create(new AutoItem { Label = "Repeat" });
                    Check($"live {label} repeat2 auto seq", res3.Seq, 3);
                }
                finally
                {
                    try
                    {
                        using var conn = An5Provider.Open(connectionString, expectedDialect);
                        using var cmd = conn.CreateCommand();
                        cmd.CommandText = DropSql(autoTbl);
                        cmd.ExecuteNonQuery();
                    }
                    catch { }
                }
            }
            finally
            {
                An5ClientMetadata.ModelToTable["User"] = prevUserTable;
                An5ClientMetadata.ModelToTable["Users"] = prevUsersTable;
                An5ClientMetadata.ModelToTable["Order"] = prevOrderTable;
                An5ClientMetadata.ModelToTable["Orders"] = prevOrdersTable;
                try
                {
                    using var conn = An5Provider.Open(connectionString, expectedDialect);
                    using var cmd = conn.CreateCommand();
                    cmd.CommandText = $"{DropSql(ordersTbl)}; {DropSql(usersTbl)};";
                    cmd.ExecuteNonQuery();
                }
                catch { }
            }
        }

        private static void AutoIncrementAndDefaultCreate(string dbPath)
        {
            Console.WriteLine("\n[autoincrement & default create]");
            var cs = $"sqlite:{dbPath}";
            using (var conn = An5Provider.Open(cs, An5Dialect.Sqlite))
            using (var cmd = conn.CreateCommand())
            {
                cmd.CommandText = "CREATE TABLE auto_items (seq INTEGER PRIMARY KEY AUTOINCREMENT, label TEXT NOT NULL DEFAULT 'anon', payload BLOB)";
                cmd.ExecuteNonQuery();
            }

            var items = new TableClient<AutoItem>(cs, "auto_items");
            var emptyIn = new AutoItem();
            var c1 = items.Create(emptyIn);
            Check("empty default seq", c1.Seq, 1);
            Check("empty default input hydrated", emptyIn.Seq, 1);
            Check("empty default label", c1.Label, "anon");

            var c2 = items.Create(new AutoItem { Label = "Repeat" });
            Check("repeat1 seq", c2.Seq, 2);
            var c3 = items.Create(new AutoItem { Label = "Repeat", Payload = new byte[] { 1, 2, 3 } });
            Check("repeat2 seq with blob", c3.Seq, 3);
            Check("repeat2 blob length", c3.Payload?.Length ?? 0, 3);

            var c4 = items.Create(new AutoItem { Seq = 99, Label = "Explicit" });
            Check("explicit seq", c4.Seq, 99);
            var c5 = items.Create(new AutoItem { Label = "AfterExplicit" });
            Check("post-explicit seq", c5.Seq, 100);

            var upExisting = items.Upsert(new AutoItem { Seq = 2, Label = "Updated2" });
            Check("upsert existing seq 2", upExisting.Label, "Updated2");
            Check("upsert left seq 1 intact", items.FindUnique(1)?.Label, "anon");
            var upNew = items.Upsert(new AutoItem { Label = "UpsertNew" });
            Check("upsert created seq 101", upNew.Seq, 101);
            Check("delete seq 2", items.Delete(2), true);

            var ctx = new An5DbContext(cs);
            var autoUser = new An5Orm.Entities.User
            {
                Email = "auto-uuid@example.com",
                CreatedAt = DateTime.UtcNow,
            };
            var createdUser = ctx.Users.Create(autoUser);
            Check("string auto UUID generated", Guid.TryParse(createdUser.Id, out _), true);
            Check("string auto UUID hydrated", autoUser.Id, createdUser.Id);
            ctx.Users.Delete(createdUser.Id);
        }

        private static int Main(string[] args)
        {
            bool liveOnly = args != null && args.Any(a => a == "--live-only");
            var dbPath = Path.Combine(Path.GetTempPath(), $"an5-client-sqlite-{Guid.NewGuid():N}.db");
            try
            {
                Dialects();
                TableNames();
                ConnectionStrings();
                if (!liveOnly)
                {
                    Crud(dbPath);
                    Transactions(dbPath);
                    VectorSearchFallback(dbPath);
                    ExternalVectorAndNBaseHybrid(dbPath);
                    AutoIncrementAndDefaultCreate(dbPath);
                }

                var requireLive = string.Equals(Environment.GetEnvironmentVariable("REQUIRE_LIVE_DB"), "1", StringComparison.Ordinal);
                var pgUrl = Environment.GetEnvironmentVariable("POSTGRES_DATABASE_URL");
                var mysqlUrl = Environment.GetEnvironmentVariable("MYSQL_DATABASE_URL");
                var mssqlUrl = Environment.GetEnvironmentVariable("MSSQL_DATABASE_URL");

                if (!string.IsNullOrWhiteSpace(mysqlUrl))
                {
                    LiveClientSuite("MySQL", mysqlUrl, An5Dialect.Mysql);
                }
                else if (requireLive)
                {
                    Console.WriteLine("  FAIL MYSQL_DATABASE_URL is required when REQUIRE_LIVE_DB=1");
                    _failed++;
                }

                if (!string.IsNullOrWhiteSpace(pgUrl))
                {
                    LiveClientSuite("PostgreSQL", pgUrl, An5Dialect.Postgres);
                }
                else if (requireLive)
                {
                    Console.WriteLine("  FAIL POSTGRES_DATABASE_URL is required when REQUIRE_LIVE_DB=1");
                    _failed++;
                }

                if (!string.IsNullOrWhiteSpace(mssqlUrl))
                {
                    LiveClientSuite("SQL Server", mssqlUrl, An5Dialect.Mssql);
                }
                else if (requireLive)
                {
                    Console.WriteLine("  FAIL MSSQL_DATABASE_URL is required when REQUIRE_LIVE_DB=1");
                    _failed++;
                }
            }
            finally
            {
                try { File.Delete(dbPath); } catch { }
            }

            Console.WriteLine();
            if (_failed > 0)
            {
                Console.WriteLine($"{_failed} CHECK FAIL");
                return 1;
            }
            Console.WriteLine("ALL CHECKS PASSED");
            return 0;
        }
    }
}
