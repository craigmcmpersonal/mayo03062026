package server

import (
	"encoding/json"
	"log/slog"
	"net/http"
	"net/url"

	"github.com/mayo03062026/provider/backend/internal/cryptography"
	"github.com/mayo03062026/provider/backend/internal/hint"
	"github.com/mayo03062026/provider/backend/internal/interaction"
	"github.com/mayo03062026/provider/backend/internal/oidc"
)

const CACHE_CONTROL_HEADER = "Cache-Control"
const CACHE_CONTROL_NO_STORE = "no-store"
const CONTENT_TYPE_HEADER = "Content-Type"
const CONTENT_TYPE_JSON = "application/json"

const FORM_PARAMETER_CLIENT_IDENTIFIER = "client_id"
const FORM_PARAMETER_CLIENT_SECRET = "client_secret"
const FORM_PARAMETER_CODE = "code"
const FORM_PARAMETER_GRANT_TYPE = "grant_type"
const FORM_PARAMETER_REDIRECT_URI = "redirect_uri"

const QUERY_PARAMETER_CLIENT_IDENTIFIER = "client_id"
const QUERY_PARAMETER_ERROR = "error"
const QUERY_PARAMETER_ERROR_DESCRIPTION = "error_description"
const QUERY_PARAMETER_ID_TOKEN_HINT = "id_token_hint"
const QUERY_PARAMETER_NONCE = "nonce"
const QUERY_PARAMETER_REDIRECT_URI = "redirect_uri"
const QUERY_PARAMETER_RESPONSE_TYPE = "response_type"
const QUERY_PARAMETER_SCOPE = "scope"
const QUERY_PARAMETER_STATE = "state"

const SPA_ROOT_PATH = "/"

func handleAuthorization(
	configuredClientIdentifier string,
	interactionCookieName string,
	hintValidator *hint.HintValidator,
	interactionStore *interaction.InteractionStore,
) http.HandlerFunc {
	result := func(responseWriter http.ResponseWriter, request *http.Request) {
		slog.Info("authorization request received",
			"method", request.Method,
			"path", request.URL.Path,
		)

		authorizationRequest := parseAuthorizationRequest(request)

		validationError := oidc.ValidateAuthorizationRequest(
			authorizationRequest,
			configuredClientIdentifier,
		)
		if validationError != nil {
			slog.Warn("authorization request validation failed",
				"client_id", authorizationRequest.ClientIdentifier,
				"error", validationError.Error(),
			)
			redirectAuthorizationError(responseWriter, request, authorizationRequest, validationError)
			return
		}

		validatedHint, hintError := hintValidator.ValidateHint(authorizationRequest.IdTokenHint)
		if hintError != nil {
			slog.Warn("id_token_hint validation failed",
				"error", hintError.Error(),
			)
			redirectAuthorizationError(responseWriter, request, authorizationRequest, hintError)
			return
		}

		newInteraction := interaction.Interaction{
			ClientIdentifier: authorizationRequest.ClientIdentifier,
			HintEmail:        validatedHint.Email,
			HintFamilyName:   validatedHint.FamilyName,
			HintGivenName:    validatedHint.GivenName,
			HintSubject:      validatedHint.Subject,
			Nonce:            authorizationRequest.Nonce,
			RedirectUri:      authorizationRequest.RedirectUri,
			Scope:            authorizationRequest.Scope,
			State:            authorizationRequest.State,
		}

		interactionIdentifier, storeError := interactionStore.Store(newInteraction)
		if storeError != nil {
			slog.Error("failed to store interaction session",
				"error", storeError.Error(),
			)
			http.Error(responseWriter, storeError.Error(), http.StatusInternalServerError)
			return
		}

		slog.Info("interaction session created",
			"interaction_id", interactionIdentifier,
			"hint_subject", validatedHint.Subject,
		)

		interactionCookie := &http.Cookie{
			HttpOnly: true,
			Name:     interactionCookieName,
			Path:     "/",
			SameSite: http.SameSiteLaxMode,
			Value:    interactionIdentifier,
		}
		http.SetCookie(responseWriter, interactionCookie)
		http.Redirect(responseWriter, request, SPA_ROOT_PATH, http.StatusFound)
	}
	return result
}

func handleDiscovery(discoveryDocumentBytes []byte) http.HandlerFunc {
	result := func(responseWriter http.ResponseWriter, request *http.Request) {
		slog.Info("discovery request received", "method", request.Method, "path", request.URL.Path)
		responseWriter.Header().Set(CONTENT_TYPE_HEADER, CONTENT_TYPE_JSON)
		responseWriter.Write(discoveryDocumentBytes)
	}
	return result
}

func handleJsonWebKeySet(keyManager *cryptography.KeyManager) http.HandlerFunc {
	result := func(responseWriter http.ResponseWriter, request *http.Request) {
		slog.Info("JWKS request received", "method", request.Method, "path", request.URL.Path)
		responseWriter.Header().Set(CONTENT_TYPE_HEADER, CONTENT_TYPE_JSON)
		responseWriter.Write(keyManager.JsonWebKeySetBytes)
	}
	return result
}

func handleToken(
	configuredClientIdentifier string,
	configuredClientSecret string,
	issuer string,
	codeStore *oidc.AuthorizationCodeStore,
	interactionStore *interaction.InteractionStore,
	keyManager *cryptography.KeyManager,
) http.HandlerFunc {
	result := func(responseWriter http.ResponseWriter, request *http.Request) {
		slog.Info("token request received",
			"method", request.Method,
			"path", request.URL.Path,
		)

		tokenRequest := parseTokenRequest(request)

		exchangedCode, exchangeError := codeStore.Exchange(tokenRequest.Code)
		if exchangeError != nil {
			slog.Warn("authorization code exchange failed",
				"error", exchangeError.Error(),
			)
			writeTokenError(responseWriter, "invalid_grant", exchangeError.Error(), http.StatusBadRequest)
			return
		}

		validationError := oidc.ValidateTokenRequest(
			tokenRequest,
			configuredClientIdentifier,
			configuredClientSecret,
			exchangedCode.RedirectUri,
		)
		if validationError != nil {
			slog.Warn("token request validation failed",
				"error", validationError.Error(),
			)
			statusCode := determineTokenErrorStatusCode(validationError)
			errorCode := determineTokenErrorCode(validationError)
			writeTokenError(responseWriter, errorCode, validationError.Error(), statusCode)
			return
		}

		completedInteraction, interactionError := interactionStore.RetrieveByAuthorizationCode(tokenRequest.Code)
		if interactionError != nil {
			slog.Error("failed to retrieve interaction for authorization code",
				"error", interactionError.Error(),
			)
			writeTokenError(responseWriter, "server_error", interactionError.Error(), http.StatusInternalServerError)
			return
		}

		identityToken, buildError := oidc.BuildIdentityToken(
			issuer,
			exchangedCode.ClientIdentifier,
			exchangedCode.Nonce,
			completedInteraction.HintSubject,
			completedInteraction.SupplementalClaims,
			keyManager,
		)
		if buildError != nil {
			slog.Error("failed to build identity token",
				"error", buildError.Error(),
			)
			writeTokenError(responseWriter, "server_error", buildError.Error(), http.StatusInternalServerError)
			return
		}

		tokenResponse, responseError := oidc.BuildTokenResponse(identityToken)
		if responseError != nil {
			slog.Error("failed to build token response",
				"error", responseError.Error(),
			)
			writeTokenError(responseWriter, "server_error", responseError.Error(), http.StatusInternalServerError)
			return
		}

		responseBytes, marshalError := json.Marshal(tokenResponse)
		if marshalError != nil {
			slog.Error("failed to marshal token response",
				"error", marshalError.Error(),
			)
			writeTokenError(responseWriter, "server_error", marshalError.Error(), http.StatusInternalServerError)
			return
		}

		slog.Info("token issued successfully",
			"subject", completedInteraction.HintSubject,
		)

		responseWriter.Header().Set(CONTENT_TYPE_HEADER, CONTENT_TYPE_JSON)
		responseWriter.Header().Set(CACHE_CONTROL_HEADER, CACHE_CONTROL_NO_STORE)
		responseWriter.Write(responseBytes)
	}
	return result
}

func marshalDiscoveryDocument(discoveryDocument oidc.DiscoveryDocument) ([]byte, error) {
	result, marshalError := json.Marshal(discoveryDocument)
	if marshalError != nil {
		return nil, marshalError
	}
	return result, nil
}

func determineTokenErrorCode(validationError error) string {
	if validationError == oidc.ErrorInvalidClientSecret || validationError == oidc.ErrorTokenClientIdentifierMismatch {
		result := "invalid_client"
		return result
	}
	result := "invalid_request"
	return result
}

func determineTokenErrorStatusCode(validationError error) int {
	if validationError == oidc.ErrorInvalidClientSecret || validationError == oidc.ErrorTokenClientIdentifierMismatch {
		result := http.StatusUnauthorized
		return result
	}
	result := http.StatusBadRequest
	return result
}

func parseAuthorizationRequest(request *http.Request) oidc.AuthorizationRequest {
	queryParameters := request.URL.Query()

	result := oidc.AuthorizationRequest{
		ClientIdentifier: queryParameters.Get(QUERY_PARAMETER_CLIENT_IDENTIFIER),
		IdTokenHint:      queryParameters.Get(QUERY_PARAMETER_ID_TOKEN_HINT),
		Nonce:            queryParameters.Get(QUERY_PARAMETER_NONCE),
		RedirectUri:      queryParameters.Get(QUERY_PARAMETER_REDIRECT_URI),
		ResponseType:     queryParameters.Get(QUERY_PARAMETER_RESPONSE_TYPE),
		Scope:            queryParameters.Get(QUERY_PARAMETER_SCOPE),
		State:            queryParameters.Get(QUERY_PARAMETER_STATE),
	}
	return result
}

func redirectAuthorizationError(
	responseWriter http.ResponseWriter,
	request *http.Request,
	authorizationRequest oidc.AuthorizationRequest,
	validationError error,
) {
	redirectUri := authorizationRequest.RedirectUri
	if redirectUri == "" {
		http.Error(responseWriter, validationError.Error(), http.StatusBadRequest)
		return
	}

	parsedRedirectUri, parseError := url.Parse(redirectUri)
	if parseError != nil {
		http.Error(responseWriter, validationError.Error(), http.StatusBadRequest)
		return
	}

	errorCode := oidc.DetermineAuthorizationErrorCode(validationError)

	queryParameters := parsedRedirectUri.Query()
	queryParameters.Set(QUERY_PARAMETER_ERROR, errorCode)
	queryParameters.Set(QUERY_PARAMETER_ERROR_DESCRIPTION, validationError.Error())

	state := authorizationRequest.State
	if state != "" {
		queryParameters.Set(QUERY_PARAMETER_STATE, state)
	}

	parsedRedirectUri.RawQuery = queryParameters.Encode()
	errorRedirectUrl := parsedRedirectUri.String()

	http.Redirect(responseWriter, request, errorRedirectUrl, http.StatusFound)
}

func parseTokenRequest(request *http.Request) oidc.TokenRequest {
	result := oidc.TokenRequest{
		ClientIdentifier: request.FormValue(FORM_PARAMETER_CLIENT_IDENTIFIER),
		ClientSecret:     request.FormValue(FORM_PARAMETER_CLIENT_SECRET),
		Code:             request.FormValue(FORM_PARAMETER_CODE),
		GrantType:        request.FormValue(FORM_PARAMETER_GRANT_TYPE),
		RedirectUri:      request.FormValue(FORM_PARAMETER_REDIRECT_URI),
	}
	return result
}

type tokenErrorResponse struct {
	Error            string `json:"error"`
	ErrorDescription string `json:"error_description"`
}

func writeTokenError(responseWriter http.ResponseWriter, errorCode string, errorDescription string, statusCode int) {
	errorResponse := tokenErrorResponse{
		Error:            errorCode,
		ErrorDescription: errorDescription,
	}

	responseBytes, marshalError := json.Marshal(errorResponse)
	if marshalError != nil {
		http.Error(responseWriter, marshalError.Error(), http.StatusInternalServerError)
		return
	}

	responseWriter.Header().Set(CONTENT_TYPE_HEADER, CONTENT_TYPE_JSON)
	responseWriter.WriteHeader(statusCode)
	responseWriter.Write(responseBytes)
}
