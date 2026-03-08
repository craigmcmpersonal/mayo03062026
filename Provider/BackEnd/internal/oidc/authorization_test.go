package oidc

import (
	"testing"
)

const TEST_CLIENT_IDENTIFIER = "test-client-id"

func TestValidateAuthorizationRequestAcceptsValidRequest(test *testing.T) {
	request := AuthorizationRequest{
		ClientIdentifier: TEST_CLIENT_IDENTIFIER,
		IdTokenHint:      "eyJhbGciOiJSUzI1NiJ9.test.signature",
		Nonce:            "test-nonce",
		RedirectUri:      "https://example.com/callback",
		ResponseType:     "code",
		Scope:            "openid",
		State:            "test-state",
	}

	validationError := ValidateAuthorizationRequest(request, TEST_CLIENT_IDENTIFIER)

	if validationError != nil {
		test.Errorf("expected no error, got %v", validationError)
	}
}

func TestValidateAuthorizationRequestAcceptsOpenidWithAdditionalScopes(test *testing.T) {
	request := AuthorizationRequest{
		ClientIdentifier: TEST_CLIENT_IDENTIFIER,
		IdTokenHint:      "eyJhbGciOiJSUzI1NiJ9.test.signature",
		Nonce:            "test-nonce",
		RedirectUri:      "https://example.com/callback",
		ResponseType:     "code",
		Scope:            "openid profile email",
		State:            "test-state",
	}

	validationError := ValidateAuthorizationRequest(request, TEST_CLIENT_IDENTIFIER)

	if validationError != nil {
		test.Errorf("expected no error, got %v", validationError)
	}
}

func TestValidateAuthorizationRequestRejectsWrongResponseType(test *testing.T) {
	request := AuthorizationRequest{
		ClientIdentifier: TEST_CLIENT_IDENTIFIER,
		IdTokenHint:      "eyJhbGciOiJSUzI1NiJ9.test.signature",
		Nonce:            "test-nonce",
		RedirectUri:      "https://example.com/callback",
		ResponseType:     "token",
		Scope:            "openid",
		State:            "test-state",
	}

	validationError := ValidateAuthorizationRequest(request, TEST_CLIENT_IDENTIFIER)

	if validationError != ErrorInvalidResponseType {
		test.Errorf("expected ErrorInvalidResponseType, got %v", validationError)
	}
}

func TestValidateAuthorizationRequestRejectsWrongClientIdentifier(test *testing.T) {
	request := AuthorizationRequest{
		ClientIdentifier: "wrong-client-id",
		IdTokenHint:      "eyJhbGciOiJSUzI1NiJ9.test.signature",
		Nonce:            "test-nonce",
		RedirectUri:      "https://example.com/callback",
		ResponseType:     "code",
		Scope:            "openid",
		State:            "test-state",
	}

	validationError := ValidateAuthorizationRequest(request, TEST_CLIENT_IDENTIFIER)

	if validationError != ErrorInvalidClientIdentifier {
		test.Errorf("expected ErrorInvalidClientIdentifier, got %v", validationError)
	}
}

func TestValidateAuthorizationRequestRejectsMissingOpenidScope(test *testing.T) {
	request := AuthorizationRequest{
		ClientIdentifier: TEST_CLIENT_IDENTIFIER,
		IdTokenHint:      "eyJhbGciOiJSUzI1NiJ9.test.signature",
		Nonce:            "test-nonce",
		RedirectUri:      "https://example.com/callback",
		ResponseType:     "code",
		Scope:            "profile email",
		State:            "test-state",
	}

	validationError := ValidateAuthorizationRequest(request, TEST_CLIENT_IDENTIFIER)

	if validationError != ErrorMissingScopeOpenid {
		test.Errorf("expected ErrorMissingScopeOpenid, got %v", validationError)
	}
}

func TestValidateAuthorizationRequestRejectsMissingIdTokenHint(test *testing.T) {
	request := AuthorizationRequest{
		ClientIdentifier: TEST_CLIENT_IDENTIFIER,
		IdTokenHint:      "",
		Nonce:            "test-nonce",
		RedirectUri:      "https://example.com/callback",
		ResponseType:     "code",
		Scope:            "openid",
		State:            "test-state",
	}

	validationError := ValidateAuthorizationRequest(request, TEST_CLIENT_IDENTIFIER)

	if validationError != ErrorIdTokenHintMissing {
		test.Errorf("expected ErrorIdTokenHintMissing, got %v", validationError)
	}
}

func TestDetermineAuthorizationErrorCodeReturnsUnauthorizedClientForClientError(test *testing.T) {
	errorCode := DetermineAuthorizationErrorCode(ErrorInvalidClientIdentifier)

	if errorCode != OIDC_ERROR_CODE_UNAUTHORIZED_CLIENT {
		test.Errorf("expected '%s', got '%s'", OIDC_ERROR_CODE_UNAUTHORIZED_CLIENT, errorCode)
	}
}

func TestDetermineAuthorizationErrorCodeReturnsInvalidRequestForOtherErrors(test *testing.T) {
	errorCode := DetermineAuthorizationErrorCode(ErrorInvalidResponseType)

	if errorCode != OIDC_ERROR_CODE_INVALID_REQUEST {
		test.Errorf("expected '%s', got '%s'", OIDC_ERROR_CODE_INVALID_REQUEST, errorCode)
	}
}
