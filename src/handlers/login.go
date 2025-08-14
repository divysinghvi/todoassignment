package handlers

import (
	"fmt"
	"net/http"
	"os"
)

func LoginHandler(w http.ResponseWriter, r *http.Request) {
	clientID := os.Getenv("CLIENT_ID")
	redirectURL := os.Getenv("REDIRECT_URL")
	issuer := os.Getenv("POCKET_ID_ISSUER") // http://localhost:1411

	authURL := fmt.Sprintf(
		"%s/authorize?response_type=code&client_id=%s&redirect_uri=%s&scope=openid%%20profile%%20email",
		issuer, clientID, redirectURL,
	)

	fmt.Println("Redirecting to:", authURL) // Debug
	http.Redirect(w, r, authURL, http.StatusFound)
}
