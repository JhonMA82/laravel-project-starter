#!/usr/bin/env sh
# Produce the read-only S3 inventory consumed by:
#   lps capabilities add tenancy --storage-inventory <file>
#
# Usage:
#   scripts/s3-inventory.sh BUCKET PREFIX OWNED_KEYS_FILE OUTPUT
#
# AWS_* credentials must be read-only and scoped to BUCKET/PREFIX. The AWS CLI
# paginates list-objects-v2 automatically. OWNED_KEYS_FILE is a reviewed list
# (one object key per line) of keys already mapped to a tenant; the script only
# reports the remainder. It never moves, copies or deletes an object.
set -eu

bucket=${1:?BUCKET is required}
prefix=${2:-}
owned_file=${3:?OWNED_KEYS_FILE is required}
output=${4:?OUTPUT is required}

command -v aws >/dev/null 2>&1 || { echo "aws CLI is required" >&2; exit 2; }
command -v jq >/dev/null 2>&1 || { echo "jq is required" >&2; exit 2; }

endpoint=""
if [ -n "${AWS_ENDPOINT_URL:-}" ]; then
  endpoint="--endpoint-url ${AWS_ENDPOINT_URL}"
fi

# shellcheck disable=SC2086
objects=$(aws s3api list-objects-v2 \
  --bucket "$bucket" \
  --prefix "$prefix" \
  ${endpoint} \
  --query 'Contents[].[Key,Size]' \
  --output json)

if [ -f "$owned_file" ]; then
  owned=$(jq -R 'select(length > 0)' "$owned_file" | jq -s '.')
else
  owned='[]'
fi

jq -n \
  --arg prefix "$prefix" \
  --argjson objects "${objects:-[]}" \
  --argjson owned "$owned" \
  '{
    disk: "s3",
    prefix: $prefix,
    unowned: (
      $objects
      | map({key: .[0], bytes: .[1]})
      | map(select(.key as $k | ($owned | index($k)) | not))
    )
  }' > "$output"
chmod 600 "$output"
