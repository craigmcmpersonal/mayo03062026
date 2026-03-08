package oidc

import (
	"testing"
)

const TEST_ISSUER = "https://test.example.com"

func TestBuildDiscoveryDocumentSetsIssuer(test *testing.T) {
	discoveryDocument := BuildDiscoveryDocument(TEST_ISSUER)

	if discoveryDocument.Issuer != TEST_ISSUER {
		test.Errorf("expected issuer '%s', got '%s'", TEST_ISSUER, discoveryDocument.Issuer)
	}
}

func TestBuildDiscoveryDocumentSetsAuthorizationEndpoint(test *testing.T) {
	discoveryDocument := BuildDiscoveryDocument(TEST_ISSUER)

	expectedEndpoint := TEST_ISSUER + "/authorize"
	if discoveryDocument.AuthorizationEndpoint != expectedEndpoint {
		test.Errorf("expected authorization endpoint '%s', got '%s'", expectedEndpoint, discoveryDocument.AuthorizationEndpoint)
	}
}

func TestBuildDiscoveryDocumentSetsTokenEndpoint(test *testing.T) {
	discoveryDocument := BuildDiscoveryDocument(TEST_ISSUER)

	expectedEndpoint := TEST_ISSUER + "/token"
	if discoveryDocument.TokenEndpoint != expectedEndpoint {
		test.Errorf("expected token endpoint '%s', got '%s'", expectedEndpoint, discoveryDocument.TokenEndpoint)
	}
}

func TestBuildDiscoveryDocumentSetsJsonWebKeySetUri(test *testing.T) {
	discoveryDocument := BuildDiscoveryDocument(TEST_ISSUER)

	expectedUri := TEST_ISSUER + "/.well-known/jwks.json"
	if discoveryDocument.JsonWebKeySetUri != expectedUri {
		test.Errorf("expected JWKS URI '%s', got '%s'", expectedUri, discoveryDocument.JsonWebKeySetUri)
	}
}

func TestBuildDiscoveryDocumentSetsResponseTypes(test *testing.T) {
	discoveryDocument := BuildDiscoveryDocument(TEST_ISSUER)

	if len(discoveryDocument.ResponseTypesSupported) != 1 {
		test.Fatalf("expected 1 response type, got %d", len(discoveryDocument.ResponseTypesSupported))
	}
	if discoveryDocument.ResponseTypesSupported[0] != "code" {
		test.Errorf("expected response type 'code', got '%s'", discoveryDocument.ResponseTypesSupported[0])
	}
}

func TestBuildDiscoveryDocumentSetsSubjectTypes(test *testing.T) {
	discoveryDocument := BuildDiscoveryDocument(TEST_ISSUER)

	if len(discoveryDocument.SubjectTypesSupported) != 1 {
		test.Fatalf("expected 1 subject type, got %d", len(discoveryDocument.SubjectTypesSupported))
	}
	if discoveryDocument.SubjectTypesSupported[0] != "public" {
		test.Errorf("expected subject type 'public', got '%s'", discoveryDocument.SubjectTypesSupported[0])
	}
}

func TestBuildDiscoveryDocumentSetsSigningAlgorithms(test *testing.T) {
	discoveryDocument := BuildDiscoveryDocument(TEST_ISSUER)

	if len(discoveryDocument.IdTokenSigningAlgorithmsSupported) != 1 {
		test.Fatalf("expected 1 signing algorithm, got %d", len(discoveryDocument.IdTokenSigningAlgorithmsSupported))
	}
	if discoveryDocument.IdTokenSigningAlgorithmsSupported[0] != "RS256" {
		test.Errorf("expected signing algorithm 'RS256', got '%s'", discoveryDocument.IdTokenSigningAlgorithmsSupported[0])
	}
}

func TestBuildDiscoveryDocumentSetsScopesSupported(test *testing.T) {
	discoveryDocument := BuildDiscoveryDocument(TEST_ISSUER)

	if len(discoveryDocument.ScopesSupported) != 1 {
		test.Fatalf("expected 1 scope, got %d", len(discoveryDocument.ScopesSupported))
	}
	if discoveryDocument.ScopesSupported[0] != "openid" {
		test.Errorf("expected scope 'openid', got '%s'", discoveryDocument.ScopesSupported[0])
	}
}

func TestBuildDiscoveryDocumentSetsTokenEndpointAuthMethods(test *testing.T) {
	discoveryDocument := BuildDiscoveryDocument(TEST_ISSUER)

	if len(discoveryDocument.TokenEndpointAuthMethodsSupported) != 1 {
		test.Fatalf("expected 1 auth method, got %d", len(discoveryDocument.TokenEndpointAuthMethodsSupported))
	}
	if discoveryDocument.TokenEndpointAuthMethodsSupported[0] != "client_secret_post" {
		test.Errorf("expected auth method 'client_secret_post', got '%s'", discoveryDocument.TokenEndpointAuthMethodsSupported[0])
	}
}

func TestBuildDiscoveryDocumentSetsClaimsSupported(test *testing.T) {
	discoveryDocument := BuildDiscoveryDocument(TEST_ISSUER)

	requiredClaims := []string{
		"sub", "iss", "aud", "exp", "iat", "nonce",
		"given_name", "middle_name", "family_name", "suffix",
		"email", "phone_number", "phone_type",
	}

	claimsMap := make(map[string]bool)
	for _, item := range discoveryDocument.ClaimsSupported {
		claimsMap[item] = true
	}

	for _, item := range requiredClaims {
		if !claimsMap[item] {
			test.Errorf("missing required claim '%s'", item)
		}
	}
}
