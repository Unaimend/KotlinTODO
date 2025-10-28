# 1. Define the variables
# NOTE: Replace this placeholder with a VALID JWT from your application's login route.
# A JWT is required because the Go handler expects user data in the request context.
JWT_TOKEN="eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJleHBpcmVzIjoxNzYxNzU5MDUwLCJ1c2VybmFtZSI6InRob21hcyJ9.JoMpqPdLosUua3019tyxiSC2t5geN18N7fySGG5RdX0"

# Define the endpoint URL
URL="http://localhost:8080/list"

# 2. Execute the GET request
# -X GET: Specifies the HTTP method (though often optional for GET)
# -H 'Authorization: Bearer ...': Sends the required JWT for authentication
curl -X GET "${URL}" \
     -H "Authorization: Bearer ${JWT_TOKEN}"
