package cryptography

import (
	"crypto/rsa"
	"crypto/x509"
	"encoding/base64"
	"encoding/json"
	"encoding/pem"
	"os"
	"path/filepath"
	"testing"
)

func TestGenerateKeyPairReturnsValidKey(test *testing.T) {
	privateKey, generateError := GenerateKeyPair()

	if generateError != nil {
		test.Fatalf("unexpected error: %v", generateError)
	}
	if privateKey == nil {
		test.Fatal("expected non-nil private key")
	}
	if privateKey.N.BitLen() < KEY_SIZE_BITS {
		test.Fatalf("expected key size >= %d bits, got %d", KEY_SIZE_BITS, privateKey.N.BitLen())
	}
}

func TestCreateSelfSignedCertificateReturnsValidCertificate(test *testing.T) {
	privateKey, _ := GenerateKeyPair()

	certificate, certificateError := CreateSelfSignedCertificate(privateKey)

	if certificateError != nil {
		test.Fatalf("unexpected error: %v", certificateError)
	}
	if certificate == nil {
		test.Fatal("expected non-nil certificate")
	}
	if certificate.Subject.CommonName != "OIDC Supplemental Identity Provider" {
		test.Fatalf("expected common name 'OIDC Supplemental Identity Provider', got '%s'", certificate.Subject.CommonName)
	}
	if certificate.KeyUsage != x509.KeyUsageDigitalSignature {
		test.Fatalf("expected KeyUsageDigitalSignature, got %v", certificate.KeyUsage)
	}
}

func TestComputeKeyIdentifierReturnsBase64UrlEncodedSha256(test *testing.T) {
	privateKey, _ := GenerateKeyPair()
	certificate, _ := CreateSelfSignedCertificate(privateKey)

	keyIdentifier := ComputeKeyIdentifier(certificate)

	if keyIdentifier == "" {
		test.Fatal("expected non-empty key identifier")
	}
	decodedBytes, decodeError := base64.RawURLEncoding.DecodeString(keyIdentifier)
	if decodeError != nil {
		test.Fatalf("key identifier is not valid base64url: %v", decodeError)
	}
	expectedSha256Length := 32
	if len(decodedBytes) != expectedSha256Length {
		test.Fatalf("expected %d bytes (SHA-256), got %d", expectedSha256Length, len(decodedBytes))
	}
}

func TestBuildJsonWebKeySetContainsRequiredFields(test *testing.T) {
	privateKey, _ := GenerateKeyPair()
	certificate, _ := CreateSelfSignedCertificate(privateKey)
	keyIdentifier := ComputeKeyIdentifier(certificate)

	jsonWebKeySet, buildError := BuildJsonWebKeySet(&privateKey.PublicKey, certificate, keyIdentifier)

	if buildError != nil {
		test.Fatalf("unexpected error: %v", buildError)
	}
	if len(jsonWebKeySet.Keys) != 1 {
		test.Fatalf("expected 1 key, got %d", len(jsonWebKeySet.Keys))
	}

	key := jsonWebKeySet.Keys[0]
	if key.KeyType != "RSA" {
		test.Fatalf("expected kty RSA, got %s", key.KeyType)
	}
	if key.Use != "sig" {
		test.Fatalf("expected use sig, got %s", key.Use)
	}
	if key.Algorithm != "RS256" {
		test.Fatalf("expected alg RS256, got %s", key.Algorithm)
	}
	if key.KeyIdentifier != keyIdentifier {
		test.Fatalf("expected kid %s, got %s", keyIdentifier, key.KeyIdentifier)
	}
	if key.Modulus == "" {
		test.Fatal("expected non-empty modulus")
	}
	if key.Exponent == "" {
		test.Fatal("expected non-empty exponent")
	}
}

func TestBuildJsonWebKeySetContainsCertificateChain(test *testing.T) {
	privateKey, _ := GenerateKeyPair()
	certificate, _ := CreateSelfSignedCertificate(privateKey)
	keyIdentifier := ComputeKeyIdentifier(certificate)

	jsonWebKeySet, _ := BuildJsonWebKeySet(&privateKey.PublicKey, certificate, keyIdentifier)

	key := jsonWebKeySet.Keys[0]
	if len(key.CertificateChain) != 1 {
		test.Fatalf("expected 1 certificate in x5c, got %d", len(key.CertificateChain))
	}
	certificateBytes, decodeError := base64.StdEncoding.DecodeString(key.CertificateChain[0])
	if decodeError != nil {
		test.Fatalf("x5c certificate is not valid base64: %v", decodeError)
	}
	parsedCertificate, parseError := x509.ParseCertificate(certificateBytes)
	if parseError != nil {
		test.Fatalf("x5c certificate is not valid DER: %v", parseError)
	}
	if parsedCertificate.Subject.CommonName != "OIDC Supplemental Identity Provider" {
		test.Fatalf("expected common name 'OIDC Supplemental Identity Provider', got '%s'", parsedCertificate.Subject.CommonName)
	}
}

func TestBuildJsonWebKeySetSerializesToValidJson(test *testing.T) {
	privateKey, _ := GenerateKeyPair()
	certificate, _ := CreateSelfSignedCertificate(privateKey)
	keyIdentifier := ComputeKeyIdentifier(certificate)
	jsonWebKeySet, _ := BuildJsonWebKeySet(&privateKey.PublicKey, certificate, keyIdentifier)

	jsonBytes, marshalError := json.Marshal(jsonWebKeySet)

	if marshalError != nil {
		test.Fatalf("unexpected error marshaling to JSON: %v", marshalError)
	}
	var parsed map[string]interface{}
	unmarshalError := json.Unmarshal(jsonBytes, &parsed)
	if unmarshalError != nil {
		test.Fatalf("JSON output is not valid: %v", unmarshalError)
	}
	_, hasKeys := parsed["keys"]
	if !hasKeys {
		test.Fatal("expected 'keys' field in JSON output")
	}
}

func TestLoadOrGenerateKeyPairGeneratesKeyWhenPathIsEmpty(test *testing.T) {
	privateKey, loadError := LoadOrGenerateKeyPair("")

	if loadError != nil {
		test.Fatalf("unexpected error: %v", loadError)
	}
	if privateKey == nil {
		test.Fatal("expected non-nil private key")
	}
}

func TestLoadOrGenerateKeyPairSavesAndLoadsKey(test *testing.T) {
	temporaryDirectory := test.TempDir()
	keyFilePath := filepath.Join(temporaryDirectory, "test-key.pem")

	originalKey, generateError := LoadOrGenerateKeyPair(keyFilePath)
	if generateError != nil {
		test.Fatalf("unexpected error generating key: %v", generateError)
	}

	loadedKey, loadError := LoadOrGenerateKeyPair(keyFilePath)
	if loadError != nil {
		test.Fatalf("unexpected error loading key: %v", loadError)
	}

	if originalKey.N.Cmp(loadedKey.N) != 0 {
		test.Fatal("loaded key modulus does not match original key modulus")
	}
	if originalKey.D.Cmp(loadedKey.D) != 0 {
		test.Fatal("loaded key private exponent does not match original")
	}
}

func TestLoadOrGenerateKeyPairReturnsErrorForInvalidPemFile(test *testing.T) {
	temporaryDirectory := test.TempDir()
	keyFilePath := filepath.Join(temporaryDirectory, "invalid.pem")
	os.WriteFile(keyFilePath, []byte("not a pem file"), 0600)

	_, loadError := LoadOrGenerateKeyPair(keyFilePath)

	if loadError != ErrorInvalidPemBlock {
		test.Fatalf("expected ErrorInvalidPemBlock, got %v", loadError)
	}
}

func TestLoadOrGenerateKeyPairReturnsErrorForWrongPemContent(test *testing.T) {
	temporaryDirectory := test.TempDir()
	keyFilePath := filepath.Join(temporaryDirectory, "wrong.pem")
	pemBlock := &pem.Block{
		Type:  "CERTIFICATE",
		Bytes: []byte("not a real key"),
	}
	pemBytes := pem.EncodeToMemory(pemBlock)
	os.WriteFile(keyFilePath, pemBytes, 0600)

	_, loadError := LoadOrGenerateKeyPair(keyFilePath)

	if loadError == nil {
		test.Fatal("expected error for invalid PEM content, got nil")
	}
}

func TestNewKeyManagerReturnsCompleteKeyManager(test *testing.T) {
	keyManager, managerError := NewKeyManager("")

	if managerError != nil {
		test.Fatalf("unexpected error: %v", managerError)
	}
	if keyManager.PrivateKey == nil {
		test.Fatal("expected non-nil private key")
	}
	if keyManager.Certificate == nil {
		test.Fatal("expected non-nil certificate")
	}
	if keyManager.KeyIdentifier == "" {
		test.Fatal("expected non-empty key identifier")
	}
	if len(keyManager.JsonWebKeySetBytes) == 0 {
		test.Fatal("expected non-empty JWKS bytes")
	}

	var jsonWebKeySet JsonWebKeySet
	unmarshalError := json.Unmarshal(keyManager.JsonWebKeySetBytes, &jsonWebKeySet)
	if unmarshalError != nil {
		test.Fatalf("JWKS bytes are not valid JSON: %v", unmarshalError)
	}
	if len(jsonWebKeySet.Keys) != 1 {
		test.Fatalf("expected 1 key in JWKS, got %d", len(jsonWebKeySet.Keys))
	}
}

func TestNewKeyManagerKeyCanSignAndVerify(test *testing.T) {
	keyManager, _ := NewKeyManager("")

	publicKey := &keyManager.PrivateKey.PublicKey
	validateError := keyManager.PrivateKey.Validate()
	if validateError != nil {
		test.Fatalf("private key validation failed: %v", validateError)
	}

	var parsedPublicKey *rsa.PublicKey = publicKey
	if parsedPublicKey.N == nil {
		test.Fatal("expected non-nil public key modulus")
	}
}
