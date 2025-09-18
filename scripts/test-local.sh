#!/bin/bash

export GITHUB_TOKEN="xxx"
export CONFIG_REPO="qmyTestOrg111/test222"


echo "Starting webhook server..."
./cherry-pick-manager -mode=webhook -port=8080 &
SERVER_PID=$!

sleep 3

echo "Testing webhook..."
curl -X POST http://localhost:8080/webhook \
  -H "Content-Type: application/json" \
  -H "X-GitHub-Event: pull_request" \
  -d '{
    "action": "closed",
    "pull_request": {
      "merged": true,
      "number": 123,
      "title": "Update collaborators configuration",
      "user": {
        "login": "testuser"
      }
    },
    "repository": {
      "name": "cherry-pick-permissions",
      "full_name": "ti-chi-bot/cherry-pick-permissions",
      "owner": {
        "login": "ti-chi-bot"
      }
    }
  }' \
  -w "\nHTTP Status: %{http_code}\n"

sleep 5

echo "Stopping webhook server..."
kill $SERVER_PID

echo "Test completed."