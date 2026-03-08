package main

import (
	"crypto/rand"
	"crypto/rsa"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"log"
	"math/big"
	"net/http"
	"net/url"
	"os"
	"sync"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

// Private constants in alphabetical order.

const authorizationCodeValue = "stub-authorization-code-12345"
const contentTypeApplicationJson = "application/json"
const contentTypeHeaderName = "Content-Type"
const defaultListeningPort = "9090"
const environmentVariableListeningPort = "STUB_COMPONENT2_PORT"
const grantTypeAuthorizationCode = "authorization_code"
const jsonWebKeyAlgorithm = "RS256"
const jsonWebKeyIdentifier = "stub-component2-key-1"
const jsonWebKeyType = "RSA"
const jsonWebKeyUse = "sig"
const logMessageServerStarting = "stub Component 2 starting on port %s"
const parameterNameClientIdentifier = "client_id"
const parameterNameCode = "code"
const parameterNameGrantType = "grant_type"
const parameterNameIdTokenHint = "id_token_hint"
const parameterNameRedirectUri = "redirect_uri"
const parameterNameState = "state"
const routePatternAuthorize = "/authorize"
const routePatternJwks = "/.well-known/jwks.json"
const routePatternToken = "/token"
const rsaKeyBitSize = 2048
const supplementalClaimDepartment = "Engineering"
const supplementalClaimDepartmentName = "department"
const supplementalClaimMembershipLevel = "premium"
const supplementalClaimMembershipLevelName = "membership_level"
const supplementalClaimPrimarySubjectName = "primary_subject"
const tokenExpirationDuration = 3600
const tokenIssuerFormat = "http://localhost:%s/.well-known/jwks.json"

// Private static variables in alphabetical order.

var lastIdTokenHintSubject string
var lastIdTokenHintMutex sync.Mutex
var signingKey *rsa.PrivateKey

func main() {
	listeningPort := loadListeningPort()
	initializationError := initializeSigningKey()
	if initializationError != nil {
		fmt.Fprintf(os.Stderr, "failed to generate RSA signing key: %v\n", initializationError)
		os.Exit(1)
	}

	serveMux := http.NewServeMux()
	serveMux.HandleFunc(routePatternAuthorize, handleAuthorize)
	serveMux.HandleFunc(routePatternJwks, handleJwks)
	serveMux.HandleFunc(routePatternToken, createTokenHandler(listeningPort))

	listenAddress := fmt.Sprintf(":%s", listeningPort)
	log.Printf(logMessageServerStarting, listeningPort)
	listenError := http.ListenAndServe(listenAddress, serveMux)
	if listenError != nil {
		fmt.Fprintf(os.Stderr, "server error: %v\n", listenError)
		os.Exit(1)
	}
}

func buildIdToken(subject string, issuer string, audience string) (string, error) {
	now := time.Now()
	expirationTime := now.Add(time.Duration(tokenExpirationDuration) * time.Second)

	claims := jwt.MapClaims{
		"aud":                               audience,
		"exp":                               jwt.NewNumericDate(expirationTime),
		"iat":                               jwt.NewNumericDate(now),
		"iss":                               issuer,
		"sub":                               subject,
		supplementalClaimDepartmentName:      supplementalClaimDepartment,
		supplementalClaimMembershipLevelName: supplementalClaimMembershipLevel,
		supplementalClaimPrimarySubjectName:  subject,
	}

	token := jwt.NewWithClaims(jwt.SigningMethodRS256, claims)
	token.Header["kid"] = jsonWebKeyIdentifier

	result, signingError := token.SignedString(signingKey)
	if signingError != nil {
		return "", signingError
	}
	return result, nil
}

func buildJwksResponse() jwksResponse {
	publicKey := &signingKey.PublicKey
	modulusBytes := publicKey.N.Bytes()
	encodedModulus := base64.RawURLEncoding.EncodeToString(modulusBytes)

	exponentBytes := big.NewInt(int64(publicKey.E)).Bytes()
	encodedExponent := base64.RawURLEncoding.EncodeToString(exponentBytes)

	key := jsonWebKey{
		Algorithm: jsonWebKeyAlgorithm,
		Exponent:  encodedExponent,
		KeyType:   jsonWebKeyType,
		Modulus:   encodedModulus,
		KeyIdentifier: jsonWebKeyIdentifier,
		Use:       jsonWebKeyUse,
	}

	result := jwksResponse{
		Keys: []jsonWebKey{key},
	}
	return result
}

func createTokenHandler(listeningPort string) http.HandlerFunc {
	result := func(responseWriter http.ResponseWriter, request *http.Request) {
		handleToken(responseWriter, request, listeningPort)
	}
	return result
}

func extractSubjectFromIdTokenHint(idTokenHint string) string {
	parser := jwt.NewParser(jwt.WithoutClaimsValidation())
	token, _, parseError := parser.ParseUnverified(idTokenHint, jwt.MapClaims{})
	if parseError != nil {
		return "stub-user-subject"
	}

	claimsMap, claimsOk := token.Claims.(jwt.MapClaims)
	if !claimsOk {
		return "stub-user-subject"
	}

	subject, subjectError := claimsMap.GetSubject()
	if subjectError != nil || subject == "" {
		return "stub-user-subject"
	}

	result := subject
	return result
}

func handleAuthorize(responseWriter http.ResponseWriter, request *http.Request) {
	if request.Method != http.MethodGet {
		http.Error(responseWriter, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	redirectUri := request.URL.Query().Get(parameterNameRedirectUri)
	stateParameter := request.URL.Query().Get(parameterNameState)
	idTokenHint := request.URL.Query().Get(parameterNameIdTokenHint)

	if redirectUri == "" {
		http.Error(responseWriter, "missing redirect_uri", http.StatusBadRequest)
		return
	}

	log.Printf("authorize request received: redirect_uri=%s, state=%s, id_token_hint_present=%t",
		redirectUri, stateParameter, idTokenHint != "")

	extractedSubject := extractSubjectFromIdTokenHint(idTokenHint)
	storeLastSubject(extractedSubject)

	parsedRedirectUri, parseError := url.Parse(redirectUri)
	if parseError != nil {
		http.Error(responseWriter, "invalid redirect_uri", http.StatusBadRequest)
		return
	}

	queryParameters := parsedRedirectUri.Query()
	queryParameters.Set(parameterNameCode, authorizationCodeValue)
	if stateParameter != "" {
		queryParameters.Set(parameterNameState, stateParameter)
	}
	parsedRedirectUri.RawQuery = queryParameters.Encode()

	redirectTarget := parsedRedirectUri.String()
	log.Printf("redirecting to: %s", redirectTarget)
	http.Redirect(responseWriter, request, redirectTarget, http.StatusFound)
}

func handleJwks(responseWriter http.ResponseWriter, request *http.Request) {
	if request.Method != http.MethodGet {
		http.Error(responseWriter, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	jwks := buildJwksResponse()
	responseWriter.Header().Set(contentTypeHeaderName, contentTypeApplicationJson)
	encodingError := json.NewEncoder(responseWriter).Encode(jwks)
	if encodingError != nil {
		http.Error(responseWriter, "failed to encode JWKS", http.StatusInternalServerError)
	}
}

func handleToken(responseWriter http.ResponseWriter, request *http.Request, listeningPort string) {
	if request.Method != http.MethodPost {
		http.Error(responseWriter, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	parseError := request.ParseForm()
	if parseError != nil {
		writeTokenError(responseWriter, "invalid_request", "failed to parse form body")
		return
	}

	grantType := request.FormValue(parameterNameGrantType)
	if grantType != grantTypeAuthorizationCode {
		writeTokenError(responseWriter, "unsupported_grant_type", "only authorization_code is supported")
		return
	}

	authorizationCode := request.FormValue(parameterNameCode)
	if authorizationCode != authorizationCodeValue {
		writeTokenError(responseWriter, "invalid_grant", "authorization code is invalid")
		return
	}

	clientIdentifier := request.FormValue(parameterNameClientIdentifier)
	issuer := fmt.Sprintf(tokenIssuerFormat, listeningPort)
	subject := extractSubjectFromStoredHint()

	log.Printf("token request received: client_id=%s, code=%s", clientIdentifier, authorizationCode)

	idToken, tokenBuildError := buildIdToken(subject, issuer, clientIdentifier)
	if tokenBuildError != nil {
		writeTokenError(responseWriter, "server_error", "failed to build id_token")
		return
	}

	tokenResponse := tokenEndpointResponse{
		AccessToken: "stub-access-token",
		IdToken:     idToken,
		TokenType:   "Bearer",
	}

	responseWriter.Header().Set(contentTypeHeaderName, contentTypeApplicationJson)
	encodingError := json.NewEncoder(responseWriter).Encode(tokenResponse)
	if encodingError != nil {
		http.Error(responseWriter, "failed to encode response", http.StatusInternalServerError)
	}
}

func initializeSigningKey() error {
	generatedKey, generationError := rsa.GenerateKey(rand.Reader, rsaKeyBitSize)
	if generationError != nil {
		return generationError
	}
	signingKey = generatedKey
	return nil
}

func loadListeningPort() string {
	portValue := os.Getenv(environmentVariableListeningPort)
	if portValue == "" {
		return defaultListeningPort
	}
	result := portValue
	return result
}

func extractSubjectFromStoredHint() string {
	lastIdTokenHintMutex.Lock()
	defer lastIdTokenHintMutex.Unlock()
	if lastIdTokenHintSubject == "" {
		return "stub-user-subject"
	}
	result := lastIdTokenHintSubject
	return result
}

func storeLastSubject(subject string) {
	lastIdTokenHintMutex.Lock()
	defer lastIdTokenHintMutex.Unlock()
	lastIdTokenHintSubject = subject
}

func writeTokenError(responseWriter http.ResponseWriter, errorCode string, errorDescription string) {
	errorResponse := tokenErrorResponse{
		Error:            errorCode,
		ErrorDescription: errorDescription,
	}
	responseWriter.Header().Set(contentTypeHeaderName, contentTypeApplicationJson)
	responseWriter.WriteHeader(http.StatusBadRequest)
	encodingError := json.NewEncoder(responseWriter).Encode(errorResponse)
	if encodingError != nil {
		http.Error(responseWriter, "failed to encode error response", http.StatusInternalServerError)
	}
}

// Private structs in alphabetical order.

type jsonWebKey struct {
	Algorithm     string `json:"alg"`
	Exponent      string `json:"e"`
	KeyIdentifier string `json:"kid"`
	KeyType       string `json:"kty"`
	Modulus       string `json:"n"`
	Use           string `json:"use"`
}

type jwksResponse struct {
	Keys []jsonWebKey `json:"keys"`
}

type tokenEndpointResponse struct {
	AccessToken string `json:"access_token"`
	IdToken     string `json:"id_token"`
	TokenType   string `json:"token_type"`
}

type tokenErrorResponse struct {
	Error            string `json:"error"`
	ErrorDescription string `json:"error_description"`
}
