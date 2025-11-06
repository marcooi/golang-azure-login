package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"

	"github.com/gorilla/mux"
	"github.com/joho/godotenv"
	"golang.org/x/oauth2"
)

var (
	oauth2Config oauth2.Config
	oauth2Token  *oauth2.Token
	clientID     string
	clientSecret string
	tenantID     string
	redirectURI  string
	issuer       string
)

func init() {
	// Load environment variables from the .env file
	if err := godotenv.Load(); err != nil {
		log.Fatal("Error loading .env file")
	}

	clientID = os.Getenv("CLIENT_ID")
	clientSecret = os.Getenv("CLIENT_SECRET")
	tenantID = os.Getenv("TENANT_ID")
	redirectURI = os.Getenv("REDIRECT_URI")
	issuer = "https://login.microsoftonline.com/" + tenantID + "/v2.0"

	oauth2Config = oauth2.Config{
		ClientID:     clientID,
		ClientSecret: clientSecret,
		RedirectURL:  redirectURI,
		Scopes:       []string{"openid", "profile", "email"},
		Endpoint: oauth2.Endpoint{
			AuthURL:  "https://login.microsoftonline.com/" + tenantID + "/oauth2/v2.0/authorize",
			TokenURL: "https://login.microsoftonline.com/" + tenantID + "/oauth2/v2.0/token",
		},
	}
}

func handleHome(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintf(w, "Welcome to the home page!")
}

func handleLogin(w http.ResponseWriter, r *http.Request) {
	url := oauth2Config.AuthCodeURL("", oauth2.AccessTypeOffline)
	http.Redirect(w, r, url, http.StatusFound)
}

func handleCallback(w http.ResponseWriter, r *http.Request) {
	code := r.URL.Query().Get("code")
	if code == "" {
		http.Error(w, "Missing code", http.StatusBadRequest)
		return
	}

	// Exchange the code for an OAuth token
	token, err := oauth2Config.Exchange(r.Context(), code)
	if err != nil {
		http.Error(w, fmt.Sprintf("Token exchange failed: %v", err), http.StatusInternalServerError)
		return
	}

	oauth2Token = token

	// Redirect to profile page
	http.Redirect(w, r, "/profile", http.StatusFound)
}

func handleProfile(w http.ResponseWriter, r *http.Request) {
	if oauth2Token == nil {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	// Call Microsoft Graph API to get user info
	resp, err := oauth2Config.Client(r.Context(), oauth2Token).Get("https://graph.microsoft.com/v1.0/me")
	if err != nil {
		http.Error(w, fmt.Sprintf("Failed to get user info: %v", err), http.StatusInternalServerError)
		return
	}
	defer resp.Body.Close()

	var profile map[string]interface{}
	if err := json.NewDecoder(resp.Body).Decode(&profile); err != nil {
		http.Error(w, fmt.Sprintf("Failed to decode response: %v", err), http.StatusInternalServerError)
		return
	}

	// Get department
	department := profile["department"]
	if department == nil {
		department = "Not provided"
	}

	// Display user information
	fmt.Fprintf(w, "Hello, %s!\n", profile["displayName"])
	fmt.Fprintf(w, "Email: %s\n", profile["userPrincipalName"])
	fmt.Fprintf(w, "ID: %s\n", profile["id"])
	fmt.Fprintf(w, "Department: %s\n", department)
}

// handleLogout clears the session and redirects to Azure AD logout endpoint
func handleLogout(w http.ResponseWriter, r *http.Request) {
	// Clear the OAuth token (session handling)
	oauth2Token = nil

	// Redirect the user to Azure AD's logout endpoint
	logoutURL := fmt.Sprintf("https://login.microsoftonline.com/%s/oauth2/v2.0/logout?post_logout_redirect_uri=%s", tenantID, redirectURI)
	http.Redirect(w, r, logoutURL, http.StatusFound)
}

func main() {
	r := mux.NewRouter()

	// Register routes
	r.HandleFunc("/", handleHome)
	r.HandleFunc("/login", handleLogin)
	r.HandleFunc("/callback", handleCallback)
	r.HandleFunc("/profile", handleProfile)
	r.HandleFunc("/logout", handleLogout) // Add logout route

	// Register the router with the default HTTP handler
	http.Handle("/", r)

	// Start the server
	fmt.Println("Server listening on http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}
