use an5_adapters::{CountArgs, Dialect, FindManyArgs};
use an5_client::client::An5Client;
use an5_client::filters::{IntFilter, NumberFilter, SortOrder, StringFilter};
use an5_client::models::{
    OrderAggregateArgs, OrderAggregateHavingInput, OrderCountAggregateFilter, OrderGroupByArgs,
    OrderNumericAggregateFilter, OrderOrderByInput, UserCreateInput, UserFindFirstArgs,
    UserFindManyArgs, UserFindUniqueArgs, UserUpdateArgs, UserUpdateInput, UserUpsertArgs,
    UserWhereInput,
};
use serde_json::json;
use std::sync::Once;
use std::time::{SystemTime, UNIX_EPOCH};

static DRIVER: Once = Once::new();
static CLIENT_TEST_GUARD: tokio::sync::Mutex<()> = tokio::sync::Mutex::const_new(());

fn ensure_drivers() {
    DRIVER.call_once(|| {
        sqlx::any::install_default_drivers();
    });
}

fn live_db_url(env_key: &str) -> Option<String> {
    let url = std::env::var(env_key).unwrap_or_default();
    let trimmed = url.trim().to_string();
    if trimmed.is_empty() {
        if std::env::var("REQUIRE_LIVE_DB").as_deref() == Ok("1") {
            panic!("REQUIRE_LIVE_DB=1 requires {env_key} to be set");
        }
        return None;
    }
    Some(trimmed)
}

async fn run_live_client_suite(expected_dialect: Dialect, db_url: &str, label: &str) {
    ensure_drivers();
    let _guard = CLIENT_TEST_GUARD.lock().await;

    let nanos = SystemTime::now()
        .duration_since(UNIX_EPOCH)
        .map(|d| d.as_nanos())
        .unwrap_or(0);
    let suffix = format!("{}_{}", std::process::id(), nanos % 1_000_000_000);
    let users_tbl = format!("an5_rc_users_{suffix}");
    let orders_tbl = format!("an5_rc_orders_{suffix}");
    let view_tbl = format!("an5_rc_high_orders_{suffix}");

    let client = An5Client::connect(db_url)
        .await
        .unwrap_or_else(|e| panic!("connect An5Client to {label}: {e}"))
        .with_table("User", &users_tbl)
        .with_table("Order", &orders_tbl);
    assert_eq!(client.adapter().dialect(), expected_dialect);
    client
        .adapter()
        .add_table_override("HighOrderView", &view_tbl);

    let q = |ident: &str| expected_dialect.quote_identifier(ident);
    let ddl = if expected_dialect == Dialect::Mysql {
        vec![
            format!("CREATE TABLE {} ({} VARCHAR(191) PRIMARY KEY, {} VARCHAR(191) UNIQUE NOT NULL, {} VARCHAR(191), {} VARCHAR(64))", q(&users_tbl), q("id"), q("email"), q("name"), q("created_at")),
            format!("CREATE TABLE {} ({} VARCHAR(191) PRIMARY KEY, {} VARCHAR(191) NOT NULL, {} INT NOT NULL, {} VARCHAR(64))", q(&orders_tbl), q("id"), q("user_id"), q("total"), q("created_at")),
            format!("CREATE VIEW {} AS SELECT {}, {}, {} FROM {} WHERE {} >= 100", q(&view_tbl), q("id"), q("user_id"), q("total"), q(&orders_tbl), q("total")),
        ]
    } else {
        vec![
            format!("CREATE TABLE {} ({} TEXT PRIMARY KEY, {} TEXT UNIQUE NOT NULL, {} TEXT, {} TEXT)", q(&users_tbl), q("id"), q("email"), q("name"), q("created_at")),
            format!("CREATE TABLE {} ({} TEXT PRIMARY KEY, {} TEXT NOT NULL, {} INTEGER NOT NULL, {} TEXT)", q(&orders_tbl), q("id"), q("user_id"), q("total"), q("created_at")),
            format!("CREATE VIEW {} AS SELECT {}, {}, {} FROM {} WHERE {} >= 100", q(&view_tbl), q("id"), q("user_id"), q("total"), q(&orders_tbl), q("total")),
        ]
    };
    for stmt in ddl {
        client
            .adapter()
            .execute_raw(&stmt, &[])
            .await
            .expect("create live client schema object");
    }

    // Non-tx create + find_many + mode="insensitive"
    let user = client
        .user()
        .create(&UserCreateInput {
            email: "LiveRust@Example.com".into(),
            name: Some("Live Rust".into()),
            created_at: None,
        })
        .await
        .expect("create user");
    let uid = user.id.clone().expect("generated id");

    let by_ci = client
        .user()
        .find_many(&UserFindManyArgs {
            where_: Some(UserWhereInput {
                email: Some(StringFilter {
                    contains: Some("LIVERUST@".into()),
                    mode: Some("insensitive".into()),
                    ..Default::default()
                }),
                ..Default::default()
            }),
            ..Default::default()
        })
        .await
        .expect("find_many insensitive");
    assert_eq!(by_ci.len(), 1);
    assert_eq!(by_ci[0].id.as_deref(), Some(uid.as_str()));

    // create_many + update_many + upsert + skip-only pagination
    let inserted = client
        .user()
        .create_many(&[
            UserCreateInput {
                email: "batch1@example.com".into(),
                name: Some("Batch1".into()),
                created_at: None,
            },
            UserCreateInput {
                email: "batch2@example.com".into(),
                name: Some("Batch2".into()),
                created_at: None,
            },
        ])
        .await
        .expect("create_many users");
    assert_eq!(inserted, 2);

    let updated = client
        .user()
        .update_many(&UserUpdateArgs {
            where_: Some(UserWhereInput {
                email: Some(StringFilter {
                    starts_with: Some("batch".into()),
                    ..Default::default()
                }),
                ..Default::default()
            }),
            data: UserUpdateInput {
                name: Some("Batch Updated".into()),
                ..Default::default()
            },
        })
        .await
        .expect("update_many users");
    assert_eq!(updated, 2);

    let upserted = client
        .user()
        .upsert(&UserUpsertArgs {
            where_: Some(UserWhereInput {
                email: Some(StringFilter {
                    equals: Some("batch1@example.com".into()),
                    ..Default::default()
                }),
                ..Default::default()
            }),
            create: UserCreateInput {
                email: "batch1@example.com".into(),
                name: Some("Ignored".into()),
                created_at: None,
            },
            update: UserUpdateInput {
                name: Some("Upserted Batch1".into()),
                ..Default::default()
            },
        })
        .await
        .expect("upsert user");
    assert_eq!(upserted.name.as_deref(), Some("Upserted Batch1"));

    let skipped = client
        .user()
        .find_many(&UserFindManyArgs {
            skip: 1,
            ..Default::default()
        })
        .await
        .expect("skip-only find_many");
    assert_eq!(skipped.len(), 2);

    let first_match = client
        .user()
        .find_first(&UserFindFirstArgs {
            where_: Some(UserWhereInput {
                email: Some(StringFilter {
                    equals: Some("batch1@example.com".into()),
                    ..Default::default()
                }),
                ..Default::default()
            }),
            select: Some(vec!["id".into(), "email".into(), "name".into()]),
            ..Default::default()
        })
        .await
        .expect("find_first")
        .expect("user exists");
    assert_eq!(first_match.name.as_deref(), Some("Upserted Batch1"));

    let unique_match = client
        .user()
        .find_unique(&UserFindUniqueArgs {
            where_: Some(UserWhereInput {
                id: Some(StringFilter {
                    equals: Some(uid.clone()),
                    ..Default::default()
                }),
                ..Default::default()
            }),
            ..Default::default()
        })
        .await
        .expect("find_unique")
        .expect("unique user exists");
    assert_eq!(unique_match.email, "LiveRust@Example.com");

    // Orders aggregate (avg) + group_by + having + view reads
    client
        .adapter()
        .execute_raw(
            &format!(
                "INSERT INTO {} ({}, {}, {}, {}) VALUES ('o1', 'u1', 60, '2026-01-01'), ('o2', 'u1', 90, NULL), ('o3', 'u2', 40, '2026-01-02'), ('o4', 'u3', 200, '2026-01-03')",
                q(&orders_tbl),
                q("id"),
                q("user_id"),
                q("total"),
                q("created_at")
            ),
            &[],
        )
        .await
        .expect("seed orders");

    let agg = client
        .order()
        .aggregate(&OrderAggregateArgs {
            sum: Some(vec!["total".into()]),
            avg: Some(vec!["total".into()]),
            min: Some(vec!["total".into()]),
            max: Some(vec!["total".into()]),
            ..Default::default()
        })
        .await
        .expect("aggregate orders");
    assert_eq!(agg["_count"].as_i64(), Some(4));
    assert_eq!(agg["_sum_total"].as_i64(), Some(390));
    assert!((agg["_avg_total"].as_f64().unwrap() - 97.5).abs() < 1e-6);

    let grouped = client
        .order()
        .group_by(&OrderGroupByArgs {
            by: vec!["user_id".into()],
            having: Some(OrderAggregateHavingInput {
                or: Some(vec![
                    OrderAggregateHavingInput {
                        count: Some(OrderCountAggregateFilter {
                            all: Some(IntFilter {
                                gte: Some(2),
                                ..Default::default()
                            }),
                            ..Default::default()
                        }),
                        sum: Some(OrderNumericAggregateFilter {
                            total: Some(NumberFilter {
                                gte: Some(150.0),
                                ..Default::default()
                            }),
                            ..Default::default()
                        }),
                        ..Default::default()
                    },
                    OrderAggregateHavingInput {
                        user_id: Some(StringFilter {
                            equals: Some("u3".into()),
                            ..Default::default()
                        }),
                        ..Default::default()
                    },
                ]),
                ..Default::default()
            }),
            order_by: Some(OrderOrderByInput {
                user_id: Some(SortOrder::Asc),
                ..Default::default()
            }),
            count: Some(json!({ "_all": true, "created_at": true })),
            sum: Some(vec!["total".into()]),
            avg: Some(vec!["total".into()]),
            ..Default::default()
        })
        .await
        .expect("group_by having");
    assert_eq!(grouped.len(), 2);
    assert_eq!(grouped[0]["user_id"].as_str(), Some("u1"));
    assert_eq!(grouped[0]["_count"].as_i64(), Some(2));
    assert_eq!(grouped[0]["_count_created_at"].as_i64(), Some(1));
    assert_eq!(grouped[0]["sum_total"].as_i64(), Some(150));
    assert!((grouped[0]["avg_total"].as_f64().unwrap() - 75.0).abs() < 1e-6);

    assert_eq!(
        client
            .adapter()
            .view("HighOrderView")
            .count(&CountArgs::default())
            .await
            .expect("view count"),
        1
    );
    let view_rows = client
        .adapter()
        .view("HighOrderView")
        .find_many(&FindManyArgs::default())
        .await
        .expect("view find_many");
    assert_eq!(view_rows[0]["id"].as_str(), Some("o4"));

    // Transaction rollback + commit via generated client adapter
    let rb_sql = format!(
        "INSERT INTO {} ({}, {}, {}) VALUES ('u-rb', 'rb@example.com', 'Rollback')",
        q(&users_tbl),
        q("id"),
        q("email"),
        q("name")
    );
    let rb: Result<(), Box<dyn std::error::Error + Send + Sync>> = client
        .adapter()
        .transaction(move |conn| {
            let sql = rb_sql.clone();
            Box::pin(async move {
                sqlx::query(&sql).execute(&mut *conn).await?;
                Err("intentional rollback".into())
            })
        })
        .await;
    assert!(rb.is_err());

    let ok_sql = format!(
        "INSERT INTO {} ({}, {}, {}) VALUES ('u-ok', 'tx@example.com', 'Committed')",
        q(&users_tbl),
        q("id"),
        q("email"),
        q("name")
    );
    client
        .adapter()
        .transaction(move |conn| {
            let sql = ok_sql.clone();
            Box::pin(async move {
                sqlx::query(&sql).execute(&mut *conn).await?;
                Ok(())
            })
        })
        .await
        .expect("transaction commit");

    assert_eq!(
        client
            .user()
            .find_many(&UserFindManyArgs {
                where_: Some(UserWhereInput {
                    email: Some(StringFilter {
                        in_list: vec!["rb@example.com".into(), "tx@example.com".into()],
                        ..Default::default()
                    }),
                    ..Default::default()
                }),
                ..Default::default()
            })
            .await
            .expect("verify tx results")
            .len(),
        1
    );

    assert!(client.user().delete(&UserFindUniqueArgs::default()).await.is_err());
    let deleted_tx = client
        .user()
        .delete(&UserFindUniqueArgs {
            where_: Some(UserWhereInput {
                email: Some(StringFilter {
                    equals: Some("tx@example.com".into()),
                    ..Default::default()
                }),
                ..Default::default()
            }),
            select: Some(vec!["id".into(), "email".into()]),
            ..Default::default()
        })
        .await
        .expect("delete tx user")
        .expect("tx user existed");
    assert_eq!(deleted_tx.email, "tx@example.com");
    assert!(deleted_tx.name.is_none());

    let _ = client
        .adapter()
        .execute_raw(&format!("DROP VIEW IF EXISTS {}", q(&view_tbl)), &[])
        .await;
    let _ = client
        .adapter()
        .execute_raw(&format!("DROP TABLE IF EXISTS {}", q(&orders_tbl)), &[])
        .await;
    let _ = client
        .adapter()
        .execute_raw(&format!("DROP TABLE IF EXISTS {}", q(&users_tbl)), &[])
        .await;
    let _ = client.adapter().disconnect().await;
    eprintln!("live_client(rust): live {label} generated client checks passed");
}

#[tokio::test]
async fn live_postgres_generated_client() {
    let Some(pg_url) = live_db_url("POSTGRES_DATABASE_URL") else {
        eprintln!("live_client(rust): skipping PostgreSQL (POSTGRES_DATABASE_URL not set)");
        return;
    };
    run_live_client_suite(Dialect::Postgres, &pg_url, "PostgreSQL").await;
}

#[tokio::test]
async fn live_mysql_generated_client() {
    let Some(mysql_url) = live_db_url("MYSQL_DATABASE_URL") else {
        eprintln!("live_client(rust): skipping MySQL (MYSQL_DATABASE_URL not set)");
        return;
    };
    run_live_client_suite(Dialect::Mysql, &mysql_url, "MySQL").await;
}
