package handlers

import (
	"net/http"

	"github.com/mayo03062026/relying-party/backend-for-frontend/internal/identity"
	"github.com/mayo03062026/relying-party/backend-for-frontend/internal/middleware"
	"github.com/mayo03062026/relying-party/backend-for-frontend/internal/oidc"
	"github.com/mayo03062026/relying-party/backend-for-frontend/internal/session"
)

// Private constants in alphabetical order.

const errorMessageCodeExchangeFailed = "failed to exchange authorization code"
const errorMessageCsrfStateMismatch = "CSRF state mismatch"
const errorMessageIdentityCorrelationFailed = "identity correlation failed"
const errorMessageMissingAuthorizationCode = "missing authorization code"
const errorMessageMissingStateParameter = "missing state parameter"
const errorMessageSupplementalTokenValidationFailed = "supplemental token validation failed"
const queryParameterNameCode = "code"
const queryParameterNameState = "state"
const redirectTargetHome = "/"

// NewSupplementalCallbackHandler creates the handler for GET /api/callback/supplemental.
func NewSupplementalCallbackHandler(
	supplementalClient *oidc.SupplementalClient,
	supplementalTokenValidator *identity.TokenValidator,
	sessionStore session.SessionStore,
) http.HandlerFunc {
	result := func(responseWriter http.ResponseWriter, request *http.Request) {
		if request.Method != http.MethodGet {
			http.Error(responseWriter, errorMessageMethodNotAllowed, http.StatusMethodNotAllowed)
			return
		}

		handleSupplementalCallback(
			responseWriter,
			request,
			supplementalClient,
			supplementalTokenValidator,
			sessionStore,
		)
	}
	return result
}

func handleSupplementalCallback(
	responseWriter http.ResponseWriter,
	request *http.Request,
	supplementalClient *oidc.SupplementalClient,
	supplementalTokenValidator *identity.TokenValidator,
	sessionStore session.SessionStore,
) {
	foundSession, exists := middleware.SessionFromContext(request.Context())
	if !exists {
		http.Error(responseWriter, errorMessageNoSessionFound, http.StatusUnauthorized)
		return
	}

	authorizationCode := request.URL.Query().Get(queryParameterNameCode)
	if authorizationCode == "" {
		http.Error(responseWriter, errorMessageMissingAuthorizationCode, http.StatusBadRequest)
		return
	}

	stateParameter := request.URL.Query().Get(queryParameterNameState)
	if stateParameter == "" {
		http.Error(responseWriter, errorMessageMissingStateParameter, http.StatusBadRequest)
		return
	}

	if stateParameter != foundSession.CsrfState {
		http.Error(responseWriter, errorMessageCsrfStateMismatch, http.StatusForbidden)
		return
	}

	tokenExchangeResult, exchangeError := supplementalClient.ExchangeCodeForToken(authorizationCode)
	if exchangeError != nil {
		http.Error(responseWriter, errorMessageCodeExchangeFailed, http.StatusBadGateway)
		return
	}

	validatedSupplementalToken, validationError := supplementalTokenValidator.ValidateToken(tokenExchangeResult.IdToken)
	if validationError != nil {
		http.Error(responseWriter, errorMessageSupplementalTokenValidationFailed, http.StatusBadGateway)
		return
	}

	primaryValidatedToken := buildPrimaryValidatedTokenFromSession(foundSession)
	correlationResult := identity.CorrelateIdentities(primaryValidatedToken, validatedSupplementalToken)
	if !correlationResult.Correlated {
		http.Error(responseWriter, errorMessageIdentityCorrelationFailed, http.StatusForbidden)
		return
	}

	foundSession.Status = session.SESSION_STATUS_COMPLETE
	foundSession.SupplementalClaims = validatedSupplementalToken.Claims
	foundSession.SupplementalIssuer = validatedSupplementalToken.Issuer
	foundSession.SupplementalSubject = validatedSupplementalToken.Subject

	updateError := sessionStore.Update(foundSession)
	if updateError != nil {
		http.Error(responseWriter, errorMessageSessionCreationFailed, http.StatusInternalServerError)
		return
	}

	http.Redirect(responseWriter, request, redirectTargetHome, http.StatusFound)
}

func buildPrimaryValidatedTokenFromSession(foundSession session.Session) identity.ValidatedToken {
	result := identity.ValidatedToken{
		Claims:   foundSession.PrimaryClaims,
		Issuer:   foundSession.PrimaryIssuer,
		RawToken: foundSession.PrimaryIdToken,
		Subject:  foundSession.PrimarySubject,
	}
	return result
}
