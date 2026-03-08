package handlers

import (
	"encoding/json"
	"net/http"

	"github.com/mayo03062026/relying-party/backend-for-frontend/internal/middleware"
	"github.com/mayo03062026/relying-party/backend-for-frontend/internal/session"
)

// UserResponse represents the JSON response from GET /api/user.
type UserResponse struct {
	PrimaryClaims      map[string]interface{} `json:"primary_claims"`
	SessionStatus      string                 `json:"session_status"`
	Subject            string                 `json:"subject"`
	SupplementalClaims map[string]interface{} `json:"supplemental_claims"`
}

func NewUserHandler() http.HandlerFunc {
	result := func(responseWriter http.ResponseWriter, request *http.Request) {
		if request.Method != http.MethodGet {
			http.Error(responseWriter, errorMessageMethodNotAllowed, http.StatusMethodNotAllowed)
			return
		}

		handleUser(responseWriter, request)
	}
	return result
}

func handleUser(
	responseWriter http.ResponseWriter,
	request *http.Request,
) {
	foundSession, exists := middleware.SessionFromContext(request.Context())
	if !exists {
		http.Error(responseWriter, errorMessageNoSessionFound, http.StatusUnauthorized)
		return
	}

	supplementalClaims := foundSession.SupplementalClaims
	if supplementalClaims == nil && foundSession.Status == session.SESSION_STATUS_COMPLETE {
		supplementalClaims = map[string]interface{}{}
	}

	userResponse := UserResponse{
		PrimaryClaims:      foundSession.PrimaryClaims,
		SessionStatus:      foundSession.Status,
		Subject:            foundSession.PrimarySubject,
		SupplementalClaims: supplementalClaims,
	}

	responseWriter.Header().Set(contentTypeHeaderName, contentTypeApplicationJson)
	responseWriter.WriteHeader(http.StatusOK)
	encodingError := json.NewEncoder(responseWriter).Encode(userResponse)
	if encodingError != nil {
		return
	}
}
