package middleware

import (
	"context"
	"net/http"

	"github.com/mayo03062026/relying-party/backend-for-frontend/internal/session"
)

type contextKeyType struct{}

var sessionContextKey = contextKeyType{}

func SessionFromContext(requestContext context.Context) (session.Session, bool) {
	foundSession, exists := requestContext.Value(sessionContextKey).(session.Session)
	return foundSession, exists
}

func NewSessionMiddleware(sessionStore session.SessionStore, cookieName string) func(http.Handler) http.Handler {
	result := func(next http.Handler) http.Handler {
		handler := http.HandlerFunc(func(responseWriter http.ResponseWriter, request *http.Request) {
			cookie, cookieError := request.Cookie(cookieName)
			if cookieError != nil {
				next.ServeHTTP(responseWriter, request)
				return
			}

			sessionIdentifier := cookie.Value
			foundSession, exists := sessionStore.FindByIdentifier(sessionIdentifier)
			if !exists {
				next.ServeHTTP(responseWriter, request)
				return
			}

			updatedContext := context.WithValue(request.Context(), sessionContextKey, foundSession)
			updatedRequest := request.WithContext(updatedContext)
			next.ServeHTTP(responseWriter, updatedRequest)
		})
		return handler
	}
	return result
}
