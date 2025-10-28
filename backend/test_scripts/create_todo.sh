curl -X POST 'http://localhost:8080/insert' \
-H 'Content-Type: application/json' \
-H 'Authorization: Bearer eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJleHBpcmVzIjoxNzYxNzQwNDA1LCJ1c2VybmFtZSI6ImhhIn0.2IkzH4RIdPxgWC_MHn7urVlmOomvWFTPIvMHkcxE2FE' \
-d '{
    "title": "API Testing Complete",
    "description": "Successfully tested JWT authentication flow with curl."
}'
