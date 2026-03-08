package identity

import "testing"

func TestCorrelateIdentities_MatchingSubjects_ReturnsCorrelated(testing *testing.T) {
	primaryToken := ValidatedToken{
		Subject: "user-123",
		Issuer:  "https://primary.example.com",
		Claims:  map[string]interface{}{"sub": "user-123"},
	}
	supplementalToken := ValidatedToken{
		Subject: "user-123",
		Issuer:  "https://supplemental.example.com",
		Claims:  map[string]interface{}{"sub": "user-123"},
	}

	result := CorrelateIdentities(primaryToken, supplementalToken)

	if !result.Correlated {
		testing.Fatalf("expected correlation to succeed, got reason: %s", result.Reason)
	}
	if result.Reason != correlationReasonSubjectsMatch {
		testing.Fatalf("expected reason %q, got %q", correlationReasonSubjectsMatch, result.Reason)
	}
}

func TestCorrelateIdentities_DifferentSubjectsWithPrimarySubjectClaim_ReturnsCorrelated(testing *testing.T) {
	primaryToken := ValidatedToken{
		Subject: "user-123",
		Issuer:  "https://primary.example.com",
		Claims:  map[string]interface{}{"sub": "user-123"},
	}
	supplementalToken := ValidatedToken{
		Subject: "supplemental-456",
		Issuer:  "https://supplemental.example.com",
		Claims: map[string]interface{}{
			"sub":             "supplemental-456",
			"primary_subject": "user-123",
		},
	}

	result := CorrelateIdentities(primaryToken, supplementalToken)

	if !result.Correlated {
		testing.Fatalf("expected correlation to succeed, got reason: %s", result.Reason)
	}
	if result.Reason != correlationReasonPrimarySubjectMatch {
		testing.Fatalf("expected reason %q, got %q", correlationReasonPrimarySubjectMatch, result.Reason)
	}
}

func TestCorrelateIdentities_DifferentSubjectsWithLinkedSubjectClaim_ReturnsCorrelated(testing *testing.T) {
	primaryToken := ValidatedToken{
		Subject: "user-123",
		Issuer:  "https://primary.example.com",
		Claims:  map[string]interface{}{"sub": "user-123"},
	}
	supplementalToken := ValidatedToken{
		Subject: "supplemental-456",
		Issuer:  "https://supplemental.example.com",
		Claims: map[string]interface{}{
			"sub":            "supplemental-456",
			"linked_subject": "user-123",
		},
	}

	result := CorrelateIdentities(primaryToken, supplementalToken)

	if !result.Correlated {
		testing.Fatalf("expected correlation to succeed, got reason: %s", result.Reason)
	}
	if result.Reason != correlationReasonLinkedSubjectMatch {
		testing.Fatalf("expected reason %q, got %q", correlationReasonLinkedSubjectMatch, result.Reason)
	}
}

func TestCorrelateIdentities_DifferentSubjectsWithNoLinkingClaim_ReturnsNotCorrelated(testing *testing.T) {
	primaryToken := ValidatedToken{
		Subject: "user-123",
		Issuer:  "https://primary.example.com",
		Claims:  map[string]interface{}{"sub": "user-123"},
	}
	supplementalToken := ValidatedToken{
		Subject: "supplemental-456",
		Issuer:  "https://supplemental.example.com",
		Claims:  map[string]interface{}{"sub": "supplemental-456"},
	}

	result := CorrelateIdentities(primaryToken, supplementalToken)

	if result.Correlated {
		testing.Fatal("expected correlation to fail, but it succeeded")
	}
	if result.Reason != correlationReasonNoLinkingClaim {
		testing.Fatalf("expected reason %q, got %q", correlationReasonNoLinkingClaim, result.Reason)
	}
}

func TestCorrelateIdentities_EmptyPrimarySubject_ReturnsNotCorrelated(testing *testing.T) {
	primaryToken := ValidatedToken{
		Subject: "",
		Issuer:  "https://primary.example.com",
		Claims:  map[string]interface{}{},
	}
	supplementalToken := ValidatedToken{
		Subject: "supplemental-456",
		Issuer:  "https://supplemental.example.com",
		Claims:  map[string]interface{}{"sub": "supplemental-456"},
	}

	result := CorrelateIdentities(primaryToken, supplementalToken)

	if result.Correlated {
		testing.Fatal("expected correlation to fail, but it succeeded")
	}
	if result.Reason != correlationReasonEmptyPrimarySubject {
		testing.Fatalf("expected reason %q, got %q", correlationReasonEmptyPrimarySubject, result.Reason)
	}
}

func TestCorrelateIdentities_EmptySupplementalSubject_ReturnsNotCorrelated(testing *testing.T) {
	primaryToken := ValidatedToken{
		Subject: "user-123",
		Issuer:  "https://primary.example.com",
		Claims:  map[string]interface{}{"sub": "user-123"},
	}
	supplementalToken := ValidatedToken{
		Subject: "",
		Issuer:  "https://supplemental.example.com",
		Claims:  map[string]interface{}{},
	}

	result := CorrelateIdentities(primaryToken, supplementalToken)

	if result.Correlated {
		testing.Fatal("expected correlation to fail, but it succeeded")
	}
	if result.Reason != correlationReasonEmptySupplementalSubject {
		testing.Fatalf("expected reason %q, got %q", correlationReasonEmptySupplementalSubject, result.Reason)
	}
}
