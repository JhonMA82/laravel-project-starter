use laravel::testing::prelude::*;

#[laravel::test]
async fn the_health_endpoint_requires_its_token(app: Application) {
    app.get("/health").await.assert_status(403);
    app.get("/health")
        .header("X-Secret-Token", "test-health-token")
        .await
        .assert_ok()
        .assert_json(json!({ "healthy": true }));
}
