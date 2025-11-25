

import requests
import json
import sys
from typing import Dict, Any, Optional
from datetime import datetime


class Colors:
    GREEN = '\033[92m'
    RED = '\033[91m'
    YELLOW = '\033[93m'
    BLUE = '\033[94m'
    RESET = '\033[0m'
    BOLD = '\033[1m'


class IntegrationTest:
    def __init__(self, base_url: str = "http://localhost:8080"):
        self.base_url = base_url.rstrip('/') + '/v1'
        self.passed = 0
        self.failed = 0
        self.test_username = f"test{datetime.now().strftime('%m%d%H%M')}"
        self.admin_username = f"adm{datetime.now().strftime('%m%d%H%M')}"
        self.test_password = "TestPassword123!"
        self.admin_password = "AdminPass123!"
        self.test_token = None
        self.admin_token = None
        self.created_user_id = None
        self.created_admin_id = None
        self.created_score_ids = []

    def log(self, message: str, level: str = "INFO"):
        colors = {
            "INFO": Colors.BLUE,
            "PASS": Colors.GREEN,
            "FAIL": Colors.RED,
            "WARN": Colors.YELLOW
        }
        color = colors.get(level, Colors.RESET)
        print(f"{color}[{level}]{Colors.RESET} {message}")

    def test(self, name: str, method: str, endpoint: str, 
             expected_status: int = 200, data: Optional[Dict] = None,
             params: Optional[Dict] = None, headers: Optional[Dict] = None,
             track_response: bool = False) -> Optional[Dict]:
        url = f"{self.base_url}{endpoint}"
        self.log(f"\n{Colors.BOLD}Testing: {name}{Colors.RESET}")
        self.log(f"  → {method} {endpoint}")

        try:
            kwargs = {}
            if data:
                kwargs['json'] = data
                self.log(f" Payload: {json.dumps(data)}")
            if params:
                kwargs['params'] = params
                self.log(f" Params: {params}")
            if headers:
                kwargs['headers'] = headers

            response = requests.request(method, url, **kwargs, timeout=10)

            if response.status_code == expected_status:
                self.log(f"\tStatus: {response.status_code}", "PASS")

                json_data = None
                try:
                    if response.text:
                        json_data = response.json()
                        self.log(f" Response: {json.dumps(json_data, indent=2)[:200]}...")
                except:
                    self.log(f"\tResponse: {response.text[:200]}")
                
                self.passed += 1
                return json_data if track_response else True
            else:
                self.log(f"\tExpected {expected_status}, got {response.status_code}", "FAIL")
                self.log(f"\tResponse: {response.text[:200]}", "FAIL")
                self.failed += 1
                return None

        except requests.exceptions.ConnectionError:
            self.log(f"\tConnection failed - is the server running at {self.base_url}?", "FAIL")
            self.failed += 1
            return None
        except Exception as e:
            self.log(f"\tError: {str(e)}", "FAIL")
            self.failed += 1
            return None


    def run_health_checks(self):
        '''Runs basic health check tests, ensuring the service is up'''        
        self.log(f"\n{Colors.BOLD}HEALTH CHECKS{Colors.RESET}")

        self.test(
            "Health endpoint",
            "GET", "/health",
            expected_status=200
        )

        self.test(
            "Health endpoint HEAD",
            "HEAD", "/health",
            expected_status=200
        )

    def create_test_user(self):
        self.log(f"\n{Colors.BOLD}SETUP - CREATE TEST USER{Colors.RESET}")

        response = self.test(
            "Create test user",
            "POST", "/users",
            expected_status=201,
            data={
                "username": self.test_username,
                "email": f"{self.test_username}@test.com",
                "password": self.test_password,
                "display_name": "TestUser",
                "country_code": "NO"
            },
            track_response=True
        )
        if response and 'id' in response:
            self.created_user_id = response['id']
            self.log(f"  Created user ID: {self.created_user_id}", "INFO")

            # Get auth token
            try:
                url = f"{self.base_url}/auth/login"
                response = requests.post(url, json={
                    "username": self.test_username,
                    "password": self.test_password
                }, timeout=10)
                if response.status_code == 200:
                    data = response.json()
                    self.test_token = data.get('sessionToken')
                    self.log(f"  User login successful", "PASS")
                else:
                    self.log(f"  User login failed: {response.status_code}", "WARN")
            except Exception as e:
                self.log(f"  Error during user login: {str(e)}", "WARN")

    def create_admin_user(self):
        """Create admin user and get auth token for cleanup operations"""
        self.log(f"\n{Colors.BOLD}SETUP - CREATE ADMIN USER{Colors.RESET}")

        # Create admin user
        response = self.test(
            "Create admin user",
            "POST", "/users",
            expected_status=201,
            data={
                "username": self.admin_username,
                "email": f"{self.admin_username}@test.com",
                "password": self.admin_password,
                "display_name": "AdminUser",
                "country_code": "US"
            },
            track_response=True
        )
        if response and 'id' in response:
            self.created_admin_id = response['id']
            self.log(f"  Created admin user ID: {self.created_admin_id}", "INFO")

            # Set admin flag
            self.log(f"  Note: Admin flag must be set manually in database", "INFO")
            self.log(f"  SQL: UPDATE users SET is_admin = true WHERE username = '{self.admin_username}';", "INFO")

            # Get auth token
            try:
                url = f"{self.base_url}/auth/login"
                response = requests.post(url, json={
                    "username": self.admin_username,
                    "password": self.admin_password
                }, timeout=10)
                
                if response.status_code == 200:
                    data = response.json()
                    self.admin_token = data.get('sessionToken')
                    self.log(f"  Admin login successful", "PASS")
                else:
                    self.log(f"  Admin login failed: {response.status_code}", "WARN")
            except Exception as e:
                self.log(f"  Error during admin login: {str(e)}", "WARN")

    def run_score_tests(self):
        self.log(f"\n{Colors.BOLD}SCORE ENDPOINTS{Colors.RESET}")


        headers = {"Authorization": self.test_token} if self.test_token else {}

        response = self.test(
            "Create singleplayer score",
            "POST", "/scores/",
            expected_status=201,
            data={
                "username": self.test_username,
                "mode": "singleplayer",
                "value": 1250
            },
            headers=headers,
            track_response=True
        )
        if response and 'id' in response:
            self.created_score_ids.append(response['id'])

        response = self.test(
            "Create multiplayer score",
            "POST", "/scores/",
            expected_status=201,
            data={
                "username": self.test_username,
                "mode": "multiplayer",
                "value": 2100
            },
            headers=headers,
            track_response=True
        )
        if response and 'id' in response:
            self.created_score_ids.append(response['id'])

        self.test(
            "Create score with missing fields",
            "POST", "/scores/",
            expected_status=400,
            data={
                "username": self.test_username
                # Missing mode and value
            },
            headers=headers
        )

        self.test(
            "Create score with negative value",
            "POST", "/scores/",
            expected_status=400,
            data={
                "username": self.test_username,
                "mode": "singleplayer",
                "value": -100
            },
            headers=headers
        )

    def run_leaderboard_tests(self):
        '''Runs tests for leaderboard endpoints'''
        self.log(f"\n{Colors.BOLD}LEADERBOARD ENDPOINTS{Colors.RESET}")

        self.test(
            "Get daily singleplayer leaderboard",
            "GET", "/leaderboard/dailyscores/",
            expected_status=200,
            params={"mode": "singleplayer", "limit": "10"}
        )

        self.test(
            "Get daily multiplayer leaderboard",
            "GET", "/leaderboard/dailyscores/",
            expected_status=200,
            params={"mode": "multiplayer", "limit": "10"}
        )

        self.test(
            "Get monthly leaderboard",
            "GET", "/leaderboard/monthlyscores/",
            expected_status=200,
            params={"mode": "singleplayer", "limit": "20"}
        )

        self.test(
            "Get yearly leaderboard",
            "GET", "/leaderboard/yearlyscores/",
            expected_status=200,
            params={"mode": "multiplayer", "limit": "15"}
        )

        self.test(
            "Get friends leaderboard",
            "GET", "/leaderboard/friends/",
            expected_status=200,
            params={"username": self.test_username, "limit": "10"}
        )

        self.test(
            "Get leaderboard with invalid mode",
            "GET", "/leaderboard/dailyscores/",
            expected_status=400,
            params={"mode": "invalid_mode", "limit": "10"}
        )

        self.test(
            "Get leaderboard with invalid period",
            "GET", "/leaderboard/invalidperiod/",
            expected_status=400,
            params={"mode": "singleplayer"}
        )

        self.test(
            "Get leaderboard with limit over 100",
            "GET", "/leaderboard/dailyscores/",
            expected_status=200,
            params={"mode": "singleplayer", "limit": "500"}
        )

        self.test(
            "Get leaderboard with negative limit",
            "GET", "/leaderboard/dailyscores/",
            expected_status=200,
            params={"mode": "singleplayer", "limit": "-5"}
        )

    def run_profile_tests(self):
        '''Runs tests for profile endpoints'''
        self.log(f"\n{Colors.BOLD}PROFILE ENDPOINTS{Colors.RESET}")

        self.test(
            "Get user profile",
            "GET", f"/profile/{self.test_username}/",
            expected_status=200
        )

        self.test(
            "Get non-existent user profile",
            "GET", "/profile/nonexistent_user_12345/",
            expected_status=404
        )

    def run_edge_case_tests(self):
        '''Runs edge case tests for various endpoints'''
        self.log(f"\n{Colors.BOLD}EDGE CASES{Colors.RESET}")

        # Test token for authenticated requests
        headers = {"Authorization": self.test_token} if self.test_token else {}

        self.test(
            "Get leaderboard with cursor",
            "GET", "/leaderboard/dailyscores/",
            expected_status=200,
            params={"mode": "singleplayer", "limit": "5", "cursor": "0"}
        )

        self.test(
            "Get custom mode leaderboard",
            "GET", "/leaderboard/dailyscores/",
            expected_status=200,
            params={"mode": "custom", "limit": "10"}
        )

        self.test(
            "Get leaderboard with default limit",
            "GET", "/leaderboard/dailyscores/",
            expected_status=200,
            params={"mode": "singleplayer"}
        )

        self.test(
            "Create score with value 0",
            "POST", "/scores/",
            expected_status=201,
            data={
                "username": self.test_username,
                "mode": "singleplayer",
                "value": 0
            },
            headers=headers,
            track_response=True
        )

        self.test(
            "Create score with high value",
            "POST", "/scores/",
            expected_status=201,
            data={
                "username": self.test_username,
                "mode": "multiplayer",
                "value": 999999
            },
            headers=headers,
            track_response=True
        )

    def cleanup(self):
        '''Cleans up any created test data to maintain a clean state'''
        self.log(f"\n{Colors.BOLD}CLEANUP{Colors.RESET}")

        cleanup_passed = 0
        cleanup_failed = 0

        if self.created_user_id and not self.test_username.startswith("test"):
            self.log(f"\tSAFETY: Skipping cleanup - username doesn't match test pattern: {self.test_username}", "WARN")
            self.log(f"\tManual cleanup may be needed for user ID: {self.created_user_id}", "WARN")
            return

        if self.created_user_id:
            try:
                url = f"{self.base_url}/users?id={self.created_user_id}"
                headers = {"Authorization": self.admin_token} if self.admin_token else {}
                response = requests.delete(url, headers=headers, timeout=10)
                if response.status_code == 200:
                    self.log(f"\tDeleted user ID: {self.created_user_id} ({self.test_username})", "PASS")
                    self.log(f"\tScores automatically deleted via CASCADE", "INFO")
                    cleanup_passed += 1
                    self.created_score_ids.clear()
                elif response.status_code == 403:
                    self.log(f"\tCannot delete user, admin privileges required (403)", "WARN")
                    self.log(f"\tRun: docker exec -it db psql -U myuser -d mydatabase -c \"UPDATE users SET is_admin=true WHERE username='{self.admin_username}'; DELETE FROM users WHERE id={self.created_user_id};\"", "INFO")
                    cleanup_failed += 1
                elif response.status_code == 404:
                    self.log(f"\tUser already deleted or doesn't exist", "WARN")
                else:
                    self.log(f"\tFailed to delete user ID {self.created_user_id}: {response.status_code}", "WARN")
                    self.log(f"\tResponse: {response.text[:200]}", "WARN")
                    cleanup_failed += 1
            except Exception as e:
                self.log(f"\tError deleting user ID {self.created_user_id}: {str(e)}", "WARN")
                cleanup_failed += 1

        # Delete admin user
        if self.created_admin_id:
            try:
                url = f"{self.base_url}/users?id={self.created_admin_id}"
                headers = {"Authorization": self.admin_token} if self.admin_token else {}
                response = requests.delete(url, headers=headers, timeout=10)
                if response.status_code == 200:
                    self.log(f"\tDeleted admin user ID: {self.created_admin_id} ({self.admin_username})", "PASS")
                    cleanup_passed += 1
            except Exception as e:
                self.log(f"\tError deleting admin ID {self.created_admin_id}: {str(e)}", "WARN")

        for score_id in self.created_score_ids:
            try:
                url = f"{self.base_url}/scores/{score_id}"
                headers = {"Authorization": self.admin_token} if self.admin_token else {}
                response = requests.delete(url, headers=headers, timeout=10)
                if response.status_code == 200:
                    self.log(f"\tDeleted score ID: {score_id}", "PASS")
                    cleanup_passed += 1
                elif response.status_code == 404:
                    self.log(f"\tScore ID {score_id} already deleted (CASCADE)", "INFO")
                else:
                    self.log(f"\tFailed to delete score ID {score_id}: {response.status_code}", "WARN")
                    cleanup_failed += 1
            except Exception as e:
                self.log(f"\tError deleting score ID {score_id}: {str(e)}", "WARN")
                cleanup_failed += 1

        if cleanup_passed > 0:
            self.log(f"\nCleaned up {cleanup_passed} item(s)", "PASS")
        if cleanup_failed > 0:
            self.log(f"\tFailed to clean up {cleanup_failed} item(s) - manual cleanup may be needed", "WARN")

    def run_all(self):
        self.log(f"{Colors.BOLD}{'='*60}{Colors.RESET}")
        self.log(f"{Colors.BOLD}REFLEX RUSH BACKEND - INTEGRATION TEST SUITE{Colors.RESET}")
        self.log(f"{Colors.BOLD}{'='*60}{Colors.RESET}")
        self.log(f"Base URL: {self.base_url}")
        self.log(f"Test User: {self.test_username}")

        self.run_health_checks()
        self.create_admin_user()
        self.create_test_user()
        self.run_score_tests()
        self.run_leaderboard_tests()
        self.run_profile_tests()
        self.run_edge_case_tests()

        self.cleanup()

        self.log(f"{Colors.BOLD}TEST SUMMARY{Colors.RESET}")
        total = self.passed + self.failed
        success_rate = (self.passed / total * 100) if total > 0 else 0

        self.log(f"Total Tests: {total}")
        self.log(f"Passed: {self.passed}", "PASS")
        self.log(f"Failed: {self.failed}", "FAIL" if self.failed > 0 else "INFO")
        self.log(f"Success Rate: {success_rate:.1f}%", 
                "PASS" if success_rate >= 80 else "WARN")

        return 0 if self.failed == 0 else 1


def main():
    base_url = sys.argv[1] if len(sys.argv) > 1 else "http://localhost:8080"

    tester = IntegrationTest(base_url)
    exit_code = tester.run_all()

    sys.exit(exit_code)


if __name__ == "__main__":
    main()
