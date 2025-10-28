curl -X POST 'http://localhost:8080/insert' \
-H 'Content-Type: application/json' \
-H 'Authorization: Bearer eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJleHBpcmVzIjoxNzYxNzM5MTQyLCJ1c2VybmFtZSI6InBldGVyIn0.VckIGEXCukJHVmrAh6ZMEGDAqKb86izw9c5zzeO_1O0' \
-d '{
    "title": "API Testing Complete",
    "description": "Successfully tested JWT authentication flow with curl.",
    "username": "harald" 
}'
