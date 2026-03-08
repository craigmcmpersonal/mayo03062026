package cryptography

import (
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/base64"
	"encoding/json"
	"encoding/pem"
	"errors"
	"math/big"
	"os"
	"time"
)

const CERTIFICATE_VALIDITY_DAYS = 365
const KEY_SIZE_BITS = 2048
const PEM_BLOCK_TYPE_RSA_PRIVATE_KEY = "RSA PRIVATE KEY"
const SERIAL_NUMBER_BIT_LENGTH = 128

var ErrorInvalidPemBlock = errors.New("failed to decode PEM block from key file")
var ErrorInvalidPrivateKey = errors.New("failed to parse RSA private key from PEM data")

type JsonWebKey struct {
	Algorithm        string   `json:"alg"`
	CertificateChain []string `json:"x5c"`
	Exponent         string   `json:"e"`
	KeyIdentifier    string   `json:"kid"`
	KeyType          string   `json:"kty"`
	Modulus          string   `json:"n"`
	Use              string   `json:"use"`
}

type JsonWebKeySet struct {
	Keys []JsonWebKey `json:"keys"`
}

type KeyManager struct {
	Certificate        *x509.Certificate
	JsonWebKeySetBytes []byte
	KeyIdentifier      string
	PrivateKey         *rsa.PrivateKey
}

func BuildJsonWebKeySet(publicKey *rsa.PublicKey, certificate *x509.Certificate, keyIdentifier string) (JsonWebKeySet, error) {
	modulusBytes := publicKey.N.Bytes()
	modulusBase64 := base64.RawURLEncoding.EncodeToString(modulusBytes)

	exponentBytes := big.NewInt(int64(publicKey.E)).Bytes()
	exponentBase64 := base64.RawURLEncoding.EncodeToString(exponentBytes)

	certificateBase64 := base64.StdEncoding.EncodeToString(certificate.Raw)

	jsonWebKey := JsonWebKey{
		Algorithm:        "RS256",
		CertificateChain: []string{certificateBase64},
		Exponent:         exponentBase64,
		KeyIdentifier:    keyIdentifier,
		KeyType:          "RSA",
		Modulus:          modulusBase64,
		Use:              "sig",
	}

	result := JsonWebKeySet{
		Keys: []JsonWebKey{jsonWebKey},
	}
	return result, nil
}

func ComputeKeyIdentifier(certificate *x509.Certificate) string {
	thumbprint := sha256.Sum256(certificate.Raw)
	result := base64.RawURLEncoding.EncodeToString(thumbprint[:])
	return result
}

func CreateSelfSignedCertificate(privateKey *rsa.PrivateKey) (*x509.Certificate, error) {
	serialNumber, serialNumberError := rand.Int(rand.Reader, new(big.Int).Lsh(big.NewInt(1), SERIAL_NUMBER_BIT_LENGTH))
	if serialNumberError != nil {
		return nil, serialNumberError
	}

	currentTime := time.Now()
	expirationTime := currentTime.AddDate(0, 0, CERTIFICATE_VALIDITY_DAYS)

	template := x509.Certificate{
		SerialNumber: serialNumber,
		Subject: pkix.Name{
			CommonName: "OIDC Supplemental Identity Provider",
		},
		NotBefore:             currentTime,
		NotAfter:              expirationTime,
		KeyUsage:              x509.KeyUsageDigitalSignature,
		BasicConstraintsValid: true,
	}

	certificateBytes, certificateError := x509.CreateCertificate(rand.Reader, &template, &template, &privateKey.PublicKey, privateKey)
	if certificateError != nil {
		return nil, certificateError
	}

	result, parseError := x509.ParseCertificate(certificateBytes)
	if parseError != nil {
		return nil, parseError
	}
	return result, nil
}

func GenerateKeyPair() (*rsa.PrivateKey, error) {
	result, generateError := rsa.GenerateKey(rand.Reader, KEY_SIZE_BITS)
	if generateError != nil {
		return nil, generateError
	}
	return result, nil
}

func LoadOrGenerateKeyPair(keyFilePath string) (*rsa.PrivateKey, error) {
	if keyFilePath == "" {
		result, generateError := GenerateKeyPair()
		return result, generateError
	}

	_, statError := os.Stat(keyFilePath)
	if statError == nil {
		result, loadError := loadPrivateKeyFromFile(keyFilePath)
		return result, loadError
	}

	privateKey, generateError := GenerateKeyPair()
	if generateError != nil {
		return nil, generateError
	}

	saveError := savePrivateKeyToFile(privateKey, keyFilePath)
	if saveError != nil {
		return nil, saveError
	}

	return privateKey, nil
}

func NewKeyManager(keyFilePath string) (*KeyManager, error) {
	privateKey, keyError := LoadOrGenerateKeyPair(keyFilePath)
	if keyError != nil {
		return nil, keyError
	}

	certificate, certificateError := CreateSelfSignedCertificate(privateKey)
	if certificateError != nil {
		return nil, certificateError
	}

	keyIdentifier := ComputeKeyIdentifier(certificate)

	jsonWebKeySet, jsonWebKeySetError := BuildJsonWebKeySet(&privateKey.PublicKey, certificate, keyIdentifier)
	if jsonWebKeySetError != nil {
		return nil, jsonWebKeySetError
	}

	jsonWebKeySetBytes, marshalError := json.Marshal(jsonWebKeySet)
	if marshalError != nil {
		return nil, marshalError
	}

	result := &KeyManager{
		Certificate:        certificate,
		JsonWebKeySetBytes: jsonWebKeySetBytes,
		KeyIdentifier:      keyIdentifier,
		PrivateKey:         privateKey,
	}
	return result, nil
}

func loadPrivateKeyFromFile(keyFilePath string) (*rsa.PrivateKey, error) {
	pemBytes, readError := os.ReadFile(keyFilePath)
	if readError != nil {
		return nil, readError
	}

	pemBlock, _ := pem.Decode(pemBytes)
	if pemBlock == nil {
		return nil, ErrorInvalidPemBlock
	}

	result, parseError := x509.ParsePKCS1PrivateKey(pemBlock.Bytes)
	if parseError != nil {
		return nil, parseError
	}
	return result, nil
}

func savePrivateKeyToFile(privateKey *rsa.PrivateKey, keyFilePath string) error {
	keyBytes := x509.MarshalPKCS1PrivateKey(privateKey)

	pemBlock := &pem.Block{
		Type:  PEM_BLOCK_TYPE_RSA_PRIVATE_KEY,
		Bytes: keyBytes,
	}

	pemBytes := pem.EncodeToMemory(pemBlock)

	result := os.WriteFile(keyFilePath, pemBytes, 0600)
	return result
}
