import { describe, it } from 'node:test';
import assert from 'node:assert/strict';
import crypto from 'node:crypto';
import fs from 'node:fs';
import http from 'node:http';
import os from 'node:os';
import path from 'node:path';
import zlib from 'node:zlib';
import { execFile } from 'node:child_process';
import { promisify } from 'node:util';
import { fileURLToPath } from 'node:url';

const execFileAsync = promisify(execFile);

import {
  ActionError,
  assetNameFor,
  findChecksum,
  normalizeVersionInput,
  parseCommandLine,
  platformAsset,
  readInput,
  resolveVersion,
  resolveWorkingDirectory,
  retry,
  runAction,
  splitArgs,
} from '../src/action.js';

const here = path.dirname(fileURLToPath(import.meta.url));
const actionRoot = path.resolve(here, '..');
const repoRoot = path.resolve(actionRoot, '..');

function tarHeader(name, size, mode) {
  const header = Buffer.alloc(512);
  header.write(name, 0, 100, 'utf8');
  header.write(`${mode.toString(8).padStart(7, '0')}\0`, 100, 8, 'ascii');
  header.write('0000000\0', 108, 8, 'ascii');
  header.write('0000000\0', 116, 8, 'ascii');
  header.write(`${size.toString(8).padStart(11, '0')}\0`, 124, 12, 'ascii');
  header.write('00000000000\0', 136, 12, 'ascii');
  header.fill(0x20, 148, 156);
  header.write('0', 156, 1, 'ascii');
  header.write('ustar\0', 257, 6, 'ascii');
  header.write('00', 263, 2, 'ascii');
  let sum = 0;
  for (const byte of header) {
    sum += byte;
  }
  header.write(`${sum.toString(8).padStart(6, '0')}\0 `, 148, 8, 'ascii');
  return header;
}

function createTarGz(files) {
  const chunks = [];
  for (const [name, file] of Object.entries(files)) {
    const content = Buffer.from(file.content);
    chunks.push(tarHeader(name, content.length, file.mode ?? 0o644));
    chunks.push(content);
    const remainder = content.length % 512;
    if (remainder !== 0) {
      chunks.push(Buffer.alloc(512 - remainder));
    }
  }
  chunks.push(Buffer.alloc(1024));
  return zlib.gzipSync(Buffer.concat(chunks));
}

function assetNameForCurrentPlatform(tag) {
  return assetNameFor(tag, platformAsset());
}

function startReleaseServer({ archive, assetName, checksum, latestTag = 'v1.2.3' }) {
  const server = http.createServer((req, res) => {
    const requestUrl = new URL(req.url, 'http://127.0.0.1');
    if (requestUrl.pathname === '/releases/latest') {
      res.writeHead(302, { Location: `/releases/tag/${latestTag}` });
      res.end();
      return;
    }
    if (requestUrl.pathname === `/releases/tag/${latestTag}`) {
      res.writeHead(200, { 'Content-Type': 'text/html' });
      res.end('<html>release</html>');
      return;
    }
    if (requestUrl.pathname === `/releases/download/${latestTag}/checksums.txt`) {
      res.writeHead(200, { 'Content-Type': 'text/plain' });
      res.end(`${checksum}  ${assetName}\n`);
      return;
    }
    if (requestUrl.pathname === `/releases/download/${latestTag}/${assetName}`) {
      res.writeHead(200, { 'Content-Type': 'application/octet-stream' });
      res.end(archive);
      return;
    }
    res.writeHead(404, { 'Content-Type': 'text/plain' });
    res.end('not found');
  });
  return new Promise((resolve) => {
    server.listen(0, '127.0.0.1', () => {
      const address = server.address();
      resolve({
        server,
        url: `http://127.0.0.1:${address.port}`,
      });
    });
  });
}

function fakeRelease() {
  const fakeBinary = `#!/usr/bin/env bash
if [ "\${1:-}" = "--version" ]; then
  printf 'agore-skill version 1.2.3\\n'
  exit 0
fi
if [ "\${1:-}" = "release" ]; then
  printf 'release failed intentionally\\n' >&2
  exit 9
fi
printf 'cwd=%s\\n' "$PWD" > marker.txt
printf 'args=%s\\n' "$*" >> marker.txt
`;
  const archive = createTarGz({
    'agore-skill': { content: fakeBinary, mode: 0o755 },
  });
  const assetName = assetNameForCurrentPlatform('v1.2.3');
  const checksum = crypto.createHash('sha256').update(archive).digest('hex');
  return { archive, assetName, checksum };
}

describe('action metadata', () => {
  it('declares a node24 JavaScript action with the bundled entry point', () => {
    const metadata = fs.readFileSync(path.join(repoRoot, 'action.yml'), 'utf8');
    assert.match(metadata, /using:\s*['"]?node24['"]?/);
    assert.match(metadata, /main:\s*['"]?action\/dist\/index\.cjs['"]?/);
    assert.match(metadata, /default:\s*lint/);
    assert.match(metadata, /default:\s*latest/);
    assert.ok(fs.existsSync(path.join(actionRoot, 'dist', 'index.cjs')));
  });
});

describe('splitArgs and parseCommandLine', () => {
  it('splits plain arguments', () => {
    assert.deepEqual(splitArgs('lint --strict --changed'), ['lint', '--strict', '--changed']);
  });

  it('preserves quoted and escaped arguments', () => {
    assert.deepEqual(splitArgs(`lint "skills/demo skill" '--description=a b' --strict`), [
      'lint',
      'skills/demo skill',
      '--description=a b',
      '--strict',
    ]);
    assert.deepEqual(splitArgs('create demo --description=a\\ b'), [
      'create',
      'demo',
      '--description=a b',
    ]);
  });

  it('rejects unterminated quotes', () => {
    assert.throws(() => splitArgs('lint "unterminated'), /unterminated quote/);
  });

  it('parses every allowed command and rejects unknown or empty commands', () => {
    for (const command of ['init', 'create', 'inspect', 'lint', 'release']) {
      assert.deepEqual(parseCommandLine(`${command} --verbose`), {
        command,
        args: ['--verbose'],
      });
    }
    assert.throws(() => parseCommandLine('   '), /must not be empty/);
    assert.throws(() => parseCommandLine('frobnicate'), /unsupported agore-skill command/);
    assert.throws(() => parseCommandLine('lint; rm -rf /'), /unsupported/);
  });
});

describe('version and platform helpers', () => {
  it('normalizes accepted version spellings and rejects invalid ones', () => {
    assert.equal(normalizeVersionInput('latest'), 'latest');
    assert.equal(normalizeVersionInput('v0.3.0'), 'v0.3.0');
    assert.equal(normalizeVersionInput('0.3.0'), 'v0.3.0');
    assert.equal(normalizeVersionInput('v0.4.0-rc.1'), 'v0.4.0-rc.1');
    assert.equal(normalizeVersionInput('  v1.2.3  '), 'v1.2.3');
    for (const invalid of ['', 'main', '1.2', 'v1.2.3/evil']) {
      assert.throws(() => normalizeVersionInput(invalid), /invalid agore-skill version/);
    }
  });

  it('maps supported runner platforms to release assets', () => {
    assert.deepEqual(platformAsset('linux', 'x64'), {
      osName: 'linux',
      archName: 'amd64',
      archiveExt: 'tar.gz',
      executableName: 'agore-skill',
    });
    assert.deepEqual(platformAsset('darwin', 'arm64'), {
      osName: 'darwin',
      archName: 'arm64',
      archiveExt: 'tar.gz',
      executableName: 'agore-skill',
    });
    assert.deepEqual(platformAsset('win32', 'x64'), {
      osName: 'windows',
      archName: 'amd64',
      archiveExt: 'zip',
      executableName: 'agore-skill.exe',
    });
    assert.equal(
      assetNameFor('v1.2.3', platformAsset('linux', 'x64')),
      'agore-skill_1.2.3_linux_amd64.tar.gz',
    );
    assert.throws(() => platformAsset('freebsd', 'x64'), /unsupported operating system/);
    assert.throws(() => platformAsset('linux', 'ia32'), /unsupported CPU architecture/);
  });

  it('parses checksum files and finds the matching asset', () => {
    const name = 'agore-skill_1.2.3_linux_amd64.tar.gz';
    const digest = 'A'.repeat(64);
    const text = [
      `${'b'.repeat(64)}  agore-skill_1.2.3_darwin_arm64.tar.gz`,
      `${digest}  ${name}`,
      '',
    ].join('\r\n');
    assert.equal(findChecksum(text, name), digest.toLowerCase());
    assert.equal(findChecksum(`${digest} *${name}\n`, name), digest.toLowerCase());
    assert.equal(findChecksum(text, 'missing'), null);
    assert.equal(findChecksum('not-a-checksum  file', name), null);
  });

  it('reads inputs from the expected environment variable spellings', () => {
    assert.equal(readInput({ 'INPUT_WORKING-DIRECTORY': 'sub' }, 'working-directory', '.'), 'sub');
    assert.equal(readInput({ INPUT_WORKING_DIRECTORY: 'sub' }, 'working-directory', '.'), 'sub');
    assert.equal(readInput({}, 'args', 'lint'), 'lint');
    assert.equal(readInput({ INPUT_ARGS: '' }, 'args', 'lint'), '');
  });

  it('resolves working directories against GITHUB_WORKSPACE', () => {
    const base = fs.mkdtempSync(path.join(os.tmpdir(), 'agore-workdir-'));
    fs.mkdirSync(path.join(base, 'skills'));
    try {
      assert.equal(
        resolveWorkingDirectory('skills', { GITHUB_WORKSPACE: base }, '/unused'),
        path.join(base, 'skills'),
      );
      assert.equal(resolveWorkingDirectory('', { GITHUB_WORKSPACE: base }, '/unused'), base);
      assert.throws(
        () => resolveWorkingDirectory('missing', { GITHUB_WORKSPACE: base }, '/unused'),
        /does not exist/,
      );
    } finally {
      fs.rmSync(base, { recursive: true, force: true });
    }
  });
});

describe('resolveVersion and retry', () => {
  it('resolves latest through the release redirect', async () => {
    const { server, url } = await startReleaseServer({
      archive: Buffer.alloc(0),
      assetName: 'unused',
      checksum: '0'.repeat(64),
    });
    try {
      assert.equal(await resolveVersion('latest', url), 'v1.2.3');
      assert.equal(await resolveVersion('0.3.0', url), 'v0.3.0');
    } finally {
      server.close();
    }
  });

  it('does not retry non-retryable errors and retries transient failures', async () => {
    let calls = 0;
    await assert.rejects(
      retry(
        async () => {
          calls += 1;
          throw new ActionError('permanent');
        },
        'operation',
        { attempts: 3, delayMs: 0 },
      ),
      /operation failed after 3 attempts: permanent/,
    );
    assert.equal(calls, 3);

    calls = 0;
    const result = await retry(
      async () => {
        calls += 1;
        if (calls === 1) {
          throw new Error('transient');
        }
        return 'ok';
      },
      'operation',
      { attempts: 3, delayMs: 0 },
    );
    assert.equal(result, 'ok');
    assert.equal(calls, 2);

    await assert.rejects(
      retry(
        async () => {
          const error = new ActionError('not found');
          error.retryable = false;
          throw error;
        },
        'operation',
        { attempts: 3, delayMs: 0 },
      ),
      /not found/,
    );
  });
});

describe('runAction', () => {
  const skipIntegration = process.platform === 'win32';

  it('installs the latest release and runs default lint in the workspace', { skip: skipIntegration }, async () => {
    const { archive, assetName, checksum } = fakeRelease();
    const { server, url } = await startReleaseServer({ archive, assetName, checksum });
    const workdir = fs.mkdtempSync(path.join(os.tmpdir(), 'agore-action-'));
    try {
      const outputs = {};
      const logs = [];
      const version = await runAction({
        env: {
          AGORE_SKILL_REPO_URL: url,
          'INPUT_WORKING-DIRECTORY': workdir,
        },
        log: (line) => logs.push(line),
        setOutput: (name, value) => {
          outputs[name] = value;
        },
        retryDelayMs: 0,
      });
      assert.equal(version, 'agore-skill version 1.2.3');
      assert.equal(outputs.version, version);
      assert.ok(logs.includes('Running agore-skill lint'));
      assert.equal(
        fs.readFileSync(path.join(workdir, 'marker.txt'), 'utf8'),
        `cwd=${workdir}\nargs=lint\n`,
      );
    } finally {
      server.close();
      fs.rmSync(workdir, { recursive: true, force: true });
    }
  });

  it('supports pinned versions and quoted CLI arguments', { skip: skipIntegration }, async () => {
    const { archive, assetName, checksum } = fakeRelease();
    const { server, url } = await startReleaseServer({ archive, assetName, checksum });
    const workdir = fs.mkdtempSync(path.join(os.tmpdir(), 'agore-action-'));
    try {
      const logs = [];
      await runAction({
        env: {
          AGORE_SKILL_REPO_URL: url,
          INPUT_VERSION: '1.2.3',
          INPUT_ARGS: `inspect "skills/demo skill" --strict`,
          INPUT_WORKING_DIRECTORY: workdir,
        },
        log: (line) => logs.push(line),
        retryDelayMs: 0,
      });
      assert.ok(logs.includes('Running agore-skill inspect skills/demo skill --strict'));
      assert.match(
        fs.readFileSync(path.join(workdir, 'marker.txt'), 'utf8'),
        /args=inspect skills\/demo skill --strict/,
      );
    } finally {
      server.close();
      fs.rmSync(workdir, { recursive: true, force: true });
    }
  });

  it('validates inputs before network access', async () => {
    const env = {
      AGORE_SKILL_REPO_URL: 'http://127.0.0.1:1',
      INPUT_WORKING_DIRECTORY: os.tmpdir(),
    };
    await assert.rejects(runAction({ env: { ...env, INPUT_ARGS: 'frobnicate' } }), /unsupported/);
    await assert.rejects(runAction({ env: { ...env, INPUT_ARGS: '   ' } }), /must not be empty/);
    await assert.rejects(runAction({ env: { ...env, INPUT_VERSION: 'main' } }), /invalid/);
    await assert.rejects(
      runAction({ env: { ...env, INPUT_WORKING_DIRECTORY: path.join(os.tmpdir(), 'missing-dir') } }),
      /does not exist/,
    );
  });

  it('rejects checksum mismatches', { skip: skipIntegration }, async () => {
    const { archive, assetName } = fakeRelease();
    const { server, url } = await startReleaseServer({
      archive,
      assetName,
      checksum: '0'.repeat(64),
    });
    try {
      await assert.rejects(
        runAction({
          env: {
            AGORE_SKILL_REPO_URL: url,
            INPUT_VERSION: 'v1.2.3',
            INPUT_WORKING_DIRECTORY: os.tmpdir(),
          },
          retryDelayMs: 0,
        }),
        /checksum mismatch/,
      );
    } finally {
      server.close();
    }
  });

  it('propagates command exit codes', { skip: skipIntegration }, async () => {
    const { archive, assetName, checksum } = fakeRelease();
    const { server, url } = await startReleaseServer({ archive, assetName, checksum });
    const workdir = fs.mkdtempSync(path.join(os.tmpdir(), 'agore-action-'));
    try {
      await assert.rejects(
        runAction({
          env: {
            AGORE_SKILL_REPO_URL: url,
            INPUT_VERSION: 'v1.2.3',
            INPUT_ARGS: 'release',
            INPUT_WORKING_DIRECTORY: workdir,
          },
          log: () => {},
          retryDelayMs: 0,
        }),
        /exited with code 9/,
      );
    } finally {
      server.close();
      fs.rmSync(workdir, { recursive: true, force: true });
    }
  });
});

describe('bundled entry point', () => {
  it('writes the version output and exits non-zero on failure', { skip: process.platform === 'win32' }, async () => {
    const { archive, assetName, checksum } = fakeRelease();
    const { server, url } = await startReleaseServer({ archive, assetName, checksum });
    const workdir = fs.mkdtempSync(path.join(os.tmpdir(), 'agore-entry-'));
    const outputFile = path.join(workdir, 'github-output');
    fs.writeFileSync(outputFile, '');
    const entry = path.join(actionRoot, 'dist', 'index.cjs');
    const baseEnv = {
      ...process.env,
      AGORE_SKILL_REPO_URL: url,
      INPUT_VERSION: 'v1.2.3',
      INPUT_WORKING_DIRECTORY: workdir,
      GITHUB_OUTPUT: outputFile,
    };
    try {
      const ok = await execFileAsync(process.execPath, [entry], {
        env: { ...baseEnv, INPUT_ARGS: 'lint' },
        encoding: 'utf8',
      });
      const output = fs.readFileSync(outputFile, 'utf8');
      assert.match(output, /^version<</);
      assert.match(output, /agore-skill version 1\.2\.3/);
      assert.match(fs.readFileSync(path.join(workdir, 'marker.txt'), 'utf8'), /args=lint/);

      let failed;
      try {
        await execFileAsync(process.execPath, [entry], {
          env: { ...baseEnv, INPUT_ARGS: 'not-a-command' },
          encoding: 'utf8',
        });
        assert.fail('expected the action to fail for an invalid command');
      } catch (error) {
        failed = error;
      }
      assert.notEqual(failed.code, 0);
      assert.match(`${ok.stdout}\n${ok.stderr}`, /Running agore-skill lint/);
      assert.match(`${failed.stdout}\n${failed.stderr}`, /::error::unsupported agore-skill command/);
    } finally {
      server.close();
      fs.rmSync(workdir, { recursive: true, force: true });
    }
  });
});
