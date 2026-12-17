import crypto from 'node:crypto';
import fs from 'node:fs';
import os from 'node:os';
import path from 'node:path';
import { spawnSync } from 'node:child_process';
import * as toolCache from '@actions/tool-cache';

const ALLOWED_COMMANDS = new Set(['init', 'create', 'inspect', 'lint', 'release']);
const SEMVER_TAG = /^v[0-9]+\.[0-9]+\.[0-9]+(?:[-+][0-9A-Za-z.-]+)?$/;
const DEFAULT_REPO_URL = 'https://github.com/agore-dev/agore-skill';
const TOOL_NAME = 'agore-skill';

class ActionError extends Error {}

function splitArgs(input) {
  const tokens = [];
  let current = '';
  let quote = null;
  let escaping = false;
  let hasToken = false;

  for (const ch of input) {
    if (escaping) {
      current += ch;
      hasToken = true;
      escaping = false;
      continue;
    }
    if (ch === '\\' && quote !== "'") {
      escaping = true;
      hasToken = true;
      continue;
    }
    if (quote) {
      if (ch === quote) {
        quote = null;
      } else {
        current += ch;
      }
      hasToken = true;
      continue;
    }
    if (ch === '"' || ch === "'") {
      quote = ch;
      hasToken = true;
      continue;
    }
    if (/\s/.test(ch)) {
      if (hasToken) {
        tokens.push(current);
        current = '';
        hasToken = false;
      }
      continue;
    }
    current += ch;
    hasToken = true;
  }

  if (escaping) {
    current += '\\';
  }
  if (quote) {
    throw new ActionError('unterminated quote in args input');
  }
  if (hasToken) {
    tokens.push(current);
  }
  return tokens;
}

function parseCommandLine(input) {
  const tokens = splitArgs(input);
  if (tokens.length === 0) {
    throw new ActionError("agore-skill action input 'args' must not be empty");
  }
  const [command, ...args] = tokens;
  if (!ALLOWED_COMMANDS.has(command)) {
    throw new ActionError(
      `unsupported agore-skill command '${command}' (expected init, create, inspect, lint, or release)`,
    );
  }
  return { command, args };
}

function normalizeVersionInput(input) {
  const value = String(input ?? '').trim();
  if (value === 'latest') {
    return value;
  }
  const tag = value.startsWith('v') ? value : /^[0-9]/.test(value) ? `v${value}` : null;
  if (!tag || !SEMVER_TAG.test(tag)) {
    throw new ActionError(`invalid agore-skill version '${input}' (expected vX.Y.Z, X.Y.Z, or latest)`);
  }
  return tag;
}

function platformAsset(platform = process.platform, arch = process.arch) {
  const osName = { linux: 'linux', darwin: 'darwin', win32: 'windows' }[platform];
  if (!osName) {
    throw new ActionError(`unsupported operating system '${platform}'`);
  }
  const archName = { x64: 'amd64', arm64: 'arm64' }[arch];
  if (!archName) {
    throw new ActionError(`unsupported CPU architecture '${arch}'`);
  }
  const archiveExt = osName === 'windows' ? 'zip' : 'tar.gz';
  return {
    osName,
    archName,
    archiveExt,
    executableName: osName === 'windows' ? 'agore-skill.exe' : 'agore-skill',
  };
}

function assetNameFor(tag, asset) {
  const assetVersion = tag.startsWith('v') ? tag.slice(1) : tag;
  return `${TOOL_NAME}_${assetVersion}_${asset.osName}_${asset.archName}.${asset.archiveExt}`;
}

function findChecksum(checksumsText, assetName) {
  for (const line of checksumsText.split(/\r?\n/)) {
    const match = line.trim().match(/^([0-9a-fA-F]{64})\s+\*?(.+)$/);
    if (match && match[2].trim() === assetName) {
      return match[1].toLowerCase();
    }
  }
  return null;
}

function sha256File(filePath) {
  return crypto.createHash('sha256').update(fs.readFileSync(filePath)).digest('hex');
}

function readInput(env, name, fallback) {
  const upper = name.replace(/ /g, '_').toUpperCase();
  const raw = env[`INPUT_${upper}`] ?? env[`INPUT_${upper.replace(/-/g, '_')}`];
  if (raw === undefined) {
    return fallback;
  }
  return String(raw).trim();
}

function resolveWorkingDirectory(value, env, cwd) {
  const raw = value === '' ? '.' : value;
  const base = env.GITHUB_WORKSPACE || cwd;
  const resolved = path.isAbsolute(raw) ? path.normalize(raw) : path.resolve(base, raw);
  let stat;
  try {
    stat = fs.statSync(resolved);
  } catch {
    throw new ActionError(`working-directory '${raw}' does not exist`);
  }
  if (!stat.isDirectory()) {
    throw new ActionError(`working-directory '${raw}' is not a directory`);
  }
  return resolved;
}

function sleep(ms) {
  return new Promise((resolve) => setTimeout(resolve, ms));
}

async function retry(operation, label, { attempts = 3, delayMs = 1000, log = () => {} } = {}) {
  let lastError;
  for (let attempt = 1; attempt <= attempts; attempt += 1) {
    try {
      return await operation(attempt);
    } catch (error) {
      lastError = error;
      if (error && error.retryable === false) {
        throw error;
      }
      if (attempt < attempts) {
        log(`${label} failed (attempt ${attempt}/${attempts}): ${error.message || error}; retrying`);
        if (delayMs > 0) {
          await sleep(delayMs);
        }
      }
    }
  }
  throw new ActionError(`${label} failed after ${attempts} attempts: ${lastError?.message || lastError}`);
}

async function resolveVersion(input, repoUrl, { fetchImpl = fetch, log = () => {} } = {}) {
  const normalized = normalizeVersionInput(input);
  if (normalized !== 'latest') {
    return normalized;
  }
  const base = repoUrl.replace(/\/+$/, '');
  const releaseUrl = `${base}/releases/latest`;
  const response = await retry(
    async () => {
      const res = await fetchImpl(releaseUrl, {
        redirect: 'follow',
        headers: { 'User-Agent': `${TOOL_NAME}-action` },
      });
      if (!res.ok) {
        try {
          await res.body?.cancel();
        } catch {
          // Ignore body cancellation failures on error responses.
        }
        const error = new ActionError(`could not resolve the latest agore-skill release from ${repoUrl}: HTTP ${res.status}`);
        error.retryable = res.status >= 500 || res.status === 429;
        throw error;
      }
      return res;
    },
    `could not resolve the latest agore-skill release from ${repoUrl}`,
    { log },
  );
  const finalUrl = response.url || releaseUrl;
  try {
    await response.body?.cancel();
  } catch {
    // The redirect target body is not needed.
  }
  const tag = finalUrl.replace(/\/+$/, '').split('/').pop();
  if (!tag || !SEMVER_TAG.test(tag)) {
    throw new ActionError(`could not determine the latest agore-skill release tag from ${finalUrl}`);
  }
  return tag;
}

async function runAction({
  env = process.env,
  cwd = process.cwd(),
  log = (line) => console.log(line),
  setOutput = () => {},
  fetchImpl = fetch,
  spawnSyncImpl = spawnSync,
  toolCacheImpl = toolCache,
  retryDelayMs = 1000,
} = {}) {
  const argsInput = readInput(env, 'args', 'lint');
  const { command, args } = parseCommandLine(argsInput);
  const versionInput = readInput(env, 'version', 'latest');
  normalizeVersionInput(versionInput);
  const workdir = resolveWorkingDirectory(
    readInput(env, 'working-directory', '.'),
    env,
    cwd,
  );
  const repoUrl = (env.AGORE_SKILL_REPO_URL || DEFAULT_REPO_URL).replace(/\/+$/, '');
  const tag = await resolveVersion(versionInput, repoUrl, { fetchImpl, log });
  const asset = platformAsset();
  const assetName = assetNameFor(tag, asset);
  const releaseBase = `${repoUrl}/releases/download/${tag}`;

  const tmpDir = fs.mkdtempSync(path.join(os.tmpdir(), 'agore-skill-action-'));
  let installedVersion;
  try {
    const archivePath = await retry(
      () =>
        toolCacheImpl.downloadTool(
          `${releaseBase}/${assetName}`,
          path.join(tmpDir, assetName),
        ),
      `failed to download ${assetName}`,
      { delayMs: retryDelayMs, log },
    );
    const checksumsPath = await retry(
      () =>
        toolCacheImpl.downloadTool(
          `${releaseBase}/checksums.txt`,
          path.join(tmpDir, 'checksums.txt'),
        ),
      'failed to download checksums.txt',
      { delayMs: retryDelayMs, log },
    );
    const expected = findChecksum(fs.readFileSync(checksumsPath, 'utf8'), assetName);
    if (!expected) {
      throw new ActionError(`release ${tag} has no checksum entry for ${assetName}`);
    }
    const actual = sha256File(archivePath);
    if (actual !== expected) {
      throw new ActionError(
        `checksum mismatch for ${assetName} (expected ${expected}, got ${actual})`,
      );
    }

    const extractDir = path.join(tmpDir, 'extracted');
    fs.mkdirSync(extractDir, { recursive: true });
    if (asset.archiveExt === 'zip') {
      await toolCacheImpl.extractZip(archivePath, extractDir);
    } else {
      await toolCacheImpl.extractTar(archivePath, extractDir);
    }
    const binPath = path.join(extractDir, asset.executableName);
    if (!fs.existsSync(binPath)) {
      throw new ActionError(
        `release ${tag} archive ${assetName} does not contain an ${asset.executableName} binary`,
      );
    }
    if (asset.osName !== 'windows') {
      fs.chmodSync(binPath, 0o755);
    }

    const versionResult = spawnSyncImpl(binPath, ['--version'], { encoding: 'utf8' });
    if (versionResult.error) {
      throw new ActionError(`failed to run agore-skill --version: ${versionResult.error.message}`);
    }
    if (versionResult.status !== 0) {
      throw new ActionError(
        `agore-skill --version exited with code ${versionResult.status ?? 'unknown'}`,
      );
    }
    installedVersion = String(versionResult.stdout || '').trim();
    setOutput('version', installedVersion);

    const cliArgs = [command, ...args];
    log(`Running agore-skill ${cliArgs.join(' ')}`);
    const result = spawnSyncImpl(binPath, cliArgs, { cwd: workdir, stdio: 'inherit' });
    if (result.error) {
      throw new ActionError(`failed to run agore-skill: ${result.error.message}`);
    }
    if (result.status !== 0) {
      const detail = result.signal ? `signal ${result.signal}` : `code ${result.status ?? 'unknown'}`;
      throw new ActionError(`agore-skill ${command} exited with ${detail}`);
    }
  } finally {
    try {
      fs.rmSync(tmpDir, { recursive: true, force: true });
    } catch {
      // Best-effort cleanup; do not hide the command result.
    }
  }
  return installedVersion;
}

export {
  ActionError,
  splitArgs,
  parseCommandLine,
  normalizeVersionInput,
  platformAsset,
  assetNameFor,
  findChecksum,
  sha256File,
  readInput,
  resolveWorkingDirectory,
  resolveVersion,
  retry,
  runAction,
};
