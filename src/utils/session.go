package utils

import (
	"net/http"
	"github.com/gorilla/sessions"
)

var store = sessions.NewCookieStore([]byte("supersecretchangeme"))

// CreateSession initializes a new session for the user
func CreateSession(w http.ResponseWriter, r *http.Request, userID string) error {
	session, err := store.Get(r, "session-name")
	if err != nil {
		return err
	}
	session.Values["userID"] = userID
	return session.Save(r, w)
}

// GetSession retrieves the user session
func GetSession(r *http.Request) (*sessions.Session, error) {
	return store.Get(r, "session-name")
}

// DestroySession clears the user session
func DestroySession(w http.ResponseWriter, r *http.Request) error {
	session, err := store.Get(r, "session-name")
	if err != nil {
		return err
	}
	session.Options.MaxAge = -1
	return session.Save(r, w)
}