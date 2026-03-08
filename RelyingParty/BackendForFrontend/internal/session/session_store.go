package session

import (
	"errors"
	"sync"
)

var ERROR_SESSION_ALREADY_EXISTS = errors.New("session with the specified identifier already exists")
var ERROR_SESSION_NOT_FOUND = errors.New("session with the specified identifier was not found")

type SessionStore interface {
	Create(session Session) error
	Delete(identifier string) error
	FindByIdentifier(identifier string) (Session, bool)
	Update(session Session) error
}

type InMemorySessionStore struct {
	mutex    sync.RWMutex
	sessions map[string]Session
}

func NewInMemorySessionStore() SessionStore {
	result := &InMemorySessionStore{
		sessions: make(map[string]Session),
	}
	return result
}

func (store *InMemorySessionStore) Create(session Session) error {
	store.mutex.Lock()
	defer store.mutex.Unlock()

	_, exists := store.sessions[session.Identifier]
	if exists {
		return ERROR_SESSION_ALREADY_EXISTS
	}

	store.sessions[session.Identifier] = session
	return nil
}

func (store *InMemorySessionStore) Delete(identifier string) error {
	store.mutex.Lock()
	defer store.mutex.Unlock()

	_, exists := store.sessions[identifier]
	if !exists {
		return ERROR_SESSION_NOT_FOUND
	}

	delete(store.sessions, identifier)
	return nil
}

func (store *InMemorySessionStore) FindByIdentifier(identifier string) (Session, bool) {
	store.mutex.RLock()
	defer store.mutex.RUnlock()

	foundSession, exists := store.sessions[identifier]
	return foundSession, exists
}

func (store *InMemorySessionStore) Update(session Session) error {
	store.mutex.Lock()
	defer store.mutex.Unlock()

	_, exists := store.sessions[session.Identifier]
	if !exists {
		return ERROR_SESSION_NOT_FOUND
	}

	store.sessions[session.Identifier] = session
	return nil
}
