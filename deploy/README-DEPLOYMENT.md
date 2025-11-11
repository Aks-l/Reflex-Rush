# OpenStack Deployment Guide

This guide covers deploying the Reflex Rush backend on OpenStack

## Instances

- **DB Instance**: PostgreSQL database
  - Requires ports: 5432 (PostgreSQL), 22 (SSH)
- **API Instance**: Go backend API server
  - Requires ports: 8080 (API), 22 (SSH)
- **LB Instance**: HAProxy load balancer (public-facing)
  - Requires ports: 80 (HTTP), 22 (SSH)

Instances are deployed in a private network, with only the load balancer open to external access


## Prerequisites

### OpenStack setup

1. **Access to OpenStack**
   - Ensure you have OpenStack CLI access
   - Source your OpenStack RC file: `source openstack-rc.sh`

2. **Repository access**
   - Read access to repository: `git@git.gvk.idi.ntnu.no:nikolos/integrasjonsprosjektrr.git`
   - SSH key configured for Git access

3. **SSH key**
   - Generate SSH key: `ssh-keygen -t rsa -b 4096 -f ~/.ssh/id_rsa` (or use existing key)
   - Upload to OpenStack: `openstack keypair create --public-key ~/.ssh/id_rsa.pub <name-of-keypair>`

4. **Network configuration**
   - Ensure you have a private network configured
   - Note your floating IP pool name
   - Configure security groups with required ports listed above

**Note:** Network names, floating IP pools, and other OpenStack-specific values are configured in `create-instances.sh`. Edit the script variables at the top if your setup differs. The default values are exclusive to NTNUs OpenStack environment.

### Manager instance

All deployment scripts run from a "manager" instance (your local machine or a dedicated OpenStack instance). This instance must have SSH access to all deployed instances.

**Manager requirements:**
- OpenStack CLI tools
- Git with repository access
- SSH access to OpenStack instances
- Bash shell

## Initial setup

### 1. Clone repository

```bash
git clone git@git.gvk.idi.ntnu.no:nikolos/integrasjonsprosjektrr.git
cd integrasjonsprosjektrr/backend
```

### 2. Configure deployment

```bash
cd deploy
cp config.sh.example config.sh
```

Edit `config.sh` and set:
- `SSH_KEY` - Path to your SSH private key (default: `~/.ssh/id_rsa`)
- `DB_PASSWORD` - PostgreSQL password (default: `postgres`)
- `DB_IP`, `API_IP`, `LB_IP`, `LB_PUBLIC_IP` - Leave empty, filled in automatically by `create-instances.sh`

**Important:** `config.sh` contains sensitive data and is gitignored

### 3. Configure OpenStack settings

Edit `create-instances.sh` to match your OpenStack environment:
- `NETWORK_NAME` - Your private network name
- `FLOATING_IP_POOL` - Your floating IP pool name
- `IMAGE` - Base OS image to use
- `FLAVOR` - Instance flavour
- `KEY_NAME` - Name of OpenStack keypair
- `SECURITY_GROUP` - Security group name

### 4. Source configuration

```bash
source config.sh
```

**Tip:** Add `source ~/path/to/integrasjonsprosjektrr/backend/deploy/config.sh` to your `~/.bashrc` for automatic loading

### 5. Create instances

```bash
./create-instances.sh
```

This script:
- Creates 3 instances: reflex-DB, reflex-API and reflex-LB
- Assigns floating IP to reflex-LB
- Automatically updates `config.sh` with instance IPs

Note: Reload configuration after deployment if using variables in terminal commands: `source config.sh`

### 6. Initial deployment

```bash
./deploy.sh
```

This orchestrates the full deployment:
- Installs Docker on all instances
- Sets up database with schema
- Deploys API with configured database connection
- Configures and starts HAProxy load balancer
- Verifies all services are healthy

Deployment takes 2-4 minutes, though times may vary

**Note:** If deployment fails, clean up and recreate instances before retrying. While the scripts should handle retries, starting fresh ensures a clean state and avoids potential conflicts from partial deployments.

## Management scripts

### Daily operations

#### Update all services
```bash
./update.sh
```
Rebuilds all services in order (DB -> API -> LB) without destroying instances. Preserves database data. Uses the same logic as individual rebuild scripts.

**With database wipe:**
```bash
./update.sh --wipe
```

#### Rebuild individual services
Individual rebuild scripts can be found in `scripts/rebuild/`:
```bash
# Rebuild database keeping data
./scripts/rebuild/rebuild-db.sh

# Rebuild database wiping data
./scripts/rebuild/rebuild-db.sh --wipe

# Rebuild API
./scripts/rebuild/rebuild-api.sh

# Rebuild load balancer
./scripts/rebuild/rebuild-lb.sh
```

#### Health check
```bash
./scripts/health/health-check.sh
```
Checks status of all services and reports health

### Instance management

#### Delete all instances
```bash
./delete-instances.sh
```
**Warning:** This permanently deletes all instances and data except manager instance

## File structure (/deploy)

```
deploy/
├── config.sh                 # Configuration (gitignored)
├── config.sh.example         # Configuration template
├── create-instances.sh       # Create OpenStack instances
├── delete-instances.sh       # Delete all instances
├── deploy.sh                 # Initial deployment orchestrator
├── update.sh                 # Update all services
├── haproxy.cfg.template      # HAProxy configuration template
├── lib/
│   ├── setup-db.sh           # Database setup logic
│   ├── setup-api.sh          # API setup logic
│   └── setup-lb.sh           # Load balancer setup logic
└── scripts/
    ├── rebuild/
    │   ├── rebuild-db.sh     # Rebuild database
    │   ├── rebuild-api.sh    # Rebuild API
    │   └── rebuild-lb.sh     # Rebuild load balancer
    └── health/
        └── health-check.sh   # Health check all services
```

## Troubleshooting

### Script fails with "Permission denied"
Ensure all scripts have execution permissions:
```bash
chmod +x deploy/*.sh
chmod +x deploy/scripts/setup/*.sh
chmod +x deploy/scripts/rebuild/*.sh
chmod +x deploy/scripts/health/*.sh
```

### Script fails with "config.sh not found"
- Source the configuration file:
   ```bash
   source deploy/config.sh
   ```
- Ensure `config.sh` is in the `deploy/` directory
- Verify that `CONFIG_PATH` is set correctly


### Cannot SSH to instances
- Verify SSH key path in `config.sh`
- Verify that security group allows SSH from manager IP
- Ensure floating IP is assigned to LB

### API cannot connect to database
- Verify that all instances are up with `openstack server list` or `deploy/scripts/health/health-check.sh`
- Check `config/db.json` has correct DB private IP
- Ensure database container is running: `ssh ubuntu@$DB_IP docker ps`

### Service does not start
SSH to the different instances and check logs:
```bash
ssh ubuntu@${INSTANCE_IP}
docker compose logs
```

## Notes

- All scripts use `set -e` to stop immediately on errors
- Docker and Docker Compose are installed automatically by deployment scripts
- Docker Compose files are instance-specific
- API database configuration is auto-generated with correct IPs during deployment
- HAProxy configuration is templated with API IP
- Scripts show full output from remote commands for troubleshooting
- All scripts assume `ubuntu` user on instances
- All scripts are assumed to be in their respective directories as shown in the file structure

## Repository

- Git: `git@git.gvk.idi.ntnu.no:nikolos/integrasjonsprosjektrr.git`
- Backend path: `backend/`
- Deployment scripts: `backend/deploy/`
