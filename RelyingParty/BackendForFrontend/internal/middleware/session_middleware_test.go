package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/mayo03062026/relying-party/backend-for-frontend/internal/session"
)

const TEST_COOKIE_NAME = "bff_session"
const TEST_SESSION_IDENTIFIER = "test-session-id-123"

func createTestSession() session.Session {
	result := session.Session{
		Identifier:     TEST_SESSION_IDENTIFIER,
		Status:         session.SESSION_STATUS_PROVISIONAL,
		CreatedAt:      time.Now(),
		ExpiresAt:      time.Now().Add(time.Hour),
		PrimarySubject: "user-subject-123",
		PrimaryIssuer:  "https://login.example.com",
		PrimaryIdToken: "test-id-token",
		PrimaryClaims:  map[string]interface{}{"email": "user@example.com"},
		CsrfState:      "csrf-state-value",
	}
	return result
}

func TestSessionMiddleware_ValidCookieAttachesSession(testing *testing.T) {
	sessionStore := session.NewInMemorySessionStore()
	testSession := createTestSession()
	sessionStore.Create(testSession)

	middleware := NewSessionMiddleware(sessionStore, TEST_COOKIE_NAME)

	var extractedSession session.Session
	var sessionFound bool

	innerHandler := http.HandlerFunc(func(responseWriter http.ResponseWriter, request *http.Request) {
		extractedSession, sessionFound = SessionFromContext(request.Context())
		responseWriter.WriteHeader(http.StatusOK)
	})

	wrappedHandler := middleware(innerHandler)

	request := httptest.NewRequest(http.MethodGet, "/api/session/status", nil)
	request.AddCookie(&http.Cookie{
		Name:  TEST_COOKIE_NAME,
		Value: TEST_SESSION_IDENTIFIER,
	})
	recorder := httptest.NewRecorder()

	wrappedHandler.ServeHTTP(recorder, request)

	if !sessionFound {
		testing.Fatal("expected session to be found in context")
	}

	if extractedSession.Identifier != TEST_SESSION_IDENTIFIER {
		testing.Errorf("expected session identifier %s, got %s", TEST_SESSION_IDENTIFIER, extractedSession.Identifier)
	}

	if extractedSession.PrimarySubject != "user-subject-123" {
		testing.Errorf("expected primary subject user-subject-123, got %s", extractedSession.PrimarySubject)
	}
}

func TestSessionMiddleware_NoCookieProceedsWithoutSession(testing *testing.T) {
	sessionStore := session.NewInMemorySessionStore()
	middleware := NewSessionMiddleware(sessionStore, TEST_COOKIE_NAME)

	var sessionFound bool
	handlerCalled := false

	innerHandler := http.HandlerFunc(func(responseWriter http.ResponseWriter, request *http.Request) {
		_, sessionFound = SessionFromContext(request.Context())
		handlerCalled = true
		responseWriter.WriteHeader(http.StatusOK)
	})

	wrappedHandler := middleware(innerHandler)

	request := httptest.NewRequest(http.MethodGet, "/api/session/status", nil)
	recorder := httptest.NewRecorder()

	wrappedHandler.ServeHTTP(recorder, request)

	if !handlerCalled {
		testing.Fatal("expected inner handler to be called")
	}

	if sessionFound {
		testing.Error("expected no session in context when no cookie is present")
	}
}

func TestSessionMiddleware_CookieWithNonexistentSessionProceedsWithoutSession(testing *testing.T) {
	sessionStore := session.NewInMemorySessionStore()
	middleware := NewSessionMiddleware(sessionStore, TEST_COOKIE_NAME)

	var sessionFound bool
	handlerCalled := false

	innerHandler := http.HandlerFunc(func(responseWriter http.ResponseWriter, request *http.Request) {
		_, sessionFound = SessionFromContext(request.Context())
		handlerCalled = true
		responseWriter.WriteHeader(http.StatusOK)
	})

	wrappedHandler := middleware(innerHandler)

	request := httptest.NewRequest(http.MethodGet, "/api/session/status", nil)
	request.AddCookie(&http.Cookie{
		Name:  TEST_COOKIE_NAME,
		Value: "nonexistent-session-id",
	})
	recorder := httptest.NewRecorder()

	wrappedHandler.ServeHTTP(recorder, request)

	if !handlerCalled {
		testing.Fatal("expected inner handler to be called")
	}

	if sessionFound {
		testing.Error("expected no session in context when session does not exist in store")
	}
}

func TestSessionFromContext_ReturnsFalseWhenNoSession(testing *testing.T) {
	request := httptest.NewRequest(http.MethodGet, "/", nil)
	_, sessionFound := SessionFromContext(request.Context())

	if sessionFound {
		testing.Error("expected SessionFromContext to return false when no session is in context")
	}
}
