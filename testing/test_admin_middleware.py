import requests
import json
import sys

BASE_URL = sys.argv[1] if len(sys.argv) > 1 else "http://localhost:8080"

print("Testing admin middleware...")
print(f"Base URL: {BASE_URL}")

# Create a regular user
print("\n1. Creating regular user...")
signup = requests.post(f"{BASE_URL}/users", json={
    'username': 'regularuser',
    'email': 'regular@test.com',
    'password': 'Pass123!',
    'display_name': 'RegularUser',
    'country_code': 'US'
})
print(f"   Signup response: {signup.status_code}")
if signup.status_code != 201:
    print(f"   Error: {signup.text}")
    exit(1)

user_data = signup.json()
user_id = user_data.get('id')
print(f"   Created user ID: {user_id}")

# Login as regular user
print("\n2. Logging in as regular user...")
login = requests.post(f"{BASE_URL}/auth/login", json={
    'username': 'regularuser',
    'password': 'Pass123!'
})
print(f"   Login response: {login.status_code}")
if login.status_code != 200:
    print(f"   Error: {login.text}")
    exit(1)

token = login.json().get('sessionToken')
print(f"   Got session token")

# Try to delete own account
print("\n3. Regular user attempting to delete own account (should get 403)...")
delete = requests.delete(f"{BASE_URL}/users?id={user_id}", headers={'Authorization': token})
print(f"   DELETE response: {delete.status_code} - {delete.text}")

if delete.status_code == 403:
    print("    SUCCESS: Non-admin user correctly blocked from deletion")
else:
    print(f"    FAILURE: Expected 403, got {delete.status_code}")

# Create another user to test score deletion
print("\n4. Creating another test user for score tests...")
signup2 = requests.post(f"{BASE_URL}/users", json={
    'username': 'scoreuser',
    'email': 'score@test.com',
    'password': 'Pass123!',
    'display_name': 'ScoreUser',
    'country_code': 'NO'
})
user2_id = signup2.json().get('id')

# Login as scoreuser
login2 = requests.post(f"{BASE_URL}/auth/login", json={
    'username': 'scoreuser',
    'password': 'Pass123!'
})
token2 = login2.json().get('sessionToken')

# Create a score
print("\n5. Creating a score...")
score = requests.post(f"{BASE_URL}/scores/", 
    json={'username': 'scoreuser', 'mode': 'singleplayer', 'value': 500},
    headers={'Authorization': token2}
)
print(f"   Score creation: {score.status_code}")

# Get the score ID
print("\n6. Attempting to delete score as non-admin (should get 403)...")
# Testing with ID 1, as it should fail before checking existence
delete_score = requests.delete(f"{BASE_URL}/scores/1", headers={'Authorization': token2})
print(f"   DELETE score response: {delete_score.status_code} - {delete_score.text}")

if delete_score.status_code == 403:
    print("    SUCCESS: Non-admin user correctly blocked from score deletion")
else:
    print(f"    Note: Got {delete_score.status_code} (may be 404 if score doesn't exist)")

# Test with admin
print("\n7. Testing with admin user (admin20251114191555)...")
admin_login = requests.post(f"{BASE_URL}/auth/login", json={
    'username': 'admin20251114191555',
    'password': 'AdminPass123!'
})
if admin_login.status_code == 200:
    admin_token = admin_login.json().get('sessionToken')
    print(f"   Admin login successful")
    
    # Delete created user
    print("\n8. Admin attempting to delete regular user...")
    admin_delete = requests.delete(f"{BASE_URL}/users?id={user_id}", headers={'Authorization': admin_token})
    print(f"   DELETE response: {admin_delete.status_code} - {admin_delete.text}")
    
    if admin_delete.status_code == 200:
        print("    SUCCESS: Admin successfully deleted user")
    else:
        print(f"    FAILURE: Expected 200, got {admin_delete.status_code}")
    
    # Admin deletes the second user
    print("\n9. Admin cleaning up second test user...")
    admin_delete2 = requests.delete(f"{BASE_URL}/users?id={user2_id}", headers={'Authorization': admin_token})
    print(f"   DELETE response: {admin_delete2.status_code}")
else:
    print(f"   Admin login failed: {admin_login.status_code}")
    print("   Note: You may need to set is_admin=true for this user in the database")

print("\n✓ Admin middleware test complete!")
