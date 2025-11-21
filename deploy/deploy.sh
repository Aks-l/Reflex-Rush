#!/bin/bash


set -e

if [ "$#" -ne 0 ]; then
    echo "Usage: $0"
    exit 1
fi

#Check config exists
if [ ! -f "$CONFIG_PATH" ]; then
    echo "Error: config.sh not found at $CONFIG_PATH"
    exit 1
fi

source $CONFIG_PATH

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
"$SCRIPT_DIR/setup/setup-db.sh" "$DB_IP" "$SSH_KEY" "$DB_PASSWORD"

#Setup API after DB
echo "API setup"
"$SCRIPT_DIR/setup/setup-api.sh" "$API_IP" "$SSH_KEY" "$DB_IP"

#Setup LB last
echo "LB setup"
"$SCRIPT_DIR/setup/setup-lb.sh" "$LB_IP" "$SSH_KEY" "$API_IP"

echo "FFinished setup test on $LB_PUBLIC_IP/health"