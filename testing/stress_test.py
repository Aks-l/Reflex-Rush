#!/usr/bin/env python3
"""
Stress test for Reflex Rush backend API.
Measures response times under concurrent load.

Usage:
    python stress_test.py [base_url] [--users N] [--duration S] [--ramp R] [-v]

Examples:
    python stress_test.py http://localhost:8080
    python stress_test.py http://localhost:8080 --users 50 --duration 30
    python stress_test.py http://10.212.26.190:8080 --users 100 --duration 60 --ramp 10
    python stress_test.py http://localhost:8080 --users 10 --ws  # Include WebSocket testing
"""

import argparse
import asyncio
import aiohttp
import time
import random
import string
import statistics
import json
from dataclasses import dataclass, field
from typing import Optional
from collections import defaultdict

try:
    import websockets
    WEBSOCKETS_AVAILABLE = True
except ImportError:
    WEBSOCKETS_AVAILABLE = False


@dataclass
class RequestResult:
    endpoint: str
    method: str
    status: int
    response_time_ms: float
    error: Optional[str] = None


@dataclass
class EndpointStats:
    requests: int = 0
    successes: int = 0
    failures: int = 0
    response_times: list = field(default_factory=list)
    errors: list = field(default_factory=list)

    def add(self, result: RequestResult):
        self.requests += 1
        self.response_times.append(result.response_time_ms)
        if result.error or result.status >= 400:
            self.failures += 1
            if result.error:
                self.errors.append(result.error)
        else:
            self.successes += 1

    def summary(self) -> dict:
        if not self.response_times:
            return {"requests": 0}
        
        sorted_times = sorted(self.response_times)
        return {
            "requests": self.requests,
            "successes": self.successes,
            "failures": self.failures,
            "success_rate": f"{(self.successes / self.requests * 100):.1f}%",
            "min_ms": f"{min(sorted_times):.1f}",
            "max_ms": f"{max(sorted_times):.1f}",
            "avg_ms": f"{statistics.mean(sorted_times):.1f}",
            "median_ms": f"{statistics.median(sorted_times):.1f}",
            "p95_ms": f"{sorted_times[int(len(sorted_times) * 0.95)]:.1f}" if len(sorted_times) >= 20 else "N/A",
            "p99_ms": f"{sorted_times[int(len(sorted_times) * 0.99)]:.1f}" if len(sorted_times) >= 100 else "N/A",
        }


class StressTest:
    def __init__(self, base_url: str, num_users: int, duration_sec: int, ramp_up_sec: int, verbose: bool = False, test_websocket: bool = False):
        self.base_url = base_url.rstrip('/')
        self.num_users = num_users
        self.duration_sec = duration_sec
        self.ramp_up_sec = ramp_up_sec
        self.verbose = verbose
        self.test_websocket = test_websocket
        self.stats: dict[str, EndpointStats] = defaultdict(EndpointStats)
        self.ws_stats: dict[str, EndpointStats] = defaultdict(EndpointStats)  # WebSocket stats
        self.running = True
        self.test_users: list[dict] = []
        self.requests_per_second: list[int] = []
        self._req_count_current_sec = 0
        self._last_sec = 0
        self.max_response_time_ms: float = 0.0
        self.max_response_endpoint: str = ""

    def _random_string(self, length: int = 8) -> str:
        return ''.join(random.choices(string.ascii_lowercase + string.digits, k=length))

    async def _make_request(
        self,
        session: aiohttp.ClientSession,
        method: str,
        endpoint: str,
        json_data: dict = None,
        headers: dict = None
    ) -> RequestResult:
        url = f"{self.base_url}{endpoint}"
        start = time.perf_counter()
        error = None
        status = 0

        try:
            async with session.request(method, url, json=json_data, headers=headers, timeout=aiohttp.ClientTimeout(total=30)) as resp:
                status = resp.status
                await resp.read()
        except asyncio.TimeoutError:
            error = "timeout"
            status = 0
        except aiohttp.ClientError as e:
            error = str(e)[:50]
            status = 0
        except Exception as e:
            error = str(e)[:50]
            status = 0

        elapsed_ms = (time.perf_counter() - start) * 1000
        result = RequestResult(endpoint, method, status, elapsed_ms, error)
        
        # Track max response time
        if elapsed_ms > self.max_response_time_ms:
            self.max_response_time_ms = elapsed_ms
            self.max_response_endpoint = f"{method} {endpoint}"
        
        # Track request rate
        current_sec = int(time.time())
        if current_sec != self._last_sec:
            if self._last_sec != 0:
                self.requests_per_second.append(self._req_count_current_sec)
            self._req_count_current_sec = 0
            self._last_sec = current_sec
        self._req_count_current_sec += 1

        # Record stats
        key = f"{method} {endpoint.split('?')[0]}"  # Strip query params for grouping
        self.stats[key].add(result)

        return result

    async def _setup_test_user(self, session: aiohttp.ClientSession, user_id: int) -> Optional[dict]:
        """Create a test user for the stress test."""
        username = f"st{user_id}{self._random_string(4)}"[:12]  # Max 12 chars, alphanumeric only
        password = self._random_string(12)
        email = f"{username}@test.local"
        
        # Register user
        result = await self._make_request(
            session, "POST", "/v1/users",
            json_data={
                "username": username,
                "password": password,
                "email": email,
                "country_code": "NO"
            }
        )
        
        if result.status != 201:
            return None

        # Login to get token
        url = f"{self.base_url}/v1/auth/login"
        start = time.perf_counter()
        try:
            async with session.post(url, json={"username": username, "password": password}, timeout=aiohttp.ClientTimeout(total=30)) as resp:
                elapsed_ms = (time.perf_counter() - start) * 1000
                if resp.status != 200:
                    return None
                data = await resp.json()
                token = data.get("sessionToken", "")
                # Record the login request in stats
                self.stats["POST /v1/auth/login"].add(RequestResult("/v1/auth/login", "POST", 200, elapsed_ms))
        except Exception:
            return None

        return {"username": username, "password": password, "token": token}

    async def _test_websocket_connection(self, user: dict) -> bool:
        """Test WebSocket connection and basic messaging."""
        if not WEBSOCKETS_AVAILABLE:
            return False
        
        ws_url = self.base_url.replace("http://", "ws://").replace("https://", "wss://")
        ws_url = f"{ws_url}/v1/ws/match"
        
        start = time.perf_counter()
        try:
            # WebSocket requires auth token - we'll test basic connection
            async with websockets.connect(
                ws_url,
                additional_headers={"Authorization": user.get("token", "")},
                close_timeout=5
            ) as ws:
                elapsed_ms = (time.perf_counter() - start) * 1000
                result = RequestResult("WS /v1/ws/match", "CONNECT", 101, elapsed_ms)
                self.ws_stats["WS CONNECT"].add(result)
                
                # Send queue_me message
                start = time.perf_counter()
                await ws.send(json.dumps({"type": "queue_me", "game_mode": "casual"}))
                elapsed_ms = (time.perf_counter() - start) * 1000
                result = RequestResult("WS queue_me", "SEND", 200, elapsed_ms)
                self.ws_stats["WS SEND queue_me"].add(result)
                
                # Wait briefly for response
                start = time.perf_counter()
                try:
                    msg = await asyncio.wait_for(ws.recv(), timeout=2.0)
                    elapsed_ms = (time.perf_counter() - start) * 1000
                    result = RequestResult("WS recv", "RECV", 200, elapsed_ms)
                    self.ws_stats["WS RECV"].add(result)
                except asyncio.TimeoutError:
                    elapsed_ms = (time.perf_counter() - start) * 1000
                    result = RequestResult("WS recv", "RECV", 408, elapsed_ms, "timeout")
                    self.ws_stats["WS RECV"].add(result)
                
                # Send dequeue
                await ws.send(json.dumps({"type": "dequeue"}))
                
                return True
        except Exception as e:
            elapsed_ms = (time.perf_counter() - start) * 1000
            result = RequestResult("WS /v1/ws/match", "CONNECT", 0, elapsed_ms, str(e)[:50])
            self.ws_stats["WS CONNECT"].add(result)
            return False

    async def _virtual_user(self, session: aiohttp.ClientSession, user_id: int, start_delay: float):
        """Simulate a virtual user making requests."""
        await asyncio.sleep(start_delay)  # Ramp-up delay
        
        # Setup user
        user = await self._setup_test_user(session, user_id)
        if user:
            self.test_users.append(user)

        while self.running:
            # Randomize request patterns to simulate real usage
            # Focus on public endpoints that don't require auth
            action = random.choices(
                ["leaderboard", "profile", "health", "user_count"],
                weights=[40, 30, 20, 10]
            )[0]

            try:
                if action == "leaderboard":
                    period = random.choice(["dailyscores", "monthlyscores", "yearlyscores"])
                    mode = random.choice(["singleplayer", "multiplayer", "custom"])
                    await self._make_request(session, "GET", f"/v1/leaderboard/{period}/?mode={mode}")
                
                elif action == "profile" and user:
                    # Profile endpoint: /v1/profile/{username}/
                    await self._make_request(session, "GET", f"/v1/profile/{user['username']}/")
                
                elif action == "health":
                    await self._make_request(session, "GET", "/v1/health")
                
                elif action == "user_count":
                    await self._make_request(session, "GET", "/v1/users/count")

            except Exception:
                pass  # Errors are already tracked

            # Random delay between requests (50-500ms)
            await asyncio.sleep(random.uniform(0.05, 0.5))
            
            # Occasionally test WebSocket if enabled
            if self.test_websocket and user and random.random() < 0.05:  # 5% chance
                await self._test_websocket_connection(user)

    async def _cleanup_test_users(self, session: aiohttp.ClientSession):
        """Delete test users created during the test."""
        print(f"\nCleaning up {len(self.test_users)} test users...")
        for user in self.test_users:
            try:
                await self._make_request(
                    session, "DELETE", f"/v1/users/{user['username']}",
                    json_data={"password": user["password"]}
                )
            except Exception:
                pass

    async def run(self):
        """Run the stress test."""
        print(f"=" * 60)
        print(f"STRESS TEST: {self.base_url}")
        print(f"=" * 60)
        print(f"Virtual Users: {self.num_users}")
        print(f"Duration: {self.duration_sec}s")
        print(f"Ramp-up: {self.ramp_up_sec}s")
        print(f"=" * 60)
        print()

        connector = aiohttp.TCPConnector(limit=self.num_users * 2, limit_per_host=self.num_users * 2)
        async with aiohttp.ClientSession(connector=connector) as session:
            # Health check first
            print("Checking backend health...")
            result = await self._make_request(session, "GET", "/v1/health")
            if result.status != 200:
                print(f"Backend not healthy! Status: {result.status}, Error: {result.error}")
                return
            print("Backend is healthy\n")

            # Start virtual users with ramp-up
            print(f"Starting {self.num_users} virtual users...")
            start_time = time.time()
            
            tasks = []
            for i in range(self.num_users):
                delay = (i / self.num_users) * self.ramp_up_sec
                task = asyncio.create_task(self._virtual_user(session, i, delay))
                tasks.append(task)

            # Progress reporting
            while time.time() - start_time < self.duration_sec:
                elapsed = int(time.time() - start_time)
                total_reqs = sum(s.requests for s in self.stats.values())
                rps = total_reqs / max(elapsed, 1)
                print(f"\r⏱️  {elapsed}/{self.duration_sec}s | Requests: {total_reqs} | RPS: {rps:.1f}", end="", flush=True)
                await asyncio.sleep(1)

            # Stop all users
            self.running = False
            print("\n\nStopping virtual users...")
            
            # Wait for tasks to complete (with timeout)
            await asyncio.wait_for(
                asyncio.gather(*tasks, return_exceptions=True),
                timeout=10
            )

            # Cleanup
            await self._cleanup_test_users(session)

        self._print_results()

    def _print_results(self):
        """Print test results."""
        print()
        print("=" * 80)
        print("STRESS TEST RESULTS")
        print("=" * 80)

        # Aggregate HTTP stats (excluding DELETE cleanup)
        http_stats = {k: v for k, v in self.stats.items() if not k.startswith("DELETE /v1/users/")}
        total_requests = sum(s.requests for s in http_stats.values())
        total_successes = sum(s.successes for s in http_stats.values())
        total_failures = sum(s.failures for s in http_stats.values())
        all_times = []
        for s in http_stats.values():
            all_times.extend(s.response_times)

        # Group endpoints by type for summary
        endpoint_groups = {
            "Health Check": ["GET /v1/health"],
            "Leaderboard": [k for k in http_stats if "leaderboard" in k.lower()],
            "User Profile": [k for k in http_stats if "profile" in k.lower()],
            "User Count": ["GET /v1/users/count"],
            "Registration": ["POST /v1/users"],
            "Login": ["POST /v1/auth/login"],
        }

        # ============== TEST CONFIGURATION TABLE ==============
        print()
        print("┌" + "─" * 40 + "┐")
        print("│" + " TEST CONFIGURATION".ljust(40) + "│")
        print("├" + "─" * 20 + "┬" + "─" * 19 + "┤")
        print(f"│ {'Base URL':<18} │ {self.base_url:<17} │")
        print(f"│ {'Virtual Users':<18} │ {self.num_users:<17} │")
        print(f"│ {'Duration':<18} │ {self.duration_sec:<14} sec │")
        print(f"│ {'Ramp-up Time':<18} │ {self.ramp_up_sec:<14} sec │")
        print("└" + "─" * 20 + "┴" + "─" * 19 + "┘")

        # ============== OVERALL SUMMARY TABLE ==============
        print()
        print("┌" + "─" * 50 + "┐")
        print("│" + " OVERALL SUMMARY".ljust(50) + "│")
        print("├" + "─" * 25 + "┬" + "─" * 24 + "┤")
        print(f"│ {'Total Requests':<23} │ {total_requests:>22} │")
        print(f"│ {'Successes':<23} │ {total_successes:>22} │")
        print(f"│ {'Failures':<23} │ {total_failures:>22} │")
        success_rate = f"{(total_successes / max(total_requests, 1) * 100):.1f}%"
        print(f"│ {'Success Rate':<23} │ {success_rate:>22} │")
        print("├" + "─" * 25 + "┼" + "─" * 24 + "┤")
        
        if all_times:
            sorted_all = sorted(all_times)
            print(f"│ {'Avg Response':<23} │ {statistics.mean(all_times):>18.1f} ms │")
            print(f"│ {'Median Response':<23} │ {statistics.median(all_times):>18.1f} ms │")
            print(f"│ {'Min Response':<23} │ {min(all_times):>18.1f} ms │")
            print(f"│ {'Max Response':<23} │ {max(all_times):>18.1f} ms │")
            if len(sorted_all) >= 20:
                print(f"│ {'P95 Response':<23} │ {sorted_all[int(len(sorted_all) * 0.95)]:>18.1f} ms │")
            if len(sorted_all) >= 100:
                print(f"│ {'P99 Response':<23} │ {sorted_all[int(len(sorted_all) * 0.99)]:>18.1f} ms │")
        print("├" + "─" * 25 + "┼" + "─" * 24 + "┤")

        if self.requests_per_second:
            print(f"│ {'Avg RPS':<23} │ {statistics.mean(self.requests_per_second):>22.1f} │")
            print(f"│ {'Peak RPS':<23} │ {max(self.requests_per_second):>22} │")
        print("└" + "─" * 25 + "┴" + "─" * 24 + "┘")

        # ============== SLOWEST REQUEST ==============
        print()
        print(f"SLOWEST REQUEST: {self.max_response_time_ms:.1f} ms on {self.max_response_endpoint}")

        # ============== ENDPOINT SUMMARY TABLE ==============
        print()
        print("┌" + "─" * 78 + "┐")
        print("│" + " ENDPOINT SUMMARY".ljust(78) + "│")
        print("├" + "─" * 22 + "┬" + "─" * 8 + "┬" + "─" * 8 + "┬" + "─" * 10 + "┬" + "─" * 10 + "┬" + "─" * 15 + "┤")
        print(f"│ {'Endpoint':<20} │ {'Reqs':>6} │ {'OK%':>6} │ {'Avg':>8} │ {'P95':>8} │ {'Max':>13} │")
        print("├" + "─" * 22 + "┼" + "─" * 8 + "┼" + "─" * 8 + "┼" + "─" * 10 + "┼" + "─" * 10 + "┼" + "─" * 15 + "┤")

        for group_name, endpoints in endpoint_groups.items():
            # Aggregate stats for this group
            group_reqs = 0
            group_successes = 0
            group_times = []
            for ep in endpoints:
                if ep in http_stats:
                    group_reqs += http_stats[ep].requests
                    group_successes += http_stats[ep].successes
                    group_times.extend(http_stats[ep].response_times)
            
            if group_reqs == 0:
                continue
            
            success_pct = f"{(group_successes / group_reqs * 100):.1f}%"
            avg_ms = f"{statistics.mean(group_times):.1f}ms" if group_times else "N/A"
            sorted_times = sorted(group_times)
            p95 = f"{sorted_times[int(len(sorted_times) * 0.95)]:.1f}ms" if len(sorted_times) >= 20 else "N/A"
            max_ms = f"{max(group_times):.1f}ms" if group_times else "N/A"
            
            print(f"│ {group_name:<20} │ {group_reqs:>6} │ {success_pct:>6} │ {avg_ms:>8} │ {p95:>8} │ {max_ms:>13} │")

        print("└" + "─" * 22 + "┴" + "─" * 8 + "┴" + "─" * 8 + "┴" + "─" * 10 + "┴" + "─" * 10 + "┴" + "─" * 15 + "┘")

        # ============== WEBSOCKET STATS ==============
        if self.ws_stats:
            ws_total = sum(s.requests for s in self.ws_stats.values())
            ws_successes = sum(s.successes for s in self.ws_stats.values())
            print()
            print("┌" + "─" * 60 + "┐")
            print("│" + " 🔌 WEBSOCKET SUMMARY".ljust(60) + "│")
            print("├" + "─" * 25 + "┬" + "─" * 8 + "┬" + "─" * 8 + "┬" + "─" * 14 + "┤")
            print(f"│ {'Operation':<23} │ {'Reqs':>6} │ {'OK%':>6} │ {'Avg':>12} │")
            print("├" + "─" * 25 + "┼" + "─" * 8 + "┼" + "─" * 8 + "┼" + "─" * 14 + "┤")
            for op, stats in self.ws_stats.items():
                summary = stats.summary()
                avg = f"{float(summary['avg_ms']):.1f}ms" if summary['requests'] > 0 else "N/A"
                print(f"│ {op:<23} │ {summary['requests']:>6} │ {summary['success_rate']:>6} │ {avg:>12} │")
            print("└" + "─" * 25 + "┴" + "─" * 8 + "┴" + "─" * 8 + "┴" + "─" * 14 + "┘")

        # ============== VERBOSE: ALL ENDPOINTS ==============
        if self.verbose:
            print()
            print("┌" + "─" * 90 + "┐")
            print("│" + " DETAILED ENDPOINT BREAKDOWN (verbose)".ljust(90) + "│")
            print("├" + "─" * 44 + "┬" + "─" * 7 + "┬" + "─" * 7 + "┬" + "─" * 9 + "┬" + "─" * 9 + "┬" + "─" * 9 + "┤")
            print(f"│ {'Endpoint':<42} │ {'Reqs':>5} │ {'OK%':>5} │ {'Avg':>7} │ {'P95':>7} │ {'Max':>7} │")
            print("├" + "─" * 44 + "┼" + "─" * 7 + "┼" + "─" * 7 + "┼" + "─" * 9 + "┼" + "─" * 9 + "┼" + "─" * 9 + "┤")

            for endpoint, stats in sorted(http_stats.items(), key=lambda x: -x[1].requests):
                summary = stats.summary()
                ep_display = endpoint[:42] if len(endpoint) <= 42 else endpoint[:39] + "..."
                print(f"│ {ep_display:<42} │ {summary['requests']:>5} │ {summary['success_rate']:>5} │ "
                      f"{summary['avg_ms']:>5}ms │ {summary['p95_ms']:>5}ms │ {summary['max_ms']:>5}ms │")

            print("└" + "─" * 44 + "┴" + "─" * 7 + "┴" + "─" * 7 + "┴" + "─" * 9 + "┴" + "─" * 9 + "┴" + "─" * 9 + "┘")

        # ============== ERRORS ==============
        all_errors = []
        for endpoint, stats in self.stats.items():
            for error in stats.errors[:3]:
                all_errors.append(f"{endpoint}: {error}")
        
        if all_errors:
            print()
            print("ERRORS (sample):")
            for error in all_errors[:10]:
                print(f"   • {error}")

        print()
        print("=" * 80)


def main():
    parser = argparse.ArgumentParser(description="Stress test for Reflex Rush backend")
    parser.add_argument("base_url", nargs="?", default="http://localhost:8080",
                        help="Base URL of the backend (default: http://localhost:8080)")
    parser.add_argument("--users", "-u", type=int, default=20,
                        help="Number of concurrent virtual users (default: 20)")
    parser.add_argument("--duration", "-d", type=int, default=30,
                        help="Test duration in seconds (default: 30)")
    parser.add_argument("--ramp", "-r", type=int, default=5,
                        help="Ramp-up time in seconds (default: 5)")
    parser.add_argument("--verbose", "-v", action="store_true",
                        help="Show detailed per-endpoint breakdown")
    parser.add_argument("--ws", "--websocket", action="store_true",
                        help="Include WebSocket testing (requires 'websockets' package)")
    
    args = parser.parse_args()
    
    if args.ws and not WEBSOCKETS_AVAILABLE:
        print("WebSocket testing requested but 'websockets' package not installed.")
        print("   Install with: pip install websockets")
        print("   Continuing without WebSocket testing...\n")
        args.ws = False

    test = StressTest(
        base_url=args.base_url,
        num_users=args.users,
        duration_sec=args.duration,
        ramp_up_sec=args.ramp,
        verbose=args.verbose,
        test_websocket=args.ws
    )

    try:
        asyncio.run(test.run())
    except KeyboardInterrupt:
        print("\n\nTest interrupted by user")


if __name__ == "__main__":
    main()
