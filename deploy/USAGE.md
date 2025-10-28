# Deploy Scripts

Deployment and management scripts for OpenStack.

## Directory Structure

```
deploy/
  create-instances.sh     # Create OpenStack instances
  delete-instances.sh     # Delete instances
  deploy.sh              # Full deployment
  config.sh              # Configuration (not in git)
  config.sh.example      # Configuration template
  
  lib/                   # Setup scripts (called by deploy.sh)
    setup-db.sh
    setup-api.sh
    setup-lb.sh
  
  scripts/
    rebuild/             # Rebuild individual services
      rebuild-api.sh
      rebuild-db.sh
      rebuild-lb.sh
    health/              # Health checks
      health-check.sh
```

## Usage

### Initial Setup
```bash
./create-instances.sh    # Creates instances, updates config.sh
./deploy.sh             # Deploys all services
```

### Rebuild Services
```bash
./scripts/rebuild/rebuild-api.sh        # Rebuild API
./scripts/rebuild/rebuild-lb.sh         # Rebuild load balancer
./scripts/rebuild/rebuild-db.sh         # Rebuild database (preserves data)
./scripts/rebuild/rebuild-db.sh --wipe  # Rebuild database (wipes data)
```

### Health Check
```bash
./scripts/health/health-check.sh        # Check all services
```

### Cleanup
```bash
./delete-instances.sh    # Delete all instances
```
