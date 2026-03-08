package oidc

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"time"

	"github.com/golang-jwt/jwt/v5"

	"github.com/mayo03062026/provider/backend/internal/cryptography"
)

const ACCESS_TOKEN_BYTE_LENGTH = 32
const IDENTITY_TOKEN_EXPIRATION_HOURS = 1
const REQUIRED_GRANT_TYPE = "authorization_code"
const TOKEN_EXPIRATION_SECONDS = 3600
const TOKEN_TYPE_BEARER = "Bearer"

var ErrorInvalidClientSecret = errors.New("client_secret does not match the configured client secret")
var ErrorInvalidGrantType = errors.New("grant_type must be 'authorization_code'")
var ErrorRedirectUriMismatch = errors.New("redirect_uri does not match the original authorization request")
var ErrorTokenClientIdentifierMismatch = errors.New("client_id does not match the configured client identifier")

type TokenRequest struct {
	ClientIdentifier string
	ClientSecret     string
	Code             string
	GrantType        string
	RedirectUri      string
}

type TokenResponse struct {
	AccessToken   string `json:"access_token"`
	ExpiresIn     int    `json:"expires_in"`
	IdentityToken string `json:"id_token"`
	TokenType     string `json:"token_type"`
}

func BuildIdentityToken(
	issuer string,
	clientIdentifier string,
	nonce string,
	subject string,
	supplementalClaims map[string]string,
	keyManager *cryptography.KeyManager,
) (string, error) {
	currentTime := time.Now()
	expirationDuration := time.Duration(IDENTITY_TOKEN_EXPIRATION_HOURS) * time.Hour
	expirationTime := currentTime.Add(expirationDuration)

	claims := jwt.MapClaims{
		"aud":   clientIdentifier,
		"exp":   jwt.NewNumericDate(expirationTime),
		"iat":   jwt.NewNumericDate(currentTime),
		"iss":   issuer,
		"nonce": nonce,
		"sub":   subject,
	}

	for claimName, claimValue := range supplementalClaims {
		claims[claimName] = claimValue
	}

	signingMethod := jwt.SigningMethodRS256
	token := jwt.NewWithClaims(signingMethod, claims)
	token.Header["kid"] = keyManager.KeyIdentifier

	result, signError := token.SignedString(keyManager.PrivateKey)
	if signError != nil {
		return "", signError
	}
	return result, nil
}

func BuildTokenResponse(identityToken string) (TokenResponse, error) {
	accessTokenBytes := make([]byte, ACCESS_TOKEN_BYTE_LENGTH)
	_, readError := rand.Read(accessTokenBytes)
	if readError != nil {
		result := TokenResponse{}
		return result, readError
	}

	accessToken := hex.EncodeToString(accessTokenBytes)

	result := TokenResponse{
		AccessToken:   accessToken,
		ExpiresIn:     TOKEN_EXPIRATION_SECONDS,
		IdentityToken: identityToken,
		TokenType:     TOKEN_TYPE_BEARER,
	}
	return result, nil
}

func ValidateTokenRequest(
	request TokenRequest,
	configuredClientIdentifier string,
	configuredClientSecret string,
	storedRedirectUri string,
) error {
	if request.GrantType != REQUIRED_GRANT_TYPE {
		return ErrorInvalidGrantType
	}

	if request.ClientIdentifier != configuredClientIdentifier {
		return ErrorTokenClientIdentifierMismatch
	}

	if request.ClientSecret != configuredClientSecret {
		return ErrorInvalidClientSecret
	}

	if request.RedirectUri != storedRedirectUri {
		return ErrorRedirectUriMismatch
	}

	return nil
}
