#!/bin/bash
#Rebuild load balancer without recreating instance
set -e

#Check config exists
if [ ! -f "$CONFIG_PATH" ]; then
    echo "Error: config.sh not found at $CONFIG_PATH"
    exit 1
fi

#Validate config
if [ -z "$LB_IP" ] || [ -z "$SSH_KEY" ] || [ -z "$API_IP" ]; then
    echo "Error: Missing required variables in config.sh"
    exit 1
fi

SSH_OPTS="-i $SSH_KEY -o StrictHostKeyChecking=no"

echo "Rebuilding LB"

#Generate HAProxy config from template
echo "Uploading config"
if [ ! -f "$BACKEND_DIR/deploy/haproxy.cfg.template" ]; then
    echo "Error: haproxy.cfg.template not found"
    exit 1
fi

sed "s/{{API_HOST}}/$API_IP/g" "$BACKEND_DIR/deploy/haproxy.cfg.template" > /tmp/haproxy.cfg
scp $SSH_OPTS /tmp/haproxy.cfg ubuntu@$LB_IP:~/haproxy.cfg > /dev/null 2>&1
scp $SSH_OPTS "$BACKEND_DIR/docker-compose.lb.yml" ubuntu@$LB_IP:~/docker-compose.yml > /dev/null 2>&1
rm /tmp/haproxy.cfg

#Stop existing containers
echo "Stopping LB"
ssh $SSH_OPTS ubuntu@$LB_IP "docker compose down" > /dev/null 2>&1

#Start
echo "Starting LB"
ssh $SSH_OPTS ubuntu@$LB_IP "docker compose up -d" > /dev/null 2>&1

#Wait for health
echo "Waiting for LB"
for i in {1..30}; do
    if ssh $SSH_OPTS ubuntu@$LB_IP "curl -f http://localhost/health" &>/dev/null; then
        echo "LB ready"
        exit 0
    fi
    echo "$i/30"
    sleep 2
done

echo "Error: LB failed to start"
exit 1
