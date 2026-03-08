# Supplemental OIDC Claims Demo

Demonstration of an end user logging into an application via Entra External ID and, in the process, obtaining a token from a supplemental OIDC provider. The system has three components:

1. **CORS Reverse Proxy** -- A Node.js proxy that forwards Entra External ID API calls from the SPA to avoid CORS issues. It mocks the role that Azure Front Door might play in production: https://learn.microsoft.com/en-us/entra/identity-platform/how-to-native-authentication-cors-solution-production-environment
2. **Backend for Frontend (BFF)** -- A Go HTTP server that manages sessions, validates tokens, orchestrates the supplemental OIDC flow, and serves the Component 1 SPA.
3. **Supplemental OIDC Provider (Component 2)** -- A Go OIDC provider with a React SPA front-end that collects supplemental information from the user and returns it as claims in an ID token.

## Prerequisites

- Go 1.25 or later
- Node.js (for the CORS reverse proxy and for building the SPAs)
- An Entra External ID tenant

## Project Structure

```
ReverseProxy/
    cors.js                               CORS reverse proxy entry point
    proxy.config.js                       Tenant and proxy configuration

RelyingParty/
    SinglePageApplication/                Component 1 React SPA
    BackendForFrontend/
        cmd/
            server/                       BFF entry point
            stub_component2/              Stub OIDC provider for local development
        internal/
            configuration/               Environment variable loading and validation
            handlers/                    HTTP request handlers
            identity/                    Token validation and identity correlation
            middleware/                  Session cookie middleware
            oidc/                        Supplemental OIDC client
            session/                     Session data model and in-memory store

Provider/
    FrontEnd/                             Component 2 React SPA
    BackEnd/
        cmd/server/main.go               Component 2 entry point
        internal/
            configuration/               Configuration loading and .env file parsing
            cryptography/                RSA key pair, certificate, JWKS
            hint/                        id_token_hint JWT validation
            interaction/                 Interaction data and session store
            oidc/                        Authorization, code store, discovery, token generation
            server/                      HTTP handlers, routes, SPA static file serving
```

## Configuration

### CORS Reverse Proxy

Edit `ReverseProxy/proxy.config.js` to set the tenant subdomain and tenant ID:

```javascript
const tenantSubdomain = "mayo02192026";
const tenantId = "308338e7-cf8d-49a3-a0a9-b41659a6b0e9";
```

The proxy listens on port 3001.

### BFF

All configuration is loaded from environment variables. See `.env.example` for the full list.

Required variables:

| Variable | Description |
|---|---|
| `ENTRA_ISSUER` | Expected issuer of Entra External ID tokens |
| `ENTRA_AUDIENCE` | Expected audience (SPA client ID) |
| `ENTRA_JWKS_URI` | Entra External ID JWKS endpoint |
| `SUPPLEMENTAL_AUTHORIZE_ENDPOINT` | Component 2 authorization endpoint |
| `SUPPLEMENTAL_TOKEN_ENDPOINT` | Component 2 token endpoint |
| `SUPPLEMENTAL_JWKS_URI` | Component 2 JWKS endpoint |
| `SUPPLEMENTAL_CLIENT_ID` | BFF's client ID at Component 2 |
| `SUPPLEMENTAL_CLIENT_SECRET` | BFF's client secret at Component 2 |
| `SUPPLEMENTAL_REDIRECT_URI` | BFF callback URL for Component 2 |
| `SPA_DIST_PATH` | Path to the Component 1 SPA's built `dist` directory |

Optional variables:

| Variable | Default | Description |
|---|---|---|
| `BFF_LISTENING_PORT` | 8080 | Port the BFF listens on |
| `BFF_SESSION_COOKIE_NAME` | bff_session | Session cookie name |
| `BFF_SESSION_COOKIE_SECURE` | true | Whether the session cookie requires HTTPS |

### Supplemental OIDC Provider (Component 2)

All configuration is provided via environment variables. An optional `.env` file is loaded automatically if present.

| Variable | Required | Default | Description |
|---|---|---|---|
| `PROVIDER_ISSUER` | Yes | | External URL for this provider |
| `PROVIDER_CLIENT_ID` | Yes | | Client ID the BFF uses |
| `PROVIDER_CLIENT_SECRET` | Yes | | Client secret the BFF uses |
| `PROVIDER_LISTEN_ADDRESS` | No | `:8082` | Local listen address |
| `PROVIDER_KEY_FILE` | No | | Path to persist the RSA private key (PEM) |
| `PROVIDER_SPA_DIST_PATH` | Yes | | Path to the Component 2 SPA's built `dist` directory |
| `PROVIDER_INTERACTION_COOKIE_NAME` | No | `provider_interaction` | Interaction cookie name |
| `HINT_JWKS_URI` | Yes | | JWKS endpoint for validating the `id_token_hint` |
| `HINT_EXPECTED_ISSUER` | Yes | | Expected issuer of the `id_token_hint` |
| `HINT_EXPECTED_AUDIENCE` | No | | Expected audience of the `id_token_hint` |

## Building

### Build the Component 1 SPA

```bash
cd RelyingParty/SinglePageApplication
npm install
npm run build
```

### Build the BFF

```bash
cd RelyingParty/BackendForFrontend
go build -o server.exe ./cmd/server/
```

### Build the Stub Component 2

```bash
cd RelyingParty/BackendForFrontend
go build -o stub_component2.exe ./cmd/stub_component2/
```

### Build the Component 2 Provider

```bash
cd Provider/BackEnd
go build -o provider.exe ./cmd/server/
```

## Running Locally

### 1. Start the CORS Reverse Proxy

```bash
cd ReverseProxy
node cors.js
```

This starts on port 3001.

### 2. Start the Stub Component 2 (or the real Provider)

**Stub** -- The stub implements minimal OIDC endpoints (authorize, token, JWKS) for local development. It generates a fresh RSA key pair on each startup, signs JWTs, and immediately redirects the authorize request back to the BFF callback with a hardcoded authorization code.

```bash
cd RelyingParty/BackendForFrontend
./stub_component2.exe
```

The stub starts on port 9090. Override with `STUB_COMPONENT2_PORT`.

**Real Provider** -- Copy `.env.example` to `.env` in `Provider/BackEnd`, fill in the values, and run:

```bash
cd Provider/BackEnd
go run ./cmd/server
```

The provider starts on the configured listen address (default `:8082`). It shuts down gracefully on SIGINT or SIGTERM, allowing in-flight requests to complete within a ten-second timeout.

### 3. Start the BFF

Set the required environment variables (or source from a `.env` file) and start the server.

On Linux/macOS:
```bash
cd RelyingParty/BackendForFrontend
export ENTRA_ISSUER="https://mayo02192026.ciamlogin.com/308338e7-cf8d-49a3-a0a9-b41659a6b0e9/v2.0"
export ENTRA_AUDIENCE="your-spa-client-id"
export ENTRA_JWKS_URI="https://mayo02192026.ciamlogin.com/308338e7-cf8d-49a3-a0a9-b41659a6b0e9/discovery/v2.0/keys"
export SUPPLEMENTAL_AUTHORIZE_ENDPOINT="http://localhost:9090/authorize"
export SUPPLEMENTAL_TOKEN_ENDPOINT="http://localhost:9090/token"
export SUPPLEMENTAL_JWKS_URI="http://localhost:9090/.well-known/jwks.json"
export SUPPLEMENTAL_CLIENT_ID="bff-client"
export SUPPLEMENTAL_CLIENT_SECRET="bff-client-secret"
export SUPPLEMENTAL_REDIRECT_URI="http://localhost:8080/api/callback/supplemental"
export SPA_DIST_PATH="../SinglePageApplication/dist"
export BFF_SESSION_COOKIE_SECURE="false"
./server.exe
```

On Windows (PowerShell):
```powershell
cd RelyingParty\BackendForFrontend
$env:ENTRA_ISSUER="https://mayo02192026.ciamlogin.com/308338e7-cf8d-49a3-a0a9-b41659a6b0e9/v2.0"
$env:ENTRA_AUDIENCE="your-spa-client-id"
$env:ENTRA_JWKS_URI="https://mayo02192026.ciamlogin.com/308338e7-cf8d-49a3-a0a9-b41659a6b0e9/discovery/v2.0/keys"
$env:SUPPLEMENTAL_AUTHORIZE_ENDPOINT="http://localhost:9090/authorize"
$env:SUPPLEMENTAL_TOKEN_ENDPOINT="http://localhost:9090/token"
$env:SUPPLEMENTAL_JWKS_URI="http://localhost:9090/.well-known/jwks.json"
$env:SUPPLEMENTAL_CLIENT_ID="bff-client"
$env:SUPPLEMENTAL_CLIENT_SECRET="bff-client-secret"
$env:SUPPLEMENTAL_REDIRECT_URI="http://localhost:8080/api/callback/supplemental"
$env:SPA_DIST_PATH="../SinglePageApplication/dist"
$env:BFF_SESSION_COOKIE_SECURE="false"
.\server.exe
```

The BFF starts on port 8080 by default.

### 4. Access the Application

Open a browser and navigate to `http://localhost:8080`. The SPA loads from the BFF's static file server.

## End-to-End Flow

1. Navigate to `http://localhost:8080` -- the BFF serves the SPA.
2. Log in via Entra External ID native authentication (routed through the CORS proxy on port 3001).
3. After authentication, the SPA calls `POST /api/session` with the tokens from Entra External ID.
4. The SPA calls `GET /api/session/status`. The BFF responds with a supplemental authorization URL pointing to Component 2.
5. The SPA redirects the browser to Component 2's authorize endpoint.
6. Component 2 validates the `id_token_hint`, presents its SPA to collect supplemental information, and redirects back to `GET /api/callback/supplemental` with an authorization code and the CSRF state.
7. The BFF exchanges the code at Component 2's token endpoint, validates the returned JWT, correlates identities, merges supplemental claims, and redirects to `/`.
8. The SPA reloads, checks session status (now complete), and calls `GET /api/user` to display the merged identity context.

## Component 2 Endpoints

### OIDC Endpoints (called by the BFF)

| Method | Path | Description |
|---|---|---|
| GET | `/.well-known/openid-configuration` | OIDC discovery document |
| GET | `/.well-known/jwks.json` | JSON Web Key Set |
| GET | `/authorize` | Authorization endpoint (redirects browser to SPA) |
| POST | `/token` | Token endpoint (exchanges authorization code for ID token) |

### SPA API Endpoints (called by the Component 2 React SPA)

| Method | Path | Description |
|---|---|---|
| GET | `/api/interaction` | Retrieve the user's identity context from the `id_token_hint` |
| POST | `/api/interaction/submit` | Submit collected supplemental information |

## Stub Component 2 Details

The stub (`cmd/stub_component2/main.go`) provides three endpoints:

- `GET /authorize` -- Reads `redirect_uri`, `state`, and `id_token_hint` from query parameters. Extracts the subject from the `id_token_hint` (without signature verification). Immediately redirects to the `redirect_uri` with `code` and `state` parameters.
- `POST /token` -- Accepts `grant_type=authorization_code` with the expected code. Returns a signed JWT `id_token` containing the subject from the earlier authorize request, plus sample supplemental claims (`department`, `membership_level`).
- `GET /.well-known/jwks.json` -- Returns the public key used to sign the stub's JWTs, enabling the BFF's token validator to verify signatures.

The stub generates a fresh RSA key pair on each startup. It is intended only for local development and testing.

## Running Tests

### BFF Tests

```bash
cd RelyingParty/BackendForFrontend
go test ./...
```

With the race detector:

```bash
go test -race ./...
```

### Component 2 Provider Tests

```bash
cd Provider/BackEnd
go test ./...
```

Tests cover configuration loading, cryptography, hint validation, interaction session management, OIDC authorization and token logic, and a full integration test exercising the complete authorization code flow.
