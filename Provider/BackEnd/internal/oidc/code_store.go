package oidc

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"sync"
	"time"
)

const AUTHORIZATION_CODE_BYTE_LENGTH = 32
const AUTHORIZATION_CODE_EXPIRATION_MINUTES = 5

var ErrorAuthorizationCodeAlreadyUsed = errors.New("authorization code has already been used")
var ErrorAuthorizationCodeExpired = errors.New("authorization code has expired")
var ErrorAuthorizationCodeNotFound = errors.New("authorization code not found")

type AuthorizationCode struct {
	ClientIdentifier      string
	ExpiresAt             time.Time
	InteractionIdentifier string
	Nonce                 string
	RedirectUri           string
	Used                  bool
}

type AuthorizationCodeStore struct {
	codes map[string]*AuthorizationCode
	mutex sync.Mutex
}

func (store *AuthorizationCodeStore) Exchange(codeValue string) (AuthorizationCode, error) {
	store.mutex.Lock()
	defer store.mutex.Unlock()

	entry, exists := store.codes[codeValue]
	if !exists {
		result := AuthorizationCode{}
		return result, ErrorAuthorizationCodeNotFound
	}

	if entry.Used {
		result := AuthorizationCode{}
		return result, ErrorAuthorizationCodeAlreadyUsed
	}

	currentTime := time.Now()
	isExpired := currentTime.After(entry.ExpiresAt)
	if isExpired {
		result := AuthorizationCode{}
		return result, ErrorAuthorizationCodeExpired
	}

	entry.Used = true

	result := *entry
	return result, nil
}

func NewAuthorizationCodeStore() *AuthorizationCodeStore {
	result := &AuthorizationCodeStore{
		codes: make(map[string]*AuthorizationCode),
	}
	return result
}

func (store *AuthorizationCodeStore) Store(
	clientIdentifier string,
	redirectUri string,
	nonce string,
	interactionIdentifier string,
) (string, error) {
	codeValue, generateError := generateRandomHexString(AUTHORIZATION_CODE_BYTE_LENGTH)
	if generateError != nil {
		return "", generateError
	}

	expirationDuration := time.Duration(AUTHORIZATION_CODE_EXPIRATION_MINUTES) * time.Minute
	expiresAt := time.Now().Add(expirationDuration)

	entry := &AuthorizationCode{
		ClientIdentifier:      clientIdentifier,
		ExpiresAt:             expiresAt,
		InteractionIdentifier: interactionIdentifier,
		Nonce:                 nonce,
		RedirectUri:           redirectUri,
		Used:                  false,
	}

	store.mutex.Lock()
	defer store.mutex.Unlock()

	store.codes[codeValue] = entry

	return codeValue, nil
}

func generateRandomHexString(byteLength int) (string, error) {
	randomBytes := make([]byte, byteLength)
	_, readError := rand.Read(randomBytes)
	if readError != nil {
		return "", readError
	}
	result := hex.EncodeToString(randomBytes)
	return result, nil
}
