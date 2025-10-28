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
	"os"
	"strings"
	"time"
)

// You would typically use a library like "golang.org/x/crypto/bcrypt"
// for secure hashing.

func createInitialAdmin(db *sql.DB, username, password string) error {
	// 1. Generate a secure hash of the password
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return fmt.Errorf("failed to hash password: %w", err)
	}

	// 2. Define the SQL INSERT statement
	// Assuming your users table has a column for 'is_admin' or 'role'
	sqlStmt := `INSERT INTO users (username, is_admin, hash) VALUES (?, ?, ?)`

	// 3. Execute the statement with the hashed password
	_, err = db.Exec(sqlStmt, username, true, hashedPassword)
	if err != nil {
		// This is a critical step; a duplicate key error usually means the user already exists.
		return fmt.Errorf("failed to insert initial admin: %w", err)
	}

	log.Println("✅ Initial admin user created.")
	return nil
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
		log.Print("failed to hash password: %w", err)
		return
	}

	// 2. Define the SQL INSERT statement
	// Assuming your users table has a column for 'is_admin' or 'role'
	sqlStmt := `INSERT INTO users (username, is_admin, hash) VALUES (?, ?, ?)`

	// 3. Execute the statement with the hashed password
	_, err = app.db.Exec(sqlStmt, username, false, hashedPassword)
	if err != nil {
		// This is a critical step; a duplicate key error usually means the user already exists.
		log.Print("failed to insert user %v: %w", username, err)
		return
	}

	log.Println("✅ User %v was created")
	return
}

type User struct {
	// Note the `json:"..."` tags. These are crucial!
	// They tell the `encoding/json` package which JSON field
	// maps to which struct field.

	//ID        int    `json:"id"`
	Username string `json:"username"`
	Password string `json:"password"`
	//Email     string `json:"email"`
	//FirstName string `json:"first_name,omitempty"` // omitempty means it can be missing
	//LastName  string `json:"last_name,omitempty"`
	//IsActive  bool   `json:"is_active"`
}

type App struct {
	//DB *sql.DB
	secretKey string
	db        *sql.DB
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

func main() {
	fmt.Println("Hello World")

	jwt_key, jwt_present := os.LookupEnv("SECRET_KEY")

	if !jwt_present {
		log.Fatal("SECRET_KEY env variable not set")
	}

	// Open a connection. If the file doesn't exist, it will be created.
	db, err := sql.Open("sqlite3", "./mydatabase.db")
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	// Example: Create a table
	sqlStmt := `CREATE TABLE IF NOT EXISTS users (id INTEGER NOT NULL PRIMARY KEY, username TEXTgUNIQUE, is_admin BOOLEAN, hash VARCHAR(60) );`
	_, err = db.Exec(sqlStmt)
	if err != nil {
		log.Fatal(err)
	}

	// 2. Check if any admin users exist
	var count int
	err = db.QueryRow("SELECT COUNT(*) FROM users WHERE is_admin = ?", true).Scan(&count)
	if err != nil {
		log.Fatal("Failed to check admin count:", err)
	}

	// 3. Create admin if none exist
	if count == 0 {
		log.Println("No admin found. Creating initial admin...")

		// **IMPORTANT:** Use a secure method to get the credentials.
		// DO NOT hardcode them in production. Use environment variables.
		defaultAdminUser, adminNamePresent := os.LookupEnv("ADMIN_USER")
		defaultAdminPass, adminPassPresent := os.LookupEnv("ADMIN_PASS")

		if !(adminNamePresent && adminPassPresent) {
			log.Fatal("ADMIN_USER or ADMIN_PASS env variable not set")
		}

		err = createInitialAdmin(db, defaultAdminUser, defaultAdminPass)
		if err != nil {
			log.Fatal("Error creating initial admin:", err)
		}
	} else {
		log.Println("Admin user already exists. Skipping creation.")
	}

	router := http.NewServeMux()

	app := &App{secretKey: jwt_key, db: db}

	prt := http.HandlerFunc(handleProtected)
	router.HandleFunc("/signup", app.SignUpHandler)
	router.HandleFunc("/login", app.LoginHandler)
	router.Handle("/protected", app.Protected(prt))

	fmt.Println("Starting the server")
	err = http.ListenAndServe("localhost:8443", router)
	if err != nil {
		fmt.Println("Could not start the server", err)
	}

}
