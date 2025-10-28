#!/bin/bash

# Check if both arguments (username and password) are provided
if [ -z "$1" ] || [ -z "$2" ]; then
    echo "Usage: $0 <username> <password>"
    exit 1
fi

USERNAME="$1"
PASSWORD="$2"
URL="http://localhost:8080/login"

# Construct the JSON data using the provided variables
JSON_DATA="{\"username\": \"${USERNAME}\", \"password\": \"${PASSWORD}\"}"

echo "Attempting to log in to ${URL} with Username: ${USERNAME}"

# Execute the curl command
curl -X POST "${URL}" \
     -H 'Content-Type: application/json' \
     -d "${JSON_DATA}"
