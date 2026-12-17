#!/usr/bin/env bash
# Composite GitHub Action entry point: install a released agore-skill binary
# and run the requested command in the consumer workspace.
set -euo pipefail

repo_url="${AGORE_SKILL_REPO_URL:-https://github.com/agore-dev/agore-skill}"
version="${AGORE_SKILL_VERSION:-latest}"
args="${AGORE_SKILL_ARGS:-lint}"
workdir="${AGORE_SKILL_WORKDIR:-.}"

fail() {
  printf '::error::%s\n' "$*" >&2
  exit 1
}

# Validate inputs before touching the network.
if [[ -z "${args//[[:space:]]/}" ]]; then
  fail "agore-skill action input 'args' must not be empty"
fi
read -r -a cli_args <<< "$args"
command_name="${cli_args[0]}"
case "$command_name" in
  init | create | inspect | lint | release) ;;
  *) fail "unsupported agore-skill command '$command_name' (expected init, create, inspect, lint, or release)" ;;
esac

case "$workdir" in
  /* | [A-Za-z]:*) ;;
  *) workdir="${GITHUB_WORKSPACE:-$PWD}/$workdir" ;;
esac
if [[ ! -d "$workdir" ]]; then
  fail "working-directory '$workdir' does not exist"
fi

resolve_version() {
  local input="$1" tag
  case "$input" in
    latest)
      local effective
      effective="$(curl --retry 3 --retry-delay 2 -fsSL -o /dev/null -w '%{url_effective}' "$repo_url/releases/latest")" ||
        fail "could not resolve the latest agore-skill release from $repo_url"
      effective="${effective%/}"
      tag="${effective##*/}"
      ;;
    v*)
      tag="$input"
      ;;
    [0-9]*)
      tag="v$input"
      ;;
    *)
      fail "invalid agore-skill version '$input' (expected vX.Y.Z, X.Y.Z, or latest)"
      ;;
  esac
  if [[ ! "$tag" =~ ^v[0-9]+\.[0-9]+\.[0-9]+([-+][0-9A-Za-z.-]+)?$ ]]; then
    fail "invalid agore-skill version '$input' (expected vX.Y.Z, X.Y.Z, or latest)"
  fi
  printf '%s\n' "$tag"
}

case "$(uname -s)" in
  Linux)
    os_name="linux"
    archive_ext="tar.gz"
    ;;
  Darwin)
    os_name="darwin"
    archive_ext="tar.gz"
    ;;
  MINGW* | MSYS* | CYGWIN*)
    os_name="windows"
    archive_ext="zip"
    ;;
  *)
    fail "unsupported operating system '$(uname -s)'"
    ;;
esac

case "$(uname -m)" in
  x86_64 | amd64)
    arch="amd64"
    ;;
  arm64 | aarch64)
    arch="arm64"
    ;;
  *)
    fail "unsupported CPU architecture '$(uname -m)'"
    ;;
esac

tag="$(resolve_version "$version")"
asset_version="${tag#v}"
asset_name="agore-skill_${asset_version}_${os_name}_${arch}.${archive_ext}"
release_base="$repo_url/releases/download/$tag"

tmp_dir="$(mktemp -d "${RUNNER_TEMP:-${TMPDIR:-/tmp}}/agore-skill-action.XXXXXX")"
trap 'rm -rf "$tmp_dir"' EXIT

download() {
  local url="$1" dest="$2"
  curl --retry 3 --retry-delay 2 -fsSL -o "$dest" "$url" || fail "failed to download $url"
}

download "$release_base/$asset_name" "$tmp_dir/$asset_name"
download "$release_base/checksums.txt" "$tmp_dir/checksums.txt"

expected_checksum="$(awk -v name="$asset_name" '$2 == name { print $1 }' "$tmp_dir/checksums.txt")"
if [[ -z "$expected_checksum" ]]; then
  fail "release $tag has no checksum entry for $asset_name"
fi
if command -v sha256sum >/dev/null 2>&1; then
  actual_checksum="$(sha256sum "$tmp_dir/$asset_name" | awk '{ print $1 }')"
else
  actual_checksum="$(shasum -a 256 "$tmp_dir/$asset_name" | awk '{ print $1 }')"
fi
if [[ "$actual_checksum" != "$expected_checksum" ]]; then
  fail "checksum mismatch for $asset_name (expected $expected_checksum, got $actual_checksum)"
fi

extract_dir="$tmp_dir/extracted"
mkdir -p "$extract_dir"
case "$archive_ext" in
  tar.gz)
    tar -xzf "$tmp_dir/$asset_name" -C "$extract_dir"
    ;;
  zip)
    if command -v unzip >/dev/null 2>&1; then
      unzip -q "$tmp_dir/$asset_name" -d "$extract_dir"
    elif command -v powershell.exe >/dev/null 2>&1; then
      powershell.exe -NoProfile -Command \
        "Expand-Archive -LiteralPath '$tmp_dir/$asset_name' -DestinationPath '$extract_dir' -Force"
    else
      fail "unzip or powershell.exe is required to extract $asset_name"
    fi
    ;;
esac

bin_path="$extract_dir/agore-skill"
if [[ ! -f "$bin_path" && -f "$extract_dir/agore-skill.exe" ]]; then
  bin_path="$extract_dir/agore-skill.exe"
fi
if [[ ! -f "$bin_path" ]]; then
  fail "release $tag archive $asset_name does not contain an agore-skill binary"
fi
chmod +x "$bin_path"

installed_version="$("$bin_path" --version)"
if [[ -n "${GITHUB_OUTPUT:-}" ]]; then
  printf 'version=%s\n' "$installed_version" >> "$GITHUB_OUTPUT"
fi

cd "$workdir"
printf 'Running agore-skill %s\n' "${cli_args[*]}"
"$bin_path" "${cli_args[@]}"
