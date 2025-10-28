import requests
import json
import sys

# --- Configuration ---
# Set protocol to HTTP, keep port 8443
LOGIN_URL = "http://localhost:8080/login"
PROTECTED_URL = "http://localhost:8080/protected"

# Hardcoded credentials are removed, as we will use command-line arguments

def get_access_token(username, password):
    """Logs in and retrieves the raw token string from the response body."""
    print(f"🔑 STEP 1: Attempting to log in user '{username}' to {LOGIN_URL}...")
    
    login_payload = {
        "username": username,
        "password": password
    }
    
    response = None
    try:
        # Send the POST request
        response = requests.post(
            LOGIN_URL,
            json=login_payload,
            timeout=10
        )
        
        # If status is NOT 200, raise the HTTPError
        response.raise_for_status() 

        # --- FIX: Use response.text to get the raw token string ---
        access_token = response.text.strip()
        
        # Basic check to ensure we didn't get an empty or error body
        if access_token and len(access_token) > 20: 
            print("✅ Raw token retrieved successfully.")
            return access_token
        else:
            print(f"❌ ERROR: Received empty or invalid token string.")
            print(f"Raw Response Body (Debug): '{response.text}'")
            return None

    except requests.exceptions.HTTPError as e:
        # Handles 4xx (Unauthorized) and 5xx errors
        print(f"🚨 FAILURE: Login failed. Status Code: {e.response.status_code}")
        print(f"Response Body: {e.response.text}")
        return None
        
    except requests.exceptions.RequestException as e:
        print(f"❌ ERROR: Request failed entirely (network or connection issue). Details: {e}")
        return None

def access_protected_resource(token):
    """Uses the token to access a protected API endpoint."""
    if not token:
        print("🚨 Skipping protected access: No valid token available.")
        return

    print("---")
    print(f"🔐 STEP 2: Calling protected endpoint {PROTECTED_URL}...")
    
    # Construct the Authorization header
    headers = {
        "Authorization": f"Bearer {token}"
    }

    try:
        # Send the GET request with the Authorization header
        response = requests.get(
            PROTECTED_URL,
            headers=headers,
            timeout=10
        )
        
        response.raise_for_status() 

        print("---")
        print("📊 Test Results:")
        # Display the response text from the protected handler
        print(response.text) 
        
        # Simple validation
        if response.status_code == 200:
            print("🎉 SUCCESS: Protected resource access confirmed!")
        
    except requests.exceptions.HTTPError as e:
        print(f"🚨 FAILURE: Protected resource access failed. Status Code: {e.response.status_code}")
        print(f"Response Body: {e.response.text}")
    except requests.exceptions.RequestException as e:
        print(f"❌ ERROR: Protected request failed. Details: {e}")

if __name__ == "__main__":
    # Check if correct number of arguments are passed (script name + username + password)
    if len(sys.argv) != 3:
        print("Usage: python your_script_name.py <username> <password>")
        print(f"Example: python {sys.argv[0]} peter 12345")
        sys.exit(1)
        
    # Assign command-line arguments to variables
    # sys.argv[0] is the script name
    # sys.argv[1] is the first argument (username)
    # sys.argv[2] is the second argument (password)
    TEST_USER = sys.argv[1]
    TEST_PASS = sys.argv[2]
    
    # --- Workflow Execution ---
    auth_token = get_access_token(TEST_USER, TEST_PASS)
    access_protected_resource(auth_token)
