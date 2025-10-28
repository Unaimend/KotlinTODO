package main

// JWT adapted from https://medium.com/@cheickzida/golang-implementing-jwt-token-authentication-bba9bfd84d60
import (
	"database/sql"
	"fmt"
	_ "github.com/mattn/go-sqlite3" // Import the driver
	"golang.org/x/crypto/bcrypt"
	"log"
	"net/http"
	"os"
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

	// Enable foreign key enforcement
	_, err = db.Exec("PRAGMA foreign_keys = ON;")
	if err != nil {
		log.Fatalf("failed to enable foreign keys: %v", err)
	}

	// Optionally verify it worked
	var fkStatus int
	db.QueryRow("PRAGMA foreign_keys;").Scan(&fkStatus)
	log.Printf("Foreign keys enabled: %v", fkStatus == 1)

	// Example: Create a table
	sqlStmt := `CREATE TABLE IF NOT EXISTS users (id INTEGER PRIMARY KEY, username TEXT UNIQUE, is_admin BOOLEAN, hash VARCHAR(60) );`
	_, err = db.Exec(sqlStmt)
	if err != nil {
		log.Fatal(err)
	}

	sqlStmt = `CREATE TABLE IF NOT EXISTS todo_items (id INTEGER PRIMARY KEY, title TEXT, description TEXT, created_by INTEGER NOT NULL, FOREIGN KEY (created_by) REFERENCES users(id));`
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
	insert := http.HandlerFunc(app.handleInsert)
	list := http.HandlerFunc(app.handleList)
	router.HandleFunc("/signup", app.SignUpHandler)
	router.HandleFunc("/login", app.LoginHandler)
	router.Handle("/protected", app.Protected(prt))
	router.Handle("/insert", app.Protected(insert))
	router.Handle("/list", app.Protected(list))

	fmt.Println("Starting the server")
	err = http.ListenAndServe(":8080", router)
	if err != nil {
		fmt.Println("Could not start the server", err)
	}

}
