#!/bin/bash
#Database setup
set -e

#Named arguments
DB_IP=$1
SSH_KEY=$2
DB_PASSWORD=$3

if [ -z "$DB_IP" ] || [ -z "$SSH_KEY" ] || [ -z "$DB_PASSWORD" ]; then
    echo "Usage: $0 <db-ip> <ssh-key> <db-password>"
    exit 1
fi

#Check config exists
if [ ! -f "$CONFIG_PATH" ]; then
    echo "Error: config.sh not found at $CONFIG_PATH"
    exit 1
fi

source $CONFIG_PATH
SSH_OPTS="-i $SSH_KEY -o StrictHostKeyChecking=no"

echo "Setup DB"

#Install Docker
echo "Installing Docker"
ssh $SSH_OPTS ubuntu@$DB_IP << 'EOF'
curl -fsSL https://get.docker.com -o get-docker.sh
sudo sh get-docker.sh
sudo usermod -aG docker ubuntu
rm get-docker.sh
EOF

#Transfer files
echo "Transferring database files"
scp $SSH_OPTS "$BACKEND_DIR/docker-compose.db.yml" ubuntu@$DB_IP:~/docker-compose.yml
scp $SSH_OPTS "$BACKEND_DIR/DBSchema.sql" ubuntu@$DB_IP:~/

#Start database
echo "Starting database"
ssh $SSH_OPTS ubuntu@$DB_IP << EOF
export DB_PASSWORD='$DB_PASSWORD'
docker compose up -d
EOF

#Wait for ready
echo "Waiting for database to start"
for i in {1..30}; do
    if ssh $SSH_OPTS ubuntu@$DB_IP "docker exec db pg_isready -U postgres" &>/dev/null; then
        echo "Database is up"
        exit 0
    fi
    echo "$i/30"
    sleep 2
done

echo "Database setup failed"
exit 1
