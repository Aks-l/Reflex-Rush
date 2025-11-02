#!/bin/bash
#Set up OpenStack instances
set -e

#Check config exists
if [ ! -f "$CONFIG_PATH" ]; then
    echo "Error: config.sh not found at $CONFIG_PATH"
    exit 1
fi

source $CONFIG_PATH

#Instance configuration
IMAGE_NAME="Ubuntu Server 24.04 LTS (Noble Numbat) amd64"
NETWORK_NAME="IntegrasjonsProsjektNetwork"
KEY_NAME="managerIP"

#Floating IP network
FLOATING_NETWORK="ntnu-internal"

#Flavors
DB_FLAVOR="gx1.2c2r"
API_FLAVOR="gx1.2c2r"
LB_FLAVOR="gx1.1c1r"

#Security groups
DB_SECURITY_GROUP="postgresDB"
API_SECURITY_GROUP="API"
LB_SECURITY_GROUP="loadBalancer"

#Instance names
DB_NAME="reflex-db"
API_NAME="reflex-api"
LB_NAME="reflex-lb"

echo "Creating instances"

openstack server create --image "$IMAGE_NAME" --flavor "$DB_FLAVOR" --network "$NETWORK_NAME" --security-group "$DB_SECURITY_GROUP" --key-name "$KEY_NAME" "$DB_NAME" > /dev/null
if [ $? -ne 0 ]; then
    echo "Error: Failed to create DB instance"
    exit 1
fi

openstack server create --image "$IMAGE_NAME" --flavor "$API_FLAVOR" --network "$NETWORK_NAME" --security-group "$API_SECURITY_GROUP" --key-name "$KEY_NAME" "$API_NAME" > /dev/null
if [ $? -ne 0 ]; then
    echo "Error: Failed to create API instance"
    exit 1
fi

openstack server create --image "$IMAGE_NAME" --flavor "$LB_FLAVOR" --network "$NETWORK_NAME" --security-group "$LB_SECURITY_GROUP" --key-name "$KEY_NAME" "$LB_NAME" > /dev/null
if [ $? -ne 0 ]; then
    echo "Error: Failed to create LB instance"
    exit 1
fi

echo "Waiting for instances to start"
for instance in "$DB_NAME" "$API_NAME" "$LB_NAME"; do
    while [ "$(openstack server show "$instance" -f value -c status)" != "ACTIVE" ]; do
        sleep 5
    done
    echo "$instance ready"
done

echo "Assigning floating IP"
FLOATING_IP=$(openstack floating ip create $FLOATING_NETWORK -f value -c floating_ip_address)
openstack server add floating ip "$LB_NAME" "$FLOATING_IP"

echo "Retrieving IPs"
DB_IP=$(openstack server show "$DB_NAME" -f json -c addresses | jq -r '.addresses.IntegrasjonsProsjektNetwork[0]')
API_IP=$(openstack server show "$API_NAME" -f json -c addresses | jq -r '.addresses.IntegrasjonsProsjektNetwork[0]')
LB_IP=$(openstack server show "$LB_NAME" -f json -c addresses | jq -r '.addresses.IntegrasjonsProsjektNetwork[0]')

echo "Updating config.sh"
sed -i "s|^export DB_IP=.*|export DB_IP=\"$DB_IP\"|" "$CONFIG_PATH"
sed -i "s|^export API_IP=.*|export API_IP=\"$API_IP\"|" "$CONFIG_PATH"
sed -i "s|^export LB_IP=.*|export LB_IP=\"$LB_IP\"|" "$CONFIG_PATH"
sed -i "s|^export LB_PUBLIC_IP=.*|export LB_PUBLIC_IP=\"$FLOATING_IP\"|" "$CONFIG_PATH"

echo ""
echo "IPs updated in config.sh:"
echo "DB_IP: $DB_IP"
echo "API_IP: $API_IP"
echo "LB_IP: $LB_IP"
echo "LB_PUBLIC_IP: $FLOATING_IP"
