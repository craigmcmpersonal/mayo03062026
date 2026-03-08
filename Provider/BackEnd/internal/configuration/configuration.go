package configuration

import (
	"errors"
	"os"
)

const DEFAULT_INTERACTION_COOKIE_NAME = "provider_interaction"
const DEFAULT_LISTEN_ADDRESS = ":8082"

const ENVIRONMENT_VARIABLE_CLIENT_IDENTIFIER = "PROVIDER_CLIENT_ID"
const ENVIRONMENT_VARIABLE_CLIENT_SECRET = "PROVIDER_CLIENT_SECRET"
const ENVIRONMENT_VARIABLE_HINT_EXPECTED_AUDIENCE = "HINT_EXPECTED_AUDIENCE"
const ENVIRONMENT_VARIABLE_HINT_EXPECTED_ISSUER = "HINT_EXPECTED_ISSUER"
const ENVIRONMENT_VARIABLE_HINT_JWKS_URI = "HINT_JWKS_URI"
const ENVIRONMENT_VARIABLE_INTERACTION_COOKIE_NAME = "PROVIDER_INTERACTION_COOKIE_NAME"
const ENVIRONMENT_VARIABLE_ISSUER = "PROVIDER_ISSUER"
const ENVIRONMENT_VARIABLE_KEY_FILE_PATH = "PROVIDER_KEY_FILE"
const ENVIRONMENT_VARIABLE_LISTEN_ADDRESS = "PROVIDER_LISTEN_ADDRESS"
const ENVIRONMENT_VARIABLE_SINGLE_PAGE_APPLICATION_DISTRIBUTION_PATH = "PROVIDER_SPA_DIST_PATH"

var ErrorClientIdentifierRequired = errors.New("PROVIDER_CLIENT_ID environment variable is required")
var ErrorClientSecretRequired = errors.New("PROVIDER_CLIENT_SECRET environment variable is required")
var ErrorHintExpectedIssuerRequired = errors.New("HINT_EXPECTED_ISSUER environment variable is required")
var ErrorHintJwksUriRequired = errors.New("HINT_JWKS_URI environment variable is required")
var ErrorIssuerRequired = errors.New("PROVIDER_ISSUER environment variable is required")
var ErrorSinglePageApplicationDistributionPathRequired = errors.New("PROVIDER_SPA_DIST_PATH environment variable is required")

type Configuration struct {
	ClientIdentifier                       string
	ClientSecret                           string
	HintExpectedAudience                   string
	HintExpectedIssuer                     string
	HintJwksUri                            string
	InteractionCookieName                  string
	Issuer                                 string
	KeyFilePath                            string
	ListenAddress                          string
	SinglePageApplicationDistributionPath  string
}

func Load() (Configuration, error) {
	environmentFileError := loadEnvironmentFile(ENVIRONMENT_FILE_NAME)
	if environmentFileError != nil {
		result := Configuration{}
		return result, environmentFileError
	}

	issuer := os.Getenv(ENVIRONMENT_VARIABLE_ISSUER)
	if issuer == "" {
		result := Configuration{}
		return result, ErrorIssuerRequired
	}

	clientIdentifier := os.Getenv(ENVIRONMENT_VARIABLE_CLIENT_IDENTIFIER)
	if clientIdentifier == "" {
		result := Configuration{}
		return result, ErrorClientIdentifierRequired
	}

	clientSecret := os.Getenv(ENVIRONMENT_VARIABLE_CLIENT_SECRET)
	if clientSecret == "" {
		result := Configuration{}
		return result, ErrorClientSecretRequired
	}

	hintJwksUri := os.Getenv(ENVIRONMENT_VARIABLE_HINT_JWKS_URI)
	if hintJwksUri == "" {
		result := Configuration{}
		return result, ErrorHintJwksUriRequired
	}

	hintExpectedIssuer := os.Getenv(ENVIRONMENT_VARIABLE_HINT_EXPECTED_ISSUER)
	if hintExpectedIssuer == "" {
		result := Configuration{}
		return result, ErrorHintExpectedIssuerRequired
	}

	singlePageApplicationDistributionPath := os.Getenv(ENVIRONMENT_VARIABLE_SINGLE_PAGE_APPLICATION_DISTRIBUTION_PATH)
	if singlePageApplicationDistributionPath == "" {
		result := Configuration{}
		return result, ErrorSinglePageApplicationDistributionPathRequired
	}

	listenAddress := os.Getenv(ENVIRONMENT_VARIABLE_LISTEN_ADDRESS)
	if listenAddress == "" {
		listenAddress = DEFAULT_LISTEN_ADDRESS
	}

	interactionCookieName := os.Getenv(ENVIRONMENT_VARIABLE_INTERACTION_COOKIE_NAME)
	if interactionCookieName == "" {
		interactionCookieName = DEFAULT_INTERACTION_COOKIE_NAME
	}

	hintExpectedAudience := os.Getenv(ENVIRONMENT_VARIABLE_HINT_EXPECTED_AUDIENCE)
	keyFilePath := os.Getenv(ENVIRONMENT_VARIABLE_KEY_FILE_PATH)

	result := Configuration{
		ClientIdentifier:                      clientIdentifier,
		ClientSecret:                          clientSecret,
		HintExpectedAudience:                  hintExpectedAudience,
		HintExpectedIssuer:                    hintExpectedIssuer,
		HintJwksUri:                           hintJwksUri,
		InteractionCookieName:                 interactionCookieName,
		Issuer:                                issuer,
		KeyFilePath:                           keyFilePath,
		ListenAddress:                         listenAddress,
		SinglePageApplicationDistributionPath: singlePageApplicationDistributionPath,
	}
	return result, nil
}
