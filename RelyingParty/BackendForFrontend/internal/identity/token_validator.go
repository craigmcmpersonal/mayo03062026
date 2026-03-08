package identity

import (
	"errors"
	"fmt"

	"github.com/MicahParks/keyfunc/v3"
	"github.com/golang-jwt/jwt/v5"
)

// Private constants in alphabetical order.

const claimNameAudience = "aud"
const claimNameIssuer = "iss"
const claimNameSubject = "sub"
const errorMessageAudienceMismatch = "token audience does not contain the expected audience"
const errorMessageClaimExtractionFailed = "failed to extract claims from token"
const errorMessageIssuerMismatch = "token issuer does not match the expected issuer"
const errorMessageJwksInitializationFailed = "failed to initialize JWKS from URI: %w"
const errorMessageMissingSubject = "token does not contain a subject claim"
const errorMessageTokenParsingFailed = "failed to parse and validate token: %w"

// TokenValidationParameters holds the parameters needed to validate a JWT.
type TokenValidationParameters struct {
	Audience string
	Issuer   string
	JwksUri  string
}

// ValidatedToken holds the result of a successful token validation.
type ValidatedToken struct {
	Claims   map[string]interface{}
	Issuer   string
	RawToken string
	Subject  string
}

// TokenValidator validates JWTs using a JWKS endpoint.
type TokenValidator struct {
	jsonWebKeySetFunction jwt.Keyfunc
	parameters            TokenValidationParameters
}

// NewTokenValidator creates a new TokenValidator that fetches keys from the given JWKS URI.
func NewTokenValidator(parameters TokenValidationParameters) (*TokenValidator, error) {
	jsonWebKeySet, jsonWebKeySetError := keyfunc.NewDefault([]string{parameters.JwksUri})
	if jsonWebKeySetError != nil {
		result := fmt.Errorf(errorMessageJwksInitializationFailed, jsonWebKeySetError)
		return nil, result
	}
	result := &TokenValidator{
		jsonWebKeySetFunction: jsonWebKeySet.Keyfunc,
		parameters:            parameters,
	}
	return result, nil
}

// ValidateToken parses and validates a raw JWT string.
func (tokenValidator *TokenValidator) ValidateToken(rawToken string) (ValidatedToken, error) {
	parsedToken, parsingError := jwt.Parse(rawToken, tokenValidator.jsonWebKeySetFunction)
	if parsingError != nil {
		result := fmt.Errorf(errorMessageTokenParsingFailed, parsingError)
		return ValidatedToken{}, result
	}

	claimsMap, claimsExtractionOk := parsedToken.Claims.(jwt.MapClaims)
	if !claimsExtractionOk {
		return ValidatedToken{}, errors.New(errorMessageClaimExtractionFailed)
	}

	issuerValidationError := validateIssuer(claimsMap, tokenValidator.parameters.Issuer)
	if issuerValidationError != nil {
		return ValidatedToken{}, issuerValidationError
	}

	audienceValidationError := validateAudience(claimsMap, tokenValidator.parameters.Audience)
	if audienceValidationError != nil {
		return ValidatedToken{}, audienceValidationError
	}

	subject, subjectExtractionError := extractSubject(claimsMap)
	if subjectExtractionError != nil {
		return ValidatedToken{}, subjectExtractionError
	}

	issuer := extractStringClaim(claimsMap, claimNameIssuer)

	allClaims := map[string]interface{}(claimsMap)

	result := ValidatedToken{
		Claims:   allClaims,
		Issuer:   issuer,
		RawToken: rawToken,
		Subject:  subject,
	}
	return result, nil
}

func extractStringClaim(claimsMap jwt.MapClaims, claimName string) string {
	claimValue, claimExists := claimsMap[claimName]
	if !claimExists {
		return ""
	}
	claimString, claimIsString := claimValue.(string)
	if !claimIsString {
		return ""
	}
	result := claimString
	return result
}

func extractSubject(claimsMap jwt.MapClaims) (string, error) {
	subject := extractStringClaim(claimsMap, claimNameSubject)
	if subject == "" {
		return "", errors.New(errorMessageMissingSubject)
	}
	result := subject
	return result, nil
}

func validateAudience(claimsMap jwt.MapClaims, expectedAudience string) error {
	audienceValue, audienceExists := claimsMap[claimNameAudience]
	if !audienceExists {
		return errors.New(errorMessageAudienceMismatch)
	}

	audienceSlice, audienceIsSlice := audienceValue.([]interface{})
	if audienceIsSlice {
		for _, item := range audienceSlice {
			itemString, itemIsString := item.(string)
			if itemIsString && itemString == expectedAudience {
				return nil
			}
		}
		return errors.New(errorMessageAudienceMismatch)
	}

	audienceString, audienceIsString := audienceValue.(string)
	if audienceIsString && audienceString == expectedAudience {
		return nil
	}

	return errors.New(errorMessageAudienceMismatch)
}

func validateIssuer(claimsMap jwt.MapClaims, expectedIssuer string) error {
	issuer := extractStringClaim(claimsMap, claimNameIssuer)
	if issuer != expectedIssuer {
		return errors.New(errorMessageIssuerMismatch)
	}
	return nil
}
