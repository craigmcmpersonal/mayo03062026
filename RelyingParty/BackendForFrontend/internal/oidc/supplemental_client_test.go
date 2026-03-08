package oidc

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"
)

const testAccessToken = "test-access-token"
const testAuthorizationCode = "test-auth-code"
const testClientIdentifier = "test-client-id"
const testClientSecret = "test-client-secret"
const testCsrfState = "random-csrf-state"
const testIdToken = "test-id-token"
const testIdTokenHint = "hint-token-value"
const testRedirectUri = "https://bff.example.com/api/callback/supplemental"

func TestBuildAuthorizationUrl_IncludesAllExpectedParameters(testing *testing.T) {
	configuration := createTestConfiguration("https://component2.example.com/authorize", "https://component2.example.com/token")
	supplementalClient := NewSupplementalClient(configuration)

	authorizationUrl := supplementalClient.BuildAuthorizationUrl(testIdTokenHint, testCsrfState)

	parsedUrl, parseError := url.Parse(authorizationUrl)
	if parseError != nil {
		testing.Fatalf("failed to parse authorization URL: %v", parseError)
	}

	queryParameters := parsedUrl.Query()

	assertQueryParameter(testing, queryParameters, parameterNameResponseType, responseTypeCode)
	assertQueryParameter(testing, queryParameters, parameterNameClientIdentifier, testClientIdentifier)
	assertQueryParameter(testing, queryParameters, parameterNameRedirectUri, testRedirectUri)
	assertQueryParameter(testing, queryParameters, parameterNameScope, scopeOpenId)
	assertQueryParameter(testing, queryParameters, parameterNameIdTokenHint, testIdTokenHint)
	assertQueryParameter(testing, queryParameters, parameterNameState, testCsrfState)
}

func TestBuildAuthorizationUrl_UsesCorrectBaseUrl(testing *testing.T) {
	expectedBaseUrl := "https://component2.example.com/authorize"
	configuration := createTestConfiguration(expectedBaseUrl, "https://component2.example.com/token")
	supplementalClient := NewSupplementalClient(configuration)

	authorizationUrl := supplementalClient.BuildAuthorizationUrl(testIdTokenHint, testCsrfState)

	parsedUrl, parseError := url.Parse(authorizationUrl)
	if parseError != nil {
		testing.Fatalf("failed to parse authorization URL: %v", parseError)
	}

	actualSchemeAndHost := parsedUrl.Scheme + "://" + parsedUrl.Host + parsedUrl.Path
	if actualSchemeAndHost != expectedBaseUrl {
		testing.Errorf("expected base URL %s, got %s", expectedBaseUrl, actualSchemeAndHost)
	}
}

func TestExchangeCodeForToken_ReturnsTokensOnSuccess(testing *testing.T) {
	testServer := httptest.NewServer(http.HandlerFunc(func(responseWriter http.ResponseWriter, request *http.Request) {
		tokenResponse := tokenEndpointResponse{
			AccessToken: testAccessToken,
			IdToken:     testIdToken,
		}
		responseWriter.Header().Set("Content-Type", "application/json")
		encodingError := json.NewEncoder(responseWriter).Encode(tokenResponse)
		if encodingError != nil {
			testing.Fatalf("failed to encode response: %v", encodingError)
		}
	}))
	defer testServer.Close()

	configuration := createTestConfiguration("https://component2.example.com/authorize", testServer.URL)
	supplementalClient := NewSupplementalClient(configuration)

	exchangeResult, exchangeError := supplementalClient.ExchangeCodeForToken(testAuthorizationCode)

	if exchangeError != nil {
		testing.Fatalf("expected no error, got: %v", exchangeError)
	}
	if exchangeResult.IdToken != testIdToken {
		testing.Errorf("expected id_token %s, got %s", testIdToken, exchangeResult.IdToken)
	}
	if exchangeResult.AccessToken != testAccessToken {
		testing.Errorf("expected access_token %s, got %s", testAccessToken, exchangeResult.AccessToken)
	}
}

func TestExchangeCodeForToken_SendsCorrectRequestParameters(testing *testing.T) {
	testServer := httptest.NewServer(http.HandlerFunc(func(responseWriter http.ResponseWriter, request *http.Request) {
		parseError := request.ParseForm()
		if parseError != nil {
			testing.Fatalf("failed to parse form: %v", parseError)
		}

		assertFormValue(testing, request, parameterNameGrantType, grantTypeAuthorizationCode)
		assertFormValue(testing, request, parameterNameCode, testAuthorizationCode)
		assertFormValue(testing, request, parameterNameClientIdentifier, testClientIdentifier)
		assertFormValue(testing, request, parameterNameClientSecret, testClientSecret)
		assertFormValue(testing, request, parameterNameRedirectUri, testRedirectUri)

		actualContentType := request.Header.Get("Content-Type")
		if actualContentType != contentTypeFormUrlEncoded {
			testing.Errorf("expected Content-Type %s, got %s", contentTypeFormUrlEncoded, actualContentType)
		}

		tokenResponse := tokenEndpointResponse{
			AccessToken: testAccessToken,
			IdToken:     testIdToken,
		}
		responseWriter.Header().Set("Content-Type", "application/json")
		encodingError := json.NewEncoder(responseWriter).Encode(tokenResponse)
		if encodingError != nil {
			testing.Fatalf("failed to encode response: %v", encodingError)
		}
	}))
	defer testServer.Close()

	configuration := createTestConfiguration("https://component2.example.com/authorize", testServer.URL)
	supplementalClient := NewSupplementalClient(configuration)

	_, exchangeError := supplementalClient.ExchangeCodeForToken(testAuthorizationCode)
	if exchangeError != nil {
		testing.Fatalf("expected no error, got: %v", exchangeError)
	}
}

func TestExchangeCodeForToken_ReturnsErrorOnHttpErrorStatus(testing *testing.T) {
	testServer := httptest.NewServer(http.HandlerFunc(func(responseWriter http.ResponseWriter, request *http.Request) {
		responseWriter.WriteHeader(http.StatusBadRequest)
		_, writeError := responseWriter.Write([]byte(`{"error":"invalid_grant"}`))
		if writeError != nil {
			testing.Fatalf("failed to write response: %v", writeError)
		}
	}))
	defer testServer.Close()

	configuration := createTestConfiguration("https://component2.example.com/authorize", testServer.URL)
	supplementalClient := NewSupplementalClient(configuration)

	_, exchangeError := supplementalClient.ExchangeCodeForToken(testAuthorizationCode)

	if exchangeError == nil {
		testing.Fatal("expected an error, got nil")
	}
}

func TestExchangeCodeForToken_ReturnsErrorOnNetworkFailure(testing *testing.T) {
	configuration := createTestConfiguration("https://component2.example.com/authorize", "http://localhost:1")
	supplementalClient := NewSupplementalClient(configuration)

	_, exchangeError := supplementalClient.ExchangeCodeForToken(testAuthorizationCode)

	if exchangeError == nil {
		testing.Fatal("expected an error, got nil")
	}
}

func TestExchangeCodeForToken_ReturnsErrorWhenResponseContainsErrorField(testing *testing.T) {
	testServer := httptest.NewServer(http.HandlerFunc(func(responseWriter http.ResponseWriter, request *http.Request) {
		tokenResponse := tokenEndpointResponse{
			Error:            "invalid_grant",
			ErrorDescription: "The authorization code has expired",
		}
		responseWriter.Header().Set("Content-Type", "application/json")
		encodingError := json.NewEncoder(responseWriter).Encode(tokenResponse)
		if encodingError != nil {
			testing.Fatalf("failed to encode response: %v", encodingError)
		}
	}))
	defer testServer.Close()

	configuration := createTestConfiguration("https://component2.example.com/authorize", testServer.URL)
	supplementalClient := NewSupplementalClient(configuration)

	_, exchangeError := supplementalClient.ExchangeCodeForToken(testAuthorizationCode)

	if exchangeError == nil {
		testing.Fatal("expected an error, got nil")
	}
}

func assertFormValue(testing *testing.T, request *http.Request, parameterName string, expectedValue string) {
	testing.Helper()
	actualValue := request.FormValue(parameterName)
	if actualValue != expectedValue {
		testing.Errorf("expected form parameter %s to be %s, got %s", parameterName, expectedValue, actualValue)
	}
}

func assertQueryParameter(testing *testing.T, queryParameters url.Values, parameterName string, expectedValue string) {
	testing.Helper()
	actualValue := queryParameters.Get(parameterName)
	if actualValue != expectedValue {
		testing.Errorf("expected query parameter %s to be %s, got %s", parameterName, expectedValue, actualValue)
	}
}

func createTestConfiguration(authorizeEndpoint string, tokenEndpoint string) SupplementalProviderConfiguration {
	result := SupplementalProviderConfiguration{
		AuthorizeEndpoint: authorizeEndpoint,
		ClientIdentifier:  testClientIdentifier,
		ClientSecret:      testClientSecret,
		RedirectUri:       testRedirectUri,
		TokenEndpoint:     tokenEndpoint,
	}
	return result
}
