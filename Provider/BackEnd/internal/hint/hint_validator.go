package hint

import (
	"context"
	"errors"
	"fmt"

	"github.com/MicahParks/keyfunc/v3"
	"github.com/golang-jwt/jwt/v5"
)

const CLAIM_AUDIENCE = "aud"
const CLAIM_EMAIL = "email"
const CLAIM_FAMILY_NAME = "family_name"
const CLAIM_GIVEN_NAME = "given_name"
const CLAIM_ISSUER = "iss"
const CLAIM_SUBJECT = "sub"

var ErrorHintAudienceMismatch = errors.New("id_token_hint audience does not match expected audience")
var ErrorHintIssuerMismatch = errors.New("id_token_hint issuer does not match expected issuer")
var ErrorHintMissing = errors.New("id_token_hint is required")
var ErrorHintSubjectMissing = errors.New("id_token_hint does not contain a subject claim")

type HintValidationParameters struct {
	ExpectedAudience string
	ExpectedIssuer   string
	JwksUri          string
}

type HintValidator struct {
	expectedAudience string
	expectedIssuer   string
	keyFunction      keyfunc.Keyfunc
}

type ValidatedHint struct {
	Email      string
	FamilyName string
	GivenName  string
	Subject    string
}

func NewHintValidator(parameters HintValidationParameters) (*HintValidator, error) {
	keyFunction, keyFunctionError := keyfunc.NewDefaultCtx(context.Background(), []string{parameters.JwksUri})
	if keyFunctionError != nil {
		return nil, fmt.Errorf("failed to initialize JWKS keyfunc from %s: %w", parameters.JwksUri, keyFunctionError)
	}

	result := &HintValidator{
		expectedAudience: parameters.ExpectedAudience,
		expectedIssuer:   parameters.ExpectedIssuer,
		keyFunction:      keyFunction,
	}
	return result, nil
}

func (validator *HintValidator) ValidateHint(rawToken string) (ValidatedHint, error) {
	if rawToken == "" {
		result := ValidatedHint{}
		return result, ErrorHintMissing
	}

	parser := jwt.NewParser(jwt.WithoutClaimsValidation())

	parsedToken, parseError := parser.Parse(rawToken, validator.keyFunction.KeyfuncCtx(context.Background()))
	if parseError != nil {
		result := ValidatedHint{}
		return result, fmt.Errorf("id_token_hint validation failed: %w", parseError)
	}

	claims, claimsValid := parsedToken.Claims.(jwt.MapClaims)
	if !claimsValid {
		result := ValidatedHint{}
		return result, errors.New("id_token_hint claims could not be extracted")
	}

	issuerError := validateIssuer(claims, validator.expectedIssuer)
	if issuerError != nil {
		result := ValidatedHint{}
		return result, issuerError
	}

	audienceError := validateAudience(claims, validator.expectedAudience)
	if audienceError != nil {
		result := ValidatedHint{}
		return result, audienceError
	}

	result, extractionError := extractHintClaims(claims)
	if extractionError != nil {
		return ValidatedHint{}, extractionError
	}
	return result, nil
}

func extractHintClaims(claims jwt.MapClaims) (ValidatedHint, error) {
	subject, subjectExists := claims[CLAIM_SUBJECT].(string)
	if !subjectExists || subject == "" {
		result := ValidatedHint{}
		return result, ErrorHintSubjectMissing
	}

	givenName, _ := claims[CLAIM_GIVEN_NAME].(string)
	familyName, _ := claims[CLAIM_FAMILY_NAME].(string)
	email, _ := claims[CLAIM_EMAIL].(string)

	result := ValidatedHint{
		Email:      email,
		FamilyName: familyName,
		GivenName:  givenName,
		Subject:    subject,
	}
	return result, nil
}

func validateAudience(claims jwt.MapClaims, expectedAudience string) error {
	if expectedAudience == "" {
		return nil
	}

	audienceValue, audienceExists := claims[CLAIM_AUDIENCE]
	if !audienceExists {
		result := ErrorHintAudienceMismatch
		return result
	}

	audienceString, isString := audienceValue.(string)
	if isString {
		if audienceString != expectedAudience {
			result := ErrorHintAudienceMismatch
			return result
		}
		return nil
	}

	audienceSlice, isSlice := audienceValue.([]interface{})
	if isSlice {
		for _, item := range audienceSlice {
			itemString, itemIsString := item.(string)
			if itemIsString && itemString == expectedAudience {
				return nil
			}
		}
		result := ErrorHintAudienceMismatch
		return result
	}

	result := ErrorHintAudienceMismatch
	return result
}

func validateIssuer(claims jwt.MapClaims, expectedIssuer string) error {
	issuer, issuerExists := claims[CLAIM_ISSUER].(string)
	if !issuerExists || issuer != expectedIssuer {
		result := ErrorHintIssuerMismatch
		return result
	}
	return nil
}
