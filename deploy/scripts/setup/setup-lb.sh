#!/bin/bash
#Load balancer setup
set -e

#Named arguments
LB_IP=$1
SSH_KEY=$2
API_HOST=$3

#Validate arguments
if [ -z "$LB_IP" ] || [ -z "$SSH_KEY" ] || [ -z "$API_HOST" ]; then
    echo "Usage: $0 <lb-ip> <ssh-key> <api-host>"
    exit 1
fi

#Check config exists
if [ ! -f "$CONFIG_PATH" ]; then
    echo "Error: config.sh not found at $CONFIG_PATH"
    exit 1
fi

source $CONFIG_PATH
SSH_OPTS="-i $SSH_KEY -o StrictHostKeyChecking=no"

#Check if haproxy.cfg.template exists
if [ ! -f "$BACKEND_DIR/deploy/haproxy.cfg.template" ]; then
    echo "Error: $BACKEND_DIR/deploy/haproxy.cfg.template not found"
    exit 1
fi

echo "Setup Load Balancer at $LB_IP"

#Install Docker
echo "Installing Docker"
ssh $SSH_OPTS ubuntu@$LB_IP << 'EOF'
curl -fsSL https://get.docker.com -o get-docker.sh
sudo sh get-docker.sh
sudo usermod -aG docker ubuntu
rm get-docker.sh
EOF

#Generate HAProxy config from template
echo "Uploading HAProxy config"
sed "s/{{API_HOST}}/$API_HOST/g" "$BACKEND_DIR/deploy/haproxy.cfg.template" > /tmp/haproxy.cfg
scp $SSH_OPTS /tmp/haproxy.cfg ubuntu@$LB_IP:~/haproxy.cfg
rm /tmp/haproxy.cfg

#Upload docker compose
echo "Uploading docker compose file"
scp $SSH_OPTS "$BACKEND_DIR/docker-compose.lb.yml" ubuntu@$LB_IP:~/docker-compose.yml

#Start load balancer
echo "Starting HAProxy"
ssh $SSH_OPTS ubuntu@$LB_IP "docker compose up -d"

#Wait for ready
echo "Waiting for load balancer to start"
for i in {1..30}; do
    if ssh $SSH_OPTS ubuntu@$LB_IP "curl -f http://localhost/health" &>/dev/null; then
        echo "Load balancer is ready"
        exit 0
    fi
    echo "$i/30"
    sleep 2
done

echo "Load balancer setup failed"
exit 1
