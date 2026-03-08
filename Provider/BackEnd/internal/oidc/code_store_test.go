package oidc

import (
	"testing"
	"time"
)

const TEST_CODE_CLIENT_IDENTIFIER = "test-client"
const TEST_CODE_INTERACTION_IDENTIFIER = "interaction-abc-123"
const TEST_CODE_NONCE = "test-nonce"
const TEST_CODE_REDIRECT_URI = "https://example.com/callback"

func TestStoreReturnsNonEmptyCode(test *testing.T) {
	store := NewAuthorizationCodeStore()

	codeValue, storeError := store.Store(
		TEST_CODE_CLIENT_IDENTIFIER,
		TEST_CODE_REDIRECT_URI,
		TEST_CODE_NONCE,
		TEST_CODE_INTERACTION_IDENTIFIER,
	)
	if storeError != nil {
		test.Fatalf("store failed: %v", storeError)
	}

	if codeValue == "" {
		test.Fatal("expected non-empty code value")
	}
}

func TestStoreGeneratesUniqueCodes(test *testing.T) {
	store := NewAuthorizationCodeStore()

	firstCode, firstError := store.Store(
		TEST_CODE_CLIENT_IDENTIFIER,
		TEST_CODE_REDIRECT_URI,
		TEST_CODE_NONCE,
		"interaction-1",
	)
	if firstError != nil {
		test.Fatalf("first store failed: %v", firstError)
	}

	secondCode, secondError := store.Store(
		TEST_CODE_CLIENT_IDENTIFIER,
		TEST_CODE_REDIRECT_URI,
		TEST_CODE_NONCE,
		"interaction-2",
	)
	if secondError != nil {
		test.Fatalf("second store failed: %v", secondError)
	}

	if firstCode == secondCode {
		test.Fatal("expected unique codes, got identical values")
	}
}

func TestExchangeReturnsStoredValues(test *testing.T) {
	store := NewAuthorizationCodeStore()

	codeValue, storeError := store.Store(
		TEST_CODE_CLIENT_IDENTIFIER,
		TEST_CODE_REDIRECT_URI,
		TEST_CODE_NONCE,
		TEST_CODE_INTERACTION_IDENTIFIER,
	)
	if storeError != nil {
		test.Fatalf("store failed: %v", storeError)
	}

	exchangedCode, exchangeError := store.Exchange(codeValue)
	if exchangeError != nil {
		test.Fatalf("exchange failed: %v", exchangeError)
	}

	if exchangedCode.ClientIdentifier != TEST_CODE_CLIENT_IDENTIFIER {
		test.Errorf("expected client identifier '%s', got '%s'", TEST_CODE_CLIENT_IDENTIFIER, exchangedCode.ClientIdentifier)
	}

	if exchangedCode.RedirectUri != TEST_CODE_REDIRECT_URI {
		test.Errorf("expected redirect URI '%s', got '%s'", TEST_CODE_REDIRECT_URI, exchangedCode.RedirectUri)
	}

	if exchangedCode.Nonce != TEST_CODE_NONCE {
		test.Errorf("expected nonce '%s', got '%s'", TEST_CODE_NONCE, exchangedCode.Nonce)
	}

	if exchangedCode.InteractionIdentifier != TEST_CODE_INTERACTION_IDENTIFIER {
		test.Errorf("expected interaction identifier '%s', got '%s'", TEST_CODE_INTERACTION_IDENTIFIER, exchangedCode.InteractionIdentifier)
	}
}

func TestExchangeRejectsUnknownCode(test *testing.T) {
	store := NewAuthorizationCodeStore()

	_, exchangeError := store.Exchange("nonexistent-code")
	if exchangeError != ErrorAuthorizationCodeNotFound {
		test.Errorf("expected ErrorAuthorizationCodeNotFound, got %v", exchangeError)
	}
}

func TestExchangeRejectsReusedCode(test *testing.T) {
	store := NewAuthorizationCodeStore()

	codeValue, storeError := store.Store(
		TEST_CODE_CLIENT_IDENTIFIER,
		TEST_CODE_REDIRECT_URI,
		TEST_CODE_NONCE,
		TEST_CODE_INTERACTION_IDENTIFIER,
	)
	if storeError != nil {
		test.Fatalf("store failed: %v", storeError)
	}

	_, firstExchangeError := store.Exchange(codeValue)
	if firstExchangeError != nil {
		test.Fatalf("first exchange failed: %v", firstExchangeError)
	}

	_, secondExchangeError := store.Exchange(codeValue)
	if secondExchangeError != ErrorAuthorizationCodeAlreadyUsed {
		test.Errorf("expected ErrorAuthorizationCodeAlreadyUsed, got %v", secondExchangeError)
	}
}

func TestExchangeRejectsExpiredCode(test *testing.T) {
	store := NewAuthorizationCodeStore()

	codeValue, storeError := store.Store(
		TEST_CODE_CLIENT_IDENTIFIER,
		TEST_CODE_REDIRECT_URI,
		TEST_CODE_NONCE,
		TEST_CODE_INTERACTION_IDENTIFIER,
	)
	if storeError != nil {
		test.Fatalf("store failed: %v", storeError)
	}

	store.mutex.Lock()
	entry := store.codes[codeValue]
	entry.ExpiresAt = time.Now().Add(-1 * time.Minute)
	store.mutex.Unlock()

	_, exchangeError := store.Exchange(codeValue)
	if exchangeError != ErrorAuthorizationCodeExpired {
		test.Errorf("expected ErrorAuthorizationCodeExpired, got %v", exchangeError)
	}
}
