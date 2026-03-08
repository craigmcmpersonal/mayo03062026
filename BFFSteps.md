# BFF Implementation Steps

Each step is scoped so that a single Claude Code agent session can complete it, including writing the code and its tests. Steps are ordered by dependency: later steps depend on artifacts produced by earlier steps.

---

## Step 1: Project Scaffolding and Configuration

**Goal**: Create the Go module, directory structure, and configuration package.

**Inputs**: BFFDesign.md (Project Structure, Configuration sections)

**Tasks**:
1. Create the directory tree under `RelyingParty/BackendForFrontend/`:
   - `cmd/server/`
   - `internal/configuration/`
   - `internal/identity/`
   - `internal/oidc/`
   - `internal/session/`
   - `internal/handlers/`
   - `internal/middleware/`
2. Initialize the Go module (`go mod init`). The module path should be `github.com/mayo03062026/relying-party/backend-for-frontend`.
3. Implement `internal/configuration/configuration.go`:
   - Define the `Configuration` struct with all fields from the design (ListeningPort, SessionCookieName, SessionCookieSecure, EntraExternalIdentityIssuer, EntraExternalIdentityAudience, EntraExternalIdentityJwksUri, SupplementalProviderAuthorizeEndpoint, SupplementalProviderTokenEndpoint, SupplementalProviderJwksUri, SupplementalProviderClientIdentifier, SupplementalProviderClientSecret, SupplementalProviderRedirectUri, SinglePageApplicationDistributionPath).
   - Implement a `LoadConfiguration()` function that reads from environment variables, applies defaults (port 8080, cookie name `bff_session`, cookie secure true), and validates that all required values are present.
   - Return a meaningful error if any required environment variable is missing.
4. Write `internal/configuration/configuration_test.go` with tests covering:
   - Successful loading with all variables set.
   - Default values applied when optional variables are absent.
   - Error returned when required variables are missing.
5. Create a minimal `cmd/server/main.go` that calls `LoadConfiguration()` and prints the loaded configuration, then exits. This placeholder will be expanded in later steps.
6. Run `go mod tidy` to resolve dependencies.

**Outputs**: A compilable Go module with configuration loading, validation, and tests passing.

---

## Step 2: Session Data Structure and In-Memory Session Store

**Goal**: Implement the session data model and the in-memory session store with full test coverage.

**Inputs**: BFFDesign.md (Session Design section)

**Tasks**:
1. Implement `internal/session/session.go`:
   - Define the `Session` struct with all fields from the design (Identifier, Status, CreatedAt, ExpiresAt, PrimarySubject, PrimaryIssuer, PrimaryIdToken, PrimaryClaims, SupplementalSubject, SupplementalIssuer, SupplementalClaims, CsrfState).
   - Define constants for session status values: `SESSION_STATUS_PROVISIONAL` and `SESSION_STATUS_COMPLETE`.
2. Implement `internal/session/session_store.go`:
   - Define the `SessionStore` interface with methods: `Create(session Session) error`, `FindByIdentifier(identifier string) (Session, bool)`, `Update(session Session) error`, `Delete(identifier string) error`.
   - Implement `InMemorySessionStore` struct with a `sync.RWMutex` and a `map[string]Session`.
   - Implement a constructor `NewInMemorySessionStore() SessionStore`.
   - `Create` returns an error if a session with the same identifier already exists.
   - `FindByIdentifier` returns the session and true if found, or a zero-value Session and false if not.
   - `Update` returns an error if the session does not exist.
   - `Delete` returns an error if the session does not exist.
3. Write `internal/session/session_store_test.go` with tests covering:
   - Create and retrieve a session.
   - Create duplicate returns error.
   - Update an existing session.
   - Update a nonexistent session returns error.
   - Delete an existing session.
   - Delete a nonexistent session returns error.
   - FindByIdentifier for a nonexistent session returns false.
   - Concurrent Create/FindByIdentifier/Update/Delete operations do not race (run with `-race`).

**Outputs**: Session package compiles and all tests pass, including under the race detector.

---

## Step 3: Token Validation

**Goal**: Implement JWT validation for both Entra External ID tokens (token 1) and supplemental provider tokens (token 2).

**Inputs**: BFFDesign.md (Security Considerations section, Dependencies section)

**Tasks**:
1. Add dependencies: `go get github.com/golang-jwt/jwt/v5 github.com/MicahParks/keyfunc/v3`.
2. Implement `internal/identity/token_validator.go`:
   - Define a `TokenValidationParameters` struct with fields: Issuer (string), Audience (string), JwksUri (string).
   - Define a `ValidatedToken` struct with fields: Subject (string), Issuer (string), Claims (map[string]interface{}), RawToken (string).
   - Implement a `TokenValidator` struct that holds a `TokenValidationParameters` and a cached JWKS keyfunc.
   - Implement a constructor `NewTokenValidator(parameters TokenValidationParameters) (*TokenValidator, error)` that initializes the JWKS keyfunc from the JwksUri.
   - Implement a `ValidateToken(rawToken string) (ValidatedToken, error)` method that:
     - Parses the JWT and verifies the signature using the JWKS.
     - Validates the issuer matches the expected issuer.
     - Validates the audience contains the expected audience.
     - Validates the token is not expired.
     - Extracts the subject and all claims.
     - Returns a `ValidatedToken` or an error with a meaningful message.
3. Write `internal/identity/token_validator_test.go` with tests covering:
   - Valid token passes validation (use a test JWKS server via `httptest.Server` and craft a signed JWT).
   - Token with wrong issuer is rejected.
   - Token with wrong audience is rejected.
   - Expired token is rejected.
   - Token with invalid signature is rejected.
   - Malformed token string is rejected.

**Outputs**: Token validator compiles and all tests pass.

---

## Step 4: Identity Correlation

**Goal**: Implement the logic that verifies token 1 and token 2 belong to the same user.

**Inputs**: BFFDesign.md (Security Considerations, item 5)

**Tasks**:
1. Implement `internal/identity/identity_correlator.go`:
   - Define an `IdentityCorrelationResult` struct with fields: Correlated (bool), Reason (string).
   - Implement a `CorrelateIdentities(primaryToken ValidatedToken, supplementalToken ValidatedToken) IdentityCorrelationResult` function that:
     - Compares the subject claims. If the subjects match, correlation succeeds.
     - If subjects do not match, checks whether the supplemental token contains a claim that references the primary subject (e.g., a `primary_subject` or `linked_subject` claim). If found and matching, correlation succeeds.
     - Otherwise, correlation fails with a descriptive reason.
2. Write `internal/identity/identity_correlator_test.go` with tests covering:
   - Matching subjects correlate successfully.
   - Non-matching subjects with a valid linking claim correlate successfully.
   - Non-matching subjects with no linking claim fail correlation.
   - Empty subject in either token fails correlation.

**Outputs**: Identity correlator compiles and all tests pass.

---

## Step 5: Supplemental OIDC Client

**Goal**: Implement the OIDC client that exchanges an authorization code at Component 2's token endpoint.

**Inputs**: BFFDesign.md (HTTP Endpoints - GET /api/callback/supplemental, Configuration section)

**Tasks**:
1. Implement `internal/oidc/supplemental_client.go`:
   - Define a `SupplementalProviderConfiguration` struct with fields: AuthorizeEndpoint (string), TokenEndpoint (string), ClientIdentifier (string), ClientSecret (string), RedirectUri (string).
   - Define a `TokenExchangeResult` struct with fields: IdToken (string), AccessToken (string).
   - Implement a `SupplementalClient` struct that holds a `SupplementalProviderConfiguration` and an `*http.Client`.
   - Implement a constructor `NewSupplementalClient(configuration SupplementalProviderConfiguration) *SupplementalClient`.
   - Implement an `ExchangeCodeForToken(authorizationCode string) (TokenExchangeResult, error)` method that:
     - Builds a POST request to the token endpoint with parameters: `grant_type=authorization_code`, `code`, `client_id`, `client_secret`, `redirect_uri`.
     - Content-Type is `application/x-www-form-urlencoded`.
     - Parses the JSON response to extract `id_token` and `access_token`.
     - Returns a meaningful error if the HTTP request fails or the response indicates an error.
   - Implement a `BuildAuthorizationUrl(idTokenHint string, csrfState string) string` method that:
     - Constructs the authorization URL with query parameters: `response_type=code`, `client_id`, `redirect_uri`, `scope=openid`, `id_token_hint`, `state`.
2. Write `internal/oidc/supplemental_client_test.go` with tests covering:
   - Successful code exchange against an `httptest.Server` that returns a valid token response.
   - Code exchange with an error response from the token endpoint.
   - Code exchange with a network error.
   - BuildAuthorizationUrl produces a correctly formatted URL with all expected query parameters.

**Outputs**: Supplemental OIDC client compiles and all tests pass.

---

## Step 6: Session Middleware

**Goal**: Implement middleware that extracts the session cookie, looks up the session, and attaches it to the request context.

**Inputs**: BFFDesign.md (Session Cookie section, Project Structure - middleware)

**Tasks**:
1. Implement `internal/middleware/session_middleware.go`:
   - Define a context key type and a package-level context key for the session.
   - Implement `SessionFromContext(context context.Context) (session.Session, bool)` to retrieve the session from the context.
   - Implement `NewSessionMiddleware(sessionStore session.SessionStore, cookieName string) func(http.Handler) http.Handler` that returns a middleware function:
     - Reads the cookie by the configured name.
     - If no cookie is present, the request proceeds without a session in the context (some endpoints like POST /api/session do not require an existing session).
     - If the cookie is present, looks up the session in the store. If found, attaches it to the context. If not found (expired or deleted), the request proceeds without a session.
2. Write `internal/middleware/session_middleware_test.go` with tests covering:
   - Request with a valid session cookie attaches the session to the context.
   - Request with no cookie proceeds without a session in the context.
   - Request with a cookie referencing a nonexistent session proceeds without a session in the context.
   - SessionFromContext returns false when no session is in the context.

**Outputs**: Session middleware compiles and all tests pass.

---

## Step 7: Session Establishment Handler (POST /api/session)

**Goal**: Implement the handler that accepts token 1 from the SPA, validates it, and creates a provisional session.

**Inputs**: BFFDesign.md (POST /api/session endpoint), Step 2 (session store), Step 3 (token validator)

**Tasks**:
1. Add dependency: `go get github.com/google/uuid`.
2. Implement `internal/handlers/session_handler.go`:
   - Define request/response types for POST /api/session:
     - `SessionEstablishmentRequest` with fields: IdToken (string), AccessToken (string).
     - `SessionEstablishmentResponse` with fields: SessionStatus (string), Subject (string).
   - Implement `NewSessionEstablishmentHandler(sessionStore session.SessionStore, tokenValidator *identity.TokenValidator, cookieName string, cookieSecure bool) http.HandlerFunc` that:
     - Rejects non-POST requests with 405.
     - Parses the JSON request body.
     - Validates the id_token using the token validator.
     - Creates a Session struct with a new UUID identifier, status provisional, primary identity fields populated from the validated token, and a generated CSRF state.
     - Stores the session in the session store.
     - Sets the session cookie on the response (HttpOnly, Secure per config, SameSite=Lax, Path=/).
     - Returns the JSON response with session status and subject.
     - Returns 400 for invalid request bodies.
     - Returns 401 for token validation failures.
3. Write `internal/handlers/session_handler_test.go` with tests covering:
   - Successful session establishment with a valid token (use a mock token validator or a test JWKS server).
   - Invalid JSON body returns 400.
   - Token validation failure returns 401.
   - Non-POST method returns 405.
   - Response sets the expected cookie attributes.
   - Response body contains the correct session status and subject.

**Outputs**: Session establishment handler compiles and all tests pass.

---

## Step 8: Session Status Handler (GET /api/session/status)

**Goal**: Implement the handler that returns the session status and, if needed, the supplemental authorization URL.

**Inputs**: BFFDesign.md (GET /api/session/status endpoint), Step 5 (supplemental client), Step 6 (session middleware)

**Tasks**:
1. Add to `internal/handlers/session_handler.go` (or a clearly separated section):
   - Define `SessionStatusResponse` with fields: SessionStatus (string), SupplementalAuthorizationUrl (*string, nullable).
   - Implement `NewSessionStatusHandler(supplementalClient *oidc.SupplementalClient, sessionStore session.SessionStore) http.HandlerFunc` that:
     - Rejects non-GET requests with 405.
     - Extracts the session from the request context (via session middleware).
     - If no session is found, returns 401.
     - If the session status is complete, returns status "complete" with a null authorization URL.
     - If the session status is provisional, calls `supplementalClient.BuildAuthorizationUrl` with the session's PrimaryIdToken and CsrfState, then returns status "provisional" with the authorization URL.
2. Write tests in `internal/handlers/session_handler_test.go` covering:
   - Provisional session returns the authorization URL.
   - Complete session returns null authorization URL.
   - No session in context returns 401.
   - Non-GET method returns 405.

**Outputs**: Session status handler compiles and all tests pass.

---

## Step 9: Supplemental Callback Handler (GET /api/callback/supplemental)

**Goal**: Implement the handler that receives the authorization code from Component 2, exchanges it for token 2, validates it, correlates identities, and merges supplemental claims.

**Inputs**: BFFDesign.md (GET /api/callback/supplemental endpoint), Steps 3-6

**Tasks**:
1. Implement `internal/handlers/callback_handler.go`:
   - Implement `NewSupplementalCallbackHandler(supplementalClient *oidc.SupplementalClient, supplementalTokenValidator *identity.TokenValidator, sessionStore session.SessionStore) http.HandlerFunc` that:
     - Rejects non-GET requests with 405.
     - Extracts the session from the request context.
     - If no session is found, returns 401.
     - Reads `code` and `state` query parameters.
     - Validates the `state` parameter against the session's CsrfState. Returns 403 if mismatched.
     - Calls `supplementalClient.ExchangeCodeForToken(code)`. Returns 502 on failure.
     - Validates the supplemental id_token using the supplemental token validator. Returns 502 on failure.
     - Calls `identity.CorrelateIdentities` with the primary and supplemental validated tokens. Returns 403 if correlation fails.
     - Updates the session: sets SupplementalSubject, SupplementalIssuer, SupplementalClaims from the validated supplemental token, and sets Status to complete.
     - Calls `sessionStore.Update`.
     - Responds with 302 redirect to `/`.
2. Write `internal/handlers/callback_handler_test.go` with tests covering:
   - Successful callback flow: valid state, successful code exchange, valid token 2, identities correlate, session updated, 302 redirect.
   - Missing session returns 401.
   - CSRF state mismatch returns 403.
   - Code exchange failure returns 502.
   - Token 2 validation failure returns 502.
   - Identity correlation failure returns 403.
   - Non-GET method returns 405.

**Outputs**: Supplemental callback handler compiles and all tests pass.

---

## Step 10: User Handler (GET /api/user) and Session Deletion Handler (DELETE /api/session)

**Goal**: Implement the handler that returns the merged identity context and the handler that terminates the session.

**Inputs**: BFFDesign.md (GET /api/user and DELETE /api/session endpoints), Step 6 (session middleware)

**Tasks**:
1. Implement `internal/handlers/user_handler.go`:
   - Define `UserResponse` with fields: Subject (string), PrimaryClaims (map[string]interface{}), SupplementalClaims (map[string]interface{}), SessionStatus (string).
   - Implement `NewUserHandler() http.HandlerFunc` that:
     - Rejects non-GET requests with 405.
     - Extracts the session from the request context.
     - If no session is found, returns 401.
     - Constructs and returns the UserResponse from the session's primary and supplemental claims.
2. Add to `internal/handlers/session_handler.go`:
   - Implement `NewSessionDeletionHandler(sessionStore session.SessionStore, cookieName string) http.HandlerFunc` that:
     - Rejects non-DELETE requests with 405.
     - Extracts the session from the request context.
     - If no session is found, returns 401.
     - Deletes the session from the store.
     - Clears the session cookie (sets Max-Age to -1).
     - Returns 204 No Content.
3. Write tests covering:
   - GET /api/user with a complete session returns all claims.
   - GET /api/user with a provisional session returns primary claims only.
   - GET /api/user with no session returns 401.
   - DELETE /api/session with a valid session deletes it, clears the cookie, returns 204.
   - DELETE /api/session with no session returns 401.

**Outputs**: User and session deletion handlers compile and all tests pass.

---

## Step 11: Server Wiring and SPA Static File Serving

**Goal**: Wire all components together in `main.go`, configure routing, and serve the SPA static assets.

**Inputs**: BFFDesign.md (Project Structure, GET / endpoint), all previous steps

**Tasks**:
1. Implement the full `cmd/server/main.go`:
   - Load configuration.
   - Initialize the in-memory session store.
   - Initialize token validators for both Entra External ID and the supplemental provider.
   - Initialize the supplemental OIDC client.
   - Create the session middleware.
   - Register routes on an `http.ServeMux`:
     - `POST /api/session` -> session establishment handler (no session middleware needed; this creates the session).
     - `GET /api/session/status` -> session status handler (wrapped in session middleware).
     - `GET /api/callback/supplemental` -> supplemental callback handler (wrapped in session middleware).
     - `GET /api/user` -> user handler (wrapped in session middleware).
     - `DELETE /api/session` -> session deletion handler (wrapped in session middleware).
     - `GET /` -> SPA static file server with fallback to `index.html`.
   - Implement SPA static file serving: use `http.FileServer` for the SPA dist directory, with a custom handler that serves `index.html` for any path that does not match a real file (SPA client-side routing fallback).
   - Start the HTTP server on the configured port with graceful shutdown on SIGINT/SIGTERM.
2. Verify the server compiles and starts with a valid configuration.
3. Write a smoke test or integration test that starts the server with `httptest.Server` and verifies:
   - Static file serving returns the SPA's index.html for `/`.
   - `/api/session` is reachable (even if it returns 400 without a body).
   - Unknown API paths return 404.

**Outputs**: The BFF server compiles, starts, serves static files, and routes API requests to the correct handlers.

---

## Step 12: SPA Integration

**Goal**: Modify the Component 1 SPA to call the BFF after native authentication and to handle the supplemental claims flow.

**Inputs**: BFFDesign.md (SPA Integration Points), existing SPA code under `RelyingParty/SinglePageApplication/src/`

**Tasks**:
1. Add new state action constants to `src/lib/State.ts`:
   - `ACTION_SESSION_ESTABLISHING` - dispatched when the SPA starts calling the BFF.
   - `ACTION_SESSION_ESTABLISHED` - dispatched when the BFF returns a provisional session.
   - `ACTION_SESSION_COMPLETE` - dispatched when the session status is complete.
   - `ACTION_SESSION_ERROR` - dispatched on BFF communication failure.
2. Add new state fields to `IState` in `src/lib/State.ts`:
   - `sessionStatus: string | null` (null, "provisional", or "complete").
   - `supplementalAuthorizationUrl: string | null`.
   - `sessionError: string | null`.
3. Add reducer cases for the new actions.
4. Create a new module `src/lib/BackendForFrontendClient.ts` with functions:
   - `establishSessionAsync(idToken: string, accessToken: string): Promise<SessionEstablishmentResponse>` - calls POST /api/session.
   - `fetchSessionStatusAsync(): Promise<SessionStatusResponse>` - calls GET /api/session/status.
   - `fetchUserAsync(): Promise<UserResponse>` - calls GET /api/user.
   - `deleteSessionAsync(): Promise<void>` - calls DELETE /api/session.
5. Modify `Login.tsx` or `App.tsx` so that after `ACTION_SIGNED_IN` (native auth success), the SPA:
   - Calls `establishSessionAsync` with the tokens.
   - Calls `fetchSessionStatusAsync`.
   - If supplemental claims are needed, redirects `window.location.href` to the supplemental authorization URL.
6. Modify `App.tsx` so that on initial load, if a session cookie exists, the SPA calls `fetchSessionStatusAsync` to determine its state (handles the return from Component 2's redirect).
7. Modify the `User.tsx` page to call `fetchUserAsync` and display the merged identity context (primary + supplemental claims).

**Outputs**: The SPA compiles, and the post-authentication flow calls the BFF endpoints. The supplemental redirect and return flow is wired end-to-end.

---

## Step 13: End-to-End Verification

**Goal**: Verify the complete flow works end-to-end with all components running locally.

**Inputs**: All previous steps, the reverse proxy under `ReverseProxy/`

**Tasks**:
1. Create a `.env.example` file in `RelyingParty/BackendForFrontend/` documenting all required environment variables with example values.
2. Build the SPA (`npm run build` in `RelyingParty/SinglePageApplication/`).
3. Configure the BFF to serve the SPA's `dist` directory.
4. Start the reverse proxy (`node ReverseProxy/cors.js`).
5. Start the BFF.
6. Since Component 2 does not yet exist, create a minimal stub in `RelyingParty/BackendForFrontend/cmd/stub_component2/main.go`:
   - A Go HTTP server that implements the minimal OIDC endpoints (authorize and token) needed by the BFF.
   - The authorize endpoint immediately redirects back to the BFF callback with a hardcoded authorization code and the state parameter.
   - The token endpoint returns a crafted JWT with a subject matching the primary user and some sample supplemental claims.
7. Verify the flow manually:
   - Navigate to the SPA.
   - Log in via Entra External ID native authentication.
   - Observe the SPA calling POST /api/session.
   - Observe the SPA calling GET /api/session/status and being told to redirect.
   - Observe the redirect to the stub Component 2, which redirects back to the BFF callback.
   - Observe the BFF exchanging the code, merging claims, and redirecting to the SPA.
   - Observe the SPA displaying the merged identity context.
8. Document any configuration or startup steps in a `RelyingParty/BackendForFrontend/README.md`.

**Outputs**: The complete flow from native authentication through supplemental claims acquisition works end-to-end in a local development environment.
