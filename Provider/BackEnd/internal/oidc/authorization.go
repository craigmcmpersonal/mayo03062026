package oidc

import (
	"errors"
	"strings"
)

const OIDC_ERROR_CODE_INVALID_REQUEST = "invalid_request"
const OIDC_ERROR_CODE_UNAUTHORIZED_CLIENT = "unauthorized_client"

const REQUIRED_RESPONSE_TYPE = "code"
const REQUIRED_SCOPE_OPENID = "openid"

var ErrorIdTokenHintMissing = errors.New("id_token_hint is required")
var ErrorInvalidClientIdentifier = errors.New("client_id does not match the configured client identifier")
var ErrorInvalidResponseType = errors.New("response_type must be 'code'")
var ErrorMissingScopeOpenid = errors.New("scope must include 'openid'")

type AuthorizationRequest struct {
	ClientIdentifier string
	IdTokenHint      string
	Nonce            string
	RedirectUri      string
	ResponseType     string
	Scope            string
	State            string
}

func DetermineAuthorizationErrorCode(validationError error) string {
	if validationError == ErrorInvalidClientIdentifier {
		result := OIDC_ERROR_CODE_UNAUTHORIZED_CLIENT
		return result
	}
	result := OIDC_ERROR_CODE_INVALID_REQUEST
	return result
}

func ValidateAuthorizationRequest(request AuthorizationRequest, configuredClientIdentifier string) error {
	if request.ResponseType != REQUIRED_RESPONSE_TYPE {
		return ErrorInvalidResponseType
	}

	if request.ClientIdentifier != configuredClientIdentifier {
		return ErrorInvalidClientIdentifier
	}

	scopeContainsOpenid := scopeIncludesOpenid(request.Scope)
	if !scopeContainsOpenid {
		return ErrorMissingScopeOpenid
	}

	if request.IdTokenHint == "" {
		return ErrorIdTokenHintMissing
	}

	return nil
}

func scopeIncludesOpenid(scope string) bool {
	scopeParts := strings.Split(scope, " ")
	for _, item := range scopeParts {
		if item == REQUIRED_SCOPE_OPENID {
			return true
		}
	}
	return false
}
