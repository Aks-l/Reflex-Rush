# Testing Guide

## Quick Start

### Unit Tests (Go)
```bash
cd backend
go test ./... -cover
```

### Integration Tests (Python)
```bash
pip install requests
python backend/integration_test.py
```

## Unit Testing

Commands must be run from the `backend` directory.

| Command | Purpose |
|---------|---------|
| `go test ./...` | Run all tests |
| `go test ./... -cover` | With coverage |
| `go test ./Handlers -v` | Specific package |
| `go clean -testcache` | Clear cache |

**Coverage:** `go test ./... -coverprofile=coverage.out && go tool cover -html=coverage.out`

## Integration Testing

Tests all major API endpoints matching Godot app usage.

**What's tested:**
- Health checks
- User creation/profiles
- Score submission
- Leaderboards (daily/monthly/yearly/friends)
- Input validation & edge cases

**Features:**
- Auto cleanup (deletes test data)
- Colored output
- CI/CD ready (exit codes)

**Usage:**
```bash
python backend/integration_test.py [URL]
# Examples:
python backend/integration_test.py http://localhost:8080
python backend/integration_test.py http://10.212.175.80
```

## Docker Testing

```bash
# Start services
docker-compose up -d

# Run tests
python backend/integration_test.py

# View logs
docker-compose logs api

# Cleanup
docker-compose down
```

## Troubleshooting

| Issue | Solution |
|-------|----------|
| Connection refused | `docker-compose ps` - check if running |
| 404 errors | `docker-compose logs api` |
| Test cache issues | `go clean -testcache` |
| Timeouts | Check database: `docker-compose ps postgres` |

## Adding Tests
To add custom tests, define new methods in `integration_test.py` similar to existing ones, and call them in the `run_tests` method.
