#!/bin/bash

# Check if both arguments (username and password) are provided
if [ -z "$1" ] || [ -z "$2" ]; then
    echo "Usage: $0 <username> <password>"
    echo "Example: $0 alice supersecurepass"
    exit 1
fi

# Assign arguments to variables for clarity
USERNAME="$1"
PASSWORD="$2"
ENDPOINT="http://localhost:8443/signup"

echo "Attempting to sign up user: ${USERNAME}"

# Execute the curl command
curl -X POST "${ENDPOINT}" \
-H 'Content-Type: application/json' \
-d "{\"username\": \"${USERNAME}\", \"password\": \"${PASSWORD}\"}"

echo "" # Add a newline for clean output
