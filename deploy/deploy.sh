#!/bin/bash


set -e

SCRIPT_DIR="$(cd "$(dirname "$0")" && pwd)"

#Load config
if [ ! -f "$SCRIPT_DIR/config.sh" ]; then
    echo "Error: config.sh not found"
    exit 1
fi

source "$SCRIPT_DIR/config.sh"

#Validate config
if [ -z "$DB_IP" ] || [ -z "$API_IP" ] || [ -z "$LB_IP" ]; then
    echo "Error: Missing IPs in config.sh"
    exit 1
fi
if [ -z "$LB_PUBLIC_IP" ]; then
    echo "Error: LB_PUBLIC_IP not set"
    exit 1
fi
if [ -z "$SSH_KEY" ] || [ -z "$DB_PASSWORD" ]; then
    echo "Error: SSH_KEY or DB_PASSWORD not set"
    exit 1
fi

echo "Deployment IPs"
echo "Database: $DB_IP"
echo "API: $API_IP"
echo "LB: $LB_IP"
echo "Public: $LB_PUBLIC_IP"

if [ ! -f "$SSH_KEY" ]; then
    echo "Error: SSH key $SSH_KEY"
    exit 1
fi

#Setup DB
echo "DB setup"
"$SCRIPT_DIR/lib/setup-db.sh" "$DB_IP" "$SSH_KEY" "$DB_PASSWORD"

#Setup API after DB
echo "API setup"
"$SCRIPT_DIR/lib/setup-api.sh" "$API_IP" "$SSH_KEY" "$DB_IP"

#Setup LB last
echo "LB setup"
"$SCRIPT_DIR/lib/setup-lb.sh" "$LB_IP" "$SSH_KEY" "$API_IP"

echo "FFinished setup test on $LB_PUBLIC_IP/health"