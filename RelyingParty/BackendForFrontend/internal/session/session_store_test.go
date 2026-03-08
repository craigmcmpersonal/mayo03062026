package session

import (
	"fmt"
	"sync"
	"testing"
	"time"
)

func createTestSession(identifier string) Session {
	result := Session{
		CsrfState:      "test-csrf-state",
		CreatedAt:       time.Now(),
		ExpiresAt:       time.Now().Add(time.Hour),
		Identifier:      identifier,
		PrimaryClaims:   map[string]interface{}{"email": "user@example.com"},
		PrimaryIdToken:  "test-id-token",
		PrimaryIssuer:   "https://issuer.example.com",
		PrimarySubject:  "user-123",
		Status:          SESSION_STATUS_PROVISIONAL,
	}
	return result
}

func TestCreateAndFindByIdentifier(test *testing.T) {
	store := NewInMemorySessionStore()
	testSession := createTestSession("session-1")

	createError := store.Create(testSession)
	if createError != nil {
		test.Fatalf("expected no error from Create, got %v", createError)
	}

	foundSession, found := store.FindByIdentifier("session-1")
	if !found {
		test.Fatal("expected session to be found")
	}

	if foundSession.Identifier != "session-1" {
		test.Errorf("expected identifier 'session-1', got '%s'", foundSession.Identifier)
	}

	if foundSession.PrimarySubject != "user-123" {
		test.Errorf("expected primary subject 'user-123', got '%s'", foundSession.PrimarySubject)
	}

	if foundSession.Status != SESSION_STATUS_PROVISIONAL {
		test.Errorf("expected status '%s', got '%s'", SESSION_STATUS_PROVISIONAL, foundSession.Status)
	}
}

func TestCreateDuplicateReturnsError(test *testing.T) {
	store := NewInMemorySessionStore()
	testSession := createTestSession("session-1")

	firstCreateError := store.Create(testSession)
	if firstCreateError != nil {
		test.Fatalf("expected no error from first Create, got %v", firstCreateError)
	}

	secondCreateError := store.Create(testSession)
	if secondCreateError == nil {
		test.Fatal("expected error from duplicate Create")
	}

	if secondCreateError != ERROR_SESSION_ALREADY_EXISTS {
		test.Errorf("expected ERROR_SESSION_ALREADY_EXISTS, got %v", secondCreateError)
	}
}

func TestUpdateExistingSession(test *testing.T) {
	store := NewInMemorySessionStore()
	testSession := createTestSession("session-1")

	createError := store.Create(testSession)
	if createError != nil {
		test.Fatalf("expected no error from Create, got %v", createError)
	}

	testSession.Status = SESSION_STATUS_COMPLETE
	testSession.SupplementalSubject = "supplemental-user-123"
	testSession.SupplementalIssuer = "https://supplemental.example.com"
	testSession.SupplementalClaims = map[string]interface{}{"role": "admin"}

	updateError := store.Update(testSession)
	if updateError != nil {
		test.Fatalf("expected no error from Update, got %v", updateError)
	}

	foundSession, found := store.FindByIdentifier("session-1")
	if !found {
		test.Fatal("expected session to be found after update")
	}

	if foundSession.Status != SESSION_STATUS_COMPLETE {
		test.Errorf("expected status '%s', got '%s'", SESSION_STATUS_COMPLETE, foundSession.Status)
	}

	if foundSession.SupplementalSubject != "supplemental-user-123" {
		test.Errorf("expected supplemental subject 'supplemental-user-123', got '%s'", foundSession.SupplementalSubject)
	}
}

func TestUpdateNonexistentSessionReturnsError(test *testing.T) {
	store := NewInMemorySessionStore()
	testSession := createTestSession("nonexistent-session")

	updateError := store.Update(testSession)
	if updateError == nil {
		test.Fatal("expected error from Update on nonexistent session")
	}

	if updateError != ERROR_SESSION_NOT_FOUND {
		test.Errorf("expected ERROR_SESSION_NOT_FOUND, got %v", updateError)
	}
}

func TestDeleteExistingSession(test *testing.T) {
	store := NewInMemorySessionStore()
	testSession := createTestSession("session-1")

	createError := store.Create(testSession)
	if createError != nil {
		test.Fatalf("expected no error from Create, got %v", createError)
	}

	deleteError := store.Delete("session-1")
	if deleteError != nil {
		test.Fatalf("expected no error from Delete, got %v", deleteError)
	}

	_, found := store.FindByIdentifier("session-1")
	if found {
		test.Fatal("expected session to not be found after deletion")
	}
}

func TestDeleteNonexistentSessionReturnsError(test *testing.T) {
	store := NewInMemorySessionStore()

	deleteError := store.Delete("nonexistent-session")
	if deleteError == nil {
		test.Fatal("expected error from Delete on nonexistent session")
	}

	if deleteError != ERROR_SESSION_NOT_FOUND {
		test.Errorf("expected ERROR_SESSION_NOT_FOUND, got %v", deleteError)
	}
}

func TestFindByIdentifierNonexistentReturnsFalse(test *testing.T) {
	store := NewInMemorySessionStore()

	_, found := store.FindByIdentifier("nonexistent-session")
	if found {
		test.Fatal("expected found to be false for nonexistent session")
	}
}

func TestConcurrentAccess(test *testing.T) {
	store := NewInMemorySessionStore()
	const GOROUTINE_COUNT = 100
	waitGroup := sync.WaitGroup{}
	waitGroup.Add(GOROUTINE_COUNT)

	for index := 0; index < GOROUTINE_COUNT; index++ {
		go func(goroutineIndex int) {
			defer waitGroup.Done()

			identifier := fmt.Sprintf("session-%d", goroutineIndex)
			testSession := createTestSession(identifier)

			createError := store.Create(testSession)
			if createError != nil {
				test.Errorf("goroutine %d: unexpected error from Create: %v", goroutineIndex, createError)
				return
			}

			_, found := store.FindByIdentifier(identifier)
			if !found {
				test.Errorf("goroutine %d: expected session to be found", goroutineIndex)
				return
			}

			testSession.Status = SESSION_STATUS_COMPLETE
			updateError := store.Update(testSession)
			if updateError != nil {
				test.Errorf("goroutine %d: unexpected error from Update: %v", goroutineIndex, updateError)
				return
			}

			deleteError := store.Delete(identifier)
			if deleteError != nil {
				test.Errorf("goroutine %d: unexpected error from Delete: %v", goroutineIndex, deleteError)
				return
			}
		}(index)
	}

	waitGroup.Wait()
}
