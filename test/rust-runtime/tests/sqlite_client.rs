use an5_client::client::An5Client;
use an5_client::filters::{BoolFilter, DateTimeFilter, Dialect, IntFilter, NumberFilter, SortOrder, StringFilter};
use an5_client::models::{
    OrderAggregateArgs, OrderAggregateHavingInput, OrderCountAggregateFilter, OrderGroupByArgs,
    OrderNumericAggregateFilter, OrderOrderByInput, UserCreateInput, UserFindFirstArgs,
    UserFindManyArgs, UserFindUniqueArgs, UserHybridVectorSearchArgs, UserUpdateArgs,
    UserUpdateInput, UserUpsertArgs, UserVectorSearchArgs, UserWhereInput,
};
use an5_adapters::{
    CountArgs, DeleteManyArgs, FindManyArgs, IndexVectorsArgs, VectorProviderError,
    VectorProviderKind, VectorRecord, VectorResult, VectorSearchHit, VectorSearchOptions,
    VectorStoreProvider,
};
use serde_json::{json, Value};
use std::sync::{Arc, Mutex};

#[tokio::test]
async fn generated_client_sqlite_crud() {
    let _ = sqlx::any::install_drivers(&[sqlx::sqlite::any::DRIVER]);
    let path = std::env::temp_dir().join(format!("an5-generated-rust-{}.sqlite",std::process::id()));
    let _ = std::fs::remove_file(&path);
    let client = An5Client::connect(&format!("sqlite:file:{}?mode=rwc",path.display())).await.unwrap();
    client.adapter().execute_raw("CREATE TABLE users (id TEXT PRIMARY KEY, email TEXT UNIQUE NOT NULL, name TEXT, created_at TEXT)",&[]).await.unwrap();
    let user = client.user().create(&UserCreateInput { email: "runtime@example.com".into(),name:Some("Runtime".into()),created_at:None }).await.unwrap();
    assert!(user.id.is_some());
    let found = client.user().find_many(&UserFindManyArgs::default()).await.unwrap();
    assert_eq!(found.len(),1);
    assert_eq!(found[0].email,user.email);
    let by_in = client.user().find_many(&UserFindManyArgs {
        where_: Some(UserWhereInput {
            email: Some(StringFilter {
                in_list: vec!["runtime@example.com".into()],
                ..Default::default()
            }),
            ..Default::default()
        }),
        ..Default::default()
    }).await.unwrap();
    assert_eq!(by_in.len(), 1);
    let by_ci = client.user().find_many(&UserFindManyArgs {
        where_: Some(UserWhereInput {
            name: Some(StringFilter {
                contains: Some("RUNTI".into()),
                mode: Some("insensitive".into()),
                ..Default::default()
            }),
            ..Default::default()
        }),
        ..Default::default()
    }).await.unwrap();
    assert_eq!(by_ci.len(), 1);
    assert!(client.user().find_many(&UserFindManyArgs {
        where_: Some(UserWhereInput {
            name: Some(StringFilter {
                equals: Some("Runtime".into()),
                mode: Some("bogus".into()),
                ..Default::default()
            }),
            ..Default::default()
        }),
        ..Default::default()
    }).await.is_err());

    client.adapter().execute_raw(
        "CREATE TABLE orders (id TEXT PRIMARY KEY, user_id TEXT NOT NULL, total INTEGER NOT NULL, created_at TEXT)",
        &[],
    ).await.unwrap();
    client.adapter().execute_raw(
        "INSERT INTO orders (id, user_id, total, created_at) VALUES ('o1', 'u1', 60, '2026-01-01'), ('o2', 'u1', 90, NULL), ('o3', 'u2', 40, '2026-01-02'), ('o4', 'u3', 200, '2026-01-03')",
        &[],
    ).await.unwrap();
    let grouped = client.order().group_by(&OrderGroupByArgs {
        by: vec!["user_id".into()],
        having: Some(OrderAggregateHavingInput {
            or: Some(vec![
                OrderAggregateHavingInput {
                    count: Some(OrderCountAggregateFilter {
                        all: Some(IntFilter { gte: Some(2), ..Default::default() }),
                        ..Default::default()
                    }),
                    sum: Some(OrderNumericAggregateFilter {
                        total: Some(NumberFilter { gte: Some(150.0), ..Default::default() }),
                        ..Default::default()
                    }),
                    ..Default::default()
                },
                OrderAggregateHavingInput {
                    user_id: Some(StringFilter { equals: Some("u3".into()), ..Default::default() }),
                    ..Default::default()
                },
            ]),
            ..Default::default()
        }),
        order_by: Some(OrderOrderByInput { user_id: Some(SortOrder::Asc), ..Default::default() }),
        count: Some(json!({ "_all": true, "created_at": true })),
        sum: Some(vec!["total".into()]),
        ..Default::default()
    }).await.unwrap();
    assert_eq!(grouped.len(), 2);
    assert_eq!(grouped[0]["user_id"].as_str(), Some("u1"));
    assert_eq!(grouped[0]["_count"].as_i64(), Some(2));
    assert_eq!(grouped[0]["_count_created_at"].as_i64(), Some(1));
    assert_eq!(grouped[0]["sum_total"].as_i64(), Some(150));
    assert_eq!(grouped[1]["user_id"].as_str(), Some("u3"));

    let paged = client.order().group_by(&OrderGroupByArgs {
        by: vec!["user_id".into()],
        order_by: Some(OrderOrderByInput { user_id: Some(SortOrder::Asc), ..Default::default() }),
        skip: 1,
        ..Default::default()
    }).await.unwrap();
    assert_eq!(paged.len(), 2);
    assert_eq!(paged[0]["user_id"].as_str(), Some("u2"));

    assert!(client.order().group_by(&OrderGroupByArgs {
        by: vec!["user_id".into()],
        having: Some(OrderAggregateHavingInput {
            total: Some(IntFilter { gt: Some(10), ..Default::default() }),
            ..Default::default()
        }),
        ..Default::default()
    }).await.is_err());

    let agg = client.order().aggregate(&OrderAggregateArgs {
        sum: Some(vec!["total".into()]),
        avg: Some(vec!["total".into()]),
        min: Some(vec!["total".into()]),
        max: Some(vec!["total".into()]),
        ..Default::default()
    }).await.unwrap();
    assert_eq!(agg["_count"].as_i64(), Some(4));
    assert_eq!(agg["_sum_total"].as_i64(), Some(390));
    assert_eq!(agg["_min_total"].as_i64(), Some(40));
    assert_eq!(agg["_max_total"].as_i64(), Some(200));

    let inserted_many = client.user().create_many(&[
        UserCreateInput { email: "batch1@example.com".into(), name: Some("Batch1".into()), created_at: None },
        UserCreateInput { email: "batch2@example.com".into(), name: Some("Batch2".into()), created_at: None },
    ]).await.unwrap();
    assert_eq!(inserted_many, 2);

    let updated_many = client.user().update_many(&UserUpdateArgs {
        where_: Some(UserWhereInput {
            email: Some(StringFilter { starts_with: Some("batch".into()), ..Default::default() }),
            ..Default::default()
        }),
        data: UserUpdateInput { name: Some("Batch Updated".into()), ..Default::default() },
    }).await.unwrap();
    assert_eq!(updated_many, 2);

    let upserted = client.user().upsert(&UserUpsertArgs {
        where_: Some(UserWhereInput {
            email: Some(StringFilter { equals: Some("batch1@example.com".into()), ..Default::default() }),
            ..Default::default()
        }),
        create: UserCreateInput { email: "batch1@example.com".into(), name: Some("Ignored".into()), created_at: None },
        update: UserUpdateInput { name: Some("Upserted Batch1".into()), ..Default::default() },
    }).await.unwrap();
    assert_eq!(upserted.name.as_deref(), Some("Upserted Batch1"));

    let first_selected = client.user().find_first(&UserFindFirstArgs {
        where_: Some(UserWhereInput {
            email: Some(StringFilter { equals: Some("batch1@example.com".into()), ..Default::default() }),
            ..Default::default()
        }),
        select: Some(vec!["id".into(), "email".into(), "name".into(), "created_at".into()]),
        ..Default::default()
    }).await.unwrap().unwrap();
    assert_eq!(first_selected.name.as_deref(), Some("Upserted Batch1"));
    assert!(first_selected.count.is_none());

    let unique_selected = client.user().find_unique(&UserFindUniqueArgs {
        where_: Some(UserWhereInput {
            id: Some(StringFilter { equals: user.id.clone(), ..Default::default() }),
            ..Default::default()
        }),
        select: Some(vec!["id".into(), "email".into(), "name".into(), "created_at".into()]),
        ..Default::default()
    }).await.unwrap().unwrap();
    assert_eq!(unique_selected.email, user.email);
    assert!(unique_selected.count.is_none());

    // Verify generated entity struct deserializes `_count` into `count` and omits it when absent
    let hydrated_user: an5_client::models::User = serde_json::from_value(json!({
        "id": "u-count",
        "email": "count@example.com",
        "name": "Counted",
        "_count": { "orders": 3 }
    })).unwrap();
    assert_eq!(
        hydrated_user.count.as_ref().and_then(|m| m.get("orders")).copied(),
        Some(3)
    );

    // Verify BoolFilter.not and DateTimeFilter.in_list/not_in serialize as expected
    let bool_json = serde_json::to_value(&BoolFilter { not: Some(false), ..Default::default() }).unwrap();
    assert_eq!(bool_json, json!({ "not": false }));
    let dt_filter: DateTimeFilter = serde_json::from_value(json!({
        "in": ["2026-01-01T00:00:00Z"],
        "notIn": ["2026-01-02T00:00:00Z"]
    })).unwrap();
    assert_eq!(dt_filter.in_list.len(), 1);
    assert_eq!(dt_filter.not_in.len(), 1);
    let dt_json = serde_json::to_value(&dt_filter).unwrap();
    assert!(dt_json.get("in").and_then(|v| v.as_array()).is_some());
    assert!(dt_json.get("notIn").and_then(|v| v.as_array()).is_some());

    // Verify delete() empty-filter rejection, Option<User> projection return,
    // create_with_projections(), upsert_with_projections(), and create_many_skip_duplicates()
    assert!(client.user().delete(&UserFindUniqueArgs::default()).await.is_err());
    assert!(client.user().delete(&UserFindUniqueArgs {
        where_: Some(UserWhereInput {
            email: Some(StringFilter { equals: Some("missing-rust@example.com".into()), ..Default::default() }),
            ..Default::default()
        }),
        ..Default::default()
    }).await.unwrap().is_none());

    let proj_created = client.user().create_with_projections(
        &UserCreateInput {
            email: "proj-rust@example.com".into(),
            name: Some("Hidden Name".into()),
            created_at: None,
        },
        None,
        Some(&["id".into(), "email".into()]),
    ).await.unwrap();
    assert_eq!(proj_created.email, "proj-rust@example.com");
    assert!(proj_created.name.is_none());

    let upserted_proj_ins = client.user().upsert_with_projections(
        &UserUpsertArgs {
            where_: Some(UserWhereInput {
                email: Some(StringFilter { equals: Some("upsert-proj@example.com".into()), ..Default::default() }),
                ..Default::default()
            }),
            create: UserCreateInput {
                email: "upsert-proj@example.com".into(),
                name: Some("Created Name".into()),
                created_at: None,
            },
            update: UserUpdateInput {
                name: Some("Noop".into()),
                ..Default::default()
            },
        },
        None,
        Some(&["id".into(), "email".into()]),
    ).await.unwrap();
    assert_eq!(upserted_proj_ins.email, "upsert-proj@example.com");
    assert!(upserted_proj_ins.name.is_none());

    let upserted_proj_upd = client.user().upsert_with_projections(
        &UserUpsertArgs {
            where_: Some(UserWhereInput {
                email: Some(StringFilter { equals: Some("upsert-proj@example.com".into()), ..Default::default() }),
                ..Default::default()
            }),
            create: UserCreateInput {
                email: "upsert-proj@example.com".into(),
                name: Some("Noop".into()),
                created_at: None,
            },
            update: UserUpdateInput {
                name: Some("Updated Visible".into()),
                ..Default::default()
            },
        },
        None,
        Some(&["id".into(), "email".into(), "name".into()]),
    ).await.unwrap();
    assert_eq!(upserted_proj_upd.name.as_deref(), Some("Updated Visible"));

    let skip_dup_count = client.user().create_many_skip_duplicates(&[
        UserCreateInput { email: "upsert-proj@example.com".into(), name: Some("Dup".into()), created_at: None },
        UserCreateInput { email: "fresh-rust@example.com".into(), name: Some("Fresh".into()), created_at: None },
    ]).await.unwrap();
    assert_eq!(skip_dup_count, 1);

    for target_email in ["proj-rust@example.com", "upsert-proj@example.com", "fresh-rust@example.com"] {
        let deleted = client.user().delete(&UserFindUniqueArgs {
            where_: Some(UserWhereInput {
                email: Some(StringFilter { equals: Some(target_email.into()), ..Default::default() }),
                ..Default::default()
            }),
            select: Some(vec!["id".into(), "email".into()]),
            ..Default::default()
        }).await.unwrap().expect("deleted user");
        assert_eq!(deleted.email, target_email);
        assert!(deleted.name.is_none());
    }

    let deleted_batches = client.user().delete_many(&UserFindUniqueArgs {
        where_: Some(UserWhereInput {
            email: Some(StringFilter { starts_with: Some("batch".into()), ..Default::default() }),
            ..Default::default()
        }),
        ..Default::default()
    }).await.unwrap();
    assert_eq!(deleted_batches, 2);

    assert!(client.table("User").find_many(&FindManyArgs {
        r#where: Some(json!({ "email": { "badOp": "x" } })),
        ..Default::default()
    }).await.is_err());
    assert_eq!(client.table("User").count(&CountArgs::default()).await.unwrap(),1);
    let empty = client.table("User").find_many(&FindManyArgs {r#where:Some(json!({"OR":[]})),..Default::default()}).await.unwrap();
    assert!(empty.is_empty());
    assert_eq!(client.table("User").delete_many(&DeleteManyArgs::default()).await.unwrap(),1);
    assert_eq!(client.table("User").count(&CountArgs::default()).await.unwrap(),0);
    let _ = client.adapter().disconnect().await;
    std::fs::remove_file(path).unwrap();

    // Generated Dialect::detect parity across SQLite/PostgreSQL/MySQL/MSSQL ADO and URI forms
    assert_eq!(Dialect::detect("Data Source=:memory:"), Dialect::Sqlite);
    assert_eq!(Dialect::detect("Data Source=./app.sqlite3;Cache=Shared"), Dialect::Sqlite);
    assert_eq!(Dialect::detect("app.db?mode=ro"), Dialect::Sqlite);
    assert_eq!(Dialect::detect("Data Source=sqlhost,1433;Initial Catalog=app"), Dialect::Mssql);
    assert_eq!(Dialect::detect("sqlserver://host;database=app;port=5432"), Dialect::Mssql);
    assert_eq!(Dialect::detect("Server=my.internal;Database=app;AllowPublicKeyRetrieval=True"), Dialect::Mysql);
    assert_eq!(Dialect::detect("Host=pg.internal;Database=app;SSL Mode=Require"), Dialect::Postgres);
}

#[derive(Default)]
struct RecordedClientVectorState {
    upserts: Vec<(Option<String>, usize)>,
    searches: Vec<(Option<String>, Option<String>)>,
}

struct MockClientVectorStore {
    hits: Vec<VectorSearchHit>,
    state: Mutex<RecordedClientVectorState>,
}

impl MockClientVectorStore {
    fn new(hits: Vec<VectorSearchHit>) -> Self {
        Self {
            hits,
            state: Mutex::new(RecordedClientVectorState::default()),
        }
    }
}

impl VectorStoreProvider for MockClientVectorStore {
    fn provider(&self) -> VectorProviderKind {
        VectorProviderKind::Qdrant
    }

    fn endpoint(&self) -> &str {
        "http://mock-qdrant.local:6333"
    }

    fn health(&self) -> VectorResult<Value> {
        Ok(json!({ "ok": true, "provider": "qdrant", "endpoint": self.endpoint() }))
    }

    fn upsert(&self, vectors: &[VectorRecord], collection: Option<&str>) -> VectorResult<usize> {
        let mut st = self.state.lock().unwrap();
        st.upserts.push((collection.map(str::to_string), vectors.len()));
        Ok(vectors.len())
    }

    fn search(&self, _vector: &[f64], opts: &VectorSearchOptions) -> VectorResult<Vec<VectorSearchHit>> {
        let mut st = self.state.lock().unwrap();
        st.searches.push((opts.collection.clone(), opts.namespace.clone()));
        if st.searches.len() > 999 {
            return Err(VectorProviderError {
                provider: "qdrant".into(),
                status: Some(500),
                message: "unreachable".into(),
            });
        }
        Ok(self.hits.clone())
    }

    fn delete(&self, ids: &[String], _collection: Option<&str>) -> VectorResult<usize> {
        Ok(ids.len())
    }
}

#[tokio::test]
async fn generated_client_external_vector_store_routing() {
    let _ = sqlx::any::install_drivers(&[sqlx::sqlite::any::DRIVER]);
    let vec_only = An5Client::connect_vector("qdrant://localhost:6333/docs").unwrap();
    assert!(vec_only.is_vector_store_only());
    assert!(vec_only.user().find_many(&UserFindManyArgs::default()).await.is_err());

    let mock_only = Arc::new(MockClientVectorStore::new(vec![]));
    let wrapped_only = An5Client::from_vector_store(mock_only.clone(), "qdrant://localhost:6333/docs");
    assert!(wrapped_only.is_vector_store_only());
    let vh = wrapped_only.vector_health().await.unwrap();
    assert_eq!(vh["ok"].as_bool(), Some(true));

    let path = std::env::temp_dir().join(format!("an5-gen-rust-vec-{}.sqlite", std::process::id()));
    let _ = std::fs::remove_file(&path);
    let sidecar = An5Client::connect(&format!("sqlite:file:{}?mode=rwc", path.display())).await.unwrap();
    assert!(!sidecar.is_vector_store_only());
    sidecar.adapter().execute_raw(
        "CREATE TABLE users (id TEXT PRIMARY KEY, email TEXT UNIQUE NOT NULL, name TEXT, created_at TEXT, embedding TEXT)",
        &[],
    ).await.unwrap();
    sidecar.adapter().execute_raw(
        "INSERT INTO users (id, email, name, embedding) VALUES ('u1', 'v1@example.com', 'First', '[1,0,0]'), ('u2', 'v2@example.com', 'Second', '[0,1,0]')",
        &[],
    ).await.unwrap();

    let mut meta_u2 = serde_json::Map::new();
    meta_u2.insert("an5Id".into(), json!("u2"));
    let mut meta_u1 = serde_json::Map::new();
    meta_u1.insert("an5Id".into(), json!("u1"));
    let store = Arc::new(MockClientVectorStore::new(vec![
        VectorSearchHit { id: "User:u2".into(), distance: 0.05, metadata: Some(meta_u2), vector: None },
        VectorSearchHit { id: "User:u1".into(), distance: 0.25, metadata: Some(meta_u1), vector: None },
    ]));
    let sidecar = sidecar.with_vector_store(store.clone());
    assert_eq!(sidecar.vector_health().await.unwrap()["provider"].as_str(), Some("qdrant"));

    let indexed = sidecar.user().index_vectors(&IndexVectorsArgs {
        vector_field: "embedding".into(),
        collection: Some("custom_users".into()),
        namespace: Some("ns_rust".into()),
        ..Default::default()
    }).await.unwrap();
    assert_eq!(indexed, 2);

    let hits = sidecar.user().vector_search(&UserVectorSearchArgs {
        vector: vec![0.0, 1.0, 0.0],
        take: Some(2),
        vector_field: "embedding".into(),
        distance_metric: "cosine".into(),
        collection: Some("custom_users".into()),
        namespace: Some("ns_rust".into()),
        ..Default::default()
    }).await.unwrap();
    assert_eq!(hits.len(), 2);
    assert_eq!(hits[0].0.id.as_deref(), Some("u2"));
    assert_eq!(hits[1].0.id.as_deref(), Some("u1"));

    let state = store.state.lock().unwrap();
    assert_eq!(state.upserts[0].0.as_deref(), Some("custom_users"));
    assert_eq!(state.searches[0].0.as_deref(), Some("custom_users"));
    assert_eq!(state.searches[0].1.as_deref(), Some("ns_rust"));
    drop(state);

    struct HybridClientTransport {
        calls: Mutex<Vec<(String, String, Option<Value>)>>,
    }
    impl an5_adapters::VectorTransport for HybridClientTransport {
        fn request_json(
            &self,
            method: &str,
            url: &str,
            _headers: &[(String, String)],
            body: Option<&Value>,
            _timeout_ms: u64,
        ) -> VectorResult<Value> {
            self.calls
                .lock()
                .unwrap()
                .push((method.to_string(), url.to_string(), body.cloned()));
            if url.ends_with("/api/collections") {
                return Ok(json!({ "collections": [{ "name": "docs_gen" }, { "name": "kb_gen" }] }));
            }
            if url.ends_with("/api/collections/docs_gen/vectors") {
                let count = body
                    .and_then(|b| b.get("vectors"))
                    .and_then(Value::as_array)
                    .map(Vec::len)
                    .unwrap_or(0);
                return Ok(json!({ "added": count }));
            }
            if url.ends_with("/api/collections/docs_gen/search/text") {
                return Ok(json!({ "results": [{ "id": 1, "distance": 0.08, "metadata": { "an5Id": "u1", "an5Model": "User" } }] }));
            }
            if url.ends_with("/api/collections/docs_gen/search/hybrid") {
                return Ok(json!({
                    "results": [
                        { "id": 2, "distance": 0.01, "metadata": { "an5Id": "u2", "an5Model": "User" } },
                        { "id": 1, "distance": 0.06, "metadata": { "an5Id": "u1", "an5Model": "User" } }
                    ]
                }));
            }
            Err(VectorProviderError {
                provider: "nbase".into(),
                status: Some(404),
                message: format!("unexpected {method} {url}"),
            })
        }
    }

    let transport = Arc::new(HybridClientTransport { calls: Mutex::new(Vec::new()) });
    let nbase_client = an5_adapters::HttpVectorClient::from_connection_string_with_transport(
        "nbase://localhost:1307?collection=docs_gen",
        transport.clone(),
    ).unwrap();
    let hybrid_client = sidecar.with_vector_store(Arc::new(nbase_client));
    let hyb_indexed = hybrid_client.user().index_vectors_with_text(&IndexVectorsArgs {
        vector_field: "embedding".into(),
        collection: Some("docs_gen".into()),
        ..Default::default()
    }, Some("name")).await.unwrap();
    assert_eq!(hyb_indexed, 2);

    let txt_hits = hybrid_client.user().vector_search_hybrid(&UserHybridVectorSearchArgs {
        text: Some("First".into()),
        take: Some(2),
        collection: Some("docs_gen".into()),
        rerank: Some(true),
        include_text: Some(true),
        ..Default::default()
    }).await.unwrap();
    assert_eq!(txt_hits.len(), 1);
    assert_eq!(txt_hits[0].0.id.as_deref(), Some("u1"));

    let hyb_hits = hybrid_client.user().vector_search_hybrid(&UserHybridVectorSearchArgs {
        vector: vec![0.0, 1.0, 0.0],
        text: Some("Second".into()),
        take: Some(2),
        collection: Some("docs_gen".into()),
        alpha: Some(0.7),
        rrf_k: Some(60),
        rerank: Some(true),
        include_text: Some(true),
        ..Default::default()
    }).await.unwrap();
    assert_eq!(hyb_hits.len(), 2);
    assert_eq!(hyb_hits[0].0.id.as_deref(), Some("u2"));
    {
        let calls = transport.calls.lock().unwrap();
        assert_eq!(calls[0].2.as_ref().unwrap()["vectors"][0]["text"].as_str(), Some("First"));
        assert_eq!(calls[2].2.as_ref().unwrap()["alpha"].as_f64(), Some(0.7));
    }
    assert_eq!(hybrid_client.list_vector_collections().await.unwrap(), vec!["docs_gen", "kb_gen"]);

    let _ = hybrid_client.adapter().disconnect().await;
    let _ = std::fs::remove_file(path);
}

#[tokio::test]
async fn generated_rust_client_sql_parity() {
    let _ = sqlx::any::install_drivers(&[sqlx::sqlite::any::DRIVER]);
    let path = std::env::temp_dir().join(format!("an5-generated-rust-parity-{}.sqlite", std::process::id()));
    let _ = std::fs::remove_file(&path);
    let client = An5Client::connect(&format!("sqlite:file:{}?mode=rwc", path.display())).await.unwrap();
    client.adapter().execute_raw(
        "CREATE TABLE users (id TEXT PRIMARY KEY, email TEXT UNIQUE NOT NULL, name TEXT, created_at TEXT)",
        &[],
    ).await.unwrap();
    client.adapter().execute_raw(
        "CREATE TABLE orders (id TEXT PRIMARY KEY, user_id TEXT NOT NULL, total INTEGER NOT NULL, created_at TEXT)",
        &[],
    ).await.unwrap();

    client.user().create(&UserCreateInput { email: "alice@example.com".into(), name: Some("Alice".into()), created_at: None }).await.unwrap();
    client.user().create(&UserCreateInput { email: "bob@example.com".into(), name: Some("Bob".into()), created_at: None }).await.unwrap();
    client.user().create(&UserCreateInput { email: "carol@example.com".into(), name: None, created_at: None }).await.unwrap();
    client.user().create(&UserCreateInput { email: "esc@example.com".into(), name: Some("100%_!x literal".into()), created_at: None }).await.unwrap();

    let users_tbl = client.adapter().table("User");
    let in_with_null = users_tbl.find_many(&FindManyArgs {
        r#where: Some(json!({ "name": { "in": ["alice", Value::Null], "mode": "insensitive" } })),
        ..Default::default()
    }).await.unwrap();
    assert_eq!(in_with_null.len(), 2);

    let not_in_with_null = users_tbl.find_many(&FindManyArgs {
        r#where: Some(json!({ "name": { "notIn": ["alice", Value::Null], "mode": "insensitive" } })),
        ..Default::default()
    }).await.unwrap();
    assert_eq!(not_in_with_null.len(), 2);

    let only_null_in = users_tbl.find_many(&FindManyArgs {
        r#where: Some(json!({ "name": { "in": [Value::Null] } })),
        ..Default::default()
    }).await.unwrap();
    assert_eq!(only_null_in.len(), 1);

    let like_escaped = client.user().find_many(&UserFindManyArgs {
        where_: Some(UserWhereInput {
            name: Some(StringFilter {
                contains: Some("100%_!x".into()),
                ..Default::default()
            }),
            ..Default::default()
        }),
        ..Default::default()
    }).await.unwrap();
    assert_eq!(like_escaped.len(), 1);
    assert_eq!(like_escaped[0].email, "esc@example.com");

    let nulls_last = users_tbl.find_many(&FindManyArgs {
        order_by: Some(json!({ "name": { "sort": "desc", "nulls": "last" } })),
        ..Default::default()
    }).await.unwrap();
    assert!(nulls_last.last().unwrap().get("name").map(|v| v.is_null()).unwrap_or(true));

    let nulls_first = users_tbl.find_many(&FindManyArgs {
        order_by: Some(json!({ "name": { "sort": "asc", "nulls": "first" } })),
        ..Default::default()
    }).await.unwrap();
    assert!(nulls_first.first().unwrap().get("name").map(|v| v.is_null()).unwrap_or(true));

    let take_zero_find = client.user().find_many(&UserFindManyArgs {
        skip: 1,
        take: Some(0),
        ..Default::default()
    }).await.unwrap();
    assert!(take_zero_find.is_empty());

    let take_zero_group = client.order().group_by(&OrderGroupByArgs {
        by: vec!["userId".into()],
        skip: 1,
        take: Some(0),
        ..Default::default()
    }).await.unwrap();
    assert!(take_zero_group.is_empty());

    let _ = client.adapter().disconnect().await;
    let _ = std::fs::remove_file(path);
}
