package oidc

import (
	"testing"

	"github.com/golang-jwt/jwt/v5"

	"github.com/mayo03062026/provider/backend/internal/cryptography"
)

const TEST_NONCE = "test-nonce"
const TEST_SUBJECT = "subject-abc-123"

func createTestKeyManager(test *testing.T) *cryptography.KeyManager {
	result, keyManagerError := cryptography.NewKeyManager("")
	if keyManagerError != nil {
		test.Fatalf("failed to create key manager: %v", keyManagerError)
	}
	return result
}

func TestBuildIdentityTokenContainsStandardClaims(test *testing.T) {
	keyManager := createTestKeyManager(test)

	supplementalClaims := map[string]string{
		"given_name":         "Jane",
		"middle_name":        "Marie",
		"family_name":        "Doe",
		"suffix":             "Jr.",
		"email":              "jane@example.com",
		"phone_country_code": "+1",
		"phone_number":       "5551234567",
		"phone_type":         "mobile",
	}

	identityToken, buildError := BuildIdentityToken(
		TEST_ISSUER,
		TEST_CLIENT_IDENTIFIER,
		TEST_NONCE,
		TEST_SUBJECT,
		supplementalClaims,
		keyManager,
	)
	if buildError != nil {
		test.Fatalf("failed to build identity token: %v", buildError)
	}

	parsedToken, parseError := jwt.Parse(identityToken, func(token *jwt.Token) (interface{}, error) {
		result := &keyManager.PrivateKey.PublicKey
		return result, nil
	})
	if parseError != nil {
		test.Fatalf("failed to parse identity token: %v", parseError)
	}

	claims, claimsValid := parsedToken.Claims.(jwt.MapClaims)
	if !claimsValid {
		test.Fatal("failed to extract claims from identity token")
	}

	issuerClaim, issuerError := claims.GetIssuer()
	if issuerError != nil {
		test.Fatalf("failed to get issuer: %v", issuerError)
	}
	if issuerClaim != TEST_ISSUER {
		test.Errorf("expected issuer '%s', got '%s'", TEST_ISSUER, issuerClaim)
	}

	subjectClaim, subjectError := claims.GetSubject()
	if subjectError != nil {
		test.Fatalf("failed to get subject: %v", subjectError)
	}
	if subjectClaim != TEST_SUBJECT {
		test.Errorf("expected subject '%s', got '%s'", TEST_SUBJECT, subjectClaim)
	}

	audienceClaim, audienceError := claims.GetAudience()
	if audienceError != nil {
		test.Fatalf("failed to get audience: %v", audienceError)
	}
	if len(audienceClaim) != 1 || audienceClaim[0] != TEST_CLIENT_IDENTIFIER {
		test.Errorf("expected audience '%s', got '%v'", TEST_CLIENT_IDENTIFIER, audienceClaim)
	}

	nonceClaim := claims["nonce"]
	if nonceClaim != TEST_NONCE {
		test.Errorf("expected nonce '%s', got '%v'", TEST_NONCE, nonceClaim)
	}
}

func TestBuildIdentityTokenContainsSupplementalClaims(test *testing.T) {
	keyManager := createTestKeyManager(test)

	supplementalClaims := map[string]string{
		"given_name":         "Jane",
		"middle_name":        "Marie",
		"family_name":        "Doe",
		"suffix":             "Jr.",
		"email":              "jane@example.com",
		"phone_country_code": "+1",
		"phone_number":       "5551234567",
		"phone_type":         "mobile",
	}

	identityToken, buildError := BuildIdentityToken(
		TEST_ISSUER,
		TEST_CLIENT_IDENTIFIER,
		TEST_NONCE,
		TEST_SUBJECT,
		supplementalClaims,
		keyManager,
	)
	if buildError != nil {
		test.Fatalf("failed to build identity token: %v", buildError)
	}

	parsedToken, parseError := jwt.Parse(identityToken, func(token *jwt.Token) (interface{}, error) {
		result := &keyManager.PrivateKey.PublicKey
		return result, nil
	})
	if parseError != nil {
		test.Fatalf("failed to parse identity token: %v", parseError)
	}

	claims, claimsValid := parsedToken.Claims.(jwt.MapClaims)
	if !claimsValid {
		test.Fatal("failed to extract claims from identity token")
	}

	for claimName, expectedValue := range supplementalClaims {
		actualValue, exists := claims[claimName]
		if !exists {
			test.Errorf("missing supplemental claim '%s'", claimName)
			continue
		}
		if actualValue != expectedValue {
			test.Errorf("expected claim '%s' to be '%s', got '%v'", claimName, expectedValue, actualValue)
		}
	}
}

func TestBuildIdentityTokenUsesCorrectKeyIdentifier(test *testing.T) {
	keyManager := createTestKeyManager(test)

	supplementalClaims := map[string]string{
		"given_name": "Jane",
	}

	identityToken, buildError := BuildIdentityToken(
		TEST_ISSUER,
		TEST_CLIENT_IDENTIFIER,
		TEST_NONCE,
		TEST_SUBJECT,
		supplementalClaims,
		keyManager,
	)
	if buildError != nil {
		test.Fatalf("failed to build identity token: %v", buildError)
	}

	parsedToken, parseError := jwt.Parse(identityToken, func(token *jwt.Token) (interface{}, error) {
		result := &keyManager.PrivateKey.PublicKey
		return result, nil
	})
	if parseError != nil {
		test.Fatalf("failed to parse identity token: %v", parseError)
	}

	keyIdentifier := parsedToken.Header["kid"]
	if keyIdentifier != keyManager.KeyIdentifier {
		test.Errorf("expected kid '%s', got '%v'", keyManager.KeyIdentifier, keyIdentifier)
	}
}

func TestBuildTokenResponseContainsAllFields(test *testing.T) {
	tokenResponse, buildError := BuildTokenResponse("test-identity-token")
	if buildError != nil {
		test.Fatalf("failed to build token response: %v", buildError)
	}

	if tokenResponse.AccessToken == "" {
		test.Error("expected non-empty access token")
	}

	if tokenResponse.ExpiresIn != TOKEN_EXPIRATION_SECONDS {
		test.Errorf("expected expires_in %d, got %d", TOKEN_EXPIRATION_SECONDS, tokenResponse.ExpiresIn)
	}

	if tokenResponse.IdentityToken != "test-identity-token" {
		test.Errorf("expected identity token 'test-identity-token', got '%s'", tokenResponse.IdentityToken)
	}

	if tokenResponse.TokenType != TOKEN_TYPE_BEARER {
		test.Errorf("expected token type '%s', got '%s'", TOKEN_TYPE_BEARER, tokenResponse.TokenType)
	}
}

func TestValidateTokenRequestAcceptsValidRequest(test *testing.T) {
	request := TokenRequest{
		ClientIdentifier: "client-id",
		ClientSecret:     "client-secret",
		Code:             "authorization-code",
		GrantType:        "authorization_code",
		RedirectUri:      "https://example.com/callback",
	}

	validationError := ValidateTokenRequest(request, "client-id", "client-secret", "https://example.com/callback")
	if validationError != nil {
		test.Errorf("expected no error, got %v", validationError)
	}
}

func TestValidateTokenRequestRejectsInvalidGrantType(test *testing.T) {
	request := TokenRequest{
		ClientIdentifier: "client-id",
		ClientSecret:     "client-secret",
		Code:             "authorization-code",
		GrantType:        "implicit",
		RedirectUri:      "https://example.com/callback",
	}

	validationError := ValidateTokenRequest(request, "client-id", "client-secret", "https://example.com/callback")
	if validationError != ErrorInvalidGrantType {
		test.Errorf("expected ErrorInvalidGrantType, got %v", validationError)
	}
}

func TestValidateTokenRequestRejectsInvalidClientIdentifier(test *testing.T) {
	request := TokenRequest{
		ClientIdentifier: "wrong-client",
		ClientSecret:     "client-secret",
		Code:             "authorization-code",
		GrantType:        "authorization_code",
		RedirectUri:      "https://example.com/callback",
	}

	validationError := ValidateTokenRequest(request, "client-id", "client-secret", "https://example.com/callback")
	if validationError != ErrorTokenClientIdentifierMismatch {
		test.Errorf("expected ErrorTokenClientIdentifierMismatch, got %v", validationError)
	}
}

func TestValidateTokenRequestRejectsInvalidClientSecret(test *testing.T) {
	request := TokenRequest{
		ClientIdentifier: "client-id",
		ClientSecret:     "wrong-secret",
		Code:             "authorization-code",
		GrantType:        "authorization_code",
		RedirectUri:      "https://example.com/callback",
	}

	validationError := ValidateTokenRequest(request, "client-id", "client-secret", "https://example.com/callback")
	if validationError != ErrorInvalidClientSecret {
		test.Errorf("expected ErrorInvalidClientSecret, got %v", validationError)
	}
}

func TestValidateTokenRequestRejectsMismatchedRedirectUri(test *testing.T) {
	request := TokenRequest{
		ClientIdentifier: "client-id",
		ClientSecret:     "client-secret",
		Code:             "authorization-code",
		GrantType:        "authorization_code",
		RedirectUri:      "https://evil.com/callback",
	}

	validationError := ValidateTokenRequest(request, "client-id", "client-secret", "https://example.com/callback")
	if validationError != ErrorRedirectUriMismatch {
		test.Errorf("expected ErrorRedirectUriMismatch, got %v", validationError)
	}
}
