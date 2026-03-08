package handlers

import (
	"crypto/rsa"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/mayo03062026/relying-party/backend-for-frontend/internal/identity"
	"github.com/mayo03062026/relying-party/backend-for-frontend/internal/oidc"
	"github.com/mayo03062026/relying-party/backend-for-frontend/internal/session"
)

// Private constants in alphabetical order.

const testSupplementalIssuer = "https://component2.example.com"
const testSupplementalSubject = "user-12345"

func buildValidSupplementalClaims() jwt.MapClaims {
	currentTime := time.Now()
	result := jwt.MapClaims{
		"aud":  testAudience,
		"exp":  jwt.NewNumericDate(currentTime.Add(time.Hour)),
		"iat":  jwt.NewNumericDate(currentTime),
		"iss":  testSupplementalIssuer,
		"sub":  testSupplementalSubject,
		"role": "admin",
	}
	return result
}

func buildValidSupplementalClaimsWithDifferentSubject() jwt.MapClaims {
	currentTime := time.Now()
	result := jwt.MapClaims{
		"aud": testAudience,
		"exp": jwt.NewNumericDate(currentTime.Add(time.Hour)),
		"iat": jwt.NewNumericDate(currentTime),
		"iss": testSupplementalIssuer,
		"sub": "completely-different-user",
	}
	return result
}

func createErrorTokenEndpointServer() *httptest.Server {
	result := httptest.NewServer(http.HandlerFunc(func(responseWriter http.ResponseWriter, request *http.Request) {
		responseWriter.WriteHeader(http.StatusBadRequest)
		responseWriter.Write([]byte(`{"error":"invalid_grant","error_description":"authorization code expired"}`))
	}))
	return result
}

func createSupplementalClientWithTokenEndpoint(tokenEndpointUrl string) *oidc.SupplementalClient {
	configuration := oidc.SupplementalProviderConfiguration{
		AuthorizeEndpoint: testSupplementalAuthorizeEndpoint,
		ClientIdentifier:  testSupplementalClientIdentifier,
		ClientSecret:      testSupplementalClientSecret,
		RedirectUri:       testSupplementalRedirectUri,
		TokenEndpoint:     tokenEndpointUrl,
	}
	result := oidc.NewSupplementalClient(configuration)
	return result
}

func createSupplementalTokenValidator(jwksServerUrl string) *identity.TokenValidator {
	parameters := identity.TokenValidationParameters{
		Audience: testAudience,
		Issuer:   testSupplementalIssuer,
		JwksUri:  jwksServerUrl,
	}
	tokenValidator, creationError := identity.NewTokenValidator(parameters)
	if creationError != nil {
		panic(fmt.Sprintf("failed to create supplemental token validator: %v", creationError))
	}
	result := tokenValidator
	return result
}

func createTestSupplementalTokenEndpointServer(
	signingKey *rsa.PrivateKey,
	claims jwt.MapClaims,
) *httptest.Server {
	signedToken := buildSignedToken(signingKey, claims)
	tokenResponse := map[string]interface{}{
		"id_token":     signedToken,
		"access_token": "supplemental-access-token",
	}
	result := httptest.NewServer(http.HandlerFunc(func(responseWriter http.ResponseWriter, request *http.Request) {
		responseWriter.Header().Set("Content-Type", "application/json")
		responseBytes, marshalError := json.Marshal(tokenResponse)
		if marshalError != nil {
			responseWriter.WriteHeader(http.StatusInternalServerError)
			return
		}
		responseWriter.Write(responseBytes)
	}))
	return result
}

func TestSupplementalCallback_CodeExchangeFailure_Returns502(testing *testing.T) {
	signingKey := generateTestSigningKey()
	jwksServer := createTestJwksServer(&signingKey.PublicKey)
	defer jwksServer.Close()

	errorTokenServer := createErrorTokenEndpointServer()
	defer errorTokenServer.Close()

	supplementalClient := createSupplementalClientWithTokenEndpoint(errorTokenServer.URL)
	supplementalTokenValidator := createSupplementalTokenValidator(jwksServer.URL)
	sessionStore := session.NewInMemorySessionStore()
	provisionalSession := createProvisionalSession(sessionStore)

	handler := NewSupplementalCallbackHandler(supplementalClient, supplementalTokenValidator, sessionStore)
	wrappedHandler := wrapWithSessionMiddleware(handler, sessionStore)

	callbackUrl := fmt.Sprintf(
		"/api/callback/supplemental?code=test-auth-code&state=%s",
		provisionalSession.CsrfState,
	)
	request := httptest.NewRequest(http.MethodGet, callbackUrl, nil)
	request.AddCookie(&http.Cookie{Name: testCookieName, Value: provisionalSession.Identifier})
	recorder := httptest.NewRecorder()

	wrappedHandler.ServeHTTP(recorder, request)

	if recorder.Code != http.StatusBadGateway {
		testing.Errorf("expected status %d, got %d", http.StatusBadGateway, recorder.Code)
	}
}

func TestSupplementalCallback_CsrfStateMismatch_Returns403(testing *testing.T) {
	signingKey := generateTestSigningKey()
	jwksServer := createTestJwksServer(&signingKey.PublicKey)
	defer jwksServer.Close()

	supplementalClient := createTestSupplementalClient()
	supplementalTokenValidator := createSupplementalTokenValidator(jwksServer.URL)
	sessionStore := session.NewInMemorySessionStore()
	provisionalSession := createProvisionalSession(sessionStore)

	handler := NewSupplementalCallbackHandler(supplementalClient, supplementalTokenValidator, sessionStore)
	wrappedHandler := wrapWithSessionMiddleware(handler, sessionStore)

	callbackUrl := "/api/callback/supplemental?code=test-auth-code&state=wrong-state-value"
	request := httptest.NewRequest(http.MethodGet, callbackUrl, nil)
	request.AddCookie(&http.Cookie{Name: testCookieName, Value: provisionalSession.Identifier})
	recorder := httptest.NewRecorder()

	wrappedHandler.ServeHTTP(recorder, request)

	if recorder.Code != http.StatusForbidden {
		testing.Errorf("expected status %d, got %d", http.StatusForbidden, recorder.Code)
	}
}

func TestSupplementalCallback_IdentityCorrelationFailure_Returns403(testing *testing.T) {
	signingKey := generateTestSigningKey()
	jwksServer := createTestJwksServer(&signingKey.PublicKey)
	defer jwksServer.Close()

	nonMatchingClaims := buildValidSupplementalClaimsWithDifferentSubject()
	tokenEndpointServer := createTestSupplementalTokenEndpointServer(signingKey, nonMatchingClaims)
	defer tokenEndpointServer.Close()

	supplementalClient := createSupplementalClientWithTokenEndpoint(tokenEndpointServer.URL)
	supplementalTokenValidator := createSupplementalTokenValidator(jwksServer.URL)
	sessionStore := session.NewInMemorySessionStore()
	provisionalSession := createProvisionalSession(sessionStore)

	handler := NewSupplementalCallbackHandler(supplementalClient, supplementalTokenValidator, sessionStore)
	wrappedHandler := wrapWithSessionMiddleware(handler, sessionStore)

	callbackUrl := fmt.Sprintf(
		"/api/callback/supplemental?code=test-auth-code&state=%s",
		provisionalSession.CsrfState,
	)
	request := httptest.NewRequest(http.MethodGet, callbackUrl, nil)
	request.AddCookie(&http.Cookie{Name: testCookieName, Value: provisionalSession.Identifier})
	recorder := httptest.NewRecorder()

	wrappedHandler.ServeHTTP(recorder, request)

	if recorder.Code != http.StatusForbidden {
		testing.Errorf("expected status %d, got %d", http.StatusForbidden, recorder.Code)
	}
}

func TestSupplementalCallback_NonGetMethod_Returns405(testing *testing.T) {
	signingKey := generateTestSigningKey()
	jwksServer := createTestJwksServer(&signingKey.PublicKey)
	defer jwksServer.Close()

	supplementalClient := createTestSupplementalClient()
	supplementalTokenValidator := createSupplementalTokenValidator(jwksServer.URL)
	sessionStore := session.NewInMemorySessionStore()

	handler := NewSupplementalCallbackHandler(supplementalClient, supplementalTokenValidator, sessionStore)
	wrappedHandler := wrapWithSessionMiddleware(handler, sessionStore)

	request := httptest.NewRequest(http.MethodPost, "/api/callback/supplemental", nil)
	recorder := httptest.NewRecorder()

	wrappedHandler.ServeHTTP(recorder, request)

	if recorder.Code != http.StatusMethodNotAllowed {
		testing.Errorf("expected status %d, got %d", http.StatusMethodNotAllowed, recorder.Code)
	}
}

func TestSupplementalCallback_NoSession_Returns401(testing *testing.T) {
	signingKey := generateTestSigningKey()
	jwksServer := createTestJwksServer(&signingKey.PublicKey)
	defer jwksServer.Close()

	supplementalClient := createTestSupplementalClient()
	supplementalTokenValidator := createSupplementalTokenValidator(jwksServer.URL)
	sessionStore := session.NewInMemorySessionStore()

	handler := NewSupplementalCallbackHandler(supplementalClient, supplementalTokenValidator, sessionStore)
	wrappedHandler := wrapWithSessionMiddleware(handler, sessionStore)

	request := httptest.NewRequest(http.MethodGet, "/api/callback/supplemental?code=test&state=test", nil)
	recorder := httptest.NewRecorder()

	wrappedHandler.ServeHTTP(recorder, request)

	if recorder.Code != http.StatusUnauthorized {
		testing.Errorf("expected status %d, got %d", http.StatusUnauthorized, recorder.Code)
	}
}

func TestSupplementalCallback_SuccessfulFlow_UpdatesSessionAndRedirects(testing *testing.T) {
	signingKey := generateTestSigningKey()
	jwksServer := createTestJwksServer(&signingKey.PublicKey)
	defer jwksServer.Close()

	supplementalClaims := buildValidSupplementalClaims()
	tokenEndpointServer := createTestSupplementalTokenEndpointServer(signingKey, supplementalClaims)
	defer tokenEndpointServer.Close()

	supplementalClient := createSupplementalClientWithTokenEndpoint(tokenEndpointServer.URL)
	supplementalTokenValidator := createSupplementalTokenValidator(jwksServer.URL)
	sessionStore := session.NewInMemorySessionStore()
	provisionalSession := createProvisionalSession(sessionStore)

	handler := NewSupplementalCallbackHandler(supplementalClient, supplementalTokenValidator, sessionStore)
	wrappedHandler := wrapWithSessionMiddleware(handler, sessionStore)

	callbackUrl := fmt.Sprintf(
		"/api/callback/supplemental?code=test-auth-code&state=%s",
		provisionalSession.CsrfState,
	)
	request := httptest.NewRequest(http.MethodGet, callbackUrl, nil)
	request.AddCookie(&http.Cookie{Name: testCookieName, Value: provisionalSession.Identifier})
	recorder := httptest.NewRecorder()

	wrappedHandler.ServeHTTP(recorder, request)

	if recorder.Code != http.StatusFound {
		testing.Fatalf("expected status %d, got %d", http.StatusFound, recorder.Code)
	}

	locationHeader := recorder.Header().Get("Location")
	if locationHeader != "/" {
		testing.Errorf("expected redirect to %q, got %q", "/", locationHeader)
	}

	updatedSession, exists := sessionStore.FindByIdentifier(provisionalSession.Identifier)
	if !exists {
		testing.Fatal("expected session to exist in the store after callback")
	}

	if updatedSession.Status != session.SESSION_STATUS_COMPLETE {
		testing.Errorf("expected session status %q, got %q", session.SESSION_STATUS_COMPLETE, updatedSession.Status)
	}

	if updatedSession.SupplementalSubject != testSupplementalSubject {
		testing.Errorf("expected supplemental subject %q, got %q", testSupplementalSubject, updatedSession.SupplementalSubject)
	}

	if updatedSession.SupplementalIssuer != testSupplementalIssuer {
		testing.Errorf("expected supplemental issuer %q, got %q", testSupplementalIssuer, updatedSession.SupplementalIssuer)
	}

	if updatedSession.SupplementalClaims == nil {
		testing.Error("expected supplemental claims to be non-nil")
	}
}

func TestSupplementalCallback_TokenValidationFailure_Returns502(testing *testing.T) {
	signingKey := generateTestSigningKey()
	differentSigningKey := generateTestSigningKey()
	jwksServer := createTestJwksServer(&signingKey.PublicKey)
	defer jwksServer.Close()

	supplementalClaims := buildValidSupplementalClaims()
	tokenEndpointServer := createTestSupplementalTokenEndpointServer(differentSigningKey, supplementalClaims)
	defer tokenEndpointServer.Close()

	supplementalClient := createSupplementalClientWithTokenEndpoint(tokenEndpointServer.URL)
	supplementalTokenValidator := createSupplementalTokenValidator(jwksServer.URL)
	sessionStore := session.NewInMemorySessionStore()
	provisionalSession := createProvisionalSession(sessionStore)

	handler := NewSupplementalCallbackHandler(supplementalClient, supplementalTokenValidator, sessionStore)
	wrappedHandler := wrapWithSessionMiddleware(handler, sessionStore)

	callbackUrl := fmt.Sprintf(
		"/api/callback/supplemental?code=test-auth-code&state=%s",
		provisionalSession.CsrfState,
	)
	request := httptest.NewRequest(http.MethodGet, callbackUrl, nil)
	request.AddCookie(&http.Cookie{Name: testCookieName, Value: provisionalSession.Identifier})
	recorder := httptest.NewRecorder()

	wrappedHandler.ServeHTTP(recorder, request)

	if recorder.Code != http.StatusBadGateway {
		testing.Errorf("expected status %d, got %d", http.StatusBadGateway, recorder.Code)
	}
}
