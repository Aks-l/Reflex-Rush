#!/bin/bash
#Rebuild database without recreating instance
set -e

#Check arguments
if [ "$#" -gt 1 ]; then
    echo "Usage: $0 [--wipe|-w]"
    exit 1
fi

if [ "$#" -eq 1 ] && [ "$1" != "--wipe" ] && [ "$1" != "-w" ]; then
    echo "Usage: $0 [--wipe|-w]"
    exit 1
fi

#Parse flag
WIPE=false
if [ "$1" = "--wipe" ] || [ "$1" = "-w" ]; then
    WIPE=true
fi

#Check config exists
if [ ! -f "$CONFIG_PATH" ]; then
    echo "Error: config.sh not found at $CONFIG_PATH, remember to source deploy/config.sh"
    exit 1
fi

#Validate config
if [ -z "$DB_IP" ] || [ -z "$SSH_KEY" ] || [ -z "$DB_PASSWORD" ]; then
    echo "Error: Missing required variables in config.sh"
    exit 1
fi

SSH_OPTS="-i $SSH_KEY -o StrictHostKeyChecking=no"

if [ "$WIPE" = true ]; then
    echo "Rebuilding DB deleting data"
else
    echo "Rebuilding DB keeping data"
fi

#Upload files
echo "Uploading files"
scp $SSH_OPTS "$BACKEND_DIR/docker-compose.db.yml" ubuntu@$DB_IP:~/docker-compose.yml > /dev/null 2>&1
scp $SSH_OPTS "$BACKEND_DIR/DBSchema.sql" ubuntu@$DB_IP:~/ > /dev/null 2>&1

#Stop database container
echo "Stopping DB"
if [ "$WIPE" = true ]; then
    ssh $SSH_OPTS ubuntu@$DB_IP "docker compose down -v" > /dev/null 2>&1
else
    ssh $SSH_OPTS ubuntu@$DB_IP "docker compose down" > /dev/null 2>&1
fi

#Start database
echo "Starting DB"
ssh $SSH_OPTS ubuntu@$DB_IP << EOF > /dev/null 2>&1
export DB_PASSWORD='$DB_PASSWORD'
docker compose up -d
EOF

#Wait for ready
echo "Waiting for DB"
for i in {1..30}; do
    if ssh $SSH_OPTS ubuntu@$DB_IP "docker exec db pg_isready -U postgres" &>/dev/null; then
        echo "DB ready"
        exit 0
    fi
    echo "$i/30"
    sleep 2
done

echo "Error: DB failed to start"
exit 1
