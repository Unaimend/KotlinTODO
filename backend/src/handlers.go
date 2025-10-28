package main

import (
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

func (app *App) SignUpHandler(w http.ResponseWriter, r *http.Request) {
	type Credentials struct {
		Username string `json:"username"`
		Password string `json:"password"`
	}

	var creds Credentials

	// Decode the JSON request body into the Credentials struct
	err := json.NewDecoder(r.Body).Decode(&creds)
	if err != nil {
		http.Error(w, "Invalid request payload", http.StatusBadRequest)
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
		return
	}

	log.Printf("✅ User %s was created", username)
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
		return nil, err
	}

	if !token.Valid {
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

		_, err := app.verifyToken(tokenString)
		if err != nil {
			w.WriteHeader(http.StatusUnauthorized)
			fmt.Fprint(w, "Invalid token")
			return
		}

		next.ServeHTTP(w, r)
	})
}

func handleProtected(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintln(w, "Welcome to the protected API!")
}

func (app *App) handleInsert(w http.ResponseWriter, r *http.Request) {
	type TodoItem struct {
		Title      string `json:title`
		Description string `json:description`
		Username   string `json:"username"`
	}

	var item TodoItem
	var user_id int
	// Decode the JSON request body into the Credentials struct
	err := json.NewDecoder(r.Body).Decode(&item)
	if err != nil {
		http.Error(w, "Invalid request payload", http.StatusBadRequest)
		return
	}

	fmt.Printf("%+v\n", item)
	
	err = app.db.QueryRow(`SELECT id FROM users where username = ?`, item.Username).Scan(&user_id)

	if err != nil {
		log.Print("Tried to get user id for user %w with error %w", item.Username, err)
	}

	// 2. Define the SQL INSERT statement
	// Assuming your users table has a column for 'is_admin' or 'role'
	sqlStmt := `INSERT INTO todo_items (title, description, created_by) VALUES (?, ?, ?)`

	// 3. Execute the statement with the hashed password
	_, err = app.db.Exec(sqlStmt, item.Title, item.Description, user_id)
	if err != nil {
		// This is a critical step; a duplicate key error usually means the user already exists.
		log.Print("Failed to insert message user %w: %w", item.Title, err)
		return
	}

	w.WriteHeader(http.StatusOK)
	fmt.Fprint(w, "Inserted item")
}
