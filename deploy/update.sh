#!/bin/bash
#Update all services in order without tearing down instances
set -e

#Check arguments
WIPE_FLAG=""
if [ "$1" = "--wipe" ] || [ "$1" = "-w" ]; then
    WIPE_FLAG="$1"
    echo "Warning: Database will be wiped"
elif [ "$#" -gt 0 ]; then
    echo "Usage: $0 [--wipe|-w]"
    exit 1
fi

#Check config exists
if [ ! -f "$CONFIG_PATH" ]; then
    echo "Error: config.sh not found at $CONFIG_PATH"
    exit 1
fi

#Validate config
if [ -z "$DB_IP" ] || [ -z "$API_IP" ] || [ -z "$LB_IP" ] || [ -z "$SSH_KEY" ]; then
    echo "Error: Missing required variables in config.sh"
    exit 1
fi

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"

echo "Rebuilding all services"

#Update DB
echo "Updating database"
"$SCRIPT_DIR/rebuild/rebuild-db.sh" $WIPE_FLAG

#Update API
echo "Updating API"
"$SCRIPT_DIR/rebuild/rebuild-api.sh"

#Update LB
echo "Updating load balancer"
"$SCRIPT_DIR/rebuild/rebuild-lb.sh"
echo "All services updated successfully"
