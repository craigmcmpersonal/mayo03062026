package server

import (
	"net/http"

	"github.com/mayo03062026/provider/backend/internal/cryptography"
	"github.com/mayo03062026/provider/backend/internal/hint"
	"github.com/mayo03062026/provider/backend/internal/interaction"
	"github.com/mayo03062026/provider/backend/internal/oidc"
)

const AUTHORIZATION_ENDPOINT_PATTERN = "GET /authorize"
const DISCOVERY_ENDPOINT_PATTERN = "GET /.well-known/openid-configuration"
const INTERACTION_ENDPOINT_PATTERN = "GET /api/interaction"
const INTERACTION_SUBMIT_ENDPOINT_PATTERN = "POST /api/interaction/submit"
const JWKS_ENDPOINT_PATTERN = "GET /.well-known/jwks.json"
const TOKEN_ENDPOINT_PATTERN = "POST /token"

func RegisterRoutes(
	multiplexer *http.ServeMux,
	discoveryDocument oidc.DiscoveryDocument,
	keyManager *cryptography.KeyManager,
	configuredClientIdentifier string,
	configuredClientSecret string,
	issuer string,
	interactionCookieName string,
	hintValidator *hint.HintValidator,
	interactionStore *interaction.InteractionStore,
	codeStore *oidc.AuthorizationCodeStore,
	singlePageApplicationDistributionPath string,
) error {
	discoveryDocumentBytes, marshalError := marshalDiscoveryDocument(discoveryDocument)
	if marshalError != nil {
		return marshalError
	}

	multiplexer.HandleFunc(AUTHORIZATION_ENDPOINT_PATTERN, handleAuthorization(
		configuredClientIdentifier,
		interactionCookieName,
		hintValidator,
		interactionStore,
	))
	multiplexer.HandleFunc(DISCOVERY_ENDPOINT_PATTERN, handleDiscovery(discoveryDocumentBytes))
	multiplexer.HandleFunc(INTERACTION_ENDPOINT_PATTERN, handleGetInteraction(
		interactionCookieName,
		interactionStore,
	))
	multiplexer.HandleFunc(INTERACTION_SUBMIT_ENDPOINT_PATTERN, handleSubmitInteraction(
		interactionCookieName,
		interactionStore,
		codeStore,
	))
	multiplexer.HandleFunc(JWKS_ENDPOINT_PATTERN, handleJsonWebKeySet(keyManager))
	multiplexer.HandleFunc(TOKEN_ENDPOINT_PATTERN, handleToken(
		configuredClientIdentifier,
		configuredClientSecret,
		issuer,
		codeStore,
		interactionStore,
		keyManager,
	))

	singlePageApplicationHandler := createSinglePageApplicationHandler(singlePageApplicationDistributionPath)
	multiplexer.HandleFunc("/", singlePageApplicationHandler)

	return nil
}
