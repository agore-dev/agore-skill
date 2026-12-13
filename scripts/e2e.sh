#!/bin/sh
# End-to-end happy path for the agore-skill lifecycle.
#
# Everything runs inside a temp directory: the binary, the generated project,
# the release archives and the dist/ output. The repository is only read from.
set -eu

root=$(cd -- "$(dirname -- "$0")/.." && pwd)
tmp=$(mktemp -d "${TMPDIR:-/tmp}/agore-skill-e2e.XXXXXX")
trap 'rm -rf "$tmp"' EXIT

bin="$tmp/bin/agore-skill"
work="$tmp/work"

echo "e2e: building binary into $tmp/bin"
go build -trimpath -o "$bin" ./cmd/agore-skill

mkdir -p "$work"

hash_file() {
  if command -v sha256sum >/dev/null 2>&1; then
    sha256sum "$1" | awk '{print $1}'
  else
    shasum -a 256 "$1" | awk '{print $1}'
  fi
}

verify_checksums() {
  dir=$1
  file=$2
  if command -v sha256sum >/dev/null 2>&1; then
    (cd "$dir" && sha256sum -c "$file")
  else
    (cd "$dir" && shasum -a 256 -c "$file")
  fi
}

list_zip() {
  if command -v unzip >/dev/null 2>&1; then
    unzip -Z1 "$1"
  else
    python3 -c 'import sys, zipfile; print("\n".join(zipfile.ZipFile(sys.argv[1]).namelist()))' "$1"
  fi
}

echo "e2e: help"
"$bin" --help >/dev/null

echo "e2e: version"
version_output=$("$bin" --version)
case "$version_output" in
  *dev*) ;;
  *)
    echo "e2e: expected a source build to report the dev version, got: $version_output" >&2
    exit 1
    ;;
esac

cd "$work"

echo "e2e: init"
"$bin" init --yes
test -f agore.yaml

echo "e2e: create"
"$bin" create demo-skill -t progressive \
  -d "Use when testing the agore-skill lifecycle end to end."
skill_dir="$work/skills/demo-skill"
test -f "$skill_dir/SKILL.md"
test -f "$skill_dir/references/guide.md"
skill_before=$(hash_file "$skill_dir/SKILL.md")

echo "e2e: inspect"
"$bin" inspect >/dev/null

echo "e2e: lint --strict"
"$bin" lint --strict

echo "e2e: lint --fix-dry-run and --fix"
fix_dir="$work/skills/fixup-skill"
mkdir -p "$fix_dir/scripts"
cat > "$fix_dir/SKILL.md" <<'EOF'
---
name: Fixup-Skill
description: Use when checking automatic lint fixes in the end-to-end flow.
allowed_tools: bash
---
Run [run.sh](scripts/run.sh).
EOF
printf '#!/usr/bin/env sh\necho hi\n' > "$fix_dir/scripts/run.sh"
chmod 644 "$fix_dir/scripts/run.sh"

if "$bin" lint fixup-skill --fix-dry-run >/dev/null 2>&1; then
  echo "e2e: dry run should report pending changes" >&2
  exit 1
fi
test ! -x "$fix_dir/scripts/run.sh"
"$bin" lint fixup-skill --fix >/dev/null
"$bin" lint fixup-skill --strict
grep -q 'allowed-tools: bash' "$fix_dir/SKILL.md"
test -x "$fix_dir/scripts/run.sh"
fixed_hash=$(hash_file "$fix_dir/SKILL.md")
"$bin" lint fixup-skill --fix >/dev/null
test "$(hash_file "$fix_dir/SKILL.md")" = "$fixed_hash"

echo "e2e: release --snapshot --clean"
"$bin" release --skill demo-skill --snapshot --clean

dist="$work/dist"
tar_archive="$dist/demo-skill_v0.0.0-snapshot.tar.gz"
zip_archive="$dist/demo-skill_v0.0.0-snapshot.zip"
checksums="$dist/demo-skill_v0.0.0-snapshot_checksums.txt"
changelog="$dist/demo-skill_v0.0.0-snapshot_CHANGELOG.md"

test -f "$tar_archive"
test -f "$zip_archive"
test -f "$checksums"
test -f "$changelog"

echo "e2e: verifying archive contents"
tar -tzf "$tar_archive" | grep -Fx "demo-skill/SKILL.md" >/dev/null
tar -tzf "$tar_archive" | grep -Fx "demo-skill/references/guide.md" >/dev/null
list_zip "$zip_archive" | grep -Fx "demo-skill/SKILL.md" >/dev/null
list_zip "$zip_archive" | grep -Fx "demo-skill/references/guide.md" >/dev/null

echo "e2e: verifying checksums"
verify_checksums "$dist" "$(basename "$checksums")"

echo "e2e: verifying SKILL.md is unchanged"
skill_after=$(hash_file "$skill_dir/SKILL.md")
if [ "$skill_before" != "$skill_after" ]; then
  echo "e2e: SKILL.md changed during release" >&2
  exit 1
fi

echo "e2e: verifying the repository was not written to"
if [ -e "$root/dist" ]; then
  echo "e2e: release artifacts leaked into $root/dist" >&2
  exit 1
fi

echo "e2e: ok"
