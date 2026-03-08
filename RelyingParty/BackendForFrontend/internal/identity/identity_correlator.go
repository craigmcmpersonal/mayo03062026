package identity

// Private constants in alphabetical order.

const claimNameLinkedSubject = "linked_subject"
const claimNamePrimarySubject = "primary_subject"
const correlationReasonEmptyPrimarySubject = "primary token has an empty subject"
const correlationReasonEmptySupplementalSubject = "supplemental token has an empty subject"
const correlationReasonLinkedSubjectMatch = "supplemental token linked_subject claim matches primary subject"
const correlationReasonNoLinkingClaim = "subjects do not match and no linking claim found in supplemental token"
const correlationReasonPrimarySubjectMatch = "supplemental token primary_subject claim matches primary subject"
const correlationReasonSubjectsMatch = "subjects match"

// IdentityCorrelationResult holds the outcome of correlating two token identities.
type IdentityCorrelationResult struct {
	Correlated bool
	Reason     string
}

// CorrelateIdentities verifies that the primary and supplemental tokens belong to the same user.
func CorrelateIdentities(primaryToken ValidatedToken, supplementalToken ValidatedToken) IdentityCorrelationResult {
	if primaryToken.Subject == "" {
		result := IdentityCorrelationResult{
			Correlated: false,
			Reason:     correlationReasonEmptyPrimarySubject,
		}
		return result
	}

	if supplementalToken.Subject == "" {
		result := IdentityCorrelationResult{
			Correlated: false,
			Reason:     correlationReasonEmptySupplementalSubject,
		}
		return result
	}

	if primaryToken.Subject == supplementalToken.Subject {
		result := IdentityCorrelationResult{
			Correlated: true,
			Reason:     correlationReasonSubjectsMatch,
		}
		return result
	}

	linkingClaimResult := checkLinkingClaims(primaryToken.Subject, supplementalToken.Claims)
	return linkingClaimResult
}

func checkLinkingClaims(primarySubject string, supplementalClaims map[string]interface{}) IdentityCorrelationResult {
	primarySubjectClaim := extractLinkingClaim(supplementalClaims, claimNamePrimarySubject)
	if primarySubjectClaim == primarySubject {
		result := IdentityCorrelationResult{
			Correlated: true,
			Reason:     correlationReasonPrimarySubjectMatch,
		}
		return result
	}

	linkedSubjectClaim := extractLinkingClaim(supplementalClaims, claimNameLinkedSubject)
	if linkedSubjectClaim == primarySubject {
		result := IdentityCorrelationResult{
			Correlated: true,
			Reason:     correlationReasonLinkedSubjectMatch,
		}
		return result
	}

	result := IdentityCorrelationResult{
		Correlated: false,
		Reason:     correlationReasonNoLinkingClaim,
	}
	return result
}

func extractLinkingClaim(claims map[string]interface{}, claimName string) string {
	claimValue, claimExists := claims[claimName]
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
