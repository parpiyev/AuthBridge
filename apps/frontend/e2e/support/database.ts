import { execFile } from 'node:child_process';
import { fileURLToPath } from 'node:url';
import { promisify } from 'node:util';

const COMPOSE_FILE = fileURLToPath(
  new URL('../../../../docker/docker-compose.yml', import.meta.url),
);

const run = promisify(execFile);

// Only for moving time: what a person sees is checked on the screen.
async function execute(sql: string, email: string) {
  await run('docker', [
    ...['compose', '-f', COMPOSE_FILE, 'exec', '-T', 'postgres'],
    ...['psql', '-q', '-v', 'ON_ERROR_STOP=1', '-U', 'authbridge', '-d', 'authbridge_e2e'],
    ...['-c', sql.replaceAll(':email', `'${email}'`)],
  ]);
}

export function makeSignInOld(email: string) {
  return execute(
    `UPDATE sessions SET authenticated_at = now() - interval '11 minutes'
     WHERE user_id IN (SELECT id FROM users WHERE lower(email) = lower(:email))`,
    email,
  );
}

export function expirePendingLink(email: string) {
  return execute(
    `UPDATE pending_links SET expires_at = now() - interval '1 second'
     WHERE user_id IN (SELECT id FROM users WHERE lower(email) = lower(:email))`,
    email,
  );
}
