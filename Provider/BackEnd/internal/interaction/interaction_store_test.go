package interaction

import (
	"testing"
	"time"
)

func TestStoreAndRetrieveSucceeds(test *testing.T) {
	store := NewInteractionStore()

	interactionToStore := Interaction{
		ClientIdentifier: "test-client",
		HintEmail:        "jane@example.com",
		HintFamilyName:   "Doe",
		HintGivenName:    "Jane",
		HintSubject:      "subject-123",
		Nonce:            "test-nonce",
		RedirectUri:      "https://example.com/callback",
		Scope:            "openid",
		State:            "test-state",
	}

	identifier, storeError := store.Store(interactionToStore)
	if storeError != nil {
		test.Fatalf("failed to store interaction: %v", storeError)
	}

	if identifier == "" {
		test.Fatal("expected non-empty identifier")
	}

	retrieved, retrieveError := store.Retrieve(identifier)
	if retrieveError != nil {
		test.Fatalf("failed to retrieve interaction: %v", retrieveError)
	}

	if retrieved.ClientIdentifier != "test-client" {
		test.Errorf("expected client identifier 'test-client', got '%s'", retrieved.ClientIdentifier)
	}

	if retrieved.HintSubject != "subject-123" {
		test.Errorf("expected hint subject 'subject-123', got '%s'", retrieved.HintSubject)
	}

	if retrieved.HintGivenName != "Jane" {
		test.Errorf("expected hint given name 'Jane', got '%s'", retrieved.HintGivenName)
	}

	if retrieved.HintFamilyName != "Doe" {
		test.Errorf("expected hint family name 'Doe', got '%s'", retrieved.HintFamilyName)
	}

	if retrieved.HintEmail != "jane@example.com" {
		test.Errorf("expected hint email 'jane@example.com', got '%s'", retrieved.HintEmail)
	}

	if retrieved.Nonce != "test-nonce" {
		test.Errorf("expected nonce 'test-nonce', got '%s'", retrieved.Nonce)
	}

	if retrieved.RedirectUri != "https://example.com/callback" {
		test.Errorf("expected redirect URI 'https://example.com/callback', got '%s'", retrieved.RedirectUri)
	}

	if retrieved.State != "test-state" {
		test.Errorf("expected state 'test-state', got '%s'", retrieved.State)
	}

	if retrieved.Status != INTERACTION_STATUS_PENDING {
		test.Errorf("expected status '%s', got '%s'", INTERACTION_STATUS_PENDING, retrieved.Status)
	}

	if retrieved.Identifier != identifier {
		test.Errorf("expected identifier '%s', got '%s'", identifier, retrieved.Identifier)
	}
}

func TestRetrieveNonexistentReturnsError(test *testing.T) {
	store := NewInteractionStore()

	_, retrieveError := store.Retrieve("nonexistent-id")

	if retrieveError != ErrorInteractionNotFound {
		test.Errorf("expected ErrorInteractionNotFound, got %v", retrieveError)
	}
}

func TestRetrieveExpiredReturnsError(test *testing.T) {
	store := NewInteractionStore()

	interactionToStore := Interaction{
		ClientIdentifier: "test-client",
		HintSubject:      "subject-123",
	}

	identifier, storeError := store.Store(interactionToStore)
	if storeError != nil {
		test.Fatalf("failed to store interaction: %v", storeError)
	}

	store.mutex.Lock()
	entry := store.interactions[identifier]
	entry.ExpiresAt = time.Now().Add(-1 * time.Minute)
	store.interactions[identifier] = entry
	store.mutex.Unlock()

	_, retrieveError := store.Retrieve(identifier)
	if retrieveError != ErrorInteractionExpired {
		test.Errorf("expected ErrorInteractionExpired, got %v", retrieveError)
	}
}

func TestRetrieveExpiredDeletesEntry(test *testing.T) {
	store := NewInteractionStore()

	interactionToStore := Interaction{
		ClientIdentifier: "test-client",
		HintSubject:      "subject-123",
	}

	identifier, storeError := store.Store(interactionToStore)
	if storeError != nil {
		test.Fatalf("failed to store interaction: %v", storeError)
	}

	store.mutex.Lock()
	entry := store.interactions[identifier]
	entry.ExpiresAt = time.Now().Add(-1 * time.Minute)
	store.interactions[identifier] = entry
	store.mutex.Unlock()

	store.Retrieve(identifier)

	_, secondRetrieveError := store.Retrieve(identifier)
	if secondRetrieveError != ErrorInteractionNotFound {
		test.Errorf("expected ErrorInteractionNotFound after expired entry cleanup, got %v", secondRetrieveError)
	}
}

func TestUpdateSucceeds(test *testing.T) {
	store := NewInteractionStore()

	interactionToStore := Interaction{
		ClientIdentifier: "test-client",
		HintSubject:      "subject-123",
	}

	identifier, storeError := store.Store(interactionToStore)
	if storeError != nil {
		test.Fatalf("failed to store interaction: %v", storeError)
	}

	retrieved, retrieveError := store.Retrieve(identifier)
	if retrieveError != nil {
		test.Fatalf("failed to retrieve interaction: %v", retrieveError)
	}

	retrieved.Status = INTERACTION_STATUS_COMPLETE
	retrieved.SupplementalClaims = map[string]string{
		"given_name": "Jane",
	}
	retrieved.AuthorizationCode = "test-code-123"

	updateError := store.Update(retrieved)
	if updateError != nil {
		test.Fatalf("failed to update interaction: %v", updateError)
	}

	updated, secondRetrieveError := store.Retrieve(identifier)
	if secondRetrieveError != nil {
		test.Fatalf("failed to retrieve updated interaction: %v", secondRetrieveError)
	}

	if updated.Status != INTERACTION_STATUS_COMPLETE {
		test.Errorf("expected status '%s', got '%s'", INTERACTION_STATUS_COMPLETE, updated.Status)
	}

	if updated.AuthorizationCode != "test-code-123" {
		test.Errorf("expected authorization code 'test-code-123', got '%s'", updated.AuthorizationCode)
	}

	givenName := updated.SupplementalClaims["given_name"]
	if givenName != "Jane" {
		test.Errorf("expected supplemental claim given_name 'Jane', got '%s'", givenName)
	}
}

func TestUpdateNonexistentReturnsError(test *testing.T) {
	store := NewInteractionStore()

	nonexistentInteraction := Interaction{
		Identifier: "nonexistent-id",
	}

	updateError := store.Update(nonexistentInteraction)
	if updateError != ErrorInteractionNotFound {
		test.Errorf("expected ErrorInteractionNotFound, got %v", updateError)
	}
}

func TestStoreGeneratesUniqueIdentifiers(test *testing.T) {
	store := NewInteractionStore()

	firstInteraction := Interaction{
		ClientIdentifier: "test-client",
		HintSubject:      "subject-1",
	}

	secondInteraction := Interaction{
		ClientIdentifier: "test-client",
		HintSubject:      "subject-2",
	}

	firstIdentifier, firstError := store.Store(firstInteraction)
	if firstError != nil {
		test.Fatalf("failed to store first interaction: %v", firstError)
	}

	secondIdentifier, secondError := store.Store(secondInteraction)
	if secondError != nil {
		test.Fatalf("failed to store second interaction: %v", secondError)
	}

	if firstIdentifier == secondIdentifier {
		test.Error("expected unique identifiers, but both were the same")
	}
}

func TestRetrieveDoesNotRemoveEntry(test *testing.T) {
	store := NewInteractionStore()

	interactionToStore := Interaction{
		ClientIdentifier: "test-client",
		HintSubject:      "subject-123",
	}

	identifier, storeError := store.Store(interactionToStore)
	if storeError != nil {
		test.Fatalf("failed to store interaction: %v", storeError)
	}

	_, firstRetrieveError := store.Retrieve(identifier)
	if firstRetrieveError != nil {
		test.Fatalf("first retrieve failed: %v", firstRetrieveError)
	}

	_, secondRetrieveError := store.Retrieve(identifier)
	if secondRetrieveError != nil {
		test.Errorf("second retrieve should succeed, got error: %v", secondRetrieveError)
	}
}

func TestRetrieveByAuthorizationCodeSucceeds(test *testing.T) {
	store := NewInteractionStore()

	interactionToStore := Interaction{
		ClientIdentifier: "test-client",
		HintSubject:      "subject-123",
	}

	identifier, storeError := store.Store(interactionToStore)
	if storeError != nil {
		test.Fatalf("failed to store interaction: %v", storeError)
	}

	retrieved, retrieveError := store.Retrieve(identifier)
	if retrieveError != nil {
		test.Fatalf("failed to retrieve interaction: %v", retrieveError)
	}

	retrieved.AuthorizationCode = "test-auth-code-456"
	retrieved.Status = INTERACTION_STATUS_COMPLETE

	updateError := store.Update(retrieved)
	if updateError != nil {
		test.Fatalf("failed to update interaction: %v", updateError)
	}

	found, findError := store.RetrieveByAuthorizationCode("test-auth-code-456")
	if findError != nil {
		test.Fatalf("failed to retrieve by authorization code: %v", findError)
	}

	if found.HintSubject != "subject-123" {
		test.Errorf("expected hint subject 'subject-123', got '%s'", found.HintSubject)
	}

	if found.Identifier != identifier {
		test.Errorf("expected identifier '%s', got '%s'", identifier, found.Identifier)
	}
}

func TestRetrieveByAuthorizationCodeReturnsNotFoundForUnknownCode(test *testing.T) {
	store := NewInteractionStore()

	_, findError := store.RetrieveByAuthorizationCode("nonexistent-code")
	if findError != ErrorInteractionNotFound {
		test.Errorf("expected ErrorInteractionNotFound, got %v", findError)
	}
}

func TestRetrieveByAuthorizationCodeReturnsExpiredError(test *testing.T) {
	store := NewInteractionStore()

	interactionToStore := Interaction{
		ClientIdentifier: "test-client",
		HintSubject:      "subject-123",
	}

	identifier, storeError := store.Store(interactionToStore)
	if storeError != nil {
		test.Fatalf("failed to store interaction: %v", storeError)
	}

	store.mutex.Lock()
	entry := store.interactions[identifier]
	entry.AuthorizationCode = "expired-code-789"
	entry.ExpiresAt = time.Now().Add(-1 * time.Minute)
	store.interactions[identifier] = entry
	store.mutex.Unlock()

	_, findError := store.RetrieveByAuthorizationCode("expired-code-789")
	if findError != ErrorInteractionExpired {
		test.Errorf("expected ErrorInteractionExpired, got %v", findError)
	}
}
