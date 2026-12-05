# Testing

```sh
cargo fmt --check
cargo clippy --locked --all-targets -- -D warnings
cargo test --locked
npm run check
npm run types:check
npm run build
npm run test:e2e
```

`npm run test:e2e` arranca `tools/e2e-server.mjs` (Node ESM): compila o reutiliza
el binario, migra una base SQLite descartable, crea el administrador con claves
aleatorias, sirve la aplicación y el worker, y limpia todo al terminar. Para
PostgreSQL, define `STARTER_E2E_DATABASE_URL` con una base descartable.

Los generadores se prueban con `--dry-run` y luego con una generación real en una
copia de la aplicación, seguida de `cargo test --locked`.
