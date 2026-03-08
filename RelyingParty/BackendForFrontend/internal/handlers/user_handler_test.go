package handlers

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/mayo03062026/relying-party/backend-for-frontend/internal/session"
)

func TestUser_CompleteSession_ReturnsAllClaims(testing *testing.T) {
	sessionStore := session.NewInMemorySessionStore()
	_ = createCompleteSession(sessionStore)

	handler := NewUserHandler()
	wrappedHandler := wrapWithSessionMiddleware(handler, sessionStore)

	request := httptest.NewRequest(http.MethodGet, "/api/user", nil)
	request.AddCookie(&http.Cookie{Name: testCookieName, Value: "test-session-id"})
	recorder := httptest.NewRecorder()

	wrappedHandler.ServeHTTP(recorder, request)

	if recorder.Code != http.StatusOK {
		testing.Fatalf("expected status %d, got %d", http.StatusOK, recorder.Code)
	}

	var responseBody UserResponse
	decodingError := json.NewDecoder(recorder.Body).Decode(&responseBody)
	if decodingError != nil {
		testing.Fatalf("failed to decode response: %v", decodingError)
	}

	if responseBody.SessionStatus != session.SESSION_STATUS_COMPLETE {
		testing.Errorf("expected session status %q, got %q", session.SESSION_STATUS_COMPLETE, responseBody.SessionStatus)
	}

	if responseBody.Subject != testSubject {
		testing.Errorf("expected subject %q, got %q", testSubject, responseBody.Subject)
	}

	if responseBody.PrimaryClaims == nil {
		testing.Error("expected primary claims to be non-nil")
	}

	if responseBody.SupplementalClaims == nil {
		testing.Error("expected supplemental claims to be non-nil")
	}

	roleValue, roleExists := responseBody.SupplementalClaims["role"]
	if !roleExists {
		testing.Error("expected supplemental claims to contain 'role'")
	}
	if roleValue != "admin" {
		testing.Errorf("expected supplemental claim 'role' to be %q, got %v", "admin", roleValue)
	}
}

func TestUser_ProvisionalSession_ReturnsPrimaryClaimsOnly(testing *testing.T) {
	sessionStore := session.NewInMemorySessionStore()
	_ = createProvisionalSession(sessionStore)

	handler := NewUserHandler()
	wrappedHandler := wrapWithSessionMiddleware(handler, sessionStore)

	request := httptest.NewRequest(http.MethodGet, "/api/user", nil)
	request.AddCookie(&http.Cookie{Name: testCookieName, Value: "test-session-id"})
	recorder := httptest.NewRecorder()

	wrappedHandler.ServeHTTP(recorder, request)

	if recorder.Code != http.StatusOK {
		testing.Fatalf("expected status %d, got %d", http.StatusOK, recorder.Code)
	}

	var responseBody UserResponse
	decodingError := json.NewDecoder(recorder.Body).Decode(&responseBody)
	if decodingError != nil {
		testing.Fatalf("failed to decode response: %v", decodingError)
	}

	if responseBody.SessionStatus != session.SESSION_STATUS_PROVISIONAL {
		testing.Errorf("expected session status %q, got %q", session.SESSION_STATUS_PROVISIONAL, responseBody.SessionStatus)
	}

	if responseBody.Subject != testSubject {
		testing.Errorf("expected subject %q, got %q", testSubject, responseBody.Subject)
	}

	if responseBody.PrimaryClaims == nil {
		testing.Error("expected primary claims to be non-nil")
	}

	if responseBody.SupplementalClaims != nil {
		testing.Errorf("expected supplemental claims to be nil for provisional session, got %v", responseBody.SupplementalClaims)
	}
}

func TestUser_NoSession_Returns401(testing *testing.T) {
	sessionStore := session.NewInMemorySessionStore()

	handler := NewUserHandler()
	wrappedHandler := wrapWithSessionMiddleware(handler, sessionStore)

	request := httptest.NewRequest(http.MethodGet, "/api/user", nil)
	recorder := httptest.NewRecorder()

	wrappedHandler.ServeHTTP(recorder, request)

	if recorder.Code != http.StatusUnauthorized {
		testing.Errorf("expected status %d, got %d", http.StatusUnauthorized, recorder.Code)
	}
}

func TestUser_NonGetMethod_Returns405(testing *testing.T) {
	sessionStore := session.NewInMemorySessionStore()

	handler := NewUserHandler()
	wrappedHandler := wrapWithSessionMiddleware(handler, sessionStore)

	request := httptest.NewRequest(http.MethodPost, "/api/user", nil)
	recorder := httptest.NewRecorder()

	wrappedHandler.ServeHTTP(recorder, request)

	if recorder.Code != http.StatusMethodNotAllowed {
		testing.Errorf("expected status %d, got %d", http.StatusMethodNotAllowed, recorder.Code)
	}
}

func TestSessionDeletion_ValidSession_DeletesAndClearsCookieReturns204(testing *testing.T) {
	sessionStore := session.NewInMemorySessionStore()
	_ = createProvisionalSession(sessionStore)

	handler := NewSessionDeletionHandler(sessionStore, testCookieName, testCookieSecure)
	wrappedHandler := wrapWithSessionMiddleware(handler, sessionStore)

	request := httptest.NewRequest(http.MethodDelete, "/api/session", nil)
	request.AddCookie(&http.Cookie{Name: testCookieName, Value: "test-session-id"})
	recorder := httptest.NewRecorder()

	wrappedHandler.ServeHTTP(recorder, request)

	if recorder.Code != http.StatusNoContent {
		testing.Fatalf("expected status %d, got %d", http.StatusNoContent, recorder.Code)
	}

	_, exists := sessionStore.FindByIdentifier("test-session-id")
	if exists {
		testing.Error("expected session to be deleted from the store")
	}

	responseResult := recorder.Result()
	defer responseResult.Body.Close()

	cookies := responseResult.Cookies()
	var sessionCookie *http.Cookie
	for _, item := range cookies {
		if item.Name == testCookieName {
			sessionCookie = item
			break
		}
	}

	if sessionCookie == nil {
		testing.Fatal("expected a cookie to be set to clear it, but none were found")
	}

	if sessionCookie.MaxAge != cookieMaxAgeExpired {
		testing.Errorf("expected cookie MaxAge %d, got %d", cookieMaxAgeExpired, sessionCookie.MaxAge)
	}
}

func TestSessionDeletion_NoSession_Returns401(testing *testing.T) {
	sessionStore := session.NewInMemorySessionStore()

	handler := NewSessionDeletionHandler(sessionStore, testCookieName, testCookieSecure)
	wrappedHandler := wrapWithSessionMiddleware(handler, sessionStore)

	request := httptest.NewRequest(http.MethodDelete, "/api/session", nil)
	recorder := httptest.NewRecorder()

	wrappedHandler.ServeHTTP(recorder, request)

	if recorder.Code != http.StatusUnauthorized {
		testing.Errorf("expected status %d, got %d", http.StatusUnauthorized, recorder.Code)
	}
}

func TestSessionDeletion_NonDeleteMethod_Returns405(testing *testing.T) {
	sessionStore := session.NewInMemorySessionStore()

	handler := NewSessionDeletionHandler(sessionStore, testCookieName, testCookieSecure)
	wrappedHandler := wrapWithSessionMiddleware(handler, sessionStore)

	request := httptest.NewRequest(http.MethodGet, "/api/session", nil)
	recorder := httptest.NewRecorder()

	wrappedHandler.ServeHTTP(recorder, request)

	if recorder.Code != http.StatusMethodNotAllowed {
		testing.Errorf("expected status %d, got %d", http.StatusMethodNotAllowed, recorder.Code)
	}
}
