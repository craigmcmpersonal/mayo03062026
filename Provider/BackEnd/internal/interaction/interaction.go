package interaction

import (
	"time"
)

const INTERACTION_STATUS_COMPLETE = "complete"
const INTERACTION_STATUS_PENDING = "pending"

type Interaction struct {
	AuthorizationCode  string
	ClientIdentifier   string
	ExpiresAt          time.Time
	HintEmail          string
	HintFamilyName     string
	HintGivenName      string
	HintSubject        string
	Identifier         string
	Nonce              string
	RedirectUri        string
	Scope              string
	State              string
	Status             string
	SupplementalClaims map[string]string
}
