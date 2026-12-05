# Pruebas

La verificación integral crea una aplicación fuera del repositorio del starter, la mueve a otra ruta, genera un recurso, inicializa su propio repositorio Git, instala las dependencias fijadas, ejecuta las verificaciones Rust y TypeScript, compila y arranca el binario para las pruebas E2E.

```sh
go test ./internal/... -count=1
go run ./cmd/legacy-check --root .
```

La matriz de aplicaciones generadas se ejecuta con los comandos `lps new`, `lps setup` y
`lps verify` documentados en `AGENTS.md`; cada combinación registra su resultado real.
Para PostgreSQL apunta `STARTER_E2E_DATABASE_URL` a una base **descartable** inicializada
antes de la ejecución. El servidor de pruebas crea registros y ejecuta migraciones reales.
Usa una base nueva para cada ejecución. Una combinación sin entorno disponible se registra
como pendiente, nunca como aprobada.

Desde una aplicación generada, con las dependencias y el binario compilados:

```sh
npm ci
npm run build
cargo build --locked
npx playwright install chromium --only-shell
npm run test:e2e
```

Playwright arranca un servidor, un worker y una base SQLite descartable por defecto. Los correos de prueba usan un buzón de prueba que recibe mensajes renderizados por Laravel Rust a través de su cola. Los escenarios dependientes del perfil se seleccionan a partir del archivo `starter.json`. Los perfiles cuyo servidor requiere PostgreSQL se comprueban en el job correspondiente de CI.

Los reportes de Playwright quedan en `playwright-report/` y las capturas de escritorio, tablet y móvil en `test-results/` de la aplicación probada. Los escenarios visuales comprueban navegación por teclado, estado claro y oscuro y desborde horizontal a cada resolución.
