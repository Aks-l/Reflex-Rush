# Rebuild & Health Check Scripts Design

## Overview
Scripts to rebuild individual services without tearing down OpenStack instances, plus a health check script to verify all services are running correctly.

## Requirements
- Rebuild individual services (API, LB, DB) without recreating instances
- Preserve data where appropriate (DB should optionally wipe)
- Health check script to verify all services
- Consistent style with existing deploy scripts (concise output, minimal decoration)
- Scripts run from manager instance in deploy/ directory

## Scripts

### 1. rebuild-api.sh
**Purpose**: Update and rebuild API service on existing instance

**Inputs**:
- Uses config.sh for API_IP and SSH_KEY
- Uses local repository files

**Process**:
1. Source config.sh
2. Upload updated backend files to API instance
3. Update db.json with correct DB_IP (like setup-api.sh does)
4. Stop existing containers: `docker compose -f docker-compose.api.yml down`
5. Rebuild and start: `docker compose -f docker-compose.api.yml up -d --build`
6. Wait for health check on localhost:8080/health
7. Report success/failure

**Output**:
```
Rebuilding API
Uploading files
Stopping API
Building and starting API
Waiting for API
API ready
```

### 2. rebuild-lb.sh
**Purpose**: Update and rebuild load balancer with new config

**Inputs**:
- Uses config.sh for LB_IP, API_IP, SSH_KEY
- Uses haproxy.cfg.template from repo

**Process**:
1. Source config.sh
2. Generate haproxy.cfg from template with API_IP
3. Upload haproxy.cfg and docker-compose.lb.yml
4. Stop existing containers: `docker compose down`
5. Start: `docker compose up -d`
6. Wait for health check on localhost/health
7. Report success/failure

**Output**:
```
Rebuilding LB
Uploading config
Stopping LB
Starting LB
Waiting for LB
LB ready
```

### 3. rebuild-db.sh
**Purpose**: Rebuild database (with optional data wipe)

**Inputs**:
- Uses config.sh for DB_IP, SSH_KEY, DB_PASSWORD
- Optional flag: `--wipe` or `-w` to clear volumes
- Uses DBSchema.sql from repo

**Process**:
1. Source config.sh
2. Parse optional --wipe flag
3. Upload docker-compose.db.yml and DBSchema.sql
4. If --wipe: `docker compose down -v` (removes volumes)
5. Else: `docker compose down` (preserves data)
6. Start: `docker compose up -d`
7. Wait for postgres ready: `docker exec db pg_isready`
8. Report success/failure

**Output** (with --wipe):
```
Rebuilding DB (wiping data)
Uploading files
Stopping DB
Starting DB
Waiting for DB
DB ready
```

**Output** (without --wipe):
```
Rebuilding DB (preserving data)
Uploading files
Stopping DB
Starting DB
Waiting for DB
DB ready
```

### 4. health-check.sh
**Purpose**: Verify all services are healthy

**Inputs**:
- Uses config.sh for all IPs and SSH_KEY

**Process**:
1. Source config.sh
2. Check DB: SSH to DB_IP, run `docker exec db pg_isready -U postgres`
3. Check API: SSH to API_IP, run `curl -f http://localhost:8080/health`
4. Check LB: SSH to LB_IP, run `curl -f http://localhost/health`
5. Also check LB from manager via public IP: `curl -f http://$LB_PUBLIC_IP/health`
6. Report status of each service

**Output** (all healthy):
```
Health check
DB: healthy
API: healthy
LB: healthy
LB (public): healthy
All services healthy
```

**Output** (with failures):
```
Health check
DB: healthy
API: unhealthy
LB: healthy
LB (public): healthy
1 service(s) unhealthy
```

## Common Patterns

### Error Handling
- All scripts use `set -e` to exit on errors
- Validate config.sh exists and is sourced
- Check required variables are set
- Report clear error messages

### SSH Operations
- Use consistent SSH_OPTS: `-i $SSH_KEY -o StrictHostKeyChecking=no`
- Silent redirects for verbose commands
- Clear progress messages

### Output Style
- Concise messages (no decorative lines)
- Action-oriented: "Rebuilding API", "Uploading files"
- Progress indicators: "Waiting for API", "API ready"
- Error format: "Error: <message>"

### Timeouts
- Health checks retry up to 30 times with 2-second sleep
- Report progress: echo "$i/30" during wait loops
- Exit with error if timeout reached

## File Structure
```
deploy/
  rebuild-api.sh
  rebuild-lb.sh
  rebuild-db.sh
  health-check.sh
  config.sh (existing)
  lib/
    (existing setup scripts)
```

## Usage Examples

```bash
# Rebuild individual services
./rebuild-api.sh
./rebuild-lb.sh
./rebuild-db.sh
./rebuild-db.sh --wipe  # Clear database

# Check health
./health-check.sh

# Typical workflow after code changes
./rebuild-api.sh
./health-check.sh
```

## Notes
- Scripts assume instances already exist and are configured
- No instance recreation, only container operations
- DB rebuild with --wipe flag destroys all data (use carefully)
- Health check can be run anytime to verify deployment status
- All scripts work from deploy/ directory like other scripts
