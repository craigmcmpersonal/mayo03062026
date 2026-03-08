package hint

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"

	"github.com/mayo03062026/provider/backend/internal/cryptography"
)

const TEST_HINT_AUDIENCE = "test-audience"
const TEST_HINT_ISSUER = "https://hint-issuer.example.com"
const TEST_HINT_SUBJECT = "user-abc-123"

func createTestJwksServer(test *testing.T, keyManager *cryptography.KeyManager) *httptest.Server {
	handler := http.HandlerFunc(func(responseWriter http.ResponseWriter, request *http.Request) {
		responseWriter.Header().Set("Content-Type", "application/json")
		responseWriter.Write(keyManager.JsonWebKeySetBytes)
	})
	result := httptest.NewServer(handler)
	test.Cleanup(func() {
		result.Close()
	})
	return result
}

func createTestHintToken(keyManager *cryptography.KeyManager, issuer string, audience string, subject string) (string, error) {
	currentTime := time.Now()
	expirationTime := currentTime.Add(time.Hour)

	claims := jwt.MapClaims{
		"aud":         audience,
		"email":       "jane@example.com",
		"exp":         expirationTime.Unix(),
		"family_name": "Doe",
		"given_name":  "Jane",
		"iat":         currentTime.Unix(),
		"iss":         issuer,
		"sub":         subject,
	}

	token := jwt.NewWithClaims(jwt.SigningMethodRS256, claims)
	token.Header["kid"] = keyManager.KeyIdentifier

	result, signError := token.SignedString(keyManager.PrivateKey)
	if signError != nil {
		return "", signError
	}
	return result, nil
}

func createTestValidator(test *testing.T, jwksUri string, expectedIssuer string, expectedAudience string) *HintValidator {
	parameters := HintValidationParameters{
		ExpectedAudience: expectedAudience,
		ExpectedIssuer:   expectedIssuer,
		JwksUri:          jwksUri,
	}

	validator, validatorError := NewHintValidator(parameters)
	if validatorError != nil {
		test.Fatalf("failed to create hint validator: %v", validatorError)
	}
	return validator
}

func TestValidateHintReturnsValidatedClaimsForValidHint(test *testing.T) {
	keyManager, _ := cryptography.NewKeyManager("")
	jwksServer := createTestJwksServer(test, keyManager)

	rawToken, tokenError := createTestHintToken(keyManager, TEST_HINT_ISSUER, TEST_HINT_AUDIENCE, TEST_HINT_SUBJECT)
	if tokenError != nil {
		test.Fatalf("failed to create test hint token: %v", tokenError)
	}

	validator := createTestValidator(test, jwksServer.URL, TEST_HINT_ISSUER, TEST_HINT_AUDIENCE)

	validatedHint, validateError := validator.ValidateHint(rawToken)

	if validateError != nil {
		test.Fatalf("unexpected validation error: %v", validateError)
	}
	if validatedHint.Subject != TEST_HINT_SUBJECT {
		test.Errorf("expected subject '%s', got '%s'", TEST_HINT_SUBJECT, validatedHint.Subject)
	}
	if validatedHint.GivenName != "Jane" {
		test.Errorf("expected given name 'Jane', got '%s'", validatedHint.GivenName)
	}
	if validatedHint.FamilyName != "Doe" {
		test.Errorf("expected family name 'Doe', got '%s'", validatedHint.FamilyName)
	}
	if validatedHint.Email != "jane@example.com" {
		test.Errorf("expected email 'jane@example.com', got '%s'", validatedHint.Email)
	}
}

func TestValidateHintReturnsErrorForEmptyToken(test *testing.T) {
	keyManager, _ := cryptography.NewKeyManager("")
	jwksServer := createTestJwksServer(test, keyManager)
	validator := createTestValidator(test, jwksServer.URL, TEST_HINT_ISSUER, TEST_HINT_AUDIENCE)

	_, validateError := validator.ValidateHint("")

	if validateError != ErrorHintMissing {
		test.Fatalf("expected ErrorHintMissing, got %v", validateError)
	}
}

func TestValidateHintReturnsErrorForWrongIssuer(test *testing.T) {
	keyManager, _ := cryptography.NewKeyManager("")
	jwksServer := createTestJwksServer(test, keyManager)

	rawToken, _ := createTestHintToken(keyManager, "https://wrong-issuer.example.com", TEST_HINT_AUDIENCE, TEST_HINT_SUBJECT)

	validator := createTestValidator(test, jwksServer.URL, TEST_HINT_ISSUER, TEST_HINT_AUDIENCE)

	_, validateError := validator.ValidateHint(rawToken)

	if validateError != ErrorHintIssuerMismatch {
		test.Fatalf("expected ErrorHintIssuerMismatch, got %v", validateError)
	}
}

func TestValidateHintReturnsErrorForInvalidSignature(test *testing.T) {
	keyManager, _ := cryptography.NewKeyManager("")
	jwksServer := createTestJwksServer(test, keyManager)

	differentKeyManager, _ := cryptography.NewKeyManager("")
	rawToken, _ := createTestHintToken(differentKeyManager, TEST_HINT_ISSUER, TEST_HINT_AUDIENCE, TEST_HINT_SUBJECT)

	validator := createTestValidator(test, jwksServer.URL, TEST_HINT_ISSUER, TEST_HINT_AUDIENCE)

	_, validateError := validator.ValidateHint(rawToken)

	if validateError == nil {
		test.Fatal("expected validation error for invalid signature, got nil")
	}
}

func TestValidateHintReturnsErrorForMalformedToken(test *testing.T) {
	keyManager, _ := cryptography.NewKeyManager("")
	jwksServer := createTestJwksServer(test, keyManager)
	validator := createTestValidator(test, jwksServer.URL, TEST_HINT_ISSUER, TEST_HINT_AUDIENCE)

	_, validateError := validator.ValidateHint("not-a-valid-jwt")

	if validateError == nil {
		test.Fatal("expected validation error for malformed token, got nil")
	}
}

func TestValidateHintAcceptsTokenWithoutAudienceCheckWhenAudienceIsEmpty(test *testing.T) {
	keyManager, _ := cryptography.NewKeyManager("")
	jwksServer := createTestJwksServer(test, keyManager)

	rawToken, _ := createTestHintToken(keyManager, TEST_HINT_ISSUER, "any-audience", TEST_HINT_SUBJECT)

	validator := createTestValidator(test, jwksServer.URL, TEST_HINT_ISSUER, "")

	validatedHint, validateError := validator.ValidateHint(rawToken)

	if validateError != nil {
		test.Fatalf("unexpected validation error: %v", validateError)
	}
	if validatedHint.Subject != TEST_HINT_SUBJECT {
		test.Errorf("expected subject '%s', got '%s'", TEST_HINT_SUBJECT, validatedHint.Subject)
	}
}

func TestValidateHintReturnsErrorForMissingSubject(test *testing.T) {
	keyManager, _ := cryptography.NewKeyManager("")
	jwksServer := createTestJwksServer(test, keyManager)

	currentTime := time.Now()
	claims := jwt.MapClaims{
		"aud": TEST_HINT_AUDIENCE,
		"exp": currentTime.Add(time.Hour).Unix(),
		"iat": currentTime.Unix(),
		"iss": TEST_HINT_ISSUER,
	}

	token := jwt.NewWithClaims(jwt.SigningMethodRS256, claims)
	token.Header["kid"] = keyManager.KeyIdentifier
	rawToken, _ := token.SignedString(keyManager.PrivateKey)

	validator := createTestValidator(test, jwksServer.URL, TEST_HINT_ISSUER, TEST_HINT_AUDIENCE)

	_, validateError := validator.ValidateHint(rawToken)

	if validateError != ErrorHintSubjectMissing {
		test.Fatalf("expected ErrorHintSubjectMissing, got %v", validateError)
	}
}

func TestValidateHintReturnsErrorForWrongAudience(test *testing.T) {
	keyManager, _ := cryptography.NewKeyManager("")
	jwksServer := createTestJwksServer(test, keyManager)

	rawToken, _ := createTestHintToken(keyManager, TEST_HINT_ISSUER, "wrong-audience", TEST_HINT_SUBJECT)

	validator := createTestValidator(test, jwksServer.URL, TEST_HINT_ISSUER, TEST_HINT_AUDIENCE)

	_, validateError := validator.ValidateHint(rawToken)

	if validateError != ErrorHintAudienceMismatch {
		test.Fatalf("expected ErrorHintAudienceMismatch, got %v", validateError)
	}
}

func TestValidateHintHandlesOptionalClaimsGracefully(test *testing.T) {
	keyManager, _ := cryptography.NewKeyManager("")
	jwksServer := createTestJwksServer(test, keyManager)

	currentTime := time.Now()
	claims := jwt.MapClaims{
		"aud": TEST_HINT_AUDIENCE,
		"exp": currentTime.Add(time.Hour).Unix(),
		"iat": currentTime.Unix(),
		"iss": TEST_HINT_ISSUER,
		"sub": TEST_HINT_SUBJECT,
	}

	token := jwt.NewWithClaims(jwt.SigningMethodRS256, claims)
	token.Header["kid"] = keyManager.KeyIdentifier
	rawToken, _ := token.SignedString(keyManager.PrivateKey)

	validator := createTestValidator(test, jwksServer.URL, TEST_HINT_ISSUER, TEST_HINT_AUDIENCE)

	validatedHint, validateError := validator.ValidateHint(rawToken)

	if validateError != nil {
		test.Fatalf("unexpected validation error: %v", validateError)
	}
	if validatedHint.Subject != TEST_HINT_SUBJECT {
		test.Errorf("expected subject '%s', got '%s'", TEST_HINT_SUBJECT, validatedHint.Subject)
	}
	if validatedHint.GivenName != "" {
		test.Errorf("expected empty given name, got '%s'", validatedHint.GivenName)
	}
	if validatedHint.FamilyName != "" {
		test.Errorf("expected empty family name, got '%s'", validatedHint.FamilyName)
	}
	if validatedHint.Email != "" {
		test.Errorf("expected empty email, got '%s'", validatedHint.Email)
	}
}

func TestValidateHintAcceptsExpiredToken(test *testing.T) {
	keyManager, _ := cryptography.NewKeyManager("")
	jwksServer := createTestJwksServer(test, keyManager)

	pastTime := time.Now().Add(-2 * time.Hour)
	claims := jwt.MapClaims{
		"aud":         TEST_HINT_AUDIENCE,
		"email":       "jane@example.com",
		"exp":         pastTime.Unix(),
		"family_name": "Doe",
		"given_name":  "Jane",
		"iat":         pastTime.Add(-time.Hour).Unix(),
		"iss":         TEST_HINT_ISSUER,
		"sub":         TEST_HINT_SUBJECT,
	}

	token := jwt.NewWithClaims(jwt.SigningMethodRS256, claims)
	token.Header["kid"] = keyManager.KeyIdentifier
	rawToken, _ := token.SignedString(keyManager.PrivateKey)

	validator := createTestValidator(test, jwksServer.URL, TEST_HINT_ISSUER, TEST_HINT_AUDIENCE)

	validatedHint, validateError := validator.ValidateHint(rawToken)

	if validateError != nil {
		test.Fatalf("expected no error for expired hint token, got %v", validateError)
	}
	if validatedHint.Subject != TEST_HINT_SUBJECT {
		test.Errorf("expected subject '%s', got '%s'", TEST_HINT_SUBJECT, validatedHint.Subject)
	}
}
