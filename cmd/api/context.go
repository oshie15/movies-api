package main

import (
	"context"
	"net/http"

	"greenlight.oshie.net/internal/data"
)

// Define a custom contextKey type, with the underlying type string.
type contextKey string

// Convert the string "authenticatedUser" to a contextKey type and assign it to the
// authenticatedUserContextKey constent. We will use this constant as the key for getting
// and setting authenticared user information in the request context.
const authenticatedUserContextKey = contextKey("authenticatedUser")

// The contextSetAuthenticatedUser() method returns a new copy of the request with the
// provided User struct added to the context. Note that we use our
// authenticatedUserContextKey constant as the key.
func (app *application) contextSetAuthenticatedUser(r *http.Request, user data.User) *http.Request {
	ctx := context.WithValue(r.Context(), authenticatedUserContextKey, user)
	return r.WithContext(ctx)
}

// The contextGetAuthentication() method retrieves the User struct  from the request
// context. If the context does not contain a valid User struct under the authenticatedUserContextKey key,
// then the typeassertion will fail and value of the 'ok' variable will be false.
func (app *application) contextGetAuthenticatedUser(r *http.Request) (data.User, bool) {
	user, ok := r.Context().Value(authenticatedUserContextKey).(data.User)
	return user, ok
}
