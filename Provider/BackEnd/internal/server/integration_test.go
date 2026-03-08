package server_test

import (
	"crypto/rsa"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"bytes"
	"os"
	"strings"

	"github.com/golang-jwt/jwt/v5"

	"github.com/mayo03062026/provider/backend/internal/cryptography"
	"github.com/mayo03062026/provider/backend/internal/hint"
	"github.com/mayo03062026/provider/backend/internal/interaction"
	"github.com/mayo03062026/provider/backend/internal/oidc"
	"github.com/mayo03062026/provider/backend/internal/server"
)

const TEST_CLIENT_IDENTIFIER = "test-client-id"
const TEST_CLIENT_SECRET = "test-client-secret"
const TEST_HINT_ISSUER = "https://hint-issuer.example.com"
const TEST_INTERACTION_COOKIE_NAME = "test_interaction"
const TEST_ISSUER = "https://test.example.com"

type testServerComponents struct {
	codeStore          *oidc.AuthorizationCodeStore
	hintKeyManager     *cryptography.KeyManager
	httpTestServer     *httptest.Server
	interactionStore   *interaction.InteractionStore
	providerKeyManager *cryptography.KeyManager
}

func createHintJwksServer(test *testing.T, hintKeyManager *cryptography.KeyManager) *httptest.Server {
	result := httptest.NewServer(http.HandlerFunc(func(responseWriter http.ResponseWriter, request *http.Request) {
		responseWriter.Header().Set("Content-Type", "application/json")
		responseWriter.Write(hintKeyManager.JsonWebKeySetBytes)
	}))
	test.Cleanup(func() {
		result.Close()
	})
	return result
}

func createTestIdTokenHint(
	test *testing.T,
	privateKey *rsa.PrivateKey,
	keyIdentifier string,
	issuer string,
	subject string,
	givenName string,
	familyName string,
	email string,
) string {
	currentTime := time.Now()
	expirationTime := currentTime.Add(1 * time.Hour)

	claims := jwt.MapClaims{
		"aud":         TEST_CLIENT_IDENTIFIER,
		"email":       email,
		"exp":         jwt.NewNumericDate(expirationTime),
		"family_name": familyName,
		"given_name":  givenName,
		"iat":         jwt.NewNumericDate(currentTime),
		"iss":         issuer,
		"sub":         subject,
	}

	token := jwt.NewWithClaims(jwt.SigningMethodRS256, claims)
	token.Header["kid"] = keyIdentifier

	result, signError := token.SignedString(privateKey)
	if signError != nil {
		test.Fatalf("failed to sign test id_token_hint: %v", signError)
	}
	return result
}

func createTestSpaDistributionDirectory(test *testing.T) string {
	temporaryDirectory, temporaryDirectoryError := os.MkdirTemp("", "spa-dist-test")
	if temporaryDirectoryError != nil {
		test.Fatalf("failed to create temp dir: %v", temporaryDirectoryError)
	}
	test.Cleanup(func() {
		os.RemoveAll(temporaryDirectory)
	})

	indexContent := []byte("<html><body>Test SPA</body></html>")
	writeError := os.WriteFile(temporaryDirectory+"/index.html", indexContent, 0644)
	if writeError != nil {
		test.Fatalf("failed to write index.html: %v", writeError)
	}

	return temporaryDirectory
}

func createTestServer(test *testing.T) testServerComponents {
	providerKeyManager, providerKeyManagerError := cryptography.NewKeyManager("")
	if providerKeyManagerError != nil {
		test.Fatalf("failed to create provider key manager: %v", providerKeyManagerError)
	}

	hintKeyManager, hintKeyManagerError := cryptography.NewKeyManager("")
	if hintKeyManagerError != nil {
		test.Fatalf("failed to create hint key manager: %v", hintKeyManagerError)
	}

	hintJwksServer := createHintJwksServer(test, hintKeyManager)

	hintValidationParameters := hint.HintValidationParameters{
		ExpectedAudience: "",
		ExpectedIssuer:   TEST_HINT_ISSUER,
		JwksUri:          hintJwksServer.URL,
	}

	hintValidator, hintValidatorError := hint.NewHintValidator(hintValidationParameters)
	if hintValidatorError != nil {
		test.Fatalf("failed to create hint validator: %v", hintValidatorError)
	}

	interactionStore := interaction.NewInteractionStore()
	codeStore := oidc.NewAuthorizationCodeStore()
	spaDistributionPath := createTestSpaDistributionDirectory(test)

	discoveryDocument := oidc.BuildDiscoveryDocument(TEST_ISSUER)

	multiplexer := http.NewServeMux()
	registrationError := server.RegisterRoutes(
		multiplexer,
		discoveryDocument,
		providerKeyManager,
		TEST_CLIENT_IDENTIFIER,
		TEST_CLIENT_SECRET,
		TEST_ISSUER,
		TEST_INTERACTION_COOKIE_NAME,
		hintValidator,
		interactionStore,
		codeStore,
		spaDistributionPath,
	)
	if registrationError != nil {
		test.Fatalf("failed to register routes: %v", registrationError)
	}

	httpTestServer := httptest.NewServer(multiplexer)
	test.Cleanup(func() {
		httpTestServer.Close()
	})

	result := testServerComponents{
		codeStore:          codeStore,
		hintKeyManager:     hintKeyManager,
		httpTestServer:     httpTestServer,
		interactionStore:   interactionStore,
		providerKeyManager: providerKeyManager,
	}
	return result
}

func TestDiscoveryEndpointReturnsValidJson(test *testing.T) {
	components := createTestServer(test)
	testServer := components.httpTestServer

	response, requestError := http.Get(testServer.URL + "/.well-known/openid-configuration")
	if requestError != nil {
		test.Fatalf("request failed: %v", requestError)
	}
	defer response.Body.Close()

	if response.StatusCode != http.StatusOK {
		test.Fatalf("expected status 200, got %d", response.StatusCode)
	}

	contentType := response.Header.Get("Content-Type")
	if contentType != "application/json" {
		test.Errorf("expected Content-Type 'application/json', got '%s'", contentType)
	}

	bodyBytes, readError := io.ReadAll(response.Body)
	if readError != nil {
		test.Fatalf("failed to read response body: %v", readError)
	}

	var discoveryDocument oidc.DiscoveryDocument
	parseError := json.Unmarshal(bodyBytes, &discoveryDocument)
	if parseError != nil {
		test.Fatalf("failed to parse discovery document: %v", parseError)
	}

	if discoveryDocument.Issuer != TEST_ISSUER {
		test.Errorf("expected issuer '%s', got '%s'", TEST_ISSUER, discoveryDocument.Issuer)
	}
	if discoveryDocument.AuthorizationEndpoint != TEST_ISSUER+"/authorize" {
		test.Errorf("expected authorization endpoint '%s/authorize', got '%s'", TEST_ISSUER, discoveryDocument.AuthorizationEndpoint)
	}
	if discoveryDocument.TokenEndpoint != TEST_ISSUER+"/token" {
		test.Errorf("expected token endpoint '%s/token', got '%s'", TEST_ISSUER, discoveryDocument.TokenEndpoint)
	}
	if discoveryDocument.JsonWebKeySetUri != TEST_ISSUER+"/.well-known/jwks.json" {
		test.Errorf("expected JWKS URI '%s/.well-known/jwks.json', got '%s'", TEST_ISSUER, discoveryDocument.JsonWebKeySetUri)
	}
}

func TestDiscoveryEndpointContainsSupplementalClaims(test *testing.T) {
	components := createTestServer(test)
	testServer := components.httpTestServer

	response, requestError := http.Get(testServer.URL + "/.well-known/openid-configuration")
	if requestError != nil {
		test.Fatalf("request failed: %v", requestError)
	}
	defer response.Body.Close()

	bodyBytes, readError := io.ReadAll(response.Body)
	if readError != nil {
		test.Fatalf("failed to read response body: %v", readError)
	}

	var discoveryDocument oidc.DiscoveryDocument
	json.Unmarshal(bodyBytes, &discoveryDocument)

	requiredClaims := []string{
		"given_name", "middle_name", "family_name", "suffix",
		"email", "phone_number", "phone_type",
	}

	claimsMap := make(map[string]bool)
	for _, item := range discoveryDocument.ClaimsSupported {
		claimsMap[item] = true
	}

	for _, item := range requiredClaims {
		if !claimsMap[item] {
			test.Errorf("missing required supplemental claim '%s'", item)
		}
	}
}

func TestJsonWebKeySetEndpointReturnsValidKeySet(test *testing.T) {
	components := createTestServer(test)
	testServer := components.httpTestServer

	response, requestError := http.Get(testServer.URL + "/.well-known/jwks.json")
	if requestError != nil {
		test.Fatalf("request failed: %v", requestError)
	}
	defer response.Body.Close()

	if response.StatusCode != http.StatusOK {
		test.Fatalf("expected status 200, got %d", response.StatusCode)
	}

	contentType := response.Header.Get("Content-Type")
	if contentType != "application/json" {
		test.Errorf("expected Content-Type 'application/json', got '%s'", contentType)
	}

	bodyBytes, readError := io.ReadAll(response.Body)
	if readError != nil {
		test.Fatalf("failed to read response body: %v", readError)
	}

	var jsonWebKeySet cryptography.JsonWebKeySet
	parseError := json.Unmarshal(bodyBytes, &jsonWebKeySet)
	if parseError != nil {
		test.Fatalf("failed to parse JWKS: %v", parseError)
	}

	if len(jsonWebKeySet.Keys) != 1 {
		test.Fatalf("expected 1 key, got %d", len(jsonWebKeySet.Keys))
	}

	firstKey := jsonWebKeySet.Keys[0]
	if firstKey.KeyType != "RSA" {
		test.Errorf("expected key type 'RSA', got '%s'", firstKey.KeyType)
	}
	if firstKey.Use != "sig" {
		test.Errorf("expected use 'sig', got '%s'", firstKey.Use)
	}
	if firstKey.Algorithm != "RS256" {
		test.Errorf("expected algorithm 'RS256', got '%s'", firstKey.Algorithm)
	}
	if firstKey.KeyIdentifier == "" {
		test.Error("expected non-empty key identifier")
	}
	if firstKey.Modulus == "" {
		test.Error("expected non-empty modulus")
	}
	if firstKey.Exponent == "" {
		test.Error("expected non-empty exponent")
	}
	if len(firstKey.CertificateChain) == 0 {
		test.Error("expected non-empty x5c certificate chain")
	}
}

func TestAuthorizeEndpointRedirectsToSpaWithCookie(test *testing.T) {
	components := createTestServer(test)
	testServer := components.httpTestServer

	idTokenHint := createTestIdTokenHint(
		test,
		components.hintKeyManager.PrivateKey,
		components.hintKeyManager.KeyIdentifier,
		TEST_HINT_ISSUER,
		"subject-abc-123",
		"Jane",
		"Doe",
		"jane@example.com",
	)

	httpClient := &http.Client{
		CheckRedirect: func(request *http.Request, via []*http.Request) error {
			return http.ErrUseLastResponse
		},
	}

	authorizeUrl := testServer.URL + "/authorize" +
		"?client_id=" + TEST_CLIENT_IDENTIFIER +
		"&redirect_uri=https://bff.example.com/callback" +
		"&response_type=code" +
		"&scope=openid" +
		"&state=test-state-value" +
		"&nonce=test-nonce-value" +
		"&id_token_hint=" + idTokenHint

	response, requestError := httpClient.Get(authorizeUrl)
	if requestError != nil {
		test.Fatalf("request failed: %v", requestError)
	}
	defer response.Body.Close()

	if response.StatusCode != http.StatusFound {
		test.Fatalf("expected status 302, got %d", response.StatusCode)
	}

	locationHeader := response.Header.Get("Location")
	if locationHeader != "/" {
		test.Errorf("expected redirect to '/', got '%s'", locationHeader)
	}

	interactionCookieFound := false
	for _, item := range response.Cookies() {
		if item.Name == TEST_INTERACTION_COOKIE_NAME {
			interactionCookieFound = true
			if !item.HttpOnly {
				test.Error("expected interaction cookie to be HttpOnly")
			}
			if item.Value == "" {
				test.Error("expected non-empty interaction cookie value")
			}
		}
	}

	if !interactionCookieFound {
		test.Error("expected interaction cookie to be set")
	}
}

func TestAuthorizeEndpointCreatesInteractionSession(test *testing.T) {
	components := createTestServer(test)
	testServer := components.httpTestServer

	idTokenHint := createTestIdTokenHint(
		test,
		components.hintKeyManager.PrivateKey,
		components.hintKeyManager.KeyIdentifier,
		TEST_HINT_ISSUER,
		"subject-xyz-789",
		"John",
		"Smith",
		"john@example.com",
	)

	httpClient := &http.Client{
		CheckRedirect: func(request *http.Request, via []*http.Request) error {
			return http.ErrUseLastResponse
		},
	}

	authorizeUrl := testServer.URL + "/authorize" +
		"?client_id=" + TEST_CLIENT_IDENTIFIER +
		"&redirect_uri=https://bff.example.com/callback" +
		"&response_type=code" +
		"&scope=openid" +
		"&state=my-state" +
		"&nonce=my-nonce" +
		"&id_token_hint=" + idTokenHint

	response, requestError := httpClient.Get(authorizeUrl)
	if requestError != nil {
		test.Fatalf("request failed: %v", requestError)
	}
	defer response.Body.Close()

	interactionCookieValue := ""
	for _, item := range response.Cookies() {
		if item.Name == TEST_INTERACTION_COOKIE_NAME {
			interactionCookieValue = item.Value
		}
	}

	if interactionCookieValue == "" {
		test.Fatal("interaction cookie not found")
	}

	storedInteraction, retrieveError := components.interactionStore.Retrieve(interactionCookieValue)
	if retrieveError != nil {
		test.Fatalf("failed to retrieve interaction: %v", retrieveError)
	}

	if storedInteraction.HintSubject != "subject-xyz-789" {
		test.Errorf("expected hint subject 'subject-xyz-789', got '%s'", storedInteraction.HintSubject)
	}

	if storedInteraction.HintGivenName != "John" {
		test.Errorf("expected hint given name 'John', got '%s'", storedInteraction.HintGivenName)
	}

	if storedInteraction.HintFamilyName != "Smith" {
		test.Errorf("expected hint family name 'Smith', got '%s'", storedInteraction.HintFamilyName)
	}

	if storedInteraction.HintEmail != "john@example.com" {
		test.Errorf("expected hint email 'john@example.com', got '%s'", storedInteraction.HintEmail)
	}

	if storedInteraction.ClientIdentifier != TEST_CLIENT_IDENTIFIER {
		test.Errorf("expected client identifier '%s', got '%s'", TEST_CLIENT_IDENTIFIER, storedInteraction.ClientIdentifier)
	}

	if storedInteraction.RedirectUri != "https://bff.example.com/callback" {
		test.Errorf("expected redirect URI 'https://bff.example.com/callback', got '%s'", storedInteraction.RedirectUri)
	}

	if storedInteraction.State != "my-state" {
		test.Errorf("expected state 'my-state', got '%s'", storedInteraction.State)
	}

	if storedInteraction.Nonce != "my-nonce" {
		test.Errorf("expected nonce 'my-nonce', got '%s'", storedInteraction.Nonce)
	}
}

func TestAuthorizeEndpointRejectsInvalidClientIdentifier(test *testing.T) {
	components := createTestServer(test)
	testServer := components.httpTestServer

	idTokenHint := createTestIdTokenHint(
		test,
		components.hintKeyManager.PrivateKey,
		components.hintKeyManager.KeyIdentifier,
		TEST_HINT_ISSUER,
		"subject-123",
		"Jane",
		"Doe",
		"jane@example.com",
	)

	httpClient := &http.Client{
		CheckRedirect: func(request *http.Request, via []*http.Request) error {
			return http.ErrUseLastResponse
		},
	}

	authorizeUrl := testServer.URL + "/authorize" +
		"?client_id=wrong-client" +
		"&redirect_uri=https://bff.example.com/callback" +
		"&response_type=code" +
		"&scope=openid" +
		"&state=test-state" +
		"&nonce=test-nonce" +
		"&id_token_hint=" + idTokenHint

	response, requestError := httpClient.Get(authorizeUrl)
	if requestError != nil {
		test.Fatalf("request failed: %v", requestError)
	}
	defer response.Body.Close()

	if response.StatusCode != http.StatusFound {
		test.Fatalf("expected status 302, got %d", response.StatusCode)
	}

	locationHeader := response.Header.Get("Location")
	if locationHeader == "/" {
		test.Error("expected error redirect, not redirect to SPA")
	}
}

func TestAuthorizeEndpointRejectsMissingIdTokenHint(test *testing.T) {
	components := createTestServer(test)
	testServer := components.httpTestServer

	httpClient := &http.Client{
		CheckRedirect: func(request *http.Request, via []*http.Request) error {
			return http.ErrUseLastResponse
		},
	}

	authorizeUrl := testServer.URL + "/authorize" +
		"?client_id=" + TEST_CLIENT_IDENTIFIER +
		"&redirect_uri=https://bff.example.com/callback" +
		"&response_type=code" +
		"&scope=openid" +
		"&state=test-state" +
		"&nonce=test-nonce"

	response, requestError := httpClient.Get(authorizeUrl)
	if requestError != nil {
		test.Fatalf("request failed: %v", requestError)
	}
	defer response.Body.Close()

	if response.StatusCode != http.StatusFound {
		test.Fatalf("expected status 302, got %d", response.StatusCode)
	}

	locationHeader := response.Header.Get("Location")
	if locationHeader == "/" {
		test.Error("expected error redirect, not redirect to SPA")
	}
}

func TestAuthorizeEndpointReturnsBadRequestForMissingRedirectUri(test *testing.T) {
	components := createTestServer(test)
	testServer := components.httpTestServer

	httpClient := &http.Client{
		CheckRedirect: func(request *http.Request, via []*http.Request) error {
			return http.ErrUseLastResponse
		},
	}

	authorizeUrl := testServer.URL + "/authorize" +
		"?client_id=wrong-client" +
		"&response_type=code" +
		"&scope=openid" +
		"&state=test-state" +
		"&nonce=test-nonce"

	response, requestError := httpClient.Get(authorizeUrl)
	if requestError != nil {
		test.Fatalf("request failed: %v", requestError)
	}
	defer response.Body.Close()

	if response.StatusCode != http.StatusBadRequest {
		test.Fatalf("expected status 400 when redirect_uri is missing, got %d", response.StatusCode)
	}
}

func TestAuthorizeEndpointRejectsInvalidHintIssuer(test *testing.T) {
	components := createTestServer(test)
	testServer := components.httpTestServer

	idTokenHint := createTestIdTokenHint(
		test,
		components.hintKeyManager.PrivateKey,
		components.hintKeyManager.KeyIdentifier,
		"https://wrong-issuer.example.com",
		"subject-123",
		"Jane",
		"Doe",
		"jane@example.com",
	)

	httpClient := &http.Client{
		CheckRedirect: func(request *http.Request, via []*http.Request) error {
			return http.ErrUseLastResponse
		},
	}

	authorizeUrl := testServer.URL + "/authorize" +
		"?client_id=" + TEST_CLIENT_IDENTIFIER +
		"&redirect_uri=https://bff.example.com/callback" +
		"&response_type=code" +
		"&scope=openid" +
		"&state=test-state" +
		"&nonce=test-nonce" +
		"&id_token_hint=" + idTokenHint

	response, requestError := httpClient.Get(authorizeUrl)
	if requestError != nil {
		test.Fatalf("request failed: %v", requestError)
	}
	defer response.Body.Close()

	if response.StatusCode != http.StatusFound {
		test.Fatalf("expected status 302, got %d", response.StatusCode)
	}

	locationHeader := response.Header.Get("Location")
	if locationHeader == "/" {
		test.Error("expected error redirect for invalid hint issuer, not redirect to SPA")
	}
}

const TEST_BFF_CALLBACK_URL = "https://bff.example.com/callback"
const TEST_HINT_EMAIL = "jane@example.com"
const TEST_HINT_FAMILY_NAME = "Doe"
const TEST_HINT_GIVEN_NAME = "Jane"
const TEST_HINT_SUBJECT = "subject-abc-123"
const TEST_NONCE = "test-nonce-value"
const TEST_STATE = "test-state-value"

func authorizeAndGetInteractionCookie(
	test *testing.T,
	components testServerComponents,
) *http.Cookie {
	idTokenHint := createTestIdTokenHint(
		test,
		components.hintKeyManager.PrivateKey,
		components.hintKeyManager.KeyIdentifier,
		TEST_HINT_ISSUER,
		TEST_HINT_SUBJECT,
		TEST_HINT_GIVEN_NAME,
		TEST_HINT_FAMILY_NAME,
		TEST_HINT_EMAIL,
	)

	httpClient := &http.Client{
		CheckRedirect: func(request *http.Request, via []*http.Request) error {
			return http.ErrUseLastResponse
		},
	}

	authorizeUrl := components.httpTestServer.URL + "/authorize" +
		"?client_id=" + TEST_CLIENT_IDENTIFIER +
		"&redirect_uri=" + TEST_BFF_CALLBACK_URL +
		"&response_type=code" +
		"&scope=openid" +
		"&state=" + TEST_STATE +
		"&nonce=" + TEST_NONCE +
		"&id_token_hint=" + idTokenHint

	response, requestError := httpClient.Get(authorizeUrl)
	if requestError != nil {
		test.Fatalf("authorize request failed: %v", requestError)
	}
	defer response.Body.Close()

	for _, item := range response.Cookies() {
		if item.Name == TEST_INTERACTION_COOKIE_NAME {
			result := item
			return result
		}
	}

	test.Fatal("interaction cookie not found after authorization")
	return nil
}

func TestGetInteractionReturnsHintIdentity(test *testing.T) {
	components := createTestServer(test)
	interactionCookie := authorizeAndGetInteractionCookie(test, components)

	request, requestError := http.NewRequest("GET", components.httpTestServer.URL+"/api/interaction", nil)
	if requestError != nil {
		test.Fatalf("failed to create request: %v", requestError)
	}
	request.AddCookie(interactionCookie)

	httpClient := &http.Client{}
	response, responseError := httpClient.Do(request)
	if responseError != nil {
		test.Fatalf("request failed: %v", responseError)
	}
	defer response.Body.Close()

	if response.StatusCode != http.StatusOK {
		test.Fatalf("expected status 200, got %d", response.StatusCode)
	}

	bodyBytes, readError := io.ReadAll(response.Body)
	if readError != nil {
		test.Fatalf("failed to read response body: %v", readError)
	}

	var contextResponse map[string]string
	parseError := json.Unmarshal(bodyBytes, &contextResponse)
	if parseError != nil {
		test.Fatalf("failed to parse response: %v", parseError)
	}

	if contextResponse["subject"] != TEST_HINT_SUBJECT {
		test.Errorf("expected subject '%s', got '%s'", TEST_HINT_SUBJECT, contextResponse["subject"])
	}

	if contextResponse["given_name"] != TEST_HINT_GIVEN_NAME {
		test.Errorf("expected given_name '%s', got '%s'", TEST_HINT_GIVEN_NAME, contextResponse["given_name"])
	}

	if contextResponse["family_name"] != TEST_HINT_FAMILY_NAME {
		test.Errorf("expected family_name '%s', got '%s'", TEST_HINT_FAMILY_NAME, contextResponse["family_name"])
	}

	if contextResponse["email"] != TEST_HINT_EMAIL {
		test.Errorf("expected email '%s', got '%s'", TEST_HINT_EMAIL, contextResponse["email"])
	}
}

func TestGetInteractionReturnsUnauthorizedWithoutCookie(test *testing.T) {
	components := createTestServer(test)

	response, responseError := http.Get(components.httpTestServer.URL + "/api/interaction")
	if responseError != nil {
		test.Fatalf("request failed: %v", responseError)
	}
	defer response.Body.Close()

	if response.StatusCode != http.StatusUnauthorized {
		test.Fatalf("expected status 401, got %d", response.StatusCode)
	}
}

func TestGetInteractionReturnsUnauthorizedWithInvalidCookie(test *testing.T) {
	components := createTestServer(test)

	invalidCookie := &http.Cookie{
		Name:  TEST_INTERACTION_COOKIE_NAME,
		Value: "nonexistent-interaction-id",
	}

	request, requestError := http.NewRequest("GET", components.httpTestServer.URL+"/api/interaction", nil)
	if requestError != nil {
		test.Fatalf("failed to create request: %v", requestError)
	}
	request.AddCookie(invalidCookie)

	httpClient := &http.Client{}
	response, responseError := httpClient.Do(request)
	if responseError != nil {
		test.Fatalf("request failed: %v", responseError)
	}
	defer response.Body.Close()

	if response.StatusCode != http.StatusUnauthorized {
		test.Fatalf("expected status 401, got %d", response.StatusCode)
	}
}

func TestSubmitInteractionReturnsRedirectUrl(test *testing.T) {
	components := createTestServer(test)
	interactionCookie := authorizeAndGetInteractionCookie(test, components)

	submissionBody := `{
		"given_name": "Jane",
		"middle_name": "Marie",
		"family_name": "Doe",
		"suffix": "Jr.",
		"email": "jane.doe@example.com",
		"phone_country_code": "+1",
		"phone_number": "5551234567",
		"phone_type": "mobile"
	}`

	request, requestError := http.NewRequest(
		"POST",
		components.httpTestServer.URL+"/api/interaction/submit",
		bytes.NewBufferString(submissionBody),
	)
	if requestError != nil {
		test.Fatalf("failed to create request: %v", requestError)
	}
	request.Header.Set("Content-Type", "application/json")
	request.AddCookie(interactionCookie)

	httpClient := &http.Client{}
	response, responseError := httpClient.Do(request)
	if responseError != nil {
		test.Fatalf("request failed: %v", responseError)
	}
	defer response.Body.Close()

	if response.StatusCode != http.StatusOK {
		bodyBytes, _ := io.ReadAll(response.Body)
		test.Fatalf("expected status 200, got %d: %s", response.StatusCode, string(bodyBytes))
	}

	bodyBytes, readError := io.ReadAll(response.Body)
	if readError != nil {
		test.Fatalf("failed to read response body: %v", readError)
	}

	var redirectResponse map[string]string
	parseError := json.Unmarshal(bodyBytes, &redirectResponse)
	if parseError != nil {
		test.Fatalf("failed to parse response: %v", parseError)
	}

	redirectUrl := redirectResponse["redirect_url"]
	if redirectUrl == "" {
		test.Fatal("expected non-empty redirect_url")
	}

	hasCallbackPrefix := strings.HasPrefix(redirectUrl, TEST_BFF_CALLBACK_URL+"?code=")
	if !hasCallbackPrefix {
		test.Errorf("expected redirect_url to start with '%s?code=', got '%s'", TEST_BFF_CALLBACK_URL, redirectUrl)
	}

	containsState := strings.Contains(redirectUrl, "&state="+TEST_STATE)
	if !containsState {
		test.Errorf("expected redirect_url to contain state parameter, got '%s'", redirectUrl)
	}
}

func TestSubmitInteractionMarksInteractionComplete(test *testing.T) {
	components := createTestServer(test)
	interactionCookie := authorizeAndGetInteractionCookie(test, components)

	submissionBody := `{
		"given_name": "Jane",
		"middle_name": "Marie",
		"family_name": "Doe",
		"suffix": "Jr.",
		"email": "jane.doe@example.com",
		"phone_country_code": "+1",
		"phone_number": "5551234567",
		"phone_type": "mobile"
	}`

	request, requestError := http.NewRequest(
		"POST",
		components.httpTestServer.URL+"/api/interaction/submit",
		bytes.NewBufferString(submissionBody),
	)
	if requestError != nil {
		test.Fatalf("failed to create request: %v", requestError)
	}
	request.Header.Set("Content-Type", "application/json")
	request.AddCookie(interactionCookie)

	httpClient := &http.Client{}
	response, responseError := httpClient.Do(request)
	if responseError != nil {
		test.Fatalf("request failed: %v", responseError)
	}
	defer response.Body.Close()

	storedInteraction, retrieveError := components.interactionStore.Retrieve(interactionCookie.Value)
	if retrieveError != nil {
		test.Fatalf("failed to retrieve interaction: %v", retrieveError)
	}

	if storedInteraction.Status != "complete" {
		test.Errorf("expected status 'complete', got '%s'", storedInteraction.Status)
	}

	if storedInteraction.AuthorizationCode == "" {
		test.Error("expected non-empty authorization code")
	}

	if storedInteraction.SupplementalClaims["given_name"] != "Jane" {
		test.Errorf("expected supplemental given_name 'Jane', got '%s'", storedInteraction.SupplementalClaims["given_name"])
	}

	if storedInteraction.SupplementalClaims["middle_name"] != "Marie" {
		test.Errorf("expected supplemental middle_name 'Marie', got '%s'", storedInteraction.SupplementalClaims["middle_name"])
	}
}

func TestSubmitInteractionRejectsIncompleteClaims(test *testing.T) {
	components := createTestServer(test)
	interactionCookie := authorizeAndGetInteractionCookie(test, components)

	submissionBody := `{
		"given_name": "Jane",
		"family_name": "Doe"
	}`

	request, requestError := http.NewRequest(
		"POST",
		components.httpTestServer.URL+"/api/interaction/submit",
		bytes.NewBufferString(submissionBody),
	)
	if requestError != nil {
		test.Fatalf("failed to create request: %v", requestError)
	}
	request.Header.Set("Content-Type", "application/json")
	request.AddCookie(interactionCookie)

	httpClient := &http.Client{}
	response, responseError := httpClient.Do(request)
	if responseError != nil {
		test.Fatalf("request failed: %v", responseError)
	}
	defer response.Body.Close()

	if response.StatusCode != http.StatusBadRequest {
		test.Fatalf("expected status 400, got %d", response.StatusCode)
	}
}

func TestSubmitInteractionReturnsUnauthorizedWithoutCookie(test *testing.T) {
	components := createTestServer(test)

	submissionBody := `{
		"given_name": "Jane",
		"middle_name": "Marie",
		"family_name": "Doe",
		"suffix": "Jr.",
		"email": "jane.doe@example.com",
		"phone_country_code": "+1",
		"phone_number": "5551234567",
		"phone_type": "mobile"
	}`

	request, requestError := http.NewRequest(
		"POST",
		components.httpTestServer.URL+"/api/interaction/submit",
		bytes.NewBufferString(submissionBody),
	)
	if requestError != nil {
		test.Fatalf("failed to create request: %v", requestError)
	}
	request.Header.Set("Content-Type", "application/json")

	httpClient := &http.Client{}
	response, responseError := httpClient.Do(request)
	if responseError != nil {
		test.Fatalf("request failed: %v", responseError)
	}
	defer response.Body.Close()

	if response.StatusCode != http.StatusUnauthorized {
		test.Fatalf("expected status 401, got %d", response.StatusCode)
	}
}

func TestSpaServesIndexHtmlForRootPath(test *testing.T) {
	components := createTestServer(test)

	response, requestError := http.Get(components.httpTestServer.URL + "/")
	if requestError != nil {
		test.Fatalf("request failed: %v", requestError)
	}
	defer response.Body.Close()

	if response.StatusCode != http.StatusOK {
		test.Fatalf("expected status 200, got %d", response.StatusCode)
	}

	bodyBytes, readError := io.ReadAll(response.Body)
	if readError != nil {
		test.Fatalf("failed to read response body: %v", readError)
	}

	bodyString := string(bodyBytes)
	containsTestContent := strings.Contains(bodyString, "Test SPA")
	if !containsTestContent {
		test.Errorf("expected response to contain 'Test SPA', got '%s'", bodyString)
	}
}

func TestSpaFallsBackToIndexHtmlForUnknownPaths(test *testing.T) {
	components := createTestServer(test)

	httpClient := &http.Client{
		CheckRedirect: func(request *http.Request, via []*http.Request) error {
			return http.ErrUseLastResponse
		},
	}

	response, requestError := httpClient.Get(components.httpTestServer.URL + "/some/spa/route")
	if requestError != nil {
		test.Fatalf("request failed: %v", requestError)
	}
	defer response.Body.Close()

	if response.StatusCode != http.StatusOK {
		test.Fatalf("expected status 200, got %d", response.StatusCode)
	}

	bodyBytes, readError := io.ReadAll(response.Body)
	if readError != nil {
		test.Fatalf("failed to read response body: %v", readError)
	}

	bodyString := string(bodyBytes)
	containsTestContent := strings.Contains(bodyString, "Test SPA")
	if !containsTestContent {
		test.Errorf("expected fallback to index.html with 'Test SPA', got '%s'", bodyString)
	}
}

func TestFullSpaApiFlow(test *testing.T) {
	components := createTestServer(test)

	interactionCookie := authorizeAndGetInteractionCookie(test, components)

	getInteractionRequest, _ := http.NewRequest("GET", components.httpTestServer.URL+"/api/interaction", nil)
	getInteractionRequest.AddCookie(interactionCookie)

	httpClient := &http.Client{}
	getResponse, getError := httpClient.Do(getInteractionRequest)
	if getError != nil {
		test.Fatalf("get interaction failed: %v", getError)
	}
	defer getResponse.Body.Close()

	if getResponse.StatusCode != http.StatusOK {
		test.Fatalf("expected get interaction status 200, got %d", getResponse.StatusCode)
	}

	getBodyBytes, _ := io.ReadAll(getResponse.Body)
	var contextResponse map[string]string
	json.Unmarshal(getBodyBytes, &contextResponse)

	if contextResponse["subject"] != TEST_HINT_SUBJECT {
		test.Errorf("expected subject '%s', got '%s'", TEST_HINT_SUBJECT, contextResponse["subject"])
	}

	submissionBody := `{
		"given_name": "Jane",
		"middle_name": "Marie",
		"family_name": "Doe",
		"suffix": "Jr.",
		"email": "jane.doe@example.com",
		"phone_country_code": "+1",
		"phone_number": "5551234567",
		"phone_type": "mobile"
	}`

	submitRequest, _ := http.NewRequest(
		"POST",
		components.httpTestServer.URL+"/api/interaction/submit",
		bytes.NewBufferString(submissionBody),
	)
	submitRequest.Header.Set("Content-Type", "application/json")
	submitRequest.AddCookie(interactionCookie)

	submitResponse, submitError := httpClient.Do(submitRequest)
	if submitError != nil {
		test.Fatalf("submit failed: %v", submitError)
	}
	defer submitResponse.Body.Close()

	if submitResponse.StatusCode != http.StatusOK {
		test.Fatalf("expected submit status 200, got %d", submitResponse.StatusCode)
	}

	submitBodyBytes, _ := io.ReadAll(submitResponse.Body)
	var redirectResponse map[string]string
	json.Unmarshal(submitBodyBytes, &redirectResponse)

	redirectUrl := redirectResponse["redirect_url"]
	hasCallbackPrefix := strings.HasPrefix(redirectUrl, TEST_BFF_CALLBACK_URL+"?code=")
	if !hasCallbackPrefix {
		test.Fatalf("expected redirect_url to start with callback URL, got '%s'", redirectUrl)
	}

	storedInteraction, retrieveError := components.interactionStore.Retrieve(interactionCookie.Value)
	if retrieveError != nil {
		test.Fatalf("failed to retrieve completed interaction: %v", retrieveError)
	}

	if storedInteraction.Status != "complete" {
		test.Errorf("expected interaction status 'complete', got '%s'", storedInteraction.Status)
	}

	_, codeExchangeError := components.codeStore.Exchange(storedInteraction.AuthorizationCode)
	if codeExchangeError != nil {
		test.Fatalf("failed to exchange authorization code: %v", codeExchangeError)
	}
}

func authorizeAndSubmit(
	test *testing.T,
	components testServerComponents,
) (string, *http.Cookie) {
	interactionCookie := authorizeAndGetInteractionCookie(test, components)

	submissionBody := `{
		"given_name": "Jane",
		"middle_name": "Marie",
		"family_name": "Doe",
		"suffix": "Jr.",
		"email": "jane.doe@example.com",
		"phone_country_code": "+1",
		"phone_number": "5551234567",
		"phone_type": "mobile"
	}`

	submitRequest, _ := http.NewRequest(
		"POST",
		components.httpTestServer.URL+"/api/interaction/submit",
		bytes.NewBufferString(submissionBody),
	)
	submitRequest.Header.Set("Content-Type", "application/json")
	submitRequest.AddCookie(interactionCookie)

	httpClient := &http.Client{}
	submitResponse, submitError := httpClient.Do(submitRequest)
	if submitError != nil {
		test.Fatalf("submit failed: %v", submitError)
	}
	defer submitResponse.Body.Close()

	if submitResponse.StatusCode != http.StatusOK {
		bodyBytes, _ := io.ReadAll(submitResponse.Body)
		test.Fatalf("expected submit status 200, got %d: %s", submitResponse.StatusCode, string(bodyBytes))
	}

	submitBodyBytes, _ := io.ReadAll(submitResponse.Body)
	var redirectResponse map[string]string
	json.Unmarshal(submitBodyBytes, &redirectResponse)

	redirectUrl := redirectResponse["redirect_url"]
	codeStart := strings.Index(redirectUrl, "code=") + len("code=")
	codeEnd := strings.Index(redirectUrl, "&state=")
	authorizationCode := redirectUrl[codeStart:codeEnd]

	return authorizationCode, interactionCookie
}

func TestTokenEndpointReturnsValidTokenResponse(test *testing.T) {
	components := createTestServer(test)
	authorizationCode, _ := authorizeAndSubmit(test, components)

	tokenRequestBody := "grant_type=authorization_code" +
		"&code=" + authorizationCode +
		"&redirect_uri=" + TEST_BFF_CALLBACK_URL +
		"&client_id=" + TEST_CLIENT_IDENTIFIER +
		"&client_secret=" + TEST_CLIENT_SECRET

	tokenRequest, _ := http.NewRequest(
		"POST",
		components.httpTestServer.URL+"/token",
		strings.NewReader(tokenRequestBody),
	)
	tokenRequest.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	httpClient := &http.Client{}
	tokenResponse, tokenError := httpClient.Do(tokenRequest)
	if tokenError != nil {
		test.Fatalf("token request failed: %v", tokenError)
	}
	defer tokenResponse.Body.Close()

	if tokenResponse.StatusCode != http.StatusOK {
		bodyBytes, _ := io.ReadAll(tokenResponse.Body)
		test.Fatalf("expected status 200, got %d: %s", tokenResponse.StatusCode, string(bodyBytes))
	}

	contentType := tokenResponse.Header.Get("Content-Type")
	if contentType != "application/json" {
		test.Errorf("expected Content-Type 'application/json', got '%s'", contentType)
	}

	cacheControl := tokenResponse.Header.Get("Cache-Control")
	if cacheControl != "no-store" {
		test.Errorf("expected Cache-Control 'no-store', got '%s'", cacheControl)
	}

	bodyBytes, readError := io.ReadAll(tokenResponse.Body)
	if readError != nil {
		test.Fatalf("failed to read token response: %v", readError)
	}

	var parsedResponse oidc.TokenResponse
	parseError := json.Unmarshal(bodyBytes, &parsedResponse)
	if parseError != nil {
		test.Fatalf("failed to parse token response: %v", parseError)
	}

	if parsedResponse.AccessToken == "" {
		test.Error("expected non-empty access_token")
	}

	if parsedResponse.TokenType != "Bearer" {
		test.Errorf("expected token_type 'Bearer', got '%s'", parsedResponse.TokenType)
	}

	if parsedResponse.ExpiresIn != 3600 {
		test.Errorf("expected expires_in 3600, got %d", parsedResponse.ExpiresIn)
	}

	if parsedResponse.IdentityToken == "" {
		test.Error("expected non-empty id_token")
	}
}

func TestTokenEndpointIdentityTokenContainsCorrectClaims(test *testing.T) {
	components := createTestServer(test)
	authorizationCode, _ := authorizeAndSubmit(test, components)

	tokenRequestBody := "grant_type=authorization_code" +
		"&code=" + authorizationCode +
		"&redirect_uri=" + TEST_BFF_CALLBACK_URL +
		"&client_id=" + TEST_CLIENT_IDENTIFIER +
		"&client_secret=" + TEST_CLIENT_SECRET

	tokenRequest, _ := http.NewRequest(
		"POST",
		components.httpTestServer.URL+"/token",
		strings.NewReader(tokenRequestBody),
	)
	tokenRequest.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	httpClient := &http.Client{}
	tokenResponse, tokenError := httpClient.Do(tokenRequest)
	if tokenError != nil {
		test.Fatalf("token request failed: %v", tokenError)
	}
	defer tokenResponse.Body.Close()

	bodyBytes, _ := io.ReadAll(tokenResponse.Body)
	var parsedResponse oidc.TokenResponse
	json.Unmarshal(bodyBytes, &parsedResponse)

	parsedToken, parseError := jwt.Parse(parsedResponse.IdentityToken, func(token *jwt.Token) (interface{}, error) {
		result := &components.providerKeyManager.PrivateKey.PublicKey
		return result, nil
	})
	if parseError != nil {
		test.Fatalf("failed to parse identity token: %v", parseError)
	}

	claims, claimsValid := parsedToken.Claims.(jwt.MapClaims)
	if !claimsValid {
		test.Fatal("failed to extract claims")
	}

	subjectClaim, subjectError := claims.GetSubject()
	if subjectError != nil {
		test.Fatalf("failed to get subject: %v", subjectError)
	}
	if subjectClaim != TEST_HINT_SUBJECT {
		test.Errorf("expected subject '%s', got '%s'", TEST_HINT_SUBJECT, subjectClaim)
	}

	issuerClaim, issuerError := claims.GetIssuer()
	if issuerError != nil {
		test.Fatalf("failed to get issuer: %v", issuerError)
	}
	if issuerClaim != TEST_ISSUER {
		test.Errorf("expected issuer '%s', got '%s'", TEST_ISSUER, issuerClaim)
	}

	nonceClaim := claims["nonce"]
	if nonceClaim != TEST_NONCE {
		test.Errorf("expected nonce '%s', got '%v'", TEST_NONCE, nonceClaim)
	}

	givenNameClaim := claims["given_name"]
	if givenNameClaim != "Jane" {
		test.Errorf("expected given_name 'Jane', got '%v'", givenNameClaim)
	}

	middleNameClaim := claims["middle_name"]
	if middleNameClaim != "Marie" {
		test.Errorf("expected middle_name 'Marie', got '%v'", middleNameClaim)
	}

	familyNameClaim := claims["family_name"]
	if familyNameClaim != "Doe" {
		test.Errorf("expected family_name 'Doe', got '%v'", familyNameClaim)
	}

	suffixClaim := claims["suffix"]
	if suffixClaim != "Jr." {
		test.Errorf("expected suffix 'Jr.', got '%v'", suffixClaim)
	}

	emailClaim := claims["email"]
	if emailClaim != "jane.doe@example.com" {
		test.Errorf("expected email 'jane.doe@example.com', got '%v'", emailClaim)
	}

	phoneNumberClaim := claims["phone_number"]
	if phoneNumberClaim != "5551234567" {
		test.Errorf("expected phone_number '5551234567', got '%v'", phoneNumberClaim)
	}

	phoneTypeClaim := claims["phone_type"]
	if phoneTypeClaim != "mobile" {
		test.Errorf("expected phone_type 'mobile', got '%v'", phoneTypeClaim)
	}

	keyIdentifier := parsedToken.Header["kid"]
	if keyIdentifier != components.providerKeyManager.KeyIdentifier {
		test.Errorf("expected kid '%s', got '%v'", components.providerKeyManager.KeyIdentifier, keyIdentifier)
	}
}

func TestTokenEndpointRejectsReusedCode(test *testing.T) {
	components := createTestServer(test)
	authorizationCode, _ := authorizeAndSubmit(test, components)

	tokenRequestBody := "grant_type=authorization_code" +
		"&code=" + authorizationCode +
		"&redirect_uri=" + TEST_BFF_CALLBACK_URL +
		"&client_id=" + TEST_CLIENT_IDENTIFIER +
		"&client_secret=" + TEST_CLIENT_SECRET

	httpClient := &http.Client{}

	firstRequest, _ := http.NewRequest(
		"POST",
		components.httpTestServer.URL+"/token",
		strings.NewReader(tokenRequestBody),
	)
	firstRequest.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	firstResponse, firstError := httpClient.Do(firstRequest)
	if firstError != nil {
		test.Fatalf("first token request failed: %v", firstError)
	}
	firstResponse.Body.Close()

	if firstResponse.StatusCode != http.StatusOK {
		test.Fatalf("expected first request status 200, got %d", firstResponse.StatusCode)
	}

	secondRequest, _ := http.NewRequest(
		"POST",
		components.httpTestServer.URL+"/token",
		strings.NewReader(tokenRequestBody),
	)
	secondRequest.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	secondResponse, secondError := httpClient.Do(secondRequest)
	if secondError != nil {
		test.Fatalf("second token request failed: %v", secondError)
	}
	defer secondResponse.Body.Close()

	if secondResponse.StatusCode != http.StatusBadRequest {
		test.Errorf("expected status 400 for reused code, got %d", secondResponse.StatusCode)
	}
}

func TestTokenEndpointRejectsInvalidClientSecret(test *testing.T) {
	components := createTestServer(test)
	authorizationCode, _ := authorizeAndSubmit(test, components)

	tokenRequestBody := "grant_type=authorization_code" +
		"&code=" + authorizationCode +
		"&redirect_uri=" + TEST_BFF_CALLBACK_URL +
		"&client_id=" + TEST_CLIENT_IDENTIFIER +
		"&client_secret=wrong-secret"

	tokenRequest, _ := http.NewRequest(
		"POST",
		components.httpTestServer.URL+"/token",
		strings.NewReader(tokenRequestBody),
	)
	tokenRequest.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	httpClient := &http.Client{}
	tokenResponse, tokenError := httpClient.Do(tokenRequest)
	if tokenError != nil {
		test.Fatalf("token request failed: %v", tokenError)
	}
	defer tokenResponse.Body.Close()

	if tokenResponse.StatusCode != http.StatusUnauthorized {
		test.Errorf("expected status 401 for invalid secret, got %d", tokenResponse.StatusCode)
	}

	bodyBytes, _ := io.ReadAll(tokenResponse.Body)
	var errorResponse map[string]string
	json.Unmarshal(bodyBytes, &errorResponse)

	if errorResponse["error"] != "invalid_client" {
		test.Errorf("expected error 'invalid_client', got '%s'", errorResponse["error"])
	}
}

func TestTokenEndpointRejectsMismatchedRedirectUri(test *testing.T) {
	components := createTestServer(test)
	authorizationCode, _ := authorizeAndSubmit(test, components)

	tokenRequestBody := "grant_type=authorization_code" +
		"&code=" + authorizationCode +
		"&redirect_uri=https://evil.example.com/callback" +
		"&client_id=" + TEST_CLIENT_IDENTIFIER +
		"&client_secret=" + TEST_CLIENT_SECRET

	tokenRequest, _ := http.NewRequest(
		"POST",
		components.httpTestServer.URL+"/token",
		strings.NewReader(tokenRequestBody),
	)
	tokenRequest.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	httpClient := &http.Client{}
	tokenResponse, tokenError := httpClient.Do(tokenRequest)
	if tokenError != nil {
		test.Fatalf("token request failed: %v", tokenError)
	}
	defer tokenResponse.Body.Close()

	if tokenResponse.StatusCode != http.StatusBadRequest {
		test.Errorf("expected status 400 for mismatched redirect_uri, got %d", tokenResponse.StatusCode)
	}
}

func TestTokenEndpointRejectsInvalidCode(test *testing.T) {
	components := createTestServer(test)

	tokenRequestBody := "grant_type=authorization_code" +
		"&code=nonexistent-code" +
		"&redirect_uri=" + TEST_BFF_CALLBACK_URL +
		"&client_id=" + TEST_CLIENT_IDENTIFIER +
		"&client_secret=" + TEST_CLIENT_SECRET

	tokenRequest, _ := http.NewRequest(
		"POST",
		components.httpTestServer.URL+"/token",
		strings.NewReader(tokenRequestBody),
	)
	tokenRequest.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	httpClient := &http.Client{}
	tokenResponse, tokenError := httpClient.Do(tokenRequest)
	if tokenError != nil {
		test.Fatalf("token request failed: %v", tokenError)
	}
	defer tokenResponse.Body.Close()

	if tokenResponse.StatusCode != http.StatusBadRequest {
		test.Errorf("expected status 400 for invalid code, got %d", tokenResponse.StatusCode)
	}
}

func TestTokenEndpointRejectsInvalidGrantType(test *testing.T) {
	components := createTestServer(test)
	authorizationCode, _ := authorizeAndSubmit(test, components)

	tokenRequestBody := "grant_type=implicit" +
		"&code=" + authorizationCode +
		"&redirect_uri=" + TEST_BFF_CALLBACK_URL +
		"&client_id=" + TEST_CLIENT_IDENTIFIER +
		"&client_secret=" + TEST_CLIENT_SECRET

	tokenRequest, _ := http.NewRequest(
		"POST",
		components.httpTestServer.URL+"/token",
		strings.NewReader(tokenRequestBody),
	)
	tokenRequest.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	httpClient := &http.Client{}
	tokenResponse, tokenError := httpClient.Do(tokenRequest)
	if tokenError != nil {
		test.Fatalf("token request failed: %v", tokenError)
	}
	defer tokenResponse.Body.Close()

	if tokenResponse.StatusCode != http.StatusBadRequest {
		test.Errorf("expected status 400 for invalid grant_type, got %d", tokenResponse.StatusCode)
	}
}

func TestFullEndToEndFlow(test *testing.T) {
	components := createTestServer(test)

	discoveryResponse, discoveryError := http.Get(components.httpTestServer.URL + "/.well-known/openid-configuration")
	if discoveryError != nil {
		test.Fatalf("discovery request failed: %v", discoveryError)
	}
	defer discoveryResponse.Body.Close()

	discoveryBytes, _ := io.ReadAll(discoveryResponse.Body)
	var discoveryDocument oidc.DiscoveryDocument
	json.Unmarshal(discoveryBytes, &discoveryDocument)

	if discoveryDocument.Issuer != TEST_ISSUER {
		test.Fatalf("unexpected issuer in discovery: '%s'", discoveryDocument.Issuer)
	}

	interactionCookie := authorizeAndGetInteractionCookie(test, components)

	getInteractionRequest, _ := http.NewRequest("GET", components.httpTestServer.URL+"/api/interaction", nil)
	getInteractionRequest.AddCookie(interactionCookie)

	httpClient := &http.Client{}
	getResponse, getError := httpClient.Do(getInteractionRequest)
	if getError != nil {
		test.Fatalf("get interaction failed: %v", getError)
	}
	defer getResponse.Body.Close()

	getBodyBytes, _ := io.ReadAll(getResponse.Body)
	var contextResponse map[string]string
	json.Unmarshal(getBodyBytes, &contextResponse)

	if contextResponse["subject"] != TEST_HINT_SUBJECT {
		test.Errorf("expected subject '%s', got '%s'", TEST_HINT_SUBJECT, contextResponse["subject"])
	}

	submissionBody := `{
		"given_name": "Jane",
		"middle_name": "Marie",
		"family_name": "Doe",
		"suffix": "Jr.",
		"email": "jane.doe@example.com",
		"phone_country_code": "+1",
		"phone_number": "5551234567",
		"phone_type": "mobile"
	}`

	submitRequest, _ := http.NewRequest(
		"POST",
		components.httpTestServer.URL+"/api/interaction/submit",
		bytes.NewBufferString(submissionBody),
	)
	submitRequest.Header.Set("Content-Type", "application/json")
	submitRequest.AddCookie(interactionCookie)

	submitResponse, submitError := httpClient.Do(submitRequest)
	if submitError != nil {
		test.Fatalf("submit failed: %v", submitError)
	}
	defer submitResponse.Body.Close()

	submitBodyBytes, _ := io.ReadAll(submitResponse.Body)
	var redirectResponse map[string]string
	json.Unmarshal(submitBodyBytes, &redirectResponse)

	redirectUrl := redirectResponse["redirect_url"]
	codeStart := strings.Index(redirectUrl, "code=") + len("code=")
	codeEnd := strings.Index(redirectUrl, "&state=")
	authorizationCode := redirectUrl[codeStart:codeEnd]

	tokenRequestBody := "grant_type=authorization_code" +
		"&code=" + authorizationCode +
		"&redirect_uri=" + TEST_BFF_CALLBACK_URL +
		"&client_id=" + TEST_CLIENT_IDENTIFIER +
		"&client_secret=" + TEST_CLIENT_SECRET

	tokenRequest, _ := http.NewRequest(
		"POST",
		components.httpTestServer.URL+"/token",
		strings.NewReader(tokenRequestBody),
	)
	tokenRequest.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	tokenResponse, tokenError := httpClient.Do(tokenRequest)
	if tokenError != nil {
		test.Fatalf("token request failed: %v", tokenError)
	}
	defer tokenResponse.Body.Close()

	if tokenResponse.StatusCode != http.StatusOK {
		tokenBodyBytes, _ := io.ReadAll(tokenResponse.Body)
		test.Fatalf("expected token status 200, got %d: %s", tokenResponse.StatusCode, string(tokenBodyBytes))
	}

	tokenBodyBytes, _ := io.ReadAll(tokenResponse.Body)
	var parsedTokenResponse oidc.TokenResponse
	json.Unmarshal(tokenBodyBytes, &parsedTokenResponse)

	jwksResponse, jwksError := http.Get(components.httpTestServer.URL + "/.well-known/jwks.json")
	if jwksError != nil {
		test.Fatalf("JWKS request failed: %v", jwksError)
	}
	defer jwksResponse.Body.Close()

	parsedIdentityToken, parseError := jwt.Parse(parsedTokenResponse.IdentityToken, func(token *jwt.Token) (interface{}, error) {
		result := &components.providerKeyManager.PrivateKey.PublicKey
		return result, nil
	})
	if parseError != nil {
		test.Fatalf("failed to verify identity token signature: %v", parseError)
	}

	claims, claimsValid := parsedIdentityToken.Claims.(jwt.MapClaims)
	if !claimsValid {
		test.Fatal("failed to extract claims from identity token")
	}

	subjectClaim, _ := claims.GetSubject()
	if subjectClaim != TEST_HINT_SUBJECT {
		test.Errorf("expected subject '%s', got '%s'", TEST_HINT_SUBJECT, subjectClaim)
	}

	issuerClaim, _ := claims.GetIssuer()
	if issuerClaim != TEST_ISSUER {
		test.Errorf("expected issuer '%s', got '%s'", TEST_ISSUER, issuerClaim)
	}

	if claims["given_name"] != "Jane" {
		test.Errorf("expected given_name 'Jane', got '%v'", claims["given_name"])
	}

	if claims["middle_name"] != "Marie" {
		test.Errorf("expected middle_name 'Marie', got '%v'", claims["middle_name"])
	}

	if claims["family_name"] != "Doe" {
		test.Errorf("expected family_name 'Doe', got '%v'", claims["family_name"])
	}

	if claims["email"] != "jane.doe@example.com" {
		test.Errorf("expected email 'jane.doe@example.com', got '%v'", claims["email"])
	}

	if claims["nonce"] != TEST_NONCE {
		test.Errorf("expected nonce '%s', got '%v'", TEST_NONCE, claims["nonce"])
	}
}
