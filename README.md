# Features
* JWT based authentication
* Proper password management
* SQLite DB with a go back-end that supports the ability to:
  * Create a new account
  * Log into an existing account
  * Create a new todo item
  * Retrieve all todo items
* Kotlin based CLI that suppers the same operations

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
  * Several routes return errors on the back-end that are not correctly handled on the front-end
* Use proper DB instead of sqlite
* Deleting items
* Proper output formatting
