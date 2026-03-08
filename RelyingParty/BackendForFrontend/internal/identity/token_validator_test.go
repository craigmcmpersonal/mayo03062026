package identity

import (
	"crypto/rand"
	"crypto/rsa"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"math/big"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

const testAudience = "test-audience"
const testIssuer = "https://test-issuer.example.com"
const testSubject = "user-12345"

func buildSignedToken(signingKey *rsa.PrivateKey, claims jwt.MapClaims) string {
	token := jwt.NewWithClaims(jwt.SigningMethodRS256, claims)
	token.Header["kid"] = "test-key-id"
	signedToken, signingError := token.SignedString(signingKey)
	if signingError != nil {
		panic(fmt.Sprintf("failed to sign test token: %v", signingError))
	}
	result := signedToken
	return result
}

func buildValidClaims() jwt.MapClaims {
	now := time.Now()
	result := jwt.MapClaims{
		"aud": testAudience,
		"exp": jwt.NewNumericDate(now.Add(time.Hour)),
		"iat": jwt.NewNumericDate(now),
		"iss": testIssuer,
		"sub": testSubject,
	}
	return result
}

func createTestJwksServer(publicKey *rsa.PublicKey) *httptest.Server {
	modulusBytes := publicKey.N.Bytes()
	exponentBytes := big.NewInt(int64(publicKey.E)).Bytes()

	jwksResponse := map[string]interface{}{
		"keys": []map[string]interface{}{
			{
				"kty": "RSA",
				"kid": "test-key-id",
				"use": "sig",
				"alg": "RS256",
				"n":   base64.RawURLEncoding.EncodeToString(modulusBytes),
				"e":   base64.RawURLEncoding.EncodeToString(exponentBytes),
			},
		},
	}

	result := httptest.NewServer(http.HandlerFunc(func(responseWriter http.ResponseWriter, request *http.Request) {
		responseWriter.Header().Set("Content-Type", "application/json")
		responseBytes, marshalError := json.Marshal(jwksResponse)
		if marshalError != nil {
			responseWriter.WriteHeader(http.StatusInternalServerError)
			return
		}
		responseWriter.Write(responseBytes)
	}))
	return result
}

func generateTestSigningKey() *rsa.PrivateKey {
	result, generationError := rsa.GenerateKey(rand.Reader, 2048)
	if generationError != nil {
		panic(fmt.Sprintf("failed to generate test RSA key: %v", generationError))
	}
	return result
}

func TestValidateToken_ExpiredToken_ReturnsError(testing *testing.T) {
	signingKey := generateTestSigningKey()
	jwksServer := createTestJwksServer(&signingKey.PublicKey)
	defer jwksServer.Close()

	parameters := TokenValidationParameters{
		Audience: testAudience,
		Issuer:   testIssuer,
		JwksUri:  jwksServer.URL,
	}
	tokenValidator, creationError := NewTokenValidator(parameters)
	if creationError != nil {
		testing.Fatalf("unexpected error creating validator: %v", creationError)
	}

	claims := buildValidClaims()
	pastTime := time.Now().Add(-2 * time.Hour)
	claims["exp"] = jwt.NewNumericDate(pastTime)
	rawToken := buildSignedToken(signingKey, claims)

	_, validationError := tokenValidator.ValidateToken(rawToken)

	if validationError == nil {
		testing.Fatal("expected error for expired token, got nil")
	}
}

func TestValidateToken_InvalidSignature_ReturnsError(testing *testing.T) {
	signingKey := generateTestSigningKey()
	differentKey := generateTestSigningKey()
	jwksServer := createTestJwksServer(&signingKey.PublicKey)
	defer jwksServer.Close()

	parameters := TokenValidationParameters{
		Audience: testAudience,
		Issuer:   testIssuer,
		JwksUri:  jwksServer.URL,
	}
	tokenValidator, creationError := NewTokenValidator(parameters)
	if creationError != nil {
		testing.Fatalf("unexpected error creating validator: %v", creationError)
	}

	claims := buildValidClaims()
	rawToken := buildSignedToken(differentKey, claims)

	_, validationError := tokenValidator.ValidateToken(rawToken)

	if validationError == nil {
		testing.Fatal("expected error for invalid signature, got nil")
	}
}

func TestValidateToken_MalformedToken_ReturnsError(testing *testing.T) {
	signingKey := generateTestSigningKey()
	jwksServer := createTestJwksServer(&signingKey.PublicKey)
	defer jwksServer.Close()

	parameters := TokenValidationParameters{
		Audience: testAudience,
		Issuer:   testIssuer,
		JwksUri:  jwksServer.URL,
	}
	tokenValidator, creationError := NewTokenValidator(parameters)
	if creationError != nil {
		testing.Fatalf("unexpected error creating validator: %v", creationError)
	}

	_, validationError := tokenValidator.ValidateToken("this-is-not-a-jwt")

	if validationError == nil {
		testing.Fatal("expected error for malformed token, got nil")
	}
}

func TestValidateToken_ValidToken_ReturnsValidatedToken(testing *testing.T) {
	signingKey := generateTestSigningKey()
	jwksServer := createTestJwksServer(&signingKey.PublicKey)
	defer jwksServer.Close()

	parameters := TokenValidationParameters{
		Audience: testAudience,
		Issuer:   testIssuer,
		JwksUri:  jwksServer.URL,
	}
	tokenValidator, creationError := NewTokenValidator(parameters)
	if creationError != nil {
		testing.Fatalf("unexpected error creating validator: %v", creationError)
	}

	claims := buildValidClaims()
	rawToken := buildSignedToken(signingKey, claims)

	validatedToken, validationError := tokenValidator.ValidateToken(rawToken)

	if validationError != nil {
		testing.Fatalf("unexpected validation error: %v", validationError)
	}
	if validatedToken.Subject != testSubject {
		testing.Errorf("expected subject %q, got %q", testSubject, validatedToken.Subject)
	}
	if validatedToken.Issuer != testIssuer {
		testing.Errorf("expected issuer %q, got %q", testIssuer, validatedToken.Issuer)
	}
	if validatedToken.RawToken != rawToken {
		testing.Error("expected raw token to match the input token")
	}
	if validatedToken.Claims == nil {
		testing.Error("expected claims to be non-nil")
	}
}

func TestValidateToken_WrongAudience_ReturnsError(testing *testing.T) {
	signingKey := generateTestSigningKey()
	jwksServer := createTestJwksServer(&signingKey.PublicKey)
	defer jwksServer.Close()

	parameters := TokenValidationParameters{
		Audience: testAudience,
		Issuer:   testIssuer,
		JwksUri:  jwksServer.URL,
	}
	tokenValidator, creationError := NewTokenValidator(parameters)
	if creationError != nil {
		testing.Fatalf("unexpected error creating validator: %v", creationError)
	}

	claims := buildValidClaims()
	claims["aud"] = "wrong-audience"
	rawToken := buildSignedToken(signingKey, claims)

	_, validationError := tokenValidator.ValidateToken(rawToken)

	if validationError == nil {
		testing.Fatal("expected error for wrong audience, got nil")
	}
}

func TestValidateToken_WrongIssuer_ReturnsError(testing *testing.T) {
	signingKey := generateTestSigningKey()
	jwksServer := createTestJwksServer(&signingKey.PublicKey)
	defer jwksServer.Close()

	parameters := TokenValidationParameters{
		Audience: testAudience,
		Issuer:   testIssuer,
		JwksUri:  jwksServer.URL,
	}
	tokenValidator, creationError := NewTokenValidator(parameters)
	if creationError != nil {
		testing.Fatalf("unexpected error creating validator: %v", creationError)
	}

	claims := buildValidClaims()
	claims["iss"] = "https://wrong-issuer.example.com"
	rawToken := buildSignedToken(signingKey, claims)

	_, validationError := tokenValidator.ValidateToken(rawToken)

	if validationError == nil {
		testing.Fatal("expected error for wrong issuer, got nil")
	}
}
