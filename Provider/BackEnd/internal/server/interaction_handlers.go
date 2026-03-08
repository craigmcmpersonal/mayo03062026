package server

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"

	"github.com/mayo03062026/provider/backend/internal/interaction"
	"github.com/mayo03062026/provider/backend/internal/oidc"
)

const SUPPLEMENTAL_CLAIM_EMAIL = "email"
const SUPPLEMENTAL_CLAIM_FAMILY_NAME = "family_name"
const SUPPLEMENTAL_CLAIM_GIVEN_NAME = "given_name"
const SUPPLEMENTAL_CLAIM_MIDDLE_NAME = "middle_name"
const SUPPLEMENTAL_CLAIM_PHONE_COUNTRY_CODE = "phone_country_code"
const SUPPLEMENTAL_CLAIM_PHONE_NUMBER = "phone_number"
const SUPPLEMENTAL_CLAIM_PHONE_TYPE = "phone_type"
const SUPPLEMENTAL_CLAIM_SUFFIX = "suffix"

var REQUIRED_SUPPLEMENTAL_CLAIMS = []string{
	SUPPLEMENTAL_CLAIM_EMAIL,
	SUPPLEMENTAL_CLAIM_FAMILY_NAME,
	SUPPLEMENTAL_CLAIM_GIVEN_NAME,
	SUPPLEMENTAL_CLAIM_MIDDLE_NAME,
	SUPPLEMENTAL_CLAIM_PHONE_COUNTRY_CODE,
	SUPPLEMENTAL_CLAIM_PHONE_NUMBER,
	SUPPLEMENTAL_CLAIM_PHONE_TYPE,
	SUPPLEMENTAL_CLAIM_SUFFIX,
}

type interactionContextResponse struct {
	Email      string `json:"email"`
	FamilyName string `json:"family_name"`
	GivenName  string `json:"given_name"`
	Subject    string `json:"subject"`
}

type submissionRedirectResponse struct {
	RedirectUrl string `json:"redirect_url"`
}

func handleGetInteraction(
	interactionCookieName string,
	interactionStore *interaction.InteractionStore,
) http.HandlerFunc {
	result := func(responseWriter http.ResponseWriter, request *http.Request) {
		slog.Info("interaction context request received")

		currentInteraction, lookupError := lookupInteractionFromCookie(
			request,
			interactionCookieName,
			interactionStore,
		)
		if lookupError != nil {
			slog.Warn("interaction lookup failed", "error", lookupError.Error())
			http.Error(responseWriter, lookupError.Error(), http.StatusUnauthorized)
			return
		}

		contextResponse := interactionContextResponse{
			Email:      currentInteraction.HintEmail,
			FamilyName: currentInteraction.HintFamilyName,
			GivenName:  currentInteraction.HintGivenName,
			Subject:    currentInteraction.HintSubject,
		}

		responseBytes, marshalError := json.Marshal(contextResponse)
		if marshalError != nil {
			slog.Error("failed to marshal interaction context", "error", marshalError.Error())
			http.Error(responseWriter, marshalError.Error(), http.StatusInternalServerError)
			return
		}

		responseWriter.Header().Set(CONTENT_TYPE_HEADER, CONTENT_TYPE_JSON)
		responseWriter.Write(responseBytes)
	}
	return result
}

func handleSubmitInteraction(
	interactionCookieName string,
	interactionStore *interaction.InteractionStore,
	codeStore *oidc.AuthorizationCodeStore,
) http.HandlerFunc {
	result := func(responseWriter http.ResponseWriter, request *http.Request) {
		slog.Info("interaction submission received")

		currentInteraction, lookupError := lookupInteractionFromCookie(
			request,
			interactionCookieName,
			interactionStore,
		)
		if lookupError != nil {
			slog.Warn("interaction lookup failed on submit", "error", lookupError.Error())
			http.Error(responseWriter, lookupError.Error(), http.StatusUnauthorized)
			return
		}

		supplementalClaims, parseError := parseSupplementalClaims(request)
		if parseError != nil {
			slog.Warn("failed to parse supplemental claims", "error", parseError.Error())
			http.Error(responseWriter, parseError.Error(), http.StatusBadRequest)
			return
		}

		validationError := validateSupplementalClaims(supplementalClaims)
		if validationError != nil {
			slog.Warn("supplemental claims validation failed", "error", validationError.Error())
			http.Error(responseWriter, validationError.Error(), http.StatusBadRequest)
			return
		}

		authorizationCode, codeError := codeStore.Store(
			currentInteraction.ClientIdentifier,
			currentInteraction.RedirectUri,
			currentInteraction.Nonce,
			currentInteraction.Identifier,
		)
		if codeError != nil {
			slog.Error("failed to generate authorization code", "error", codeError.Error())
			http.Error(responseWriter, codeError.Error(), http.StatusInternalServerError)
			return
		}

		currentInteraction.AuthorizationCode = authorizationCode
		currentInteraction.Status = interaction.INTERACTION_STATUS_COMPLETE
		currentInteraction.SupplementalClaims = supplementalClaims

		updateError := interactionStore.Update(currentInteraction)
		if updateError != nil {
			slog.Error("failed to update interaction", "error", updateError.Error())
			http.Error(responseWriter, updateError.Error(), http.StatusInternalServerError)
			return
		}

		redirectUrl := currentInteraction.RedirectUri +
			"?code=" + authorizationCode +
			"&state=" + currentInteraction.State

		slog.Info("interaction completed",
			"interaction_id", currentInteraction.Identifier,
			"redirect_uri", currentInteraction.RedirectUri,
		)

		redirectResponse := submissionRedirectResponse{
			RedirectUrl: redirectUrl,
		}

		responseBytes, marshalError := json.Marshal(redirectResponse)
		if marshalError != nil {
			slog.Error("failed to marshal redirect response", "error", marshalError.Error())
			http.Error(responseWriter, marshalError.Error(), http.StatusInternalServerError)
			return
		}

		responseWriter.Header().Set(CONTENT_TYPE_HEADER, CONTENT_TYPE_JSON)
		responseWriter.Write(responseBytes)
	}
	return result
}

func lookupInteractionFromCookie(
	request *http.Request,
	interactionCookieName string,
	interactionStore *interaction.InteractionStore,
) (interaction.Interaction, error) {
	cookie, cookieError := request.Cookie(interactionCookieName)
	if cookieError != nil {
		result := interaction.Interaction{}
		return result, cookieError
	}

	result, retrieveError := interactionStore.Retrieve(cookie.Value)
	if retrieveError != nil {
		emptyInteraction := interaction.Interaction{}
		return emptyInteraction, retrieveError
	}
	return result, nil
}

func parseSupplementalClaims(request *http.Request) (map[string]string, error) {
	decoder := json.NewDecoder(request.Body)
	var rawClaims map[string]string
	decodeError := decoder.Decode(&rawClaims)
	if decodeError != nil {
		return nil, decodeError
	}
	result := rawClaims
	return result, nil
}

func validateSupplementalClaims(claims map[string]string) error {
	for _, item := range REQUIRED_SUPPLEMENTAL_CLAIMS {
		claimValue, exists := claims[item]
		if !exists || claimValue == "" {
			result := errors.New("missing required field: " + item)
			return result
		}
	}
	return nil
}
