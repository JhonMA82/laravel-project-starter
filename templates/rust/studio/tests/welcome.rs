use laravel::testing::prelude::*;

#[laravel::test]
async fn the_home_page_redirects_to_the_dashboard(app: Application) {
    app.get("/").await.assert_status(302);
}
