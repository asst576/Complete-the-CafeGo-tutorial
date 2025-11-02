package main

import (
	"crypto/rand"
	"encoding/base64"
	"fmt"
	"html/template"
	"log"
	"net/http"
	"strconv"
	"strings"
)

type IndexPageData struct {
	Username string
	Products []Product
}

func generateSessionToken() string {
	rawBytes := make([]byte, 16)
	_, err := rand.Read(rawBytes)
	if err != nil {
		log.Fatal(err)
	}
	return base64.StdEncoding.EncodeToString(rawBytes)
}

func indexHandler(w http.ResponseWriter, r *http.Request) {
	tmpl, err := template.ParseFiles("./templates/index.html")
	if err != nil {
		log.Fatal(err)
	}
	cookies := r.Cookies()
	var sessionToken string
	for _, cookie := range cookies {
		if cookie.Name == "cafego_session" {
			sessionToken = cookie.Value
			break
		}
	}
	user := getUserFromSessionToken(sessionToken)
	sampleProducts := getProducts()
	samplePageData := IndexPageData{Username: user.Username, Products: sampleProducts}
	err = tmpl.Execute(w, samplePageData)
	if err != nil {
		log.Fatal(err)
	}
}

func productHandler(w http.ResponseWriter, r *http.Request) {
	// Expect URL format: /product/<id>
	path := strings.TrimSuffix(r.URL.Path, "/")
	parts := strings.Split(path, "/")
	if len(parts) < 3 || parts[2] == "" {
		http.NotFound(w, r)
		return
	}

	productID, err := strconv.Atoi(parts[2])
	if err != nil {
		http.Error(w, "Invalid product ID", http.StatusBadRequest)
		return
	}

	// Handle POST request (Add to Cart)
	if r.Method == http.MethodPost {
		// Parse form data
		if err := r.ParseForm(); err != nil {
			http.Error(w, "Unable to parse form", http.StatusBadRequest)
			return
		}

		qtyStr := r.FormValue("quantity")
		if qtyStr == "" {
			http.Error(w, "Quantity is required", http.StatusBadRequest)
			return
		}

		quantity, err := strconv.Atoi(qtyStr)
		if err != nil || quantity < 1 {
			http.Error(w, "Invalid quantity", http.StatusBadRequest)
			return
		}

		// Retrieve session token from cookie
		cookie, err := r.Cookie("session_token")
		if err != nil {
			http.Redirect(w, r, "/login", http.StatusFound)
			return
		}

		// Get user from session
		user := getUserFromSessionToken(cookie.Value)
		if user.Id == 0 {
			http.Redirect(w, r, "/login", http.StatusFound)
			return
		}

		// Create a cart item
		createCartItem(user.Id, productID, quantity)

		// Redirect to homepage after adding item
		http.Redirect(w, r, "/", http.StatusFound)
		return
	}

	// Handle GET request (Display product)
	products := getProducts()
	var product Product
	for _, p := range products {
		if p.Id == productID {
			product = p
			break
		}
	}

	if product.Id == 0 {
		http.NotFound(w, r)
		return
	}

	// Render product page
	tmpl, err := template.ParseFiles("templates/product.html")
	if err != nil {
		log.Fatal(err)
	}

	err = tmpl.Execute(w, product)
	if err != nil {
		log.Fatal(err)
	}
}

func main() {
	initDB()
	http.HandleFunc("/", indexHandler)
	http.HandleFunc("/product/", productHandler)
	http.HandleFunc("/cart/", cartHandler)
	http.HandleFunc("/login", loginHandler)

	log.Println("Listening on :3000")
	log.Fatal(http.ListenAndServe(":3000", nil))

}

func loginHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method == "GET" {
		tmpl, err := template.ParseFiles("./templates/login.html")
		if err != nil {
			log.Fatal(err)
		}
		err = tmpl.Execute(w, nil)
		if err != nil {
			log.Fatal(err)
		}
	} else if r.Method == "POST" {
		rUsername := r.FormValue("username")
		rPassword := r.FormValue("password")
		var user User
		for _, u := range getUsers() {
			if (rUsername == u.Username) && (rPassword == u.Password) {
				user = u
			}
		}
		if user == (User{}) {
			fmt.Fprint(w, "Invalid login. Please go back and try again.")
			return
		}
		// Set a session instead of a username
		token := generateSessionToken()
		setSession(token, user)
		http.SetCookie(w, &http.Cookie{
			Name:  "session_token", // make this match productHandler
			Value: token,
			Path:  "/",
		})
		http.Redirect(w, r, "/", http.StatusFound)

	}
}

func cartHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method == "POST" {
		// --- Read session cookie ---
		cookies := r.Cookies()
		var sessionToken string
		for _, c := range cookies {
			if c.Name == "cafego_session" {
				sessionToken = c.Value
				break
			}
		}

		// --- Get user from session ---
		user := getUserFromSessionToken(sessionToken)
		if user == (User{}) {
			http.Redirect(w, r, "/login/", http.StatusFound)
			return
		}

		// --- Perform checkout ---
		checkoutItemsForUser(user)

		// --- Redirect after checkout ---
		http.Redirect(w, r, "/", http.StatusFound)
		return
	}

	// GET branch: render the cart page
	tmpl, err := template.ParseFiles("./templates/cart.html")
	if err != nil {
		log.Fatal(err)
	}

	// --- Read session cookie ---
	cookies := r.Cookies()
	var sessionToken string
	for _, c := range cookies {
		if c.Name == "cafego_session" {
			sessionToken = c.Value
			break
		}
	}

	// --- Get user ---
	user := getUserFromSessionToken(sessionToken)
	if user == (User{}) {
		http.Redirect(w, r, "/login/", http.StatusFound)
		return
	}

	// --- Load cart items ---
	cartItems := getCartItemsByUser(user)

	// --- Display page ---
	pageData := CartPageData{
		CartItems: cartItems,
		User:      user,
	}

	tmpl.Execute(w, pageData)
}

type CartPageData struct {
	CartItems []CartItem
	User      User
}
