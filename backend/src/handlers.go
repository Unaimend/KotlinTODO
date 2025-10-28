package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/golang-jwt/jwt/v5"
	_ "github.com/mattn/go-sqlite3" // Import the driver
	"golang.org/x/crypto/bcrypt"
	"log"
	"net/http"
	"strings"
	"time"
)

type App struct {
	//DB *sql.DB
	secretKey string
	db        *sql.DB
}

type TodoItem struct {
	Title       string `json:title`
	Description string `json:description`
}

type contextKey string

const userContextKey contextKey = "username"

func (app *App) SignUpHandler(w http.ResponseWriter, r *http.Request) {
	type Credentials struct {
		Username string `json:"username"`
		Password string `json:"password"`
	}

	var creds Credentials

	// Decode the JSON request body into the Credentials struct
	err := json.NewDecoder(r.Body).Decode(&creds)
	if err != nil {
		http.Error(w, "Invalid request payload 1", http.StatusBadRequest)
		return
	}

	// Now you have the username and password
	username := creds.Username
	password := creds.Password

	//func (app *App) SignUpHandler(username, password string) error {
	// 1. Generate a secure hash of the password
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		log.Printf("failed to hash password: %w", err)
		// TODO Write a response
		return
	}

	// 2. Define the SQL INSERT statement
	// Assuming your users table has a column for 'is_admin' or 'role'
	sqlStmt := `INSERT INTO users (username, is_admin, hash) VALUES (?, ?, ?)`

	// 3. Execute the statement with the hashed password
	_, err = app.db.Exec(sqlStmt, username, false, hashedPassword)
	if err != nil {
		// This is a critical step; a duplicate key error usually means the user already exists.
		log.Printf("failed to insert user %w: %w", username, err)
		// TODO Write a response
		return
	}

	log.Printf("✅ User %s was created", username)
	w.WriteHeader(http.StatusOK)
	fmt.Fprint(w, "User created")

	return
}

func (app *App) createToken(username string) (string, error) {
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"username": username,
		"expires":  time.Now().Add(time.Hour * 24).Unix(),
	})

	tokenString, err := token.SignedString([]byte(app.secretKey))
	if err != nil {
		return "", err
	}

	return tokenString, nil
}

func (app *App) verifyToken(tokenString string) (*jwt.Token, error) {
	token, err := jwt.Parse(tokenString, func(t *jwt.Token) (interface{}, error) {
		// Ensure the signing method is HMAC
		if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", t.Header["alg"])
		}
		return []byte(app.secretKey), nil
	})

	if err != nil {
		log.Printf("Error parsing token: %v", err)
		return nil, err
	}

	if !token.Valid {
		log.Printf("Error parsing token: %v", err)
		return nil, fmt.Errorf("invalid token")
	}

	return token, nil
}

func (app *App) LoginHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	var u User
	json.NewDecoder(r.Body).Decode(&u)
	fmt.Printf("The user request value %v", u)
	// TODO Fix with hashed passwords

	sqlStmt := `SELECT id, username, is_admin, hash  FROM users WHERE username = ?`

	// 2. Query the single row for the user.
	var userID string
	var username string
	var storedHash string
	var isAdmin bool

	row := app.db.QueryRow(sqlStmt, u.Username)
	err := row.Scan(&userID, &username, &isAdmin, &storedHash)

	if err == sql.ErrNoRows {
		// User not found
		log.Printf("invalid username or password")
		return
	}
	if err != nil {
		log.Printf("database query error: %w", err)
		return
	}
	log.Printf("Returned value %v %v %v %v", userID, username, storedHash, isAdmin)
	// 2. COMPARE the user's provided password against the retrieved hash.
	// bcrypt handles the unhashing of the stored hash, extracts the salt,
	// applies it to the input password, and compares the resulting hash.
	err = bcrypt.CompareHashAndPassword([]byte(storedHash), []byte(u.Password))

	if err != nil {
		if errors.Is(err, bcrypt.ErrMismatchedHashAndPassword) {
			// Password mismatch
			log.Printf("Login failed: Password mismatch for user '%s'.", username)
			w.WriteHeader(http.StatusUnauthorized)
			fmt.Fprint(w, "Invalid credentials")
			return
		}
		// Other bcrypt error (e.g., hash is corrupted)
		log.Print("password comparison error: %w", err)
		w.WriteHeader(http.StatusUnauthorized)
		fmt.Fprint(w, "Invalid credentials")
		return
	}

	tokenString, err := app.createToken(u.Username)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		fmt.Fprint(w, "No username found: %v", err)
		return
	}
	w.WriteHeader(http.StatusOK)
	fmt.Fprint(w, tokenString)
}

func (app *App) Protected(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		tokenString := r.Header.Get("Authorization")
		if tokenString == "" {
			w.WriteHeader(http.StatusUnauthorized)
			fmt.Fprint(w, "Missing authorization header")
			return
		}

		const bearerPrefix = "Bearer "
		if !strings.HasPrefix(tokenString, bearerPrefix) {
			w.WriteHeader(http.StatusUnauthorized)
			fmt.Fprint(w, "Invalid Authorization header format")
			return
		}
		tokenString = tokenString[len(bearerPrefix):]

		token, err := app.verifyToken(tokenString)
		if err != nil {
			w.WriteHeader(http.StatusUnauthorized)
			fmt.Fprint(w, "Invalid token")
			return
		}

		// 1. Extract the claims from the verified token
		claims, ok := token.Claims.(jwt.MapClaims)
		if !ok {
			w.WriteHeader(http.StatusInternalServerError)
			fmt.Fprint(w, "Failed to parse token claims")
			return
		}

		// 2. Safely retrieve the username claim
		username, ok := claims["username"].(string)
		if !ok {
			w.WriteHeader(http.StatusInternalServerError)
			fmt.Fprint(w, "Username claim missing or invalid")
			return
		}

		// 3. Store the trusted username in the request context
		ctx := r.Context()
		ctx = context.WithValue(ctx, userContextKey, username)

		// 4. Call the next handler with the modified request
		next.ServeHTTP(w, r.WithContext(ctx))

	})
}

func handleProtected(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintln(w, "Welcome to the protected API!")
}

func (app *App) handleInsert(w http.ResponseWriter, r *http.Request) {

	var item TodoItem
	var user_id int

	ctx := r.Context()
	username, ok := ctx.Value(userContextKey).(string)
	if !ok {
		// This guards against a middleware failure or a request hitting this
		// handler without going through the protected middleware.
		w.WriteHeader(http.StatusInternalServerError)
		fmt.Fprint(w, "Error: User identity not found in request context.")
		return
	}

	// Decode the JSON request body into the Credentials struct
	err := json.NewDecoder(r.Body).Decode(&item)
	if err != nil {
		log.Printf("Invalid request payload %v", err)
		http.Error(w, "Invalid request payload 2", http.StatusBadRequest)
		return
	}

	fmt.Printf("%+v\n", item)

	err = app.db.QueryRow(`SELECT id FROM users where username = ?`, username).Scan(&user_id)

	if err != nil {
		// Handle case where username exists in JWT but not in DB (shouldn't happen)
		log.Printf("Failed to get user ID for user '%s': %v", username, err)
		w.WriteHeader(http.StatusInternalServerError)
		fmt.Fprint(w, "User lookup error.")
		return
	}
	// 2. Define the SQL INSERT statement
	// Assuming your users table has a column for 'is_admin' or 'role'
	sqlStmt := `INSERT INTO todo_items (title, description, created_by) VALUES (?, ?, ?)`

	// 3. Execute the statement with the hashed password
	_, err = app.db.Exec(sqlStmt, item.Title, item.Description, user_id)
	if err != nil {
		// This is a critical step; a duplicate key error usually means the user already exists.
		log.Print("Failed to insert message user %w: %w", item.Title, err)
		w.WriteHeader(http.StatusInternalServerError)
		fmt.Fprint(w, "Database error during insert.")
		return
	}

	w.WriteHeader(http.StatusOK)
	fmt.Fprint(w, "Inserted item")
}

func (app *App) handleList(w http.ResponseWriter, r *http.Request) {
	var user_id int

	ctx := r.Context()
	var todoItems []TodoItem // Assuming you have a struct to hold the data
	var throwAway1 int
	var throwAway2 int
	username, ok := ctx.Value(userContextKey).(string)
	if !ok {
		// This guards against a middleware failure or a request hitting this
		// handler without going through the protected middleware.
		w.WriteHeader(http.StatusInternalServerError)
		fmt.Fprint(w, "Error: User identity not found in request context.")
		return
	}

	err := app.db.QueryRow(`SELECT id FROM users where username = ?`, username).Scan(&user_id)

	if err != nil {
		// Handle case where username exists in JWT but not in DB (shouldn't happen)
		log.Printf("Failed to get user ID for user '%s': %v", username, err)
		w.WriteHeader(http.StatusInternalServerError)
		fmt.Fprint(w, "User lookup error.")
		return
	}
	sqlStmt := `SELECT * FROM todo_items WHERE created_by = ?`

	// 3. Execute the statement with the hashed password
	rows, err := app.db.Query(sqlStmt, user_id)
	defer rows.Close()
	if err != nil {
		log.Printf("Failed to get items for user %v: %v", user_id, err)
		fmt.Fprint(w, "Could not get items")
		return
	}

	for rows.Next() {
		var item TodoItem // Create a new struct for each row
		// Scan the values from the current row into the struct fields
		err = rows.Scan(&throwAway1, &item.Title, &item.Description, &throwAway2)
		if err != nil {
			log.Printf("Failed to scan row: %v", err)
			return 
		}
		todoItems = append(todoItems, item)
	}
  // 5. Check for any error that occurred during the iteration
  if err = rows.Err(); err != nil {
      // Handle error (e.g., log it and return)
			log.Printf("Failed to scan rows")
      return 
  }
	jsonData, err := json.Marshal(todoItems)
	if err != nil {
		log.Fatalf("Error marshaling to JSON: %v", err)
	}
	w.WriteHeader(http.StatusOK)
	fmt.Fprint(w, string(jsonData))
}
