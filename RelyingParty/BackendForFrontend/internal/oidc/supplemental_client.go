package oidc

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
)

// Private constants in alphabetical order.

const contentTypeFormUrlEncoded = "application/x-www-form-urlencoded"
const errorMessageCodeExchangeFailed = "supplemental provider token request failed with status %d: %s"
const errorMessageCodeExchangeRequestFailed = "failed to send token request to supplemental provider: %w"
const errorMessageResponseBodyReadFailed = "failed to read supplemental provider token response body: %w"
const errorMessageResponseDecodeFailed = "failed to decode supplemental provider token response: %w"
const errorMessageTokenResponseError = "supplemental provider returned error: %s (description: %s)"
const grantTypeAuthorizationCode = "authorization_code"
const parameterNameClientIdentifier = "client_id"
const parameterNameClientSecret = "client_secret"
const parameterNameCode = "code"
const parameterNameGrantType = "grant_type"
const parameterNameIdTokenHint = "id_token_hint"
const parameterNameRedirectUri = "redirect_uri"
const parameterNameResponseType = "response_type"
const parameterNameScope = "scope"
const parameterNameState = "state"
const responseTypeCode = "code"
const scopeOpenId = "openid"

// SupplementalProviderConfiguration holds the configuration for the supplemental OIDC provider.
type SupplementalProviderConfiguration struct {
	AuthorizeEndpoint string
	ClientIdentifier  string
	ClientSecret      string
	RedirectUri       string
	TokenEndpoint     string
}

// TokenExchangeResult holds the tokens returned from a code exchange.
type TokenExchangeResult struct {
	AccessToken string
	IdToken     string
}

// SupplementalClient is an OIDC client for the supplemental provider (Component 2).
type SupplementalClient struct {
	configuration SupplementalProviderConfiguration
	httpClient    *http.Client
}

// NewSupplementalClient creates a new SupplementalClient with the given configuration.
func NewSupplementalClient(configuration SupplementalProviderConfiguration) *SupplementalClient {
	result := &SupplementalClient{
		configuration: configuration,
		httpClient:    &http.Client{},
	}
	return result
}

// BuildAuthorizationUrl constructs the authorization URL for the supplemental provider.
func (supplementalClient *SupplementalClient) BuildAuthorizationUrl(idTokenHint string, csrfState string) string {
	parsedUrl, parseError := url.Parse(supplementalClient.configuration.AuthorizeEndpoint)
	if parseError != nil {
		result := supplementalClient.configuration.AuthorizeEndpoint
		return result
	}

	queryParameters := parsedUrl.Query()
	queryParameters.Set(parameterNameResponseType, responseTypeCode)
	queryParameters.Set(parameterNameClientIdentifier, supplementalClient.configuration.ClientIdentifier)
	queryParameters.Set(parameterNameRedirectUri, supplementalClient.configuration.RedirectUri)
	queryParameters.Set(parameterNameScope, scopeOpenId)
	queryParameters.Set(parameterNameIdTokenHint, idTokenHint)
	queryParameters.Set(parameterNameState, csrfState)
	parsedUrl.RawQuery = queryParameters.Encode()

	result := parsedUrl.String()
	return result
}

// ExchangeCodeForToken exchanges an authorization code for tokens at the supplemental provider's token endpoint.
func (supplementalClient *SupplementalClient) ExchangeCodeForToken(authorizationCode string) (TokenExchangeResult, error) {
	requestBody := buildTokenRequestBody(
		authorizationCode,
		supplementalClient.configuration.ClientIdentifier,
		supplementalClient.configuration.ClientSecret,
		supplementalClient.configuration.RedirectUri,
	)

	response, requestError := supplementalClient.httpClient.Post(
		supplementalClient.configuration.TokenEndpoint,
		contentTypeFormUrlEncoded,
		strings.NewReader(requestBody),
	)
	if requestError != nil {
		result := fmt.Errorf(errorMessageCodeExchangeRequestFailed, requestError)
		return TokenExchangeResult{}, result
	}
	defer response.Body.Close()

	bodyBytes, readError := io.ReadAll(response.Body)
	if readError != nil {
		result := fmt.Errorf(errorMessageResponseBodyReadFailed, readError)
		return TokenExchangeResult{}, result
	}

	if response.StatusCode != http.StatusOK {
		result := fmt.Errorf(errorMessageCodeExchangeFailed, response.StatusCode, string(bodyBytes))
		return TokenExchangeResult{}, result
	}

	tokenResponse, decodeError := decodeTokenResponse(bodyBytes)
	if decodeError != nil {
		return TokenExchangeResult{}, decodeError
	}

	errorField := tokenResponse.Error
	if errorField != "" {
		result := fmt.Errorf(errorMessageTokenResponseError, errorField, tokenResponse.ErrorDescription)
		return TokenExchangeResult{}, result
	}

	result := TokenExchangeResult{
		AccessToken: tokenResponse.AccessToken,
		IdToken:     tokenResponse.IdToken,
	}
	return result, nil
}

func buildTokenRequestBody(authorizationCode string, clientIdentifier string, clientSecret string, redirectUri string) string {
	formValues := url.Values{}
	formValues.Set(parameterNameGrantType, grantTypeAuthorizationCode)
	formValues.Set(parameterNameCode, authorizationCode)
	formValues.Set(parameterNameClientIdentifier, clientIdentifier)
	formValues.Set(parameterNameClientSecret, clientSecret)
	formValues.Set(parameterNameRedirectUri, redirectUri)
	result := formValues.Encode()
	return result
}

func decodeTokenResponse(bodyBytes []byte) (tokenEndpointResponse, error) {
	var tokenResponse tokenEndpointResponse
	decodeError := json.Unmarshal(bodyBytes, &tokenResponse)
	if decodeError != nil {
		result := fmt.Errorf(errorMessageResponseDecodeFailed, decodeError)
		return tokenEndpointResponse{}, result
	}
	result := tokenResponse
	return result, nil
}

// tokenEndpointResponse represents the JSON response from an OIDC token endpoint.
type tokenEndpointResponse struct {
	AccessToken      string `json:"access_token"`
	Error            string `json:"error"`
	ErrorDescription string `json:"error_description"`
	IdToken          string `json:"id_token"`
}
