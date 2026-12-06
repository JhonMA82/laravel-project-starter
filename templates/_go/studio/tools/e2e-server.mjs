// Disposable Go Studio application for Playwright. No Python or shell
// interpolation is involved: every child is spawned with argument arrays.
import { spawn } from 'node:child_process';
import { closeSync, existsSync, mkdirSync, openSync, rmSync } from 'node:fs';
import { randomBytes } from 'node:crypto';
import { join, resolve } from 'node:path';
import { tmpdir } from 'node:os';

const appRoot = resolve(import.meta.dirname, '..');
const env = { ...process.env };
const state = resolve(required('STARTER_E2E_STATE'));
const port = env.STARTER_E2E_PORT ?? '8765';
const manifest = join(appRoot, 'public', 'build', 'manifest.json');

function required(name) {
    const value = env[name];
    if (!value) throw new Error(`${name} is required`);
    return value;
}

function run(command, args, options = {}) {
    return new Promise((resolvePromise, reject) => {
        const child = spawn(command, args, { cwd: appRoot, env, ...options });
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

async function binary(stateDir) {
    if (env.STARTER_E2E_BINARY) return resolve(env.STARTER_E2E_BINARY);
    const target = join(stateDir, 'app');
    await run('go', ['build', '-o', target, '.']);
    return target;
}

function checkEnvironment() {
    if (!existsSync(manifest)) {
        throw new Error('Frontend manifest is missing. Run npm ci and npm run build first.');
    }
    if (!env.STARTER_E2E_ADMIN_EMAIL || !env.STARTER_E2E_ADMIN_PASSWORD) {
        throw new Error('STARTER_E2E_ADMIN_EMAIL and STARTER_E2E_ADMIN_PASSWORD are required');
    }
}

async function main() {
    checkEnvironment();
    mkdirSync(state, { recursive: true });
    const databaseUrl = env.STARTER_E2E_DATABASE_URL;
    if (databaseUrl && !/^(postgres(ql)?|mysql):\/\//.test(databaseUrl)) {
        throw new Error('STARTER_E2E_DATABASE_URL requires a disposable PostgreSQL or MySQL database');
    }
    const databaseDir = databaseUrl ? null : join(tmpdir(), `go-studio-db-${randomBytes(8).toString('hex')}`);
    if (databaseDir) mkdirSync(databaseDir, { recursive: true });
    const database = databaseDir ? join(databaseDir, 'database.sqlite') : null;
    env.APP_BASE_PATH = appRoot;
    env.APP_ENV = 'testing';
    env.APP_KEY = `base64:${randomBytes(32).toString('base64')}`;
    env.APP_DEBUG = 'false';
    env.APP_URL = `http://127.0.0.1:${port}`;
    env.SERVER_HOST = '127.0.0.1';
    env.SERVER_PORT = port;
    env.DATABASE_URL = databaseUrl ?? `sqlite://${database}`;
    env.STARTER_ADMIN_NAME = 'Browser test administrator';
    env.STARTER_ADMIN_EMAIL = required('STARTER_E2E_ADMIN_EMAIL');
    env.STARTER_ADMIN_PASSWORD = required('STARTER_E2E_ADMIN_PASSWORD');
    env.STARTER_REGISTRATION = 'false';
    env.CACHE_STORE = 'database';
    env.SESSION_DRIVER = 'database';
    env.SESSION_ENCRYPT = 'true';
    env.QUEUE_CONNECTION = 'database';
    env.MAIL_MAILER = 'log';
    env.INERTIA_SSR = 'false';
    env.BCRYPT_ROUNDS = '4';
    env.FILESYSTEM_DISK = 'local';
    env.LOG_LEVEL = 'info';

    const app = await binary(state);
    await run(app, ['migrate', '--force']);
    await run(app, ['starter:admin']);

    const logFd = openSync(join(state, 'server.log'), 'a');
    const server = spawn(app, ['serve', '--host', '127.0.0.1', '--port', port], {
        cwd: appRoot,
        env,
        stdio: ['ignore', logFd, logFd],
    });
    closeSync(logFd);
    const backend = databaseUrl ? (databaseUrl.startsWith('mysql') ? 'mysql' : 'postgres') : 'sqlite';
    console.log(`Go Studio E2E server on ${port} (${backend})`);

    let stopping = false;
    const stop = (code) => {
        if (stopping) return;
        stopping = true;
        if (server.exitCode === null) server.kill('SIGTERM');
        if (databaseDir) rmSync(databaseDir, { recursive: true, force: true });
        process.exit(code);
    };
    server.on('error', (error) => {
        console.error(error.message);
        stop(1);
    });
    server.on('exit', (code, signal) => {
        if (!stopping) {
            console.error(`Application terminated during the test run (${signal ?? code})`);
            stop(1);
        }
    });
    process.on('SIGINT', () => stop(0));
    process.on('SIGTERM', () => stop(0));
}

main().catch((error) => {
    console.error(error.message);
    process.exit(1);
});
