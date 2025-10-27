#!/bin/bash
#Rebuild API service without recreating instance
set -e

#Check config exists
if [ ! -f "$CONFIG_PATH" ]; then
    echo "Error: config.sh not found at $CONFIG_PATH"
    exit 1
fi

#Validate config
if [ -z "$API_IP" ] || [ -z "$SSH_KEY" ] || [ -z "$DB_IP" ]; then
    echo "Error: Variables in config.sh not set"
    exit 1
fi

SSH_OPTS="-i $SSH_KEY -o StrictHostKeyChecking=no"

echo "Rebuilding API"

#Update db.json with actual DB IP
echo "Uploading files"
TMP_DB_JSON="/tmp/db.json.$$"
sed "s/\"host\": \"db\"/\"host\": \"$DB_IP\"/" "$BACKEND_DIR/config/db.json" > "$TMP_DB_JSON"

scp $SSH_OPTS -r "$BACKEND_DIR"/* ubuntu@$API_IP:~/ > /dev/null 2>&1
scp $SSH_OPTS "$TMP_DB_JSON" ubuntu@$API_IP:~/config/db.json > /dev/null 2>&1
rm "$TMP_DB_JSON"

#Stop API container
echo "Stopping API"
ssh $SSH_OPTS ubuntu@$API_IP "docker compose -f docker-compose.api.yml down" > /dev/null 2>&1

#Build and start
echo "Building and starting API"
ssh $SSH_OPTS ubuntu@$API_IP "docker compose -f docker-compose.api.yml up -d --build" > /dev/null 2>&1

#Wait for ready
echo "Waiting for API"
for i in {1..30}; do
    if ssh $SSH_OPTS ubuntu@$API_IP "curl -f http://localhost:8080/health" &>/dev/null; then
        echo "API ready"
        exit 0
    fi
    echo "$i/30"
    sleep 2
done

echo "Error: API failed to start"
exit 1
