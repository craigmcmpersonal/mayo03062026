package interaction

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"sync"
	"time"
)

const INTERACTION_EXPIRATION_MINUTES = 15
const INTERACTION_IDENTIFIER_BYTE_LENGTH = 16

var ErrorInteractionExpired = errors.New("interaction session has expired")
var ErrorInteractionNotFound = errors.New("interaction session not found")

type InteractionStore struct {
	interactions map[string]Interaction
	mutex        sync.Mutex
}

func NewInteractionStore() *InteractionStore {
	result := &InteractionStore{
		interactions: make(map[string]Interaction),
	}
	return result
}

func (store *InteractionStore) RetrieveByAuthorizationCode(authorizationCode string) (Interaction, error) {
	store.mutex.Lock()
	defer store.mutex.Unlock()

	for _, item := range store.interactions {
		if item.AuthorizationCode == authorizationCode {
			currentTime := time.Now()
			isExpired := currentTime.After(item.ExpiresAt)
			if isExpired {
				delete(store.interactions, item.Identifier)
				result := Interaction{}
				return result, ErrorInteractionExpired
			}
			result := item
			return result, nil
		}
	}

	result := Interaction{}
	return result, ErrorInteractionNotFound
}

func (store *InteractionStore) Retrieve(identifier string) (Interaction, error) {
	store.mutex.Lock()
	defer store.mutex.Unlock()

	entry, exists := store.interactions[identifier]
	if !exists {
		result := Interaction{}
		return result, ErrorInteractionNotFound
	}

	currentTime := time.Now()
	isExpired := currentTime.After(entry.ExpiresAt)
	if isExpired {
		delete(store.interactions, identifier)
		result := Interaction{}
		return result, ErrorInteractionExpired
	}

	result := entry
	return result, nil
}

func (store *InteractionStore) Store(interactionToStore Interaction) (string, error) {
	identifier, generateError := generateRandomHexString(INTERACTION_IDENTIFIER_BYTE_LENGTH)
	if generateError != nil {
		return "", generateError
	}

	expirationDuration := time.Duration(INTERACTION_EXPIRATION_MINUTES) * time.Minute
	expiresAt := time.Now().Add(expirationDuration)

	interactionToStore.Identifier = identifier
	interactionToStore.ExpiresAt = expiresAt
	interactionToStore.Status = INTERACTION_STATUS_PENDING

	store.mutex.Lock()
	defer store.mutex.Unlock()

	store.interactions[identifier] = interactionToStore

	return identifier, nil
}

func (store *InteractionStore) Update(updatedInteraction Interaction) error {
	store.mutex.Lock()
	defer store.mutex.Unlock()

	_, exists := store.interactions[updatedInteraction.Identifier]
	if !exists {
		result := ErrorInteractionNotFound
		return result
	}

	store.interactions[updatedInteraction.Identifier] = updatedInteraction

	return nil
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
