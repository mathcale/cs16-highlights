#!/usr/bin/env bash
# Runs the unit tests and prints a Markdown coverage report by package.
# Fails when a test fails or the total is below COVERAGE_MIN percent.
set -euo pipefail

min="${COVERAGE_MIN:-75}"
profile="${COVERAGE_PROFILE:-coverage.out}"
module="$(go list -m)"
packages="$(go list ./cmd/... ./internal/... ./pkg/... | grep -vE '/(mocks|fixtures)$' | paste -sd, -)"

go test -covermode=atomic -coverpkg="$packages" -coverprofile="$profile" ./... >&2

# With -coverpkg a block is listed once per test binary, so it counts as covered if any ran it.
awk -v min="$min" -v module="$module/" '
  NR > 1 { size[$1] = $2; if ($3 > 0) hit[$1] = 1 }
  END {
    for (block in size) {
      name = block
      sub(/\/[^\/]*$/, "", name)
      sub(module, "", name)
      total[name] += size[block]; all += size[block]
      if (block in hit) { covered[name] += size[block]; done += size[block] }
    }
    percent = all ? 100 * done / all : 0
    ok = percent >= min
    printf "## Test coverage: %.1f%%\n\n", percent
    printf "%s The minimum is %s%%.\n\n", ok ? "Passed." : "**Failed.**", min
    print "| Package | Coverage |\n|---|---:|"
    fflush()
    for (name in total)
      printf "| `%s` | %.1f%% |\n", name, 100 * covered[name] / total[name] | "sort"
    close("sort")
    exit !ok
  }
' "$profile"
