#!/usr/bin/env bash
set -euo pipefail

TIMESTAMP=$(date +%s)
LOG="user-management-api-test.log"
BASE_URL="http://localhost:8080"

# remove previous run log to avoid accumulating many files
if [ -f "$LOG" ]; then
  rm -f "$LOG"
fi

exec > >(tee "$LOG") 2>&1

echo "== User-management API test: $(date) =="
echo "Log file: $LOG"

command -v jq >/dev/null 2>&1 || { echo "jq is required (brew install jq)"; exit 1; }

echo "\n-- Auth: login as sushant --"
login_resp=$(curl -s -X POST "$BASE_URL/api/v1/auth/login" -H "Content-Type: application/json" -d '{"username":"sushant","password":"sush206"}')
echo "$login_resp" | jq '.' || true
TOKEN=$(echo "$login_resp" | jq -r '.data.access_token // empty')
if [ -z "$TOKEN" ]; then echo "Failed to obtain token"; exit 1; fi
AUTH_HEADER="Authorization: Bearer $TOKEN"

echo "\n-- Create user --"
UNAME="testuser_${TIMESTAMP}"
create_resp=$(curl -s -X POST "$BASE_URL/api/v1/users" -H "Content-Type: application/json" -H "$AUTH_HEADER" -d "{\"username\":\"$UNAME\",\"email\":\"$UNAME@example.com\",\"password\":\"Test@12345\",\"first_name\":\"Test\",\"last_name\":\"User\"}")
echo "$create_resp" | jq '.' || true
USER_ID=$(echo "$create_resp" | jq -r '.data.id // empty')

echo "\n-- List users --"
curl -s -X GET "$BASE_URL/api/v1/users" -H "$AUTH_HEADER" | jq '.' || true

if [ -n "$USER_ID" ]; then
  echo "\n-- Get user $USER_ID --"
  curl -s -X GET "$BASE_URL/api/v1/users/$USER_ID" -H "$AUTH_HEADER" | jq '.' || true

  echo "\n-- Update user $USER_ID --"
  curl -s -X PUT "$BASE_URL/api/v1/users/$USER_ID" -H "$AUTH_HEADER" -H "Content-Type: application/json" -d '{"first_name":"Updated","last_name":"User"}' | jq '.' || true
fi

echo "\n-- Roles: create, list, assign --"
ROLE_NAME="testrole_${TIMESTAMP}"
role_create=$(curl -s -X POST "$BASE_URL/api/v1/roles" -H "$AUTH_HEADER" -H "Content-Type: application/json" -d "{\"name\":\"$ROLE_NAME\",\"description\":\"test role\"}")
echo "$role_create" | jq '.' || true
ROLE_ID=$(echo "$role_create" | jq -r '.data.id // empty')

curl -s -X GET "$BASE_URL/api/v1/roles" -H "$AUTH_HEADER" | jq '.' || true

if [ -n "$USER_ID" ] && [ -n "$ROLE_ID" ]; then
  echo "\n-- Assign role to user --"
  curl -s -X POST "$BASE_URL/api/v1/users/$USER_ID/roles" -H "$AUTH_HEADER" -H "Content-Type: application/json" -d "{\"role_id\":\"$ROLE_ID\"}" | jq '.' || true
  echo "\n-- Get user roles --"
  curl -s -X GET "$BASE_URL/api/v1/users/$USER_ID/roles" -H "$AUTH_HEADER" | jq '.' || true
  echo "\n-- Remove role --"
  curl -s -X DELETE "$BASE_URL/api/v1/users/$USER_ID/roles/$ROLE_ID" -H "$AUTH_HEADER" | jq '.' || true
fi

echo "\n-- Security policies: create & attach --"
policy_create=$(curl -s -X POST "$BASE_URL/api/v1/security-policies" -H "$AUTH_HEADER" -H "Content-Type: application/json" -d '{"name":"test-policy","description":"test policy"}')
echo "$policy_create" | jq '.' || true
POLICY_ID=$(echo "$policy_create" | jq -r '.data.id // empty')

if [ -n "$USER_ID" ] && [ -n "$POLICY_ID" ]; then
  echo "\n-- Link policy to user --"
  curl -s -X POST "$BASE_URL/api/v1/users/$USER_ID/security-policies" -H "$AUTH_HEADER" -H "Content-Type: application/json" -d "{\"security_policy_id\":\"$POLICY_ID\"}" | jq '.' || true
  echo "\n-- Get user policies --"
  curl -s -X GET "$BASE_URL/api/v1/users/$USER_ID/security-policies" -H "$AUTH_HEADER" | jq '.' || true
  echo "\n-- Unlink policy --"
  curl -s -X DELETE "$BASE_URL/api/v1/users/$USER_ID/security-policies/$POLICY_ID" -H "$AUTH_HEADER" | jq '.' || true
fi

echo "\n-- Cleanup: delete created role, policy, user --"
if [ -n "$ROLE_ID" ]; then
  curl -s -X DELETE "$BASE_URL/api/v1/roles/$ROLE_ID" -H "$AUTH_HEADER" | jq '.' || true
fi
if [ -n "$POLICY_ID" ]; then
  curl -s -X DELETE "$BASE_URL/api/v1/security-policies/$POLICY_ID" -H "$AUTH_HEADER" | jq '.' || true
fi
if [ -n "$USER_ID" ]; then
  curl -s -X DELETE "$BASE_URL/api/v1/users/$USER_ID" -H "$AUTH_HEADER" | jq '.' || true
fi

echo "\n== Done: $(date) =="
echo "Log file saved to $LOG"

exit 0
