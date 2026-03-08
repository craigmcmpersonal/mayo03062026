package handlers

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"time"

	"github.com/google/uuid"
	"github.com/mayo03062026/relying-party/backend-for-frontend/internal/identity"
	"github.com/mayo03062026/relying-party/backend-for-frontend/internal/middleware"
	"github.com/mayo03062026/relying-party/backend-for-frontend/internal/oidc"
	"github.com/mayo03062026/relying-party/backend-for-frontend/internal/session"
)

// Private constants in alphabetical order.

const contentTypeApplicationJson = "application/json"
const contentTypeHeaderName = "Content-Type"
const cookieMaxAgeExpired = -1
const cookieMaxAgeOneHour = 3600
const cookiePath = "/"
const csrfStateByteLength = 32
const errorMessageCsrfStateGenerationFailed = "failed to generate CSRF state"
const errorMessageInvalidRequestBody = "invalid request body"
const errorMessageMethodNotAllowed = "method not allowed"
const errorMessageNoSessionFound = "no session found"
const errorMessageSessionCreationFailed = "failed to create session"
const errorMessageSessionDeletionFailed = "failed to delete session"
const errorMessageTokenValidationFailed = "token validation failed"
const requestFieldNameAccessToken = "access_token"
const requestFieldNameIdToken = "id_token"
const responseFieldNameSessionStatus = "session_status"
const responseFieldNameSubject = "subject"

// SessionEstablishmentRequest represents the JSON body for POST /api/session.
type SessionEstablishmentRequest struct {
	AccessToken string `json:"access_token"`
	IdToken     string `json:"id_token"`
}

// SessionEstablishmentResponse represents the JSON response from POST /api/session.
type SessionEstablishmentResponse struct {
	SessionStatus string `json:"session_status"`
	Subject       string `json:"subject"`
}

// SessionStatusResponse represents the JSON response from GET /api/session/status.
type SessionStatusResponse struct {
	SessionStatus               string  `json:"session_status"`
	SupplementalAuthorizationUrl *string `json:"supplemental_authorization_url"`
}

func NewSessionEstablishmentHandler(
	sessionStore session.SessionStore,
	tokenValidator *identity.TokenValidator,
	cookieName string,
	cookieSecure bool,
) http.HandlerFunc {
	result := func(responseWriter http.ResponseWriter, request *http.Request) {
		if request.Method != http.MethodPost {
			http.Error(responseWriter, errorMessageMethodNotAllowed, http.StatusMethodNotAllowed)
			return
		}

		handleSessionEstablishment(responseWriter, request, sessionStore, tokenValidator, cookieName, cookieSecure)
	}
	return result
}

func NewSessionDeletionHandler(
	sessionStore session.SessionStore,
	cookieName string,
	cookieSecure bool,
) http.HandlerFunc {
	result := func(responseWriter http.ResponseWriter, request *http.Request) {
		if request.Method != http.MethodDelete {
			http.Error(responseWriter, errorMessageMethodNotAllowed, http.StatusMethodNotAllowed)
			return
		}

		handleSessionDeletion(responseWriter, request, sessionStore, cookieName, cookieSecure)
	}
	return result
}

func NewSessionStatusHandler(
	supplementalClient *oidc.SupplementalClient,
	sessionStore session.SessionStore,
) http.HandlerFunc {
	result := func(responseWriter http.ResponseWriter, request *http.Request) {
		if request.Method != http.MethodGet {
			http.Error(responseWriter, errorMessageMethodNotAllowed, http.StatusMethodNotAllowed)
			return
		}

		handleSessionStatus(responseWriter, request, supplementalClient)
	}
	return result
}

func generateCsrfState() (string, error) {
	randomBytes := make([]byte, csrfStateByteLength)
	_, readError := rand.Read(randomBytes)
	if readError != nil {
		return "", readError
	}
	result := hex.EncodeToString(randomBytes)
	return result, nil
}

func handleSessionDeletion(
	responseWriter http.ResponseWriter,
	request *http.Request,
	sessionStore session.SessionStore,
	cookieName string,
	cookieSecure bool,
) {
	foundSession, exists := middleware.SessionFromContext(request.Context())
	if !exists {
		http.Error(responseWriter, errorMessageNoSessionFound, http.StatusUnauthorized)
		return
	}

	deletionError := sessionStore.Delete(foundSession.Identifier)
	if deletionError != nil {
		http.Error(responseWriter, errorMessageSessionDeletionFailed, http.StatusInternalServerError)
		return
	}

	expiredCookie := &http.Cookie{
		HttpOnly: true,
		MaxAge:   cookieMaxAgeExpired,
		Name:     cookieName,
		Path:     cookiePath,
		SameSite: http.SameSiteLaxMode,
		Secure:   cookieSecure,
		Value:    "",
	}
	http.SetCookie(responseWriter, expiredCookie)

	responseWriter.WriteHeader(http.StatusNoContent)
}

func handleSessionEstablishment(
	responseWriter http.ResponseWriter,
	request *http.Request,
	sessionStore session.SessionStore,
	tokenValidator *identity.TokenValidator,
	cookieName string,
	cookieSecure bool,
) {
	var establishmentRequest SessionEstablishmentRequest
	decoder := json.NewDecoder(request.Body)
	decodingError := decoder.Decode(&establishmentRequest)
	if decodingError != nil {
		http.Error(responseWriter, errorMessageInvalidRequestBody, http.StatusBadRequest)
		return
	}

	validatedToken, validationError := tokenValidator.ValidateToken(establishmentRequest.IdToken)
	if validationError != nil {
		http.Error(responseWriter, errorMessageTokenValidationFailed, http.StatusUnauthorized)
		return
	}

	csrfState, csrfStateError := generateCsrfState()
	if csrfStateError != nil {
		http.Error(responseWriter, errorMessageCsrfStateGenerationFailed, http.StatusInternalServerError)
		return
	}

	sessionIdentifier := uuid.New().String()
	currentTime := time.Now()
	expirationTime := currentTime.Add(time.Duration(cookieMaxAgeOneHour) * time.Second)

	newSession := session.Session{
		CsrfState:      csrfState,
		CreatedAt:      currentTime,
		ExpiresAt:      expirationTime,
		Identifier:     sessionIdentifier,
		PrimaryClaims:  validatedToken.Claims,
		PrimaryIdToken: validatedToken.RawToken,
		PrimaryIssuer:  validatedToken.Issuer,
		PrimarySubject: validatedToken.Subject,
		Status:         session.SESSION_STATUS_PROVISIONAL,
	}

	creationError := sessionStore.Create(newSession)
	if creationError != nil {
		http.Error(responseWriter, errorMessageSessionCreationFailed, http.StatusInternalServerError)
		return
	}

	sessionCookie := &http.Cookie{
		HttpOnly: true,
		MaxAge:   cookieMaxAgeOneHour,
		Name:     cookieName,
		Path:     cookiePath,
		SameSite: http.SameSiteLaxMode,
		Secure:   cookieSecure,
		Value:    sessionIdentifier,
	}
	http.SetCookie(responseWriter, sessionCookie)

	establishmentResponse := SessionEstablishmentResponse{
		SessionStatus: session.SESSION_STATUS_PROVISIONAL,
		Subject:       validatedToken.Subject,
	}

	responseWriter.Header().Set(contentTypeHeaderName, contentTypeApplicationJson)
	responseWriter.WriteHeader(http.StatusOK)
	encodingError := json.NewEncoder(responseWriter).Encode(establishmentResponse)
	if encodingError != nil {
		return
	}
}

func handleSessionStatus(
	responseWriter http.ResponseWriter,
	request *http.Request,
	supplementalClient *oidc.SupplementalClient,
) {
	foundSession, exists := middleware.SessionFromContext(request.Context())
	if !exists {
		http.Error(responseWriter, errorMessageNoSessionFound, http.StatusUnauthorized)
		return
	}

	var statusResponse SessionStatusResponse

	if foundSession.Status == session.SESSION_STATUS_COMPLETE {
		statusResponse = SessionStatusResponse{
			SessionStatus:               session.SESSION_STATUS_COMPLETE,
			SupplementalAuthorizationUrl: nil,
		}
	} else {
		authorizationUrl := supplementalClient.BuildAuthorizationUrl(
			foundSession.PrimaryIdToken,
			foundSession.CsrfState,
		)
		statusResponse = SessionStatusResponse{
			SessionStatus:               session.SESSION_STATUS_PROVISIONAL,
			SupplementalAuthorizationUrl: &authorizationUrl,
		}
	}

	responseWriter.Header().Set(contentTypeHeaderName, contentTypeApplicationJson)
	responseWriter.WriteHeader(http.StatusOK)
	encodingError := json.NewEncoder(responseWriter).Encode(statusResponse)
	if encodingError != nil {
		return
	}
}
