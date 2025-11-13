#!/bin/bash
#Health check for all services
set -e

#Check arguments
if [ "$#" -gt 0 ]; then
    echo "Usage: $0"
    exit 1
fi

#Check config exists
if [ ! -f "$CONFIG_PATH" ]; then
    echo "Error: config.sh not found at $CONFIG_PATH"
    exit 1
fi

#Validate config
if [ -z "$DB_IP" ] || [ -z "$API_IP" ] || [ -z "$LB_IP" ] || [ -z "$LB_PUBLIC_IP" ] || [ -z "$SSH_KEY" ]; then
    echo "Error: Missing required variables in config.sh"
    exit 1
fi

SSH_OPTS="-i $SSH_KEY -o StrictHostKeyChecking=no"

echo "Health check"

FAILED=false

#Check DB
if ssh $SSH_OPTS ubuntu@$DB_IP "docker exec db pg_isready -U postgres" &>/dev/null; then
    echo "DB: up"
else
    echo "DB: down"
    FAILED=true
fi

#Check API
if ssh $SSH_OPTS ubuntu@$API_IP "curl -f http://localhost:8080/health" &>/dev/null; then
    echo "API: up"
else
    echo "API: down"
    FAILED=true
fi

#Check LB (internal)
if ssh $SSH_OPTS ubuntu@$LB_IP "curl -f http://localhost/health" &>/dev/null; then
    echo "LB: up"
else
    echo "LB: down"
    FAILED=true
fi

#Check LB (public)
if curl -f "http://$LB_PUBLIC_IP/health" &>/dev/null; then
    echo "LB (public): up"
else
    echo "LB (public): down"
    FAILED=true
fi

if [ "$FAILED" = false ]; then
    echo "All services up"
    exit 0
else
    echo "Some services down"
    exit 1
fi
