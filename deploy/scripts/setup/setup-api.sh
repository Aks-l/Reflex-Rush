#!/bin/bash
# API instance setup
set -e

#Naming arguments
API_IP=$1
SSH_KEY=$2
DB_IP=$3

if [ -z "$API_IP" ] || [ -z "$SSH_KEY" ] || [ -z "$DB_IP" ]; then
    echo "Usage: $0 <api-ip> <ssh-key> <db-ip>"
    exit 1
fi

#Check config exists
if [ ! -f "$CONFIG_PATH" ]; then
    echo "Error: config.sh not found at $CONFIG_PATH"
    exit 1
fi

source $CONFIG_PATH
SSH_OPTS="-i $SSH_KEY -o StrictHostKeyChecking=no"


#Check if db.json exists
if [ ! -f "$BACKEND_DIR/config/db.json" ]; then
    echo "Error: $BACKEND_DIR/config/db.json not found"
    exit 1
fi

echo "Setup API at $API_IP"

#Install docker
echo "Installing Docker"
ssh $SSH_OPTS ubuntu@$API_IP << 'EOF'
curl -fsSL https://get.docker.com -o get-docker.sh
sudo sh get-docker.sh
sudo usermod -aG docker ubuntu
rm get-docker.sh
EOF

#Update db.json with actual DB IP
echo "Configuring database connection"
TMP_DB_JSON="/tmp/db.json.$$"
sed "s/\"host\": \"db\"/\"host\": \"$DB_IP\"/" "$BACKEND_DIR/config/db.json" > "$TMP_DB_JSON"

#Pass backend files
echo "Uploading API files"
scp $SSH_OPTS -r "$BACKEND_DIR"/* ubuntu@$API_IP:~/
scp $SSH_OPTS "$TMP_DB_JSON" ubuntu@$API_IP:~/config/db.json
rm "$TMP_DB_JSON"

#Build and run API
echo "Building and starting API"
ssh $SSH_OPTS ubuntu@$API_IP "docker compose -f docker-compose.api.yml up -d --build"

#Wait for setup to finish
echo "Waiting for API to finish"
for i in {1..30}; do
    if ssh $SSH_OPTS ubuntu@$API_IP "curl -f http://localhost:8080/health" &>/dev/null; then
        echo "API is up"
        exit 0
    fi
    echo "$i/30"
    sleep 2
done

echo "API setup failed"
exit 1
