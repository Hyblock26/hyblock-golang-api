#!/usr/bin/env bash
# Merge Swagger security from OR (two objects) to AND (one object with both).
# Run after: swag init -g cmd/server/main.go --parseDependency --parseInternal -o docs
set -e
cd "$(dirname "$0")/.."

# docs/docs.go and docs/swagger.json: merge two security objects into one (AND)
# Handles OAuth2Password+ApiKeyAuth or BearerAuth+ApiKeyAuth
for f in docs/docs.go docs/swagger.json; do
  if [ -f "$f" ]; then
    perl -i -0pe 's/"(OAuth2Password|BearerAuth)": \[\]\s*\},\s*\{\s*"ApiKeyAuth": \[\]/"$1": [],\n            "ApiKeyAuth": []/gs' "$f"
  fi
done

# docs/swagger.yaml: merge into one security object (AND)
if [ -f docs/swagger.yaml ]; then
  perl -i -0pe 's/security:\n- (OAuth2Password|BearerAuth): \[\]\n- ApiKeyAuth: \[\]/security:\n- \1: []\n  ApiKeyAuth: []/s' docs/swagger.yaml
fi

echo "Swagger security patched to AND (OAuth2 + API key required)."
