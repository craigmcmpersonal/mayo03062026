package configuration

import (
	"fmt"
	"os"
	"strconv"
)

const DEFAULT_LISTENING_PORT = 8080
const DEFAULT_SESSION_COOKIE_NAME = "bff_session"
const DEFAULT_SESSION_COOKIE_SECURE = true

const ENVIRONMENT_VARIABLE_ENTRA_AUDIENCE = "ENTRA_AUDIENCE"
const ENVIRONMENT_VARIABLE_ENTRA_ISSUER = "ENTRA_ISSUER"
const ENVIRONMENT_VARIABLE_ENTRA_JWKS_URI = "ENTRA_JWKS_URI"
const ENVIRONMENT_VARIABLE_LISTENING_PORT = "BFF_LISTENING_PORT"
const ENVIRONMENT_VARIABLE_SESSION_COOKIE_NAME = "BFF_SESSION_COOKIE_NAME"
const ENVIRONMENT_VARIABLE_SESSION_COOKIE_SECURE = "BFF_SESSION_COOKIE_SECURE"
const ENVIRONMENT_VARIABLE_SPA_DISTRIBUTION_PATH = "SPA_DIST_PATH"
const ENVIRONMENT_VARIABLE_SUPPLEMENTAL_AUTHORIZE_ENDPOINT = "SUPPLEMENTAL_AUTHORIZE_ENDPOINT"
const ENVIRONMENT_VARIABLE_SUPPLEMENTAL_CLIENT_IDENTIFIER = "SUPPLEMENTAL_CLIENT_ID"
const ENVIRONMENT_VARIABLE_SUPPLEMENTAL_CLIENT_SECRET = "SUPPLEMENTAL_CLIENT_SECRET"
const ENVIRONMENT_VARIABLE_SUPPLEMENTAL_JWKS_URI = "SUPPLEMENTAL_JWKS_URI"
const ENVIRONMENT_VARIABLE_SUPPLEMENTAL_REDIRECT_URI = "SUPPLEMENTAL_REDIRECT_URI"
const ENVIRONMENT_VARIABLE_SUPPLEMENTAL_TOKEN_ENDPOINT = "SUPPLEMENTAL_TOKEN_ENDPOINT"

type Configuration struct {
	ListeningPort                         int
	SessionCookieName                     string
	SessionCookieSecure                   bool

	EntraExternalIdentityIssuer           string
	EntraExternalIdentityAudience         string
	EntraExternalIdentityJwksUri          string

	SupplementalProviderAuthorizeEndpoint string
	SupplementalProviderTokenEndpoint     string
	SupplementalProviderJwksUri           string
	SupplementalProviderClientIdentifier  string
	SupplementalProviderClientSecret      string
	SupplementalProviderRedirectUri       string

	SinglePageApplicationDistributionPath string
}

func LoadConfiguration() (Configuration, error) {
	listeningPort, portError := loadListeningPort()
	if portError != nil {
		return Configuration{}, portError
	}

	sessionCookieName := loadStringWithDefault(ENVIRONMENT_VARIABLE_SESSION_COOKIE_NAME, DEFAULT_SESSION_COOKIE_NAME)

	sessionCookieSecure, secureError := loadBoolWithDefault(ENVIRONMENT_VARIABLE_SESSION_COOKIE_SECURE, DEFAULT_SESSION_COOKIE_SECURE)
	if secureError != nil {
		return Configuration{}, secureError
	}

	entraIssuer, entraIssuerError := loadRequiredString(ENVIRONMENT_VARIABLE_ENTRA_ISSUER)
	if entraIssuerError != nil {
		return Configuration{}, entraIssuerError
	}

	entraAudience, entraAudienceError := loadRequiredString(ENVIRONMENT_VARIABLE_ENTRA_AUDIENCE)
	if entraAudienceError != nil {
		return Configuration{}, entraAudienceError
	}

	entraJwksUri, entraJwksUriError := loadRequiredString(ENVIRONMENT_VARIABLE_ENTRA_JWKS_URI)
	if entraJwksUriError != nil {
		return Configuration{}, entraJwksUriError
	}

	supplementalAuthorizeEndpoint, supplementalAuthorizeError := loadRequiredString(ENVIRONMENT_VARIABLE_SUPPLEMENTAL_AUTHORIZE_ENDPOINT)
	if supplementalAuthorizeError != nil {
		return Configuration{}, supplementalAuthorizeError
	}

	supplementalTokenEndpoint, supplementalTokenError := loadRequiredString(ENVIRONMENT_VARIABLE_SUPPLEMENTAL_TOKEN_ENDPOINT)
	if supplementalTokenError != nil {
		return Configuration{}, supplementalTokenError
	}

	supplementalJwksUri, supplementalJwksUriError := loadRequiredString(ENVIRONMENT_VARIABLE_SUPPLEMENTAL_JWKS_URI)
	if supplementalJwksUriError != nil {
		return Configuration{}, supplementalJwksUriError
	}

	supplementalClientIdentifier, supplementalClientIdentifierError := loadRequiredString(ENVIRONMENT_VARIABLE_SUPPLEMENTAL_CLIENT_IDENTIFIER)
	if supplementalClientIdentifierError != nil {
		return Configuration{}, supplementalClientIdentifierError
	}

	supplementalClientSecret, supplementalClientSecretError := loadRequiredString(ENVIRONMENT_VARIABLE_SUPPLEMENTAL_CLIENT_SECRET)
	if supplementalClientSecretError != nil {
		return Configuration{}, supplementalClientSecretError
	}

	supplementalRedirectUri, supplementalRedirectUriError := loadRequiredString(ENVIRONMENT_VARIABLE_SUPPLEMENTAL_REDIRECT_URI)
	if supplementalRedirectUriError != nil {
		return Configuration{}, supplementalRedirectUriError
	}

	spaDistributionPath, spaDistributionPathError := loadRequiredString(ENVIRONMENT_VARIABLE_SPA_DISTRIBUTION_PATH)
	if spaDistributionPathError != nil {
		return Configuration{}, spaDistributionPathError
	}

	result := Configuration{
		ListeningPort:                         listeningPort,
		SessionCookieName:                     sessionCookieName,
		SessionCookieSecure:                   sessionCookieSecure,
		EntraExternalIdentityIssuer:           entraIssuer,
		EntraExternalIdentityAudience:         entraAudience,
		EntraExternalIdentityJwksUri:          entraJwksUri,
		SupplementalProviderAuthorizeEndpoint: supplementalAuthorizeEndpoint,
		SupplementalProviderTokenEndpoint:     supplementalTokenEndpoint,
		SupplementalProviderJwksUri:           supplementalJwksUri,
		SupplementalProviderClientIdentifier:  supplementalClientIdentifier,
		SupplementalProviderClientSecret:      supplementalClientSecret,
		SupplementalProviderRedirectUri:       supplementalRedirectUri,
		SinglePageApplicationDistributionPath: spaDistributionPath,
	}
	return result, nil
}

func loadBoolWithDefault(environmentVariableName string, defaultValue bool) (bool, error) {
	rawValue := os.Getenv(environmentVariableName)
	if rawValue == "" {
		return defaultValue, nil
	}
	parsedValue, parseError := strconv.ParseBool(rawValue)
	if parseError != nil {
		result := fmt.Errorf("environment variable %s has invalid boolean value: %s", environmentVariableName, rawValue)
		return false, result
	}
	return parsedValue, nil
}

func loadListeningPort() (int, error) {
	rawValue := os.Getenv(ENVIRONMENT_VARIABLE_LISTENING_PORT)
	if rawValue == "" {
		return DEFAULT_LISTENING_PORT, nil
	}
	parsedValue, parseError := strconv.Atoi(rawValue)
	if parseError != nil {
		result := fmt.Errorf("environment variable %s has invalid integer value: %s", ENVIRONMENT_VARIABLE_LISTENING_PORT, rawValue)
		return 0, result
	}
	return parsedValue, nil
}

func loadRequiredString(environmentVariableName string) (string, error) {
	value := os.Getenv(environmentVariableName)
	if value == "" {
		result := fmt.Errorf("required environment variable %s is not set", environmentVariableName)
		return "", result
	}
	return value, nil
}

func loadStringWithDefault(environmentVariableName string, defaultValue string) string {
	value := os.Getenv(environmentVariableName)
	if value == "" {
		return defaultValue
	}
	return value
}
