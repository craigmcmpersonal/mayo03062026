package configuration

import (
	"os"
	"testing"
)

func setAllRequiredEnvironmentVariables(testInstance *testing.T) {
	testInstance.Helper()
	testInstance.Setenv(ENVIRONMENT_VARIABLE_ENTRA_ISSUER, "https://login.example.com/tenant-id/v2.0")
	testInstance.Setenv(ENVIRONMENT_VARIABLE_ENTRA_AUDIENCE, "client-id-123")
	testInstance.Setenv(ENVIRONMENT_VARIABLE_ENTRA_JWKS_URI, "https://login.example.com/tenant-id/discovery/v2.0/keys")
	testInstance.Setenv(ENVIRONMENT_VARIABLE_SUPPLEMENTAL_AUTHORIZE_ENDPOINT, "https://component2.example.com/authorize")
	testInstance.Setenv(ENVIRONMENT_VARIABLE_SUPPLEMENTAL_TOKEN_ENDPOINT, "https://component2.example.com/token")
	testInstance.Setenv(ENVIRONMENT_VARIABLE_SUPPLEMENTAL_JWKS_URI, "https://component2.example.com/.well-known/jwks.json")
	testInstance.Setenv(ENVIRONMENT_VARIABLE_SUPPLEMENTAL_CLIENT_IDENTIFIER, "supplemental-client-id")
	testInstance.Setenv(ENVIRONMENT_VARIABLE_SUPPLEMENTAL_CLIENT_SECRET, "supplemental-client-secret")
	testInstance.Setenv(ENVIRONMENT_VARIABLE_SUPPLEMENTAL_REDIRECT_URI, "https://app.example.com/api/callback/supplemental")
	testInstance.Setenv(ENVIRONMENT_VARIABLE_SPA_DISTRIBUTION_PATH, "/var/www/dist")
}

func TestLoadConfigurationSucceedsWithAllVariablesSet(testInstance *testing.T) {
	setAllRequiredEnvironmentVariables(testInstance)
	testInstance.Setenv(ENVIRONMENT_VARIABLE_LISTENING_PORT, "9090")
	testInstance.Setenv(ENVIRONMENT_VARIABLE_SESSION_COOKIE_NAME, "my_session")
	testInstance.Setenv(ENVIRONMENT_VARIABLE_SESSION_COOKIE_SECURE, "false")

	loadedConfiguration, loadError := LoadConfiguration()

	if loadError != nil {
		testInstance.Fatalf("expected no error, got: %v", loadError)
	}
	if loadedConfiguration.ListeningPort != 9090 {
		testInstance.Errorf("expected ListeningPort 9090, got %d", loadedConfiguration.ListeningPort)
	}
	if loadedConfiguration.SessionCookieName != "my_session" {
		testInstance.Errorf("expected SessionCookieName 'my_session', got '%s'", loadedConfiguration.SessionCookieName)
	}
	if loadedConfiguration.SessionCookieSecure != false {
		testInstance.Errorf("expected SessionCookieSecure false, got %v", loadedConfiguration.SessionCookieSecure)
	}
	if loadedConfiguration.EntraExternalIdentityIssuer != "https://login.example.com/tenant-id/v2.0" {
		testInstance.Errorf("unexpected EntraExternalIdentityIssuer: %s", loadedConfiguration.EntraExternalIdentityIssuer)
	}
	if loadedConfiguration.EntraExternalIdentityAudience != "client-id-123" {
		testInstance.Errorf("unexpected EntraExternalIdentityAudience: %s", loadedConfiguration.EntraExternalIdentityAudience)
	}
	if loadedConfiguration.SinglePageApplicationDistributionPath != "/var/www/dist" {
		testInstance.Errorf("unexpected SinglePageApplicationDistributionPath: %s", loadedConfiguration.SinglePageApplicationDistributionPath)
	}
}

func TestLoadConfigurationAppliesDefaultValues(testInstance *testing.T) {
	setAllRequiredEnvironmentVariables(testInstance)

	loadedConfiguration, loadError := LoadConfiguration()

	if loadError != nil {
		testInstance.Fatalf("expected no error, got: %v", loadError)
	}
	if loadedConfiguration.ListeningPort != DEFAULT_LISTENING_PORT {
		testInstance.Errorf("expected default ListeningPort %d, got %d", DEFAULT_LISTENING_PORT, loadedConfiguration.ListeningPort)
	}
	if loadedConfiguration.SessionCookieName != DEFAULT_SESSION_COOKIE_NAME {
		testInstance.Errorf("expected default SessionCookieName '%s', got '%s'", DEFAULT_SESSION_COOKIE_NAME, loadedConfiguration.SessionCookieName)
	}
	if loadedConfiguration.SessionCookieSecure != DEFAULT_SESSION_COOKIE_SECURE {
		testInstance.Errorf("expected default SessionCookieSecure %v, got %v", DEFAULT_SESSION_COOKIE_SECURE, loadedConfiguration.SessionCookieSecure)
	}
}

func TestLoadConfigurationReturnsErrorWhenRequiredVariableMissing(testInstance *testing.T) {
	requiredVariables := []string{
		ENVIRONMENT_VARIABLE_ENTRA_ISSUER,
		ENVIRONMENT_VARIABLE_ENTRA_AUDIENCE,
		ENVIRONMENT_VARIABLE_ENTRA_JWKS_URI,
		ENVIRONMENT_VARIABLE_SUPPLEMENTAL_AUTHORIZE_ENDPOINT,
		ENVIRONMENT_VARIABLE_SUPPLEMENTAL_TOKEN_ENDPOINT,
		ENVIRONMENT_VARIABLE_SUPPLEMENTAL_JWKS_URI,
		ENVIRONMENT_VARIABLE_SUPPLEMENTAL_CLIENT_IDENTIFIER,
		ENVIRONMENT_VARIABLE_SUPPLEMENTAL_CLIENT_SECRET,
		ENVIRONMENT_VARIABLE_SUPPLEMENTAL_REDIRECT_URI,
		ENVIRONMENT_VARIABLE_SPA_DISTRIBUTION_PATH,
	}

	for _, item := range requiredVariables {
		testInstance.Run(item, func(subTestInstance *testing.T) {
			setAllRequiredEnvironmentVariables(subTestInstance)
			os.Unsetenv(item)

			_, loadError := LoadConfiguration()

			if loadError == nil {
				subTestInstance.Fatalf("expected error when %s is missing, got nil", item)
			}
		})
	}
}

func TestLoadConfigurationReturnsErrorForInvalidPort(testInstance *testing.T) {
	setAllRequiredEnvironmentVariables(testInstance)
	testInstance.Setenv(ENVIRONMENT_VARIABLE_LISTENING_PORT, "not-a-number")

	_, loadError := LoadConfiguration()

	if loadError == nil {
		testInstance.Fatal("expected error for invalid port, got nil")
	}
}

func TestLoadConfigurationReturnsErrorForInvalidCookieSecure(testInstance *testing.T) {
	setAllRequiredEnvironmentVariables(testInstance)
	testInstance.Setenv(ENVIRONMENT_VARIABLE_SESSION_COOKIE_SECURE, "not-a-bool")

	_, loadError := LoadConfiguration()

	if loadError == nil {
		testInstance.Fatal("expected error for invalid cookie secure value, got nil")
	}
}
