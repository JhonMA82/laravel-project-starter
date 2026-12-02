---
name: testing
description: Verify an app or generated module with Rust and Playwright.
---

# testing

Use cargo test --locked and npm run check. Build the frontend and Rust binary, install Playwright Chromium and run npm run test:e2e. E2E uses real migrations, queue and scoped routes. Tests capture rendered mail through a testing-only transport.
