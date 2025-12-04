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
python testing/integration_test.py http://localhost:8080
```

### Stress Tests (Python)
```bash
pip install aiohttp websockets
python testing/stress_test.py http://localhost:8080 --users 100 --duration 60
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
python testing/integration_test.py [URL]
# Examples:
python testing/integration_test.py http://localhost:8080
python testing/integration_test.py http://10.212.175.80
```

## Stress Testing

Load testing tool that simulates concurrent virtual users to measure backend performance under heavy load.

### Installation
```bash
pip install aiohttp websockets
```

### Usage
```bash
python testing/stress_test.py [URL] [OPTIONS]
```

### Options
| Option | Short | Default | Description |
|--------|-------|---------|-------------|
| `--users` | `-u` | 20 | Number of concurrent virtual users |
| `--duration` | `-d` | 30 | Test duration in seconds |
| `--ramp` | `-r` | 5 | Ramp-up time (gradual user start) |
| `--verbose` | `-v` | false | Show detailed per-endpoint breakdown |
| `--ws` | | false | Include WebSocket testing |

### Examples
```bash
# Basic test (20 users, 30 seconds)
python testing/stress_test.py http://localhost:8080

# Heavy load test
python testing/stress_test.py http://localhost:8080 --users 1000 --duration 60 --ramp 15

# With WebSocket testing
python testing/stress_test.py http://localhost:8080 --users 50 --duration 30 --ws

# Verbose output (all endpoints)
python testing/stress_test.py http://localhost:8080 --users 100 -v

# Full test (all features)
python testing/stress_test.py http://localhost:8080 --users 500 --duration 60 --ws -v
```

### Output
The stress test produces a formatted summary including:
- **Test Configuration**: Users, duration, ramp-up time
- **Overall Summary**: Total requests, success rate, response times (avg, median, P95, P99), RPS
- **Endpoint Summary**: Grouped statistics for Health, Leaderboard, Profile, Registration, Login
- **WebSocket Summary**: Connection and message stats (when `--ws` enabled)
- **Verbose Breakdown**: Per-endpoint details (when `-v` enabled)

### Sample Output
```
┌──────────────────────────────────────────────────┐
│ OVERALL SUMMARY                                │
├─────────────────────────┬────────────────────────┤
│ Total Requests          │                 143488 │
│ Success Rate            │                 100.0% │
│ Avg Response            │               58.2 ms │
│ Peak RPS                │                   2834 │
└─────────────────────────┴────────────────────────┘
```

### What's Tested
- **HTTP Endpoints**: Health check, leaderboards, user profiles, user count, registration, login
- **WebSocket**: Connection establishment, queue_me message, server response (with `--ws`)
- **Auto-cleanup**: Test users are automatically deleted after the test

## Docker Testing

```bash
# Start services
docker-compose up -d

# Run tests
python testing/integration_test.py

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
| WebSocket test fails | Ensure `websockets` package is installed |
| High failure rate | Reduce `--users` or increase `--ramp` time |

## Adding Tests
To add custom tests, define new methods in `integration_test.py` similar to existing ones, and call them in the `run_tests` method.
