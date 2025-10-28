curl -X POST 'http://localhost:8080/insert' \
-H 'Content-Type: application/json' \
-H 'Authorization: Bearer eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJleHBpcmVzIjoxNzYxNzU5MDUwLCJ1c2VybmFtZSI6InRob21hcyJ9.JoMpqPdLosUua3019tyxiSC2t5geN18N7fySGG5RdX0' \
-d '{
    "title": "API Testing Complete",
    "description": "Successfully tested JWT authentication flow with curl."
}'
