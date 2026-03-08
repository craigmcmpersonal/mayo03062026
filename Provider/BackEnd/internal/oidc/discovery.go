package oidc

const AUTHORIZATION_ENDPOINT_PATH = "/authorize"
const JWKS_ENDPOINT_PATH = "/.well-known/jwks.json"
const TOKEN_ENDPOINT_PATH = "/token"

type DiscoveryDocument struct {
	AuthorizationEndpoint             string   `json:"authorization_endpoint"`
	ClaimsSupported                   []string `json:"claims_supported"`
	IdTokenSigningAlgorithmsSupported []string `json:"id_token_signing_alg_values_supported"`
	Issuer                            string   `json:"issuer"`
	JsonWebKeySetUri                  string   `json:"jwks_uri"`
	ResponseTypesSupported            []string `json:"response_types_supported"`
	ScopesSupported                   []string `json:"scopes_supported"`
	SubjectTypesSupported             []string `json:"subject_types_supported"`
	TokenEndpoint                     string   `json:"token_endpoint"`
	TokenEndpointAuthMethodsSupported []string `json:"token_endpoint_auth_methods_supported"`
}

func BuildDiscoveryDocument(issuer string) DiscoveryDocument {
	authorizationEndpoint := issuer + AUTHORIZATION_ENDPOINT_PATH
	jsonWebKeySetUri := issuer + JWKS_ENDPOINT_PATH
	tokenEndpoint := issuer + TOKEN_ENDPOINT_PATH

	result := DiscoveryDocument{
		AuthorizationEndpoint: authorizationEndpoint,
		ClaimsSupported: []string{
			"sub", "iss", "aud", "exp", "iat", "nonce",
			"given_name", "middle_name", "family_name", "suffix",
			"email", "phone_number", "phone_type",
		},
		IdTokenSigningAlgorithmsSupported: []string{"RS256"},
		Issuer:                           issuer,
		JsonWebKeySetUri:                 jsonWebKeySetUri,
		ResponseTypesSupported:           []string{"code"},
		ScopesSupported:                  []string{"openid"},
		SubjectTypesSupported:            []string{"public"},
		TokenEndpoint:                    tokenEndpoint,
		TokenEndpointAuthMethodsSupported: []string{"client_secret_post"},
	}
	return result
}
