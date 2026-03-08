package session

import "time"

const SESSION_STATUS_COMPLETE = "complete"
const SESSION_STATUS_PROVISIONAL = "provisional"

type Session struct {
	CsrfState           string
	CreatedAt           time.Time
	ExpiresAt           time.Time
	Identifier          string
	PrimaryClaims       map[string]interface{}
	PrimaryIdToken      string
	PrimaryIssuer       string
	PrimarySubject      string
	Status              string
	SupplementalClaims  map[string]interface{}
	SupplementalIssuer  string
	SupplementalSubject string
}
