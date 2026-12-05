// Disposable Laravel Rust application and queue worker for Playwright.
// Uses only Node's standard library; no Python and no shell interpolation.
import { spawn } from 'node:child_process';
import { closeSync, existsSync, mkdirSync, openSync, readFileSync, rmSync } from 'node:fs';
import { randomBytes } from 'node:crypto';
import { join, resolve } from 'node:path';
import { tmpdir } from 'node:os';

const appRoot = resolve(import.meta.dirname, '..');
const env = { ...process.env };
const state = resolve(required('STARTER_E2E_STATE'));
const port = env.STARTER_E2E_PORT ?? '8765';
const manifest = join(appRoot, 'public', 'build', 'manifest.json');
const appKey = `base64:${randomBytes(32).toString('base64')}`;

function required(name) {
    const value = env[name];
    if (!value) throw new Error(`${name} is required`);
    return value;
}

function packageName() {
    const cargo = readFileSync(join(appRoot, 'Cargo.toml'), 'utf8');
    const section = cargo.split(/^\[/m).find((block) => block.startsWith('package]'));
    if (!section) throw new Error('Cargo.toml has no package section');
    const match = section.match(/^name\s*=\s*"([^"]+)"/m);
    if (!match) throw new Error('Cargo.toml has no package name');
    return match[1];
}

function appBinary() {
    if (env.STARTER_E2E_BINARY) return resolve(env.STARTER_E2E_BINARY);
    const name = process.platform === 'win32' ? `${packageName()}.exe` : packageName();
    return resolve(env.CARGO_TARGET_DIR ?? 'target', 'debug', name);
}

function run(command, args) {
    return new Promise((resolvePromise, reject) => {
        const child = spawn(command, args, { cwd: appRoot, env });
        let output = '';
        child.stdout?.on('data', (chunk) => { output += chunk; });
        child.stderr?.on('data', (chunk) => { output += chunk; });
        child.on('error', reject);
        child.on('exit', (code, signal) => {
            if (code === 0) resolvePromise();
            else reject(new Error(`${command} ${args.join(' ')} failed (${signal ?? code})\n${output}`));
        });
    });
}

function checkEnvironment() {
    if (!existsSync(manifest)) {
        throw new Error('Frontend manifest is missing. Run npm ci and npm run build first.');
    }
    if (!existsSync(appBinary())) {
        throw new Error(`App binary missing at ${appBinary()}. Run cargo build --locked from the app first.`);
    }
    if (!env.STARTER_E2E_ADMIN_EMAIL || !env.STARTER_E2E_ADMIN_PASSWORD) {
        throw new Error('STARTER_E2E_ADMIN_EMAIL and STARTER_E2E_ADMIN_PASSWORD are required');
    }
}

async function main() {
    checkEnvironment();
    mkdirSync(state, { recursive: true });
    const databaseDir = join(tmpdir(), `laravel-rust-db-${randomBytes(8).toString('hex')}`);
    mkdirSync(databaseDir, { recursive: true });
    const databaseUrl = env.STARTER_E2E_DATABASE_URL;
    const database = databaseUrl ? 'postgres' : 'sqlite';
    if (databaseUrl && !/^postgres(ql)?:\/\//.test(databaseUrl)) {
        throw new Error('STARTER_E2E_DATABASE_URL requires a disposable PostgreSQL database');
    }
    const mailbox = join(state, 'mailbox');
    mkdirSync(mailbox, { recursive: true, mode: 0o700 });
    Object.assign(env, {
        APP_BASE_PATH: appRoot,
        APP_ENV: 'testing',
        APP_KEY: appKey,
        APP_DEBUG: 'false',
        SERVER_HOST: '127.0.0.1',
        SERVER_PORT: port,
        APP_URL: `http://127.0.0.1:${port}`,
        DB_CONNECTION: database,
        DATABASE_URL: databaseUrl ?? `sqlite://${join(databaseDir, 'database.sqlite')}?mode=rwc`,
        STARTER_REGISTRATION: 'true',
        STARTER_ADMIN_NAME: 'Browser test administrator',
        STARTER_ADMIN_EMAIL: required('STARTER_E2E_ADMIN_EMAIL'),
        STARTER_ADMIN_PASSWORD: required('STARTER_E2E_ADMIN_PASSWORD'),
        CACHE_STORE: 'database',
        SESSION_DRIVER: 'database',
        SESSION_ENCRYPT: 'true',
        SESSION_SECURE_COOKIE: 'false',
        QUEUE_CONNECTION: 'database',
        WORKFLOW_STORE: 'database',
        MAIL_MAILER: 'test-mailbox',
        STARTER_E2E_MAIL_DIR: mailbox,
        BROADCAST_CONNECTION: env.STARTER_E2E_BROADCAST ?? 'discard',
        FILESYSTEM_DISK: 'local',
        INERTIA_SSR: 'false',
        BCRYPT_ROUNDS: '4',
        LOG_CHANNEL: 'stderr',
        LOG_FORMAT: 'json',
        LOG_LEVEL: 'debug',
        OTEL_SDK_DISABLED: 'true',
    });

    const binary = appBinary();
    await run(binary, ['migrate', '--force']);
    await run(binary, ['starter:admin']);

    const children = [];
    const spawnLogged = (name, args) => {
        const fd = openSync(join(state, `${name}.log`), 'a');
        const child = spawn(binary, args, { cwd: appRoot, env, stdio: ['ignore', fd, fd] });
        closeSync(fd);
        children.push({ name, child });
    };
    spawnLogged('server', ['serve', '--host', '127.0.0.1', '--port', port]);
    spawnLogged('worker', ['queue:work', '--sleep', '1']);
    console.log(`Laravel Rust E2E server on port ${port} (${database})`);

    let stopping = false;
    const stop = (code) => {
        if (stopping) return;
        stopping = true;
        for (const { child } of children) {
            if (child.exitCode === null) child.kill('SIGTERM');
        }
        rmSync(mailbox, { recursive: true, force: true });
        for (const name of ['server.log', 'worker.log']) rmSync(join(state, name), { force: true });
        rmSync(databaseDir, { recursive: true, force: true });
        process.exit(code);
    };
    for (const { name, child } of children) {
        child.on('error', (error) => {
            console.error(`${name}: ${error.message}`);
            stop(1);
        });
        child.on('exit', (code, signal) => {
            if (!stopping) {
                console.error(`${name} terminated during the test run (${signal ?? code})`);
                stop(1);
            }
        });
    }
    process.on('SIGINT', () => stop(0));
    process.on('SIGTERM', () => stop(0));
}

main().catch((error) => {
    console.error(error.message);
    process.exit(1);
});
