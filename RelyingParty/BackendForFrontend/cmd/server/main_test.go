package main

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/mayo03062026/relying-party/backend-for-frontend/internal/configuration"
	"github.com/mayo03062026/relying-party/backend-for-frontend/internal/handlers"
	"github.com/mayo03062026/relying-party/backend-for-frontend/internal/middleware"
	"github.com/mayo03062026/relying-party/backend-for-frontend/internal/oidc"
	"github.com/mayo03062026/relying-party/backend-for-frontend/internal/session"
)

const testIndexHtmlContent = "<!DOCTYPE html><html><body>SPA Index</body></html>"
const testAssetCssContent = "body { color: red; }"

func TestRootServesIndexHtml(test *testing.T) {
	testServer := createTestServer(test)
	defer testServer.Close()

	response, requestError := http.Get(testServer.URL + "/")
	if requestError != nil {
		test.Fatalf("unexpected error: %v", requestError)
	}
	defer response.Body.Close()

	if response.StatusCode != http.StatusOK {
		test.Errorf("expected status 200, got %d", response.StatusCode)
	}

	bodyBytes := make([]byte, len(testIndexHtmlContent)+100)
	bytesRead, _ := response.Body.Read(bodyBytes)
	bodyString := string(bodyBytes[:bytesRead])
	if !strings.Contains(bodyString, "SPA Index") {
		test.Errorf("expected response to contain 'SPA Index', got: %s", bodyString)
	}
}

func TestStaticAssetIsServed(test *testing.T) {
	testServer := createTestServer(test)
	defer testServer.Close()

	response, requestError := http.Get(testServer.URL + "/assets/style.css")
	if requestError != nil {
		test.Fatalf("unexpected error: %v", requestError)
	}
	defer response.Body.Close()

	if response.StatusCode != http.StatusOK {
		test.Errorf("expected status 200, got %d", response.StatusCode)
	}

	bodyBytes := make([]byte, len(testAssetCssContent)+100)
	bytesRead, _ := response.Body.Read(bodyBytes)
	bodyString := string(bodyBytes[:bytesRead])
	if !strings.Contains(bodyString, "body { color: red; }") {
		test.Errorf("expected CSS content, got: %s", bodyString)
	}
}

func TestClientSideRouteFallsBackToIndexHtml(test *testing.T) {
	testServer := createTestServer(test)
	defer testServer.Close()

	response, requestError := http.Get(testServer.URL + "/some/client/route")
	if requestError != nil {
		test.Fatalf("unexpected error: %v", requestError)
	}
	defer response.Body.Close()

	if response.StatusCode != http.StatusOK {
		test.Errorf("expected status 200, got %d", response.StatusCode)
	}

	bodyBytes := make([]byte, len(testIndexHtmlContent)+100)
	bytesRead, _ := response.Body.Read(bodyBytes)
	bodyString := string(bodyBytes[:bytesRead])
	if !strings.Contains(bodyString, "SPA Index") {
		test.Errorf("expected response to contain 'SPA Index', got: %s", bodyString)
	}
}

func TestApiSessionIsReachable(test *testing.T) {
	testServer := createTestServer(test)
	defer testServer.Close()

	response, requestError := http.Post(testServer.URL+"/api/session", "application/json", strings.NewReader("not-json"))
	if requestError != nil {
		test.Fatalf("unexpected error: %v", requestError)
	}
	defer response.Body.Close()

	if response.StatusCode == http.StatusNotFound {
		test.Error("expected /api/session to be reachable, got 404")
	}
	if response.StatusCode != http.StatusBadRequest {
		test.Errorf("expected status 400 for invalid body, got %d", response.StatusCode)
	}
}

func TestApiSessionStatusRequiresSession(test *testing.T) {
	testServer := createTestServer(test)
	defer testServer.Close()

	response, requestError := http.Get(testServer.URL + "/api/session/status")
	if requestError != nil {
		test.Fatalf("unexpected error: %v", requestError)
	}
	defer response.Body.Close()

	if response.StatusCode != http.StatusUnauthorized {
		test.Errorf("expected status 401, got %d", response.StatusCode)
	}
}

func TestApiUserRequiresSession(test *testing.T) {
	testServer := createTestServer(test)
	defer testServer.Close()

	response, requestError := http.Get(testServer.URL + "/api/user")
	if requestError != nil {
		test.Fatalf("unexpected error: %v", requestError)
	}
	defer response.Body.Close()

	if response.StatusCode != http.StatusUnauthorized {
		test.Errorf("expected status 401, got %d", response.StatusCode)
	}
}

func TestApiCallbackSupplementalRequiresSession(test *testing.T) {
	testServer := createTestServer(test)
	defer testServer.Close()

	response, requestError := http.Get(testServer.URL + "/api/callback/supplemental?code=abc&state=xyz")
	if requestError != nil {
		test.Fatalf("unexpected error: %v", requestError)
	}
	defer response.Body.Close()

	if response.StatusCode != http.StatusUnauthorized {
		test.Errorf("expected status 401, got %d", response.StatusCode)
	}
}

func TestUnknownApiPathReturnsNotFound(test *testing.T) {
	testServer := createTestServer(test)
	defer testServer.Close()

	response, requestError := http.Get(testServer.URL + "/api/nonexistent")
	if requestError != nil {
		test.Fatalf("unexpected error: %v", requestError)
	}
	defer response.Body.Close()

	if response.StatusCode != http.StatusNotFound {
		test.Errorf("expected status 404, got %d", response.StatusCode)
	}
}

func TestDeleteSessionRequiresSession(test *testing.T) {
	testServer := createTestServer(test)
	defer testServer.Close()

	deleteRequest, _ := http.NewRequest(http.MethodDelete, testServer.URL+"/api/session", nil)
	client := &http.Client{}
	response, requestError := client.Do(deleteRequest)
	if requestError != nil {
		test.Fatalf("unexpected error: %v", requestError)
	}
	defer response.Body.Close()

	if response.StatusCode != http.StatusUnauthorized {
		test.Errorf("expected status 401, got %d", response.StatusCode)
	}
}

func createTestServer(test *testing.T) *httptest.Server {
	test.Helper()

	temporaryDistributionPath := createTemporarySpaDistribution(test)

	sessionStore := session.NewInMemorySessionStore()

	supplementalProviderConfiguration := oidc.SupplementalProviderConfiguration{
		AuthorizeEndpoint: "https://example.com/authorize",
		ClientIdentifier:  "test-client-id",
		ClientSecret:      "test-client-secret",
		RedirectUri:       "https://example.com/callback",
		TokenEndpoint:     "https://example.com/token",
	}
	supplementalClient := oidc.NewSupplementalClient(supplementalProviderConfiguration)

	sessionMiddleware := middleware.NewSessionMiddleware(sessionStore, "bff_session")

	testConfiguration := configuration.Configuration{
		ListeningPort:                         8080,
		SessionCookieName:                     "bff_session",
		SessionCookieSecure:                   false,
		SinglePageApplicationDistributionPath: temporaryDistributionPath,
		SupplementalProviderAuthorizeEndpoint: "https://example.com/authorize",
		SupplementalProviderClientIdentifier:  "test-client-id",
		SupplementalProviderClientSecret:      "test-client-secret",
		SupplementalProviderRedirectUri:       "https://example.com/callback",
		SupplementalProviderTokenEndpoint:     "https://example.com/token",
	}

	sessionEstablishmentHandler := handlers.NewSessionEstablishmentHandler(
		sessionStore,
		nil,
		testConfiguration.SessionCookieName,
		testConfiguration.SessionCookieSecure,
	)

	sessionStatusHandler := handlers.NewSessionStatusHandler(supplementalClient, sessionStore)
	wrappedSessionStatusHandler := sessionMiddleware(sessionStatusHandler)

	supplementalCallbackHandler := handlers.NewSupplementalCallbackHandler(
		supplementalClient,
		nil,
		sessionStore,
	)
	wrappedSupplementalCallbackHandler := sessionMiddleware(supplementalCallbackHandler)

	userHandler := handlers.NewUserHandler()
	wrappedUserHandler := sessionMiddleware(userHandler)

	sessionDeletionHandler := handlers.NewSessionDeletionHandler(
		sessionStore,
		testConfiguration.SessionCookieName,
		testConfiguration.SessionCookieSecure,
	)
	wrappedSessionDeletionHandler := sessionMiddleware(sessionDeletionHandler)

	spaHandler := newSinglePageApplicationHandler(temporaryDistributionPath)

	serveMux := http.NewServeMux()
	serveMux.HandleFunc(routePatternApiSession, createSessionRouteHandler(sessionEstablishmentHandler, wrappedSessionDeletionHandler))
	serveMux.Handle(routePatternApiSessionStatus, wrappedSessionStatusHandler)
	serveMux.Handle(routePatternApiCallbackSupplemental, wrappedSupplementalCallbackHandler)
	serveMux.Handle(routePatternApiUser, wrappedUserHandler)
	serveMux.Handle(routePatternCatchAll, spaHandler)

	result := httptest.NewServer(serveMux)
	return result
}

func createTemporarySpaDistribution(test *testing.T) string {
	test.Helper()

	temporaryDirectory := test.TempDir()

	indexFilePath := filepath.Join(temporaryDirectory, "index.html")
	writeError := os.WriteFile(indexFilePath, []byte(testIndexHtmlContent), 0644)
	if writeError != nil {
		test.Fatalf("failed to write test index.html: %v", writeError)
	}

	assetsDirectory := filepath.Join(temporaryDirectory, "assets")
	mkdirError := os.MkdirAll(assetsDirectory, 0755)
	if mkdirError != nil {
		test.Fatalf("failed to create assets directory: %v", mkdirError)
	}

	cssFilePath := filepath.Join(assetsDirectory, "style.css")
	cssWriteError := os.WriteFile(cssFilePath, []byte(testAssetCssContent), 0644)
	if cssWriteError != nil {
		test.Fatalf("failed to write test CSS file: %v", cssWriteError)
	}

	result := temporaryDirectory
	return result
}
