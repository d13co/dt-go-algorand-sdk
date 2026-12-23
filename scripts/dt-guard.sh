#!/usr/bin/env bash
# dt-go-algorand-sdk: checks that the fork's changes to upstream code stay
# small, so that upstream releases merge cleanly. Fork code lives in dt_*.go
# files; the only other files the fork may change are listed below, plus the
# types that go-algorand's scripts/export_sdk_types.py exports from
# dt-algorand, so that they match the node's. .dt-base
# holds the upstream commit the fork is built on: update it when merging an
# upstream release.
set -euo pipefail
cd "$(git rev-parse --show-toplevel)"

base=$(tr -d '[:space:]' < .dt-base)
if ! git cat-file -e "$base^{commit}" 2>/dev/null; then
  echo "dt-guard: this clone lacks the upstream commit in .dt-base ($base): fetch it, or the full history of a shallow clone" >&2
  exit 1
fi

# upstream_diff runs git diff against the base, whatever the user's settings.
# A file moved to a dt_ name counts as removed from upstream's.
upstream_diff() {
  git diff --no-color --no-ext-diff --no-textconv --no-renames "$@"
}

allowed=(
  .dt-base
  .github/workflows/dtsdk.yml
  DTALGOSDK.md
  README.md
  client/v2/common/common.go
  # Fields that upstream's generated models lack, checked below: keep them
  # when regenerating the models.
  client/v2/common/models/application_params.go
  client/v2/common/models/application_state_operation.go
  client/v2/common/models/simulate_trace_config.go
  scripts/dt-guard.sh
  # Exported from dt-algorand by its scripts/export_sdk_types.py.
  protocol/config/config.go
  protocol/config/consensus.go
  protocol/consensus.go
  types/applications.go
  types/asset.go
  types/block.go
  types/signature.go
  types/statedelta.go
  types/transaction.go
)
fail=0

# Upstream workflows must only run in upstream's repository.
for wf in .github/workflows/*.yml; do
  [ "$wf" = .github/workflows/dtsdk.yml ] && continue
  allowed+=("$wf")
  if ! grep -q "if: github.repository == 'algorand/go-algorand-sdk'" "$wf"; then
    echo "dt-guard: $wf lacks the upstream repository guard" >&2
    fail=1
  fi
done

changed=$(upstream_diff --name-only "$base" -- .)
while IFS= read -r path; do
  [ -n "$path" ] || continue
  case "$(basename "$path")" in dt_*) continue ;; esac
  ok=0
  for a in "${allowed[@]}"; do
    [ "$path" = "$a" ] && ok=1 && break
  done
  if [ "$ok" = 0 ]; then
    echo "dt-guard: $path differs from upstream ($base) but is not a dt_ file or allowlisted" >&2
    fail=1
  fi
done <<< "$changed"

# only_adds FILE LINE...: FILE differs from upstream only by these lines and
# by comments. A compiler directive (//go:build) is no comment.
only_adds() {
  local file=$1 diff removed added
  shift
  diff=$(upstream_diff -U0 "$base" -- "$file")
  removed=$(grep '^-' <<< "$diff" | grep -v '^--- ' || true)
  if [ -n "$removed" ]; then
    echo "dt-guard: $file removes upstream's lines:" >&2
    echo "$removed" >&2
    fail=1
  fi
  added=$(sed -nE '/^\+\+\+ /d; s/^\+[[:space:]]*//p' <<< "$diff" | grep -vE '^(//( .*)?)?$' | sort || true)
  if [ "$added" != "$(printf '%s\n' "$@" | sort)" ]; then
    echo "dt-guard: $file must add these lines to upstream's, and only these:" >&2
    printf '  %s\n' "$@" >&2
    echo "but it adds:" >&2
    echo "$added" >&2
    fail=1
  fi
}

# The one edit to upstream code: the ResponseInfo hook in submitFormRaw.
only_adds client/v2/common/common.go \
  'info := resetResponseInfo(ctx)' \
  'if err == nil {' \
  'info.fill(resp)' \
  '}'

# The fork's fields in upstream's generated models.
only_adds client/v2/common/models/application_params.go \
  'FamilyBoxAccess bool `json:"family-box-access,omitempty"`' \
  'ForeignBoxReads bool `json:"foreign-box-reads,omitempty"`' \
  'SizeSponsor string `json:"size-sponsor,omitempty"`'
only_adds client/v2/common/models/application_state_operation.go \
  'AppId uint64 `json:"app-id,omitempty"`'
only_adds client/v2/common/models/simulate_trace_config.go \
  'StateChangeAppId bool `json:"state-change-app-id,omitempty"`'

if [ "$fail" = 0 ]; then
  echo "dt-guard: ok"
fi
exit "$fail"
