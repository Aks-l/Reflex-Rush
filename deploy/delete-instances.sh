#!/bin/bash
#Delete instances, excepting manager
set -e

SCRIPT_DIR="$(cd "$(dirname "$0")" && pwd)"

# Instance names
DB_NAME="reflex-db"
API_NAME="reflex-api"
LB_NAME="reflex-lb"

echo "Deleting instances"

for instance in "$DB_NAME" "$API_NAME" "$LB_NAME"; do
    if openstack server show "$instance" &> /dev/null; then
        openstack server delete "$instance"
        echo "$instance deleted"
    fi
done

echo "Done"
