package handlers

import (
	"bytes"
	"crypto/rand"
	"crypto/rsa"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"math/big"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/mayo03062026/relying-party/backend-for-frontend/internal/identity"
	"github.com/mayo03062026/relying-party/backend-for-frontend/internal/middleware"
	"github.com/mayo03062026/relying-party/backend-for-frontend/internal/oidc"
	"github.com/mayo03062026/relying-party/backend-for-frontend/internal/session"
)

// Private constants in alphabetical order.

const testAudience = "test-audience"
const testCookieName = "bff_session"
const testCookieSecure = false
const testCsrfState = "test-csrf-state-value"
const testIssuer = "https://test-issuer.example.com"
const testPrimaryIdToken = "test-primary-id-token"
const testSubject = "user-12345"
const testSupplementalAuthorizeEndpoint = "https://component2.example.com/authorize"
const testSupplementalClientIdentifier = "test-client-id"
const testSupplementalClientSecret = "test-client-secret"
const testSupplementalRedirectUri = "https://bff.example.com/api/callback/supplemental"
const testSupplementalTokenEndpoint = "https://component2.example.com/token"

func buildSignedToken(signingKey *rsa.PrivateKey, claims jwt.MapClaims) string {
	token := jwt.NewWithClaims(jwt.SigningMethodRS256, claims)
	token.Header["kid"] = "test-key-id"
	signedToken, signingError := token.SignedString(signingKey)
	if signingError != nil {
		panic(fmt.Sprintf("failed to sign test token: %v", signingError))
	}
	result := signedToken
	return result
}

func buildValidClaims() jwt.MapClaims {
	currentTime := time.Now()
	result := jwt.MapClaims{
		"aud": testAudience,
		"exp": jwt.NewNumericDate(currentTime.Add(time.Hour)),
		"iat": jwt.NewNumericDate(currentTime),
		"iss": testIssuer,
		"sub": testSubject,
	}
	return result
}

func createTestJwksServer(publicKey *rsa.PublicKey) *httptest.Server {
	modulusBytes := publicKey.N.Bytes()
	exponentBytes := big.NewInt(int64(publicKey.E)).Bytes()

	jwksResponse := map[string]interface{}{
		"keys": []map[string]interface{}{
			{
				"kty": "RSA",
				"kid": "test-key-id",
				"use": "sig",
				"alg": "RS256",
				"n":   base64.RawURLEncoding.EncodeToString(modulusBytes),
				"e":   base64.RawURLEncoding.EncodeToString(exponentBytes),
			},
		},
	}

	result := httptest.NewServer(http.HandlerFunc(func(responseWriter http.ResponseWriter, request *http.Request) {
		responseWriter.Header().Set("Content-Type", "application/json")
		responseBytes, marshalError := json.Marshal(jwksResponse)
		if marshalError != nil {
			responseWriter.WriteHeader(http.StatusInternalServerError)
			return
		}
		responseWriter.Write(responseBytes)
	}))
	return result
}

func createTestTokenValidator(jwksServerUrl string) *identity.TokenValidator {
	parameters := identity.TokenValidationParameters{
		Audience: testAudience,
		Issuer:   testIssuer,
		JwksUri:  jwksServerUrl,
	}
	tokenValidator, creationError := identity.NewTokenValidator(parameters)
	if creationError != nil {
		panic(fmt.Sprintf("failed to create test token validator: %v", creationError))
	}
	result := tokenValidator
	return result
}

func generateTestSigningKey() *rsa.PrivateKey {
	result, generationError := rsa.GenerateKey(rand.Reader, 2048)
	if generationError != nil {
		panic(fmt.Sprintf("failed to generate test RSA key: %v", generationError))
	}
	return result
}

func TestSessionEstablishment_InvalidJsonBody_Returns400(testing *testing.T) {
	signingKey := generateTestSigningKey()
	jwksServer := createTestJwksServer(&signingKey.PublicKey)
	defer jwksServer.Close()

	tokenValidator := createTestTokenValidator(jwksServer.URL)
	sessionStore := session.NewInMemorySessionStore()
	handler := NewSessionEstablishmentHandler(sessionStore, tokenValidator, testCookieName, testCookieSecure)

	requestBody := strings.NewReader("this is not json")
	request := httptest.NewRequest(http.MethodPost, "/api/session", requestBody)
	recorder := httptest.NewRecorder()

	handler.ServeHTTP(recorder, request)

	if recorder.Code != http.StatusBadRequest {
		testing.Errorf("expected status %d, got %d", http.StatusBadRequest, recorder.Code)
	}
}

func TestSessionEstablishment_NonPostMethod_Returns405(testing *testing.T) {
	signingKey := generateTestSigningKey()
	jwksServer := createTestJwksServer(&signingKey.PublicKey)
	defer jwksServer.Close()

	tokenValidator := createTestTokenValidator(jwksServer.URL)
	sessionStore := session.NewInMemorySessionStore()
	handler := NewSessionEstablishmentHandler(sessionStore, tokenValidator, testCookieName, testCookieSecure)

	request := httptest.NewRequest(http.MethodGet, "/api/session", nil)
	recorder := httptest.NewRecorder()

	handler.ServeHTTP(recorder, request)

	if recorder.Code != http.StatusMethodNotAllowed {
		testing.Errorf("expected status %d, got %d", http.StatusMethodNotAllowed, recorder.Code)
	}
}

func TestSessionEstablishment_TokenValidationFailure_Returns401(testing *testing.T) {
	signingKey := generateTestSigningKey()
	jwksServer := createTestJwksServer(&signingKey.PublicKey)
	defer jwksServer.Close()

	tokenValidator := createTestTokenValidator(jwksServer.URL)
	sessionStore := session.NewInMemorySessionStore()
	handler := NewSessionEstablishmentHandler(sessionStore, tokenValidator, testCookieName, testCookieSecure)

	requestPayload := SessionEstablishmentRequest{
		IdToken:     "invalid-token",
		AccessToken: "some-access-token",
	}
	requestBytes, marshalError := json.Marshal(requestPayload)
	if marshalError != nil {
		testing.Fatalf("failed to marshal request: %v", marshalError)
	}

	request := httptest.NewRequest(http.MethodPost, "/api/session", bytes.NewReader(requestBytes))
	recorder := httptest.NewRecorder()

	handler.ServeHTTP(recorder, request)

	if recorder.Code != http.StatusUnauthorized {
		testing.Errorf("expected status %d, got %d", http.StatusUnauthorized, recorder.Code)
	}
}

func TestSessionEstablishment_ValidToken_Returns200WithSessionStatusAndSubject(testing *testing.T) {
	signingKey := generateTestSigningKey()
	jwksServer := createTestJwksServer(&signingKey.PublicKey)
	defer jwksServer.Close()

	tokenValidator := createTestTokenValidator(jwksServer.URL)
	sessionStore := session.NewInMemorySessionStore()
	handler := NewSessionEstablishmentHandler(sessionStore, tokenValidator, testCookieName, testCookieSecure)

	claims := buildValidClaims()
	signedToken := buildSignedToken(signingKey, claims)

	requestPayload := SessionEstablishmentRequest{
		IdToken:     signedToken,
		AccessToken: "some-access-token",
	}
	requestBytes, marshalError := json.Marshal(requestPayload)
	if marshalError != nil {
		testing.Fatalf("failed to marshal request: %v", marshalError)
	}

	request := httptest.NewRequest(http.MethodPost, "/api/session", bytes.NewReader(requestBytes))
	recorder := httptest.NewRecorder()

	handler.ServeHTTP(recorder, request)

	if recorder.Code != http.StatusOK {
		testing.Fatalf("expected status %d, got %d", http.StatusOK, recorder.Code)
	}

	var responseBody SessionEstablishmentResponse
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
}

func TestSessionEstablishment_ValidToken_SetsCookieWithExpectedAttributes(testing *testing.T) {
	signingKey := generateTestSigningKey()
	jwksServer := createTestJwksServer(&signingKey.PublicKey)
	defer jwksServer.Close()

	tokenValidator := createTestTokenValidator(jwksServer.URL)
	sessionStore := session.NewInMemorySessionStore()
	handler := NewSessionEstablishmentHandler(sessionStore, tokenValidator, testCookieName, testCookieSecure)

	claims := buildValidClaims()
	signedToken := buildSignedToken(signingKey, claims)

	requestPayload := SessionEstablishmentRequest{
		IdToken:     signedToken,
		AccessToken: "some-access-token",
	}
	requestBytes, marshalError := json.Marshal(requestPayload)
	if marshalError != nil {
		testing.Fatalf("failed to marshal request: %v", marshalError)
	}

	request := httptest.NewRequest(http.MethodPost, "/api/session", bytes.NewReader(requestBytes))
	recorder := httptest.NewRecorder()

	handler.ServeHTTP(recorder, request)

	responseResult := recorder.Result()
	defer responseResult.Body.Close()

	cookies := responseResult.Cookies()
	if len(cookies) == 0 {
		testing.Fatal("expected a cookie to be set, but none were found")
	}

	var sessionCookie *http.Cookie
	for _, item := range cookies {
		if item.Name == testCookieName {
			sessionCookie = item
			break
		}
	}

	if sessionCookie == nil {
		testing.Fatalf("expected cookie named %q, but it was not found", testCookieName)
	}

	if !sessionCookie.HttpOnly {
		testing.Error("expected cookie to be HttpOnly")
	}

	if sessionCookie.Path != "/" {
		testing.Errorf("expected cookie path %q, got %q", "/", sessionCookie.Path)
	}

	if sessionCookie.MaxAge != cookieMaxAgeOneHour {
		testing.Errorf("expected cookie MaxAge %d, got %d", cookieMaxAgeOneHour, sessionCookie.MaxAge)
	}

	if sessionCookie.Value == "" {
		testing.Error("expected cookie value to be non-empty")
	}
}

func TestSessionEstablishment_ValidToken_CreatesSessionInStore(testing *testing.T) {
	signingKey := generateTestSigningKey()
	jwksServer := createTestJwksServer(&signingKey.PublicKey)
	defer jwksServer.Close()

	tokenValidator := createTestTokenValidator(jwksServer.URL)
	sessionStore := session.NewInMemorySessionStore()
	handler := NewSessionEstablishmentHandler(sessionStore, tokenValidator, testCookieName, testCookieSecure)

	claims := buildValidClaims()
	signedToken := buildSignedToken(signingKey, claims)

	requestPayload := SessionEstablishmentRequest{
		IdToken:     signedToken,
		AccessToken: "some-access-token",
	}
	requestBytes, marshalError := json.Marshal(requestPayload)
	if marshalError != nil {
		testing.Fatalf("failed to marshal request: %v", marshalError)
	}

	request := httptest.NewRequest(http.MethodPost, "/api/session", bytes.NewReader(requestBytes))
	recorder := httptest.NewRecorder()

	handler.ServeHTTP(recorder, request)

	responseResult := recorder.Result()
	defer responseResult.Body.Close()

	cookies := responseResult.Cookies()
	var sessionIdentifier string
	for _, item := range cookies {
		if item.Name == testCookieName {
			sessionIdentifier = item.Value
			break
		}
	}

	if sessionIdentifier == "" {
		testing.Fatal("no session cookie found in response")
	}

	storedSession, exists := sessionStore.FindByIdentifier(sessionIdentifier)
	if !exists {
		testing.Fatal("expected session to exist in the store, but it was not found")
	}

	if storedSession.PrimarySubject != testSubject {
		testing.Errorf("expected primary subject %q, got %q", testSubject, storedSession.PrimarySubject)
	}

	if storedSession.PrimaryIssuer != testIssuer {
		testing.Errorf("expected primary issuer %q, got %q", testIssuer, storedSession.PrimaryIssuer)
	}

	if storedSession.Status != session.SESSION_STATUS_PROVISIONAL {
		testing.Errorf("expected session status %q, got %q", session.SESSION_STATUS_PROVISIONAL, storedSession.Status)
	}

	if storedSession.CsrfState == "" {
		testing.Error("expected CSRF state to be non-empty")
	}

	if storedSession.PrimaryIdToken == "" {
		testing.Error("expected primary ID token to be non-empty")
	}
}

func createTestSupplementalClient() *oidc.SupplementalClient {
	configuration := oidc.SupplementalProviderConfiguration{
		AuthorizeEndpoint: testSupplementalAuthorizeEndpoint,
		ClientIdentifier:  testSupplementalClientIdentifier,
		ClientSecret:      testSupplementalClientSecret,
		RedirectUri:       testSupplementalRedirectUri,
		TokenEndpoint:     testSupplementalTokenEndpoint,
	}
	result := oidc.NewSupplementalClient(configuration)
	return result
}

func createProvisionalSession(sessionStore session.SessionStore) session.Session {
	provisionalSession := session.Session{
		CsrfState:      testCsrfState,
		CreatedAt:      time.Now(),
		ExpiresAt:      time.Now().Add(time.Hour),
		Identifier:     "test-session-id",
		PrimaryClaims:  map[string]interface{}{"sub": testSubject},
		PrimaryIdToken: testPrimaryIdToken,
		PrimaryIssuer:  testIssuer,
		PrimarySubject: testSubject,
		Status:         session.SESSION_STATUS_PROVISIONAL,
	}
	creationError := sessionStore.Create(provisionalSession)
	if creationError != nil {
		panic(fmt.Sprintf("failed to create test session: %v", creationError))
	}
	result := provisionalSession
	return result
}

func createCompleteSession(sessionStore session.SessionStore) session.Session {
	completeSession := session.Session{
		CsrfState:          testCsrfState,
		CreatedAt:           time.Now(),
		ExpiresAt:           time.Now().Add(time.Hour),
		Identifier:          "test-session-id",
		PrimaryClaims:       map[string]interface{}{"sub": testSubject},
		PrimaryIdToken:      testPrimaryIdToken,
		PrimaryIssuer:       testIssuer,
		PrimarySubject:      testSubject,
		Status:              session.SESSION_STATUS_COMPLETE,
		SupplementalClaims:  map[string]interface{}{"role": "admin"},
		SupplementalIssuer:  "https://component2.example.com",
		SupplementalSubject: testSubject,
	}
	creationError := sessionStore.Create(completeSession)
	if creationError != nil {
		panic(fmt.Sprintf("failed to create test session: %v", creationError))
	}
	result := completeSession
	return result
}

func wrapWithSessionMiddleware(
	handler http.HandlerFunc,
	sessionStore session.SessionStore,
) http.Handler {
	sessionMiddleware := middleware.NewSessionMiddleware(sessionStore, testCookieName)
	result := sessionMiddleware(handler)
	return result
}

func TestSessionStatus_ProvisionalSession_ReturnsAuthorizationUrl(testing *testing.T) {
	sessionStore := session.NewInMemorySessionStore()
	_ = createProvisionalSession(sessionStore)
	supplementalClient := createTestSupplementalClient()

	handler := NewSessionStatusHandler(supplementalClient, sessionStore)
	wrappedHandler := wrapWithSessionMiddleware(handler, sessionStore)

	request := httptest.NewRequest(http.MethodGet, "/api/session/status", nil)
	request.AddCookie(&http.Cookie{Name: testCookieName, Value: "test-session-id"})
	recorder := httptest.NewRecorder()

	wrappedHandler.ServeHTTP(recorder, request)

	if recorder.Code != http.StatusOK {
		testing.Fatalf("expected status %d, got %d", http.StatusOK, recorder.Code)
	}

	var responseBody SessionStatusResponse
	decodingError := json.NewDecoder(recorder.Body).Decode(&responseBody)
	if decodingError != nil {
		testing.Fatalf("failed to decode response: %v", decodingError)
	}

	if responseBody.SessionStatus != session.SESSION_STATUS_PROVISIONAL {
		testing.Errorf("expected session status %q, got %q", session.SESSION_STATUS_PROVISIONAL, responseBody.SessionStatus)
	}

	if responseBody.SupplementalAuthorizationUrl == nil {
		testing.Fatal("expected supplemental authorization URL to be non-nil")
	}

	authorizationUrl := *responseBody.SupplementalAuthorizationUrl
	if !strings.Contains(authorizationUrl, testSupplementalAuthorizeEndpoint) {
		testing.Errorf("expected authorization URL to contain %q, got %q", testSupplementalAuthorizeEndpoint, authorizationUrl)
	}
	if !strings.Contains(authorizationUrl, testSupplementalClientIdentifier) {
		testing.Errorf("expected authorization URL to contain client_id %q, got %q", testSupplementalClientIdentifier, authorizationUrl)
	}
	if !strings.Contains(authorizationUrl, testCsrfState) {
		testing.Errorf("expected authorization URL to contain state %q, got %q", testCsrfState, authorizationUrl)
	}
}

func TestSessionStatus_CompleteSession_ReturnsNullAuthorizationUrl(testing *testing.T) {
	sessionStore := session.NewInMemorySessionStore()
	_ = createCompleteSession(sessionStore)
	supplementalClient := createTestSupplementalClient()

	handler := NewSessionStatusHandler(supplementalClient, sessionStore)
	wrappedHandler := wrapWithSessionMiddleware(handler, sessionStore)

	request := httptest.NewRequest(http.MethodGet, "/api/session/status", nil)
	request.AddCookie(&http.Cookie{Name: testCookieName, Value: "test-session-id"})
	recorder := httptest.NewRecorder()

	wrappedHandler.ServeHTTP(recorder, request)

	if recorder.Code != http.StatusOK {
		testing.Fatalf("expected status %d, got %d", http.StatusOK, recorder.Code)
	}

	var responseBody SessionStatusResponse
	decodingError := json.NewDecoder(recorder.Body).Decode(&responseBody)
	if decodingError != nil {
		testing.Fatalf("failed to decode response: %v", decodingError)
	}

	if responseBody.SessionStatus != session.SESSION_STATUS_COMPLETE {
		testing.Errorf("expected session status %q, got %q", session.SESSION_STATUS_COMPLETE, responseBody.SessionStatus)
	}

	if responseBody.SupplementalAuthorizationUrl != nil {
		testing.Errorf("expected supplemental authorization URL to be nil, got %q", *responseBody.SupplementalAuthorizationUrl)
	}
}

func TestSessionStatus_NoSession_Returns401(testing *testing.T) {
	sessionStore := session.NewInMemorySessionStore()
	supplementalClient := createTestSupplementalClient()

	handler := NewSessionStatusHandler(supplementalClient, sessionStore)
	wrappedHandler := wrapWithSessionMiddleware(handler, sessionStore)

	request := httptest.NewRequest(http.MethodGet, "/api/session/status", nil)
	recorder := httptest.NewRecorder()

	wrappedHandler.ServeHTTP(recorder, request)

	if recorder.Code != http.StatusUnauthorized {
		testing.Errorf("expected status %d, got %d", http.StatusUnauthorized, recorder.Code)
	}
}

func TestSessionStatus_NonGetMethod_Returns405(testing *testing.T) {
	sessionStore := session.NewInMemorySessionStore()
	supplementalClient := createTestSupplementalClient()

	handler := NewSessionStatusHandler(supplementalClient, sessionStore)
	wrappedHandler := wrapWithSessionMiddleware(handler, sessionStore)

	request := httptest.NewRequest(http.MethodPost, "/api/session/status", nil)
	recorder := httptest.NewRecorder()

	wrappedHandler.ServeHTTP(recorder, request)

	if recorder.Code != http.StatusMethodNotAllowed {
		testing.Errorf("expected status %d, got %d", http.StatusMethodNotAllowed, recorder.Code)
	}
}
