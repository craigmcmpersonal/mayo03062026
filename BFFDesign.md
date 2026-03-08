# Backend for Frontend (BFF) Design

## Overview

The BFF is a Go HTTP server that sits between the Component 1 SPA and the supplemental OIDC provider (Component 2). The SPA performs primary authentication with Entra External ID directly via the reverse proxy using native authentication APIs. The BFF's responsibilities begin after the SPA obtains token 1 from Entra External ID.

## Role of the BFF

1. Accept and validate token 1 from the SPA after native authentication.
2. Create a secure, server-side session backed by an HTTP-only cookie.
3. Determine whether supplemental claims from Component 2 are required.
4. Orchestrate the OIDC authorization code flow with Component 2 to obtain supplemental claims.
5. Merge supplemental claims into the session.
6. Serve the SPA's static assets.
7. Provide session-aware API endpoints for normal app usage.

## Authentication Flow (BFF Perspective)

```
SPA authenticates with Entra External ID via reverse proxy (no BFF involvement)
    |
    v
SPA sends token 1 to BFF  -->  POST /api/session
    |
    v
BFF validates token 1, creates provisional session, sets HTTP-only cookie
    |
    v
SPA checks session status  -->  GET /api/session/status
    |
    v
BFF determines supplemental claims are needed, responds with redirect target
    |
    v
SPA redirects browser to Component 2 authorize endpoint
    (includes id_token_hint derived from token 1)
    |
    v
User interacts with Component 2
    |
    v
Component 2 redirects to BFF callback  -->  GET /api/callback/supplemental?code=...
    |
    v
BFF redeems code at Component 2 token endpoint for token 2
BFF validates token 2
BFF correlates token 1 identity with token 2 identity
BFF merges supplemental claims into session
    |
    v
BFF redirects browser to SPA home (/)
    |
    v
SPA makes API calls with session cookie  -->  GET /api/user
BFF reads merged identity context from session, returns authorized response
```

## HTTP Endpoints

### POST /api/session

Establishes a provisional server-side session after the SPA completes native authentication.

**Request body** (JSON):
```json
{
  "id_token": "<token 1 id_token from Entra External ID>",
  "access_token": "<token 1 access_token from Entra External ID>"
}
```

**Processing:**
1. Validate the id_token signature and claims (issuer, audience, expiration).
2. Extract the subject identifier and relevant claims from the id_token.
3. Create a server-side session record containing the primary identity claims.
4. Mark the session as provisional (supplemental claims not yet obtained).
5. Generate a session identifier.
6. Return a secure, HTTP-only, SameSite=Lax cookie containing the session identifier.

**Response** (200):
```json
{
  "session_status": "provisional",
  "subject": "<sub claim from token 1>"
}
```

### GET /api/session/status

Returns the current session status and, if supplemental claims are needed, the information the SPA needs to redirect to Component 2.

**Processing:**
1. Read the session cookie.
2. Look up the session record.
3. If the session already has supplemental claims merged, return status "complete".
4. If supplemental claims are still needed, build the Component 2 authorization URL with:
   - `response_type=code`
   - `client_id=<BFF's client ID at Component 2>`
   - `redirect_uri=<BFF callback URL>`
   - `scope=openid`
   - `id_token_hint=<token 1 id_token>`
   - `state=<session-bound CSRF token>`
5. Return the authorization URL to the SPA.

**Response when supplemental claims are needed** (200):
```json
{
  "session_status": "provisional",
  "supplemental_authorization_url": "https://<component2>/authorize?response_type=code&client_id=...&redirect_uri=...&scope=openid&id_token_hint=...&state=..."
}
```

**Response when session is complete** (200):
```json
{
  "session_status": "complete",
  "supplemental_authorization_url": null
}
```

### GET /api/callback/supplemental

Receives the authorization code from Component 2 after the user completes the supplemental interaction.

**Query parameters:**
- `code` - the authorization code from Component 2
- `state` - the CSRF state parameter

**Processing:**
1. Read the session cookie.
2. Look up the session record.
3. Validate the `state` parameter against the session-bound CSRF token.
4. Exchange the authorization code for token 2 at Component 2's token endpoint (server-to-server POST).
5. Validate token 2 (signature, issuer, audience, expiration).
6. Correlate the identity in token 1 with the identity in token 2 (verify the subject matches or is linked).
7. Extract supplemental claims from token 2.
8. Merge supplemental claims into the session record.
9. Update session status to "complete".
10. Redirect the browser to the SPA home page (`/`).

**Response:** 302 redirect to `/`

### GET /api/user

Returns the merged identity context for the authenticated user.

**Processing:**
1. Read the session cookie.
2. Look up the session record.
3. Return the merged identity claims (primary + supplemental).

**Response** (200):
```json
{
  "subject": "<sub>",
  "email": "<email from token 1>",
  "name": "<name from token 1>",
  "supplemental_claims": {
    "<claim_name>": "<claim_value>"
  }
}
```

### DELETE /api/session

Terminates the session.

**Processing:**
1. Read the session cookie.
2. Delete the session record.
3. Clear the session cookie.

**Response:** 204 No Content

### GET / (and all non-API paths)

Serves the SPA's static assets from the `dist` directory of the SinglePageApplication build output. All paths that do not match `/api/*` fall through to serving `index.html` (SPA client-side routing).

## Project Structure

```
RelyingParty/BackendForFrontend/
    cmd/
        server/
            main.go                  -- Entry point; wires dependencies, starts HTTP server
    internal/
        configuration/
            configuration.go         -- Strongly typed configuration loading and validation
        identity/
            token_validator.go       -- Token validation (signature, claims)
            identity_correlator.go   -- Correlates token 1 and token 2 identities
        oidc/
            supplemental_client.go   -- OIDC client for Component 2 (code exchange, token request)
        session/
            session.go               -- Session data structure
            session_store.go         -- In-memory session store (interface + implementation)
        handlers/
            session_handler.go       -- HTTP handler for /api/session and /api/session/status
            callback_handler.go      -- HTTP handler for /api/callback/supplemental
            user_handler.go          -- HTTP handler for /api/user
        middleware/
            session_middleware.go    -- Extracts and validates session cookie, attaches session to context
    go.mod
    go.sum
```

### Layer Separation

Following the coding guidelines, framework-dependent code is minimized:

- **`cmd/server/main.go`**: The only file that depends on `net/http` for server startup. It wires together configuration, session store, handlers, and middleware, then starts the server.
- **`internal/handlers/`**: These files depend on `net/http` for request/response types. Each handler function validates the request, extracts parameters, and delegates to the business logic layer. Handlers contain no business logic beyond request parsing and response formatting.
- **`internal/middleware/`**: Depends on `net/http` for middleware chaining. Extracts the session cookie and attaches the session to the request context.
- **`internal/identity/`**, **`internal/oidc/`**, **`internal/session/`**: Pure business logic with no dependency on `net/http`. These packages are independently testable.

### No External Web Framework

The BFF uses only the Go standard library (`net/http`, `net/http/httputil`, `encoding/json`, `crypto/*`, etc.). No third-party web framework (Gin, Echo, Chi, etc.) is needed because the routing is simple and the standard library's `http.ServeMux` (with Go 1.22+ method-based routing) is sufficient.

## Configuration

Configuration is loaded from environment variables, validated at startup, and bound to a strongly typed struct.

```go
type Configuration struct {
    ListeningPort                          int
    SessionCookieName                      string
    SessionCookieSecure                    bool

    EntraExternalIdentityIssuer            string
    EntraExternalIdentityAudience          string
    EntraExternalIdentityJwksUri           string

    SupplementalProviderAuthorizeEndpoint  string
    SupplementalProviderTokenEndpoint      string
    SupplementalProviderJwksUri            string
    SupplementalProviderClientIdentifier   string
    SupplementalProviderClientSecret       string
    SupplementalProviderRedirectUri        string

    SinglePageApplicationDistributionPath  string
}
```

| Environment Variable | Description |
|---|---|
| `BFF_LISTENING_PORT` | Port the BFF listens on (default: 8080) |
| `BFF_SESSION_COOKIE_NAME` | Name of the session cookie (default: `bff_session`) |
| `BFF_SESSION_COOKIE_SECURE` | Whether to set the Secure flag on the cookie (default: true) |
| `ENTRA_ISSUER` | Expected issuer of token 1 |
| `ENTRA_AUDIENCE` | Expected audience of token 1 (the SPA's client ID) |
| `ENTRA_JWKS_URI` | JWKS endpoint for token 1 signature validation |
| `SUPPLEMENTAL_AUTHORIZE_ENDPOINT` | Component 2 authorization endpoint |
| `SUPPLEMENTAL_TOKEN_ENDPOINT` | Component 2 token endpoint |
| `SUPPLEMENTAL_JWKS_URI` | Component 2 JWKS endpoint for token 2 validation |
| `SUPPLEMENTAL_CLIENT_ID` | BFF's client ID registered at Component 2 |
| `SUPPLEMENTAL_CLIENT_SECRET` | BFF's client secret at Component 2 |
| `SUPPLEMENTAL_REDIRECT_URI` | BFF's callback URL for Component 2 |
| `SPA_DIST_PATH` | Path to the SPA's built `dist` directory |

## Session Design

### Session Data Structure

```go
type Session struct {
    Identifier                  string
    Status                      string    // "provisional" or "complete"
    CreatedAt                   time.Time
    ExpiresAt                   time.Time

    PrimarySubject              string
    PrimaryIssuer               string
    PrimaryIdToken              string
    PrimaryClaims               map[string]interface{}

    SupplementalSubject         string
    SupplementalIssuer          string
    SupplementalClaims          map[string]interface{}

    CsrfState                   string
}
```

### Session Store

The session store is an interface, initially implemented as an in-memory store with a sync.RWMutex for thread safety. This can be swapped for Redis or another backing store later without changing the business logic.

```go
type SessionStore interface {
    Create(session Session) error
    FindByIdentifier(identifier string) (Session, bool)
    Update(session Session) error
    Delete(identifier string) error
}
```

### Session Cookie

- **Name**: Configurable (default `bff_session`)
- **Value**: The session identifier (a UUID)
- **HttpOnly**: true (not accessible to JavaScript)
- **Secure**: true in production
- **SameSite**: Lax
- **Path**: `/`
- **Max-Age**: 3600 seconds (1 hour, configurable)

## Security Considerations

1. **Token validation**: Token 1 is validated by verifying the JWT signature against the JWKS endpoint, checking issuer, audience, and expiration. Token 2 is validated similarly against Component 2's JWKS.
2. **CSRF protection**: The `state` parameter in the Component 2 authorization request is a cryptographically random value stored in the session. It is verified when the callback is received.
3. **Session cookie security**: HTTP-only, Secure, SameSite=Lax flags prevent common cookie theft vectors.
4. **Token storage**: Tokens are stored server-side in the session, never exposed to the browser after initial submission.
5. **Identity correlation**: The BFF verifies that the identity in token 2 corresponds to the identity in token 1 before merging claims, preventing token substitution attacks.
6. **No secrets in code**: All secrets (client secret, connection strings) come from environment variables.

## Dependencies

External Go modules:

| Module | Purpose |
|---|---|
| `github.com/golang-jwt/jwt/v5` | JWT parsing and validation |
| `github.com/MicahParks/keyfunc/v3` | JWKS fetching and caching for JWT signature verification |
| `github.com/google/uuid` | Session identifier generation |

All other functionality uses the Go standard library.

## SPA Integration Points

The SPA will need the following changes to integrate with the BFF:

1. **After native authentication succeeds**: The SPA dispatches a new action (e.g., `ACTION_SESSION_ESTABLISHING`) and calls `POST /api/session` with the tokens obtained from Entra External ID.
2. **After session establishment**: The SPA calls `GET /api/session/status` to determine if supplemental claims are needed. If the response includes a `supplemental_authorization_url`, the SPA redirects the browser to that URL.
3. **After returning from Component 2**: The browser hits the BFF callback directly (`/api/callback/supplemental`), which processes the code and redirects to `/`. The SPA loads, checks session status again, and finds it complete.
4. **Normal usage**: The SPA calls `GET /api/user` to get the merged identity context for display or business logic.
5. **Logout**: The SPA calls `DELETE /api/session` to terminate the server-side session.

## Testing Strategy

- **`internal/identity/`**: Unit tests with crafted JWTs and mock JWKS endpoints.
- **`internal/oidc/`**: Unit tests with an `httptest.Server` simulating Component 2's token endpoint.
- **`internal/session/`**: Unit tests for the in-memory session store (concurrent access, expiration).
- **`internal/handlers/`**: Integration tests using `httptest.Server` with injected mock dependencies.
- **End-to-end**: Manual or automated test with the real SPA, reverse proxy, and a stubbed Component 2.
