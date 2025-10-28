package main

import (
	"encoding/json"
	"fmt"
	"github.com/golang-jwt/jwt/v5"
	"log"
	"net/http"
	"os"
	"strings"
	"time"
)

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
	if u.Username == "Chek" && u.Password == "123456" {
		tokenString, err := app.createToken(u.Username)
		if err != nil {
			w.WriteHeader(http.StatusInternalServerError)
			fmt.Fprint(w, "No username found: %v", err)
			return
		}
		w.WriteHeader(http.StatusOK)
		fmt.Fprint(w, tokenString)
		return
	} else {
		w.WriteHeader(http.StatusUnauthorized)
		fmt.Fprint(w, "Invalid credentials")
	}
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

		fmt.Fprint(w, "Welcome to the the protected area")
		next.ServeHTTP(w, r)
	})
}

func  handleProtected(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintln(w, "Welcome to the protected API!")
}


func main() {
	fmt.Println("Hello World")

	jwt_key, jwt_present := os.LookupEnv("SECRET_KEY")

	if !jwt_present {
		log.Fatal("SECRET_KEY env variable not set")
	}

	router := http.NewServeMux()

	app := &App{secretKey: jwt_key}


	prt := http.HandlerFunc(handleProtected)
	router.HandleFunc("/login", app.LoginHandler)
	router.Handle("/protected", app.Protected(prt))

	fmt.Println("Starting the server")
	err := http.ListenAndServe("localhost:8443", router)
	if err != nil {
		fmt.Println("Could not start the server", err)
	}

}
