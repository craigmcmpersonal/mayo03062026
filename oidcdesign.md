# Design: Supplemental OIDC Provider (Component 2)

## Overview

A Go OIDC provider that acts as Component 2 in the supplemental claims scenario. The BFF (Backend for Frontend) is its relying party. Unlike the existing OIDC provider at `C:\code\oidc` (which federates with Entra External ID using hardcoded test users and a server-rendered login form), this provider serves a React SPA front-end that collects supplemental information from the user. The collected information becomes supplemental claims in the ID token returned to the BFF.

The existing OIDC provider's cryptography, discovery, authorization code store, and token generation packages can be reused with adaptation. The major new concerns are: `id_token_hint` validation on the authorize endpoint, an interaction session linking the authorization request to the SPA's data collection, internal API endpoints for the SPA, and SPA static file serving.

---

## How This Provider Differs from the Existing OIDC Provider

| Aspect | Existing Provider (`C:\code\oidc`) | This Provider (Component 2) |
|---|---|---|
| Relying party | Entra External ID | The BFF |
| User interaction | Server-rendered HTML login form (select a test user) | React SPA that collects supplemental information |
| User identity source | Hardcoded test users in `testdata/users.json` | `id_token_hint` from the BFF, validated against the BFF's Entra JWKS |
| ID token claims | Standard OIDC claims from test user records | Subject from the `id_token_hint` plus supplemental claims collected by the SPA |
| Front-end serving | None (inline HTML) | Static file server for the SPA `dist` directory |
| Internal API | `POST /login` (form submission selecting a user) | `POST /api/interaction/submit` (SPA submits collected data) and `GET /api/interaction` (SPA fetches interaction context) |
| Session management | Pending authorization store only | Pending authorization store plus an interaction session linking the authorization request to the SPA's data collection |

### What Can Be Reused Directly

- **`internal/cryptography/key_manager.go`**: RSA key generation, PEM persistence, self-signed certificate creation, JWKS building. Copy as-is.
- **`internal/configuration/environment_file.go`**: `.env` file parsing. Copy as-is.
- **`internal/oidc/code_store.go`**: Authorization code store (in-memory, single-use, expiring). Copy as-is.
- **`internal/oidc/discovery.go`**: Discovery document structure and builder. Copy with minor adaptation (different claims_supported list, possibly different scopes).
- **`internal/oidc/token.go`**: Token response builder and JWT signing. Adapt to include supplemental claims instead of hardcoded user claims.

### What Requires New Implementation

- **`id_token_hint` validation**: The authorize endpoint must accept and validate an `id_token_hint` JWT from the BFF, verifying it against Entra External ID's JWKS.
- **Interaction session store**: A new in-memory store linking a pending authorization to the SPA's data collection session, holding the validated hint identity and the supplemental data once submitted.
- **SPA API endpoints**: `GET /api/interaction` (SPA retrieves the user's name and context from the hint), `POST /api/interaction/submit` (SPA submits collected supplemental data), and the completion redirect.
- **SPA static file serving**: Serve the React SPA from the `dist` directory with client-side routing fallback.

---

## Architecture

```
+-------------------+       +-------------------+
|                   |       |                   |
|   BFF             | ----> |   Component 2     |
|   (Relying Party) | <---- |   Go OIDC Provider|
|                   |       |   + React SPA     |
+-------------------+       +-------------------+
```

The BFF redirects the user's browser to this provider's `/authorize` endpoint. The provider validates the `id_token_hint`, creates an interaction session, and serves the SPA. The SPA collects supplemental information, submits it to the provider's internal API, and the provider redirects the browser back to the BFF with an authorization code. The BFF then exchanges the code for an ID token containing the supplemental claims.

---

## Project Layout

```
Provider/
  BackEnd/
    cmd/
      server/
        main.go                       -- Entry point: load configuration, start HTTP server
    internal/
      configuration/
        configuration.go              -- Configuration loading from environment/file
        environment_file.go           -- .env file parsing (reused from existing provider)
      cryptography/
        key_manager.go                -- RSA key pair, certificate, JWKS (reused from existing provider)
      hint/
        hint_validator.go             -- id_token_hint JWT validation against Entra JWKS
      interaction/
        interaction.go                -- Interaction data structure
        interaction_store.go          -- In-memory interaction session store
      oidc/
        authorization.go              -- Authorization endpoint logic (with id_token_hint support)
        code_store.go                 -- Authorization code storage (reused from existing provider)
        discovery.go                  -- OIDC discovery document (adapted)
        token.go                      -- Token generation with supplemental claims (adapted)
      server/
        handlers.go                   -- HTTP handlers for OIDC endpoints
        interaction_handlers.go       -- HTTP handlers for SPA API endpoints
        spa.go                        -- SPA static file serving with fallback
        routes.go                     -- Route registration
    go.mod
    go.sum
    .env.example
  FrontEnd/                           -- Already implemented React SPA
    dist/                             -- Build output served by the Go server
    src/
      ...
```

### Separation of Concerns

Following the web service coding guidelines, only the `server` package imports `net/http`. All business logic in `hint`, `interaction`, `oidc`, and `cryptography` is independently testable without an HTTP server.

---

## Endpoints

### OIDC Endpoints (Called by the BFF)

#### 1. Discovery: `GET /.well-known/openid-configuration`

Returns the OIDC discovery document. Reused from the existing provider with adapted claims and scopes.

```json
{
  "issuer": "https://<provider-base-url>",
  "authorization_endpoint": "https://<provider-base-url>/authorize",
  "token_endpoint": "https://<provider-base-url>/token",
  "jwks_uri": "https://<provider-base-url>/.well-known/jwks.json",
  "response_types_supported": ["code"],
  "subject_types_supported": ["public"],
  "id_token_signing_alg_values_supported": ["RS256"],
  "scopes_supported": ["openid"],
  "token_endpoint_auth_methods_supported": ["client_secret_post"],
  "claims_supported": [
    "sub", "iss", "aud", "exp", "iat", "nonce",
    "given_name", "middle_name", "family_name", "suffix",
    "email", "phone_number", "phone_type"
  ]
}
```

#### 2. JWKS: `GET /.well-known/jwks.json`

Returns the JSON Web Key Set. Reused as-is from the existing provider.

#### 3. Authorization: `GET /authorize`

The BFF redirects the user's browser here.

**Query parameters:**

| Parameter | Required | Description |
|---|---|---|
| `client_id` | Yes | Must match the configured client ID |
| `redirect_uri` | Yes | The BFF's callback URL |
| `response_type` | Yes | Must be `code` |
| `scope` | Yes | Must include `openid` |
| `state` | Yes | Opaque value to echo back |
| `nonce` | Yes | Value to embed in the ID token |
| `id_token_hint` | Yes | The primary ID token (token 1) from Entra External ID |

**Behavior:**

1. Validate `client_id`, `response_type`, and `scope` (reuse validation logic from existing provider).
2. Validate the `id_token_hint` JWT:
   - Verify the signature against Entra External ID's JWKS (fetched and cached at startup or on first use).
   - Extract the subject (`sub`), name claims (`given_name`, `family_name`), and email from the hint.
   - Do NOT validate expiration on the hint (it may have been issued some time ago; the BFF has already validated it).
3. Create an interaction session containing:
   - The validated hint identity (subject, name, email).
   - The original authorization parameters (client ID, redirect URI, state, nonce, scope).
   - A unique interaction identifier (used as a cookie value for the SPA).
   - An expiration timestamp (fifteen minutes).
4. Set an HTTP-only interaction cookie on the response.
5. Redirect the browser to the SPA (302 to `/`).

**Error handling:**

- Invalid `client_id`, `response_type`, or `scope`: redirect to `redirect_uri` with `error` and `error_description` query parameters per RFC 6749 section 4.1.2.1.
- Invalid or missing `id_token_hint`: redirect to `redirect_uri` with `error=invalid_request` and `error_description` explaining the hint failure.
- If `redirect_uri` itself is invalid or missing, return an HTTP 400 error page (cannot redirect to an invalid URI).

#### 4. Token: `POST /token`

The BFF exchanges the authorization code for tokens (server-to-server call).

**Form parameters:**

| Parameter | Description |
|---|---|
| `grant_type` | Must be `authorization_code` |
| `code` | The authorization code |
| `redirect_uri` | Must match the original |
| `client_id` | Must match (sent via `client_secret_post`) |
| `client_secret` | Must match the configured secret |

**Behavior:**

1. Validate all parameters (reuse validation logic from existing provider).
2. Exchange the authorization code (look up in code store, verify not expired or reused, mark as used).
3. Look up the completed interaction session associated with the code to retrieve the supplemental claims and hint subject.
4. Build and sign an ID token (JWT) with:
   - Standard OIDC claims: `iss`, `sub`, `aud`, `exp`, `iat`, `nonce`.
   - The `sub` claim is the same subject from the `id_token_hint` (preserving identity correlation).
   - Supplemental claims collected by the SPA (e.g., `given_name`, `middle_name`, `family_name`, `suffix`, `email`, `phone_number`, `phone_type`).
5. Return the token response.

**Token Response:**

```json
{
  "access_token": "<opaque-string>",
  "token_type": "Bearer",
  "expires_in": 3600,
  "id_token": "<signed-jwt>"
}
```

### SPA API Endpoints (Called by the React SPA)

#### 5. Get Interaction Context: `GET /api/interaction`

The SPA calls this on load to retrieve the user's identity context (from the `id_token_hint`) so it can pre-populate form fields.

**Processing:**

1. Read the interaction cookie.
2. Look up the interaction session.
3. If no valid interaction session exists, return 401.
4. Return the hint identity claims.

**Response (200):**

```json
{
  "subject": "<sub from id_token_hint>",
  "given_name": "<given_name from hint, if present>",
  "family_name": "<family_name from hint, if present>",
  "email": "<email from hint, if present>"
}
```

#### 6. Submit Supplemental Information: `POST /api/interaction/submit`

The SPA submits the collected supplemental information.

**Request body (JSON):**

```json
{
  "given_name": "Jane",
  "middle_name": "Marie",
  "family_name": "Doe",
  "suffix": "Jr.",
  "email": "jane.doe@example.com",
  "phone_country_code": "+1",
  "phone_number": "5551234567",
  "phone_type": "mobile"
}
```

**Processing:**

1. Read the interaction cookie.
2. Look up the interaction session. If not found or expired, return 401.
3. Validate the submitted data (all required fields present and non-empty).
4. Store the supplemental claims in the interaction session.
5. Generate an authorization code via the code store, associated with this interaction.
6. Mark the interaction as complete.
7. Return a redirect URL containing the authorization code and state parameter.

**Response (200):**

```json
{
  "redirect_url": "<redirect_uri>?code=<authorization_code>&state=<state>"
}
```

The SPA then redirects the browser to this URL, which takes the user back to the BFF.

---

## Interaction Session

The interaction session is the key new concept. It bridges the OIDC authorization request (from the BFF) to the SPA's data collection, and ultimately to the authorization code and token issuance.

### Interaction Data Structure

```go
type Interaction struct {
    Identifier              string
    ExpiresAt               time.Time
    Status                  string    // "pending" or "complete"

    // From the authorization request
    ClientIdentifier        string
    RedirectUri             string
    State                   string
    Nonce                   string
    Scope                   string

    // From the validated id_token_hint
    HintSubject             string
    HintGivenName           string
    HintFamilyName          string
    HintEmail               string

    // Collected by the SPA
    SupplementalClaims      map[string]string

    // Set when complete
    AuthorizationCode       string
}
```

### Interaction Store

An in-memory map keyed by the interaction identifier, protected by a `sync.Mutex`. Entries expire after fifteen minutes.

```go
type InteractionStore interface {
    Store(interaction Interaction) error
    Retrieve(identifier string) (Interaction, error)
    Update(interaction Interaction) error
}
```

### Interaction Lifecycle

```
1. /authorize         -> Create interaction (status: pending)
                      -> Set interaction cookie
                      -> Redirect to SPA

2. GET /api/interaction -> SPA reads hint identity from interaction

3. POST /api/interaction/submit -> SPA submits supplemental data
                                -> Store supplemental claims in interaction
                                -> Generate authorization code
                                -> Mark interaction complete
                                -> Return redirect URL

4. SPA redirects browser -> Browser goes to BFF callback with code

5. POST /token        -> BFF exchanges code
                      -> Provider looks up interaction via code
                      -> Provider builds ID token with supplemental claims
                      -> Return token response
```

---

## Configuration

All configuration is provided via environment variables, with an optional `.env` file.

| Variable | Required | Description | Example |
|---|---|---|---|
| `PROVIDER_ISSUER` | Yes | The external URL for this provider | `https://abc123.ngrok-free.app` |
| `PROVIDER_CLIENT_ID` | Yes | The client ID the BFF uses | `supplemental-provider` |
| `PROVIDER_CLIENT_SECRET` | Yes | The client secret the BFF uses | `supersecret` |
| `PROVIDER_LISTEN_ADDRESS` | No | Local listen address (default `:8082`) | `:8082` |
| `PROVIDER_KEY_FILE` | No | Path to persist the RSA private key (PEM) | `./keys/signing.pem` |
| `PROVIDER_SPA_DIST_PATH` | Yes | Path to the SPA's built `dist` directory | `../FrontEnd/dist` |
| `PROVIDER_INTERACTION_COOKIE_NAME` | No | Name of the interaction cookie (default `provider_interaction`) | `provider_interaction` |
| `HINT_JWKS_URI` | Yes | JWKS endpoint for validating the `id_token_hint` | `https://login.microsoftonline.com/.../discovery/v2.0/keys` |
| `HINT_EXPECTED_ISSUER` | Yes | Expected issuer of the `id_token_hint` | `https://mayo02192026.ciamlogin.com/...` |
| `HINT_EXPECTED_AUDIENCE` | No | Expected audience of the `id_token_hint` (if empty, audience is not checked) | `fc7b16a6-...` |

```go
type Configuration struct {
    Issuer                      string
    ClientIdentifier            string
    ClientSecret                string
    ListenAddress               string
    KeyFilePath                 string
    SinglePageApplicationDistributionPath string
    InteractionCookieName       string
    HintJwksUri                 string
    HintExpectedIssuer          string
    HintExpectedAudience        string
}
```

---

## Cryptography

Identical to the existing provider:

- **RSA 2048-bit** key pair, generated or loaded from PEM file at startup.
- **Self-signed X.509 certificate** (one-year validity) for the `x5c` JWKS field.
- **RS256** signing for ID tokens.
- **`kid`**: SHA-256 thumbprint of the certificate, base64url-encoded.

---

## ID Token Claims

The ID token issued by this provider contains the subject from the `id_token_hint` and the supplemental claims collected by the SPA.

| Claim | Source | Description |
|---|---|---|
| `iss` | Configuration | This provider's issuer URL |
| `sub` | `id_token_hint` | Same subject as the primary identity (enables correlation at the BFF) |
| `aud` | Authorization request | The BFF's client ID |
| `exp` | Generated | Current time plus one hour |
| `iat` | Generated | Current time |
| `nonce` | Authorization request | The nonce from the BFF's authorization request |
| `given_name` | SPA form | User's first name |
| `middle_name` | SPA form | User's middle name |
| `family_name` | SPA form | User's last name |
| `suffix` | SPA form | User's name suffix |
| `email` | SPA form | User's email address |
| `phone_number` | SPA form | User's phone number (with country code) |
| `phone_type` | SPA form | Type of phone (mobile, home, work) |

---

## SPA Static File Serving

The Go server serves the React SPA's built `dist` directory. A custom handler serves `index.html` for any path that does not match a real static file, enabling client-side routing. API paths (`/api/*`) and OIDC paths (`/.well-known/*`, `/authorize`, `/token`) are handled by their respective handlers and are not affected by the SPA fallback.

---

## Error Handling

### OIDC Endpoints

- **Authorization endpoint errors**: Redirect to `redirect_uri` with `error` and `error_description` query parameters per RFC 6749 section 4.1.2.1. If `redirect_uri` is invalid, return HTTP 400.
- **Token endpoint errors**: Return JSON `{"error": "...", "error_description": "..."}` with appropriate HTTP status codes (400 for invalid requests, 401 for invalid client credentials) per RFC 6749 section 5.2.

### SPA API Endpoints

- **401**: No valid interaction session (expired or missing cookie).
- **400**: Invalid or incomplete submission data.
- **500**: Unexpected server errors.

---

## Security Considerations

1. **`id_token_hint` validation**: The hint is validated against Entra External ID's JWKS to ensure it was genuinely issued by Entra. Expiration is not checked (the BFF already validated it when creating the session).
2. **Interaction cookie**: HTTP-only, SameSite=Lax, Secure in production. Prevents JavaScript access and limits cross-site usage.
3. **Authorization code**: Cryptographically random, single-use, five-minute expiration.
4. **Subject preservation**: The `sub` claim in the issued ID token matches the `sub` from the `id_token_hint`, allowing the BFF to correlate token 1 and token 2 identities.
5. **No secrets in code**: All secrets come from environment variables.
6. **CSRF**: The `state` parameter from the BFF's authorization request is echoed back in the redirect, and the BFF validates it.

---

## Dependencies

| Dependency | Purpose |
|---|---|
| `github.com/golang-jwt/jwt/v5` | JWT creation, signing, and parsing |
| `github.com/MicahParks/keyfunc/v3` | JWKS fetching and caching for `id_token_hint` validation |
| Standard library | Everything else (`net/http`, `crypto/*`, `encoding/json`, `log/slog`, etc.) |

---

## Authorization Flow (Sequence)

```
BFF              Browser          Component 2 (this)       Entra JWKS
 |                  |                    |                      |
 |-- 1. Redirect -->|                    |                      |
 |   (to /authorize with id_token_hint)  |                      |
 |                  |                    |                      |
 |                  |-- 2. GET /authorize?client_id=...         |
 |                  |    &redirect_uri=...&response_type=code   |
 |                  |    &scope=openid&state=...&nonce=...      |
 |                  |    &id_token_hint=<token1>                |
 |                  |                    |                      |
 |                  |                    |-- 3. Fetch JWKS ---->|
 |                  |                    |<--- JWKS keys -------|
 |                  |                    |                      |
 |                  |                    |-- 4. Validate hint   |
 |                  |                    |   Extract sub, name  |
 |                  |                    |   Create interaction  |
 |                  |                    |                      |
 |                  |<-- 5. Set interaction cookie               |
 |                  |    302 Redirect to / (SPA)                |
 |                  |                    |                      |
 |                  |-- 6. GET / ------->|                      |
 |                  |<-- SPA HTML/JS ----|                      |
 |                  |                    |                      |
 |                  |-- 7. GET /api/interaction                 |
 |                  |<-- {subject, given_name, ...}             |
 |                  |                    |                      |
 |     User fills out form in SPA       |                      |
 |                  |                    |                      |
 |                  |-- 8. POST /api/interaction/submit         |
 |                  |    {given_name, middle_name, ...}         |
 |                  |                    |                      |
 |                  |                    |-- 9. Store claims    |
 |                  |                    |   Generate auth code  |
 |                  |                    |   Mark complete       |
 |                  |                    |                      |
 |                  |<-- {redirect_url: <redirect_uri>?code=...&state=...}
 |                  |                    |                      |
 |                  |-- 10. Follow redirect_url                 |
 |<-- 11. GET /api/callback/supplemental?code=...&state=...    |
 |                  |                    |                      |
 |-- 12. POST /token (server-to-server)  |                      |
 |   grant_type=authorization_code       |                      |
 |   code=...&client_id=...&client_secret=...                  |
 |                  |                    |                      |
 |                  |        13. Exchange code                  |
 |                  |            Look up interaction             |
 |                  |            Build ID token with             |
 |                  |            supplemental claims             |
 |                  |                    |                      |
 |<-- 14. {id_token, access_token} ------|                      |
 |                  |                    |                      |
 |  15. Validate token 2                 |                      |
 |      Correlate sub with token 1       |                      |
 |      Merge supplemental claims        |                      |
 |      into session                     |                      |
 |                  |                    |                      |
 |-- 16. 302 Redirect to SPA home       |                      |
```

---

## In-Memory State

Three in-memory maps with expiring entries:

1. **Interaction sessions**: Keyed by a random interaction identifier. Stores the authorization request parameters, validated hint identity, supplemental claims (once submitted), and status. Expires after fifteen minutes.

2. **Authorization codes**: Keyed by the code string. Stores `client_id`, `redirect_uri`, `nonce`, interaction identifier, `used` flag. Expires after five minutes. Single use. (Reused from the existing provider, adapted to reference an interaction identifier instead of a user identifier.)

3. **No pending authorization store needed**: Unlike the existing provider (which has a two-step authorize-then-login flow), this provider creates the interaction session directly on `/authorize` and does not need a separate pending authorization store. The interaction session serves both purposes.

---

## Testing Strategy

### Unit Tests (no HTTP server)

- **`internal/configuration/`**: Configuration loading, environment variable parsing, defaults, missing required fields.
- **`internal/cryptography/`**: Key generation, PEM round-trip, certificate creation, JWKS structure (including `x5c`), `kid` computation. (Reuse tests from existing provider.)
- **`internal/hint/`**: `id_token_hint` validation with a test JWKS server — valid hint, wrong issuer, invalid signature, malformed token.
- **`internal/interaction/`**: Interaction store — create/retrieve/update, expiration, retrieve nonexistent.
- **`internal/oidc/`**: Authorization request validation (including `id_token_hint` presence), code store (reuse tests), token construction with supplemental claims (decode JWT, verify all claims), discovery document structure.

### Integration Tests (with HTTP server)

- Full flow end-to-end:
  1. `GET /.well-known/openid-configuration` — validate structure.
  2. `GET /authorize` with valid parameters and a crafted `id_token_hint` — verify redirect to SPA and interaction cookie.
  3. `GET /api/interaction` with the interaction cookie — verify hint identity returned.
  4. `POST /api/interaction/submit` with supplemental data — verify redirect URL returned with code and state.
  5. `POST /token` with the code — verify ID token contains supplemental claims and matching subject.
  6. `GET /.well-known/jwks.json` — verify ID token signature.
- Error cases: invalid client ID, missing `id_token_hint`, expired interaction, reused code, mismatched redirect URI, invalid client secret.

---

## Implementation Steps

Each step is scoped so that a single Claude Code agent session can complete it. Steps must be executed in order.

---

### Step 1: Project Skeleton, Configuration, and Cryptography

**Goal**: Establish the Go module, directory structure, configuration loading, and RSA key management.

**Tasks**:

1. Create the directory tree under `Provider/BackEnd/`:
   - `cmd/server/`
   - `internal/configuration/`
   - `internal/cryptography/`
   - `internal/hint/`
   - `internal/interaction/`
   - `internal/oidc/`
   - `internal/server/`
2. Initialize the Go module (`go mod init github.com/mayo03062026/provider/backend`).
3. Copy and adapt `internal/configuration/environment_file.go` from the existing provider.
4. Implement `internal/configuration/configuration.go`:
   - Define the `Configuration` struct with all fields from this design.
   - Implement `LoadConfiguration()` that reads from environment variables, applies defaults (`ListenAddress` defaults to `:8082`, `InteractionCookieName` defaults to `provider_interaction`), and validates required fields.
5. Copy `internal/cryptography/key_manager.go` from the existing provider (no changes needed).
6. Unit tests for configuration (valid, missing required, defaults) and cryptography (reuse from existing provider).

**No HTTP server yet.**

---

### Step 2: Hint Validator, Discovery, and JWKS Endpoint

**Goal**: Implement `id_token_hint` validation, the discovery document, the JWKS endpoint, and the HTTP server skeleton.

**Tasks**:

1. Add dependencies: `go get github.com/golang-jwt/jwt/v5 github.com/MicahParks/keyfunc/v3`.
2. Implement `internal/hint/hint_validator.go`:
   - Define a `HintValidationParameters` struct with fields: `JwksUri`, `ExpectedIssuer`, `ExpectedAudience` (optional).
   - Define a `ValidatedHint` struct with fields: `Subject`, `GivenName`, `FamilyName`, `Email`.
   - Implement `NewHintValidator(parameters HintValidationParameters) (*HintValidator, error)` — initializes the JWKS keyfunc.
   - Implement `ValidateHint(rawToken string) (ValidatedHint, error)` — parses and validates the JWT (signature, issuer, optionally audience), extracts identity claims. Does NOT check expiration.
3. Implement `internal/oidc/discovery.go` — adapted discovery document with supplemental claims in `claims_supported`.
4. Implement `internal/server/routes.go` — register `GET /.well-known/openid-configuration` and `GET /.well-known/jwks.json`.
5. Implement `internal/server/handlers.go` — discovery and JWKS handlers.
6. Implement `cmd/server/main.go` — wire configuration, key manager, discovery, JWKS, and start HTTP server.
7. Unit tests for hint validation (valid hint, wrong issuer, invalid signature, malformed token) and discovery document.
8. Integration test: fetch discovery and JWKS, validate structure.

---

### Step 3: Interaction Store and Authorization Endpoint

**Goal**: Implement the interaction session store and the authorization endpoint that validates the `id_token_hint` and creates an interaction.

**Tasks**:

1. Implement `internal/interaction/interaction.go`:
   - Define the `Interaction` struct with all fields from this design.
   - Define constants for status values: `INTERACTION_STATUS_PENDING` and `INTERACTION_STATUS_COMPLETE`.
2. Implement `internal/interaction/interaction_store.go`:
   - In-memory map with `sync.Mutex`.
   - Methods: `Store`, `Retrieve`, `Update`.
   - Fifteen-minute expiration checked on retrieval.
3. Implement `internal/oidc/authorization.go`:
   - `AuthorizationRequest` struct including `IdTokenHint` field.
   - `ValidateAuthorizationRequest` — validates `client_id`, `response_type`, `scope`, and requires `id_token_hint` to be present.
4. Add `GET /authorize` route and handler:
   - Parse query parameters.
   - Validate authorization request.
   - Validate `id_token_hint` using the hint validator.
   - Create an interaction session.
   - Set the interaction cookie.
   - Redirect to `/` (the SPA).
5. Unit tests for interaction store (create, retrieve, update, expiration, concurrent access) and authorization request validation.
6. Integration test: `GET /authorize` with valid parameters and a crafted hint — verify redirect and cookie.

---

### Step 4: SPA API Endpoints and SPA Static File Serving

**Goal**: Implement the SPA's API endpoints and static file serving.

**Tasks**:

1. Implement `internal/server/interaction_handlers.go`:
   - `GET /api/interaction` handler: read interaction cookie, look up interaction, return hint identity.
   - `POST /api/interaction/submit` handler: read interaction cookie, look up interaction, validate and store supplemental claims, generate authorization code, mark interaction complete, return redirect URL.
2. Copy and adapt `internal/oidc/code_store.go` from the existing provider. Adapt the `AuthorizationCode` struct to reference an interaction identifier instead of a user identifier.
3. Implement `internal/server/spa.go`:
   - SPA static file server using `http.FileServer`.
   - Fallback to `index.html` for paths that do not match real files.
   - Exclude `/api/*`, `/.well-known/*`, `/authorize`, and `/token` from fallback.
4. Register routes for SPA API endpoints and the SPA static file server.
5. Unit tests for interaction handlers (valid interaction, no cookie, expired interaction, valid submission, incomplete submission).
6. Integration test: full SPA API flow — authorize, get interaction, submit, verify redirect URL.

---

### Step 5: Token Endpoint and Full Flow

**Goal**: Implement the token endpoint and verify the complete authorization code flow.

**Tasks**:

1. Implement `internal/oidc/token.go` — adapted from existing provider:
   - `TokenRequest`, `ValidateTokenRequest` (reuse).
   - `BuildIdentityToken` — takes the interaction's supplemental claims and hint subject instead of a hardcoded user. Includes supplemental claims as top-level JWT claims.
   - `BuildTokenResponse` (reuse).
2. Add `POST /token` route and handler.
3. Full integration test: walk through the entire flow:
   - Fetch discovery document.
   - `GET /authorize` with a crafted `id_token_hint` — capture interaction cookie.
   - `GET /api/interaction` — verify hint identity.
   - `POST /api/interaction/submit` with supplemental data — capture redirect URL with code.
   - `POST /token` with the code — receive token response.
   - Verify ID token signature against JWKS.
   - Verify all claims: `sub` matches hint subject, supplemental claims present.
   - Error paths: reused code fails, invalid client secret fails, mismatched redirect URI fails.

---

### Step 6: Polish, Logging, and Documentation

**Goal**: Add structured logging, finalize error handling, and write documentation.

**Tasks**:

1. Add structured logging via `log/slog` at key points: startup, incoming requests, authorization, hint validation, interaction lifecycle, token exchanges, errors.
2. Ensure all OIDC error responses comply with RFC 6749.
3. Graceful shutdown on SIGINT/SIGTERM.
4. Create `.env.example` with placeholder values.
5. Write `Provider/BackEnd/README.md` covering: what this is, prerequisites, configuration, running, testing.
6. Run `go vet ./...` and `go test ./...`, fix any issues.

---

## Non-Goals

- Production security (no rate limiting, no TLS termination).
- Refresh tokens (the BFF does not need them from this provider).
- UserInfo endpoint (the BFF reads all claims from the ID token).
- PKCE (the BFF-to-provider channel uses `client_secret_post`).
- Access token introspection or revocation.
- Database persistence (in-memory is sufficient for this demonstration).
