package configuration

import (
	"os"
	"testing"
)

func clearEnvironmentVariables() {
	os.Unsetenv(ENVIRONMENT_VARIABLE_CLIENT_IDENTIFIER)
	os.Unsetenv(ENVIRONMENT_VARIABLE_CLIENT_SECRET)
	os.Unsetenv(ENVIRONMENT_VARIABLE_HINT_EXPECTED_AUDIENCE)
	os.Unsetenv(ENVIRONMENT_VARIABLE_HINT_EXPECTED_ISSUER)
	os.Unsetenv(ENVIRONMENT_VARIABLE_HINT_JWKS_URI)
	os.Unsetenv(ENVIRONMENT_VARIABLE_INTERACTION_COOKIE_NAME)
	os.Unsetenv(ENVIRONMENT_VARIABLE_ISSUER)
	os.Unsetenv(ENVIRONMENT_VARIABLE_KEY_FILE_PATH)
	os.Unsetenv(ENVIRONMENT_VARIABLE_LISTEN_ADDRESS)
	os.Unsetenv(ENVIRONMENT_VARIABLE_SINGLE_PAGE_APPLICATION_DISTRIBUTION_PATH)
}

func setRequiredEnvironmentVariables() {
	os.Setenv(ENVIRONMENT_VARIABLE_ISSUER, "https://test.example.com")
	os.Setenv(ENVIRONMENT_VARIABLE_CLIENT_IDENTIFIER, "test-client")
	os.Setenv(ENVIRONMENT_VARIABLE_CLIENT_SECRET, "test-secret")
	os.Setenv(ENVIRONMENT_VARIABLE_HINT_JWKS_URI, "https://login.example.com/jwks")
	os.Setenv(ENVIRONMENT_VARIABLE_HINT_EXPECTED_ISSUER, "https://login.example.com")
	os.Setenv(ENVIRONMENT_VARIABLE_SINGLE_PAGE_APPLICATION_DISTRIBUTION_PATH, "../FrontEnd/dist")
}

func TestLoadReturnsErrorWhenIssuerIsMissing(test *testing.T) {
	clearEnvironmentVariables()

	_, loadError := Load()

	if loadError != ErrorIssuerRequired {
		test.Fatalf("expected ErrorIssuerRequired, got %v", loadError)
	}
}

func TestLoadReturnsErrorWhenClientIdentifierIsMissing(test *testing.T) {
	clearEnvironmentVariables()
	os.Setenv(ENVIRONMENT_VARIABLE_ISSUER, "https://test.example.com")

	_, loadError := Load()

	if loadError != ErrorClientIdentifierRequired {
		test.Fatalf("expected ErrorClientIdentifierRequired, got %v", loadError)
	}
}

func TestLoadReturnsErrorWhenClientSecretIsMissing(test *testing.T) {
	clearEnvironmentVariables()
	os.Setenv(ENVIRONMENT_VARIABLE_ISSUER, "https://test.example.com")
	os.Setenv(ENVIRONMENT_VARIABLE_CLIENT_IDENTIFIER, "test-client")

	_, loadError := Load()

	if loadError != ErrorClientSecretRequired {
		test.Fatalf("expected ErrorClientSecretRequired, got %v", loadError)
	}
}

func TestLoadReturnsErrorWhenHintJwksUriIsMissing(test *testing.T) {
	clearEnvironmentVariables()
	os.Setenv(ENVIRONMENT_VARIABLE_ISSUER, "https://test.example.com")
	os.Setenv(ENVIRONMENT_VARIABLE_CLIENT_IDENTIFIER, "test-client")
	os.Setenv(ENVIRONMENT_VARIABLE_CLIENT_SECRET, "test-secret")

	_, loadError := Load()

	if loadError != ErrorHintJwksUriRequired {
		test.Fatalf("expected ErrorHintJwksUriRequired, got %v", loadError)
	}
}

func TestLoadReturnsErrorWhenHintExpectedIssuerIsMissing(test *testing.T) {
	clearEnvironmentVariables()
	os.Setenv(ENVIRONMENT_VARIABLE_ISSUER, "https://test.example.com")
	os.Setenv(ENVIRONMENT_VARIABLE_CLIENT_IDENTIFIER, "test-client")
	os.Setenv(ENVIRONMENT_VARIABLE_CLIENT_SECRET, "test-secret")
	os.Setenv(ENVIRONMENT_VARIABLE_HINT_JWKS_URI, "https://login.example.com/jwks")

	_, loadError := Load()

	if loadError != ErrorHintExpectedIssuerRequired {
		test.Fatalf("expected ErrorHintExpectedIssuerRequired, got %v", loadError)
	}
}

func TestLoadReturnsErrorWhenSinglePageApplicationDistributionPathIsMissing(test *testing.T) {
	clearEnvironmentVariables()
	os.Setenv(ENVIRONMENT_VARIABLE_ISSUER, "https://test.example.com")
	os.Setenv(ENVIRONMENT_VARIABLE_CLIENT_IDENTIFIER, "test-client")
	os.Setenv(ENVIRONMENT_VARIABLE_CLIENT_SECRET, "test-secret")
	os.Setenv(ENVIRONMENT_VARIABLE_HINT_JWKS_URI, "https://login.example.com/jwks")
	os.Setenv(ENVIRONMENT_VARIABLE_HINT_EXPECTED_ISSUER, "https://login.example.com")

	_, loadError := Load()

	if loadError != ErrorSinglePageApplicationDistributionPathRequired {
		test.Fatalf("expected ErrorSinglePageApplicationDistributionPathRequired, got %v", loadError)
	}
}

func TestLoadReturnsConfigurationWithAllFieldsPopulated(test *testing.T) {
	clearEnvironmentVariables()
	setRequiredEnvironmentVariables()
	os.Setenv(ENVIRONMENT_VARIABLE_LISTEN_ADDRESS, ":9090")
	os.Setenv(ENVIRONMENT_VARIABLE_KEY_FILE_PATH, "/tmp/test.pem")
	os.Setenv(ENVIRONMENT_VARIABLE_INTERACTION_COOKIE_NAME, "custom_cookie")
	os.Setenv(ENVIRONMENT_VARIABLE_HINT_EXPECTED_AUDIENCE, "test-audience")

	configuration, loadError := Load()

	if loadError != nil {
		test.Fatalf("unexpected error: %v", loadError)
	}
	if configuration.Issuer != "https://test.example.com" {
		test.Fatalf("expected issuer https://test.example.com, got %s", configuration.Issuer)
	}
	if configuration.ClientIdentifier != "test-client" {
		test.Fatalf("expected client identifier test-client, got %s", configuration.ClientIdentifier)
	}
	if configuration.ClientSecret != "test-secret" {
		test.Fatalf("expected client secret test-secret, got %s", configuration.ClientSecret)
	}
	if configuration.HintJwksUri != "https://login.example.com/jwks" {
		test.Fatalf("expected hint JWKS URI https://login.example.com/jwks, got %s", configuration.HintJwksUri)
	}
	if configuration.HintExpectedIssuer != "https://login.example.com" {
		test.Fatalf("expected hint expected issuer https://login.example.com, got %s", configuration.HintExpectedIssuer)
	}
	if configuration.HintExpectedAudience != "test-audience" {
		test.Fatalf("expected hint expected audience test-audience, got %s", configuration.HintExpectedAudience)
	}
	if configuration.SinglePageApplicationDistributionPath != "../FrontEnd/dist" {
		test.Fatalf("expected SPA dist path ../FrontEnd/dist, got %s", configuration.SinglePageApplicationDistributionPath)
	}
	if configuration.ListenAddress != ":9090" {
		test.Fatalf("expected listen address :9090, got %s", configuration.ListenAddress)
	}
	if configuration.KeyFilePath != "/tmp/test.pem" {
		test.Fatalf("expected key file path /tmp/test.pem, got %s", configuration.KeyFilePath)
	}
	if configuration.InteractionCookieName != "custom_cookie" {
		test.Fatalf("expected interaction cookie name custom_cookie, got %s", configuration.InteractionCookieName)
	}
}

func TestLoadAppliesDefaultListenAddress(test *testing.T) {
	clearEnvironmentVariables()
	setRequiredEnvironmentVariables()

	configuration, loadError := Load()

	if loadError != nil {
		test.Fatalf("unexpected error: %v", loadError)
	}
	if configuration.ListenAddress != DEFAULT_LISTEN_ADDRESS {
		test.Fatalf("expected default listen address %s, got %s", DEFAULT_LISTEN_ADDRESS, configuration.ListenAddress)
	}
}

func TestLoadAppliesDefaultInteractionCookieName(test *testing.T) {
	clearEnvironmentVariables()
	setRequiredEnvironmentVariables()

	configuration, loadError := Load()

	if loadError != nil {
		test.Fatalf("unexpected error: %v", loadError)
	}
	if configuration.InteractionCookieName != DEFAULT_INTERACTION_COOKIE_NAME {
		test.Fatalf("expected default interaction cookie name %s, got %s", DEFAULT_INTERACTION_COOKIE_NAME, configuration.InteractionCookieName)
	}
}

func TestLoadReturnsEmptyKeyFilePathWhenNotSet(test *testing.T) {
	clearEnvironmentVariables()
	setRequiredEnvironmentVariables()

	configuration, loadError := Load()

	if loadError != nil {
		test.Fatalf("unexpected error: %v", loadError)
	}
	if configuration.KeyFilePath != "" {
		test.Fatalf("expected empty key file path, got %s", configuration.KeyFilePath)
	}
}

func TestLoadReturnsEmptyHintExpectedAudienceWhenNotSet(test *testing.T) {
	clearEnvironmentVariables()
	setRequiredEnvironmentVariables()

	configuration, loadError := Load()

	if loadError != nil {
		test.Fatalf("unexpected error: %v", loadError)
	}
	if configuration.HintExpectedAudience != "" {
		test.Fatalf("expected empty hint expected audience, got %s", configuration.HintExpectedAudience)
	}
}
