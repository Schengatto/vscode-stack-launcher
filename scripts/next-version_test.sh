#!/usr/bin/env bash
set -uo pipefail

script_dir="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
failures=0

expect_next_version() {
  local description="$1" current_version="$2" expected="$3"
  shift 3
  local actual
  actual=$(printf '%s\n' "$@" | bash "$script_dir/next-version.sh" "$current_version")
  if [[ "$actual" == "$expected" ]]; then
    echo "ok   $description"
    return
  fi
  echo "FAIL $description: expected '$expected', got '$actual'"
  failures=$((failures + 1))
}

expect_next_version "no commits" 0.1.0 ""
expect_next_version "only chores and docs" 0.1.0 "" "docs: update readme" "chore: bump" "test: add case"
expect_next_version "site and ci scopes are ignored" 0.1.0 "" "feat(site): new hero" "fix(ci): cache" "feat(docs): guide"
expect_next_version "fix is a patch" 0.1.0 0.1.1 "fix(launcher): open the window first"
expect_next_version "perf and refactor are patches" 0.1.0 0.1.1 "perf: faster" "refactor: split packages"
expect_next_version "feat is a minor" 0.1.0 0.2.0 "feat(launcher): ask for the path"
expect_next_version "feat wins over fix" 0.1.4 0.2.0 "fix: a" "feat: b" "fix: c"
expect_next_version "breaking before 1.0 is a minor" 0.3.2 0.4.0 "feat!: new format"
expect_next_version "breaking after 1.0 is a major" 1.2.3 2.0.0 "fix(config)!: rename key"
expect_next_version "feat after 1.0 is a minor" 1.2.3 1.3.0 "feat: x"
expect_next_version "fix after 1.0 is a patch" 1.2.3 1.2.4 "fix: x"
expect_next_version "unrelated subjects are ignored" 0.1.0 0.1.1 "Merge branch main" "fix: real change"

exit $((failures > 0))
