
# Dev environment
Start the dev environment
```
docker compose -f docker-compose.dev.yml up -d
```
or 
```
docker compose -f docker-compose-dev.yml up --build --force-recreate -d
```

Shell into the container
```
docker compose exec middleware bash
```

## Running the backend
go run ./src/


## Possible Improvements
* Use HTTPS
* Use salted passwords
* Use a state machine for the CLI 
* Add CLI and API tests
* Improved error handling
