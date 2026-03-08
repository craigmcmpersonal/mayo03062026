# Backend for Frontend (BFF)

A Go HTTP server that sits between the Component 1 SPA and the supplemental OIDC provider (Component 2). It manages server-side sessions, validates tokens from Entra External ID, orchestrates the supplemental OIDC flow with Component 2, and serves the SPA's static assets.

## Prerequisites

- Go 1.25 or later
- Node.js (for building the SPA and running the CORS reverse proxy)
- The SPA built under `RelyingParty/SinglePageApplication/dist/`

## Project Structure

```
cmd/
    server/              -- BFF entry point
    stub_component2/     -- Stub OIDC provider for local development
internal/
    configuration/       -- Environment variable loading and validation
    handlers/            -- HTTP request handlers
    identity/            -- Token validation and identity correlation
    middleware/          -- Session cookie middleware
    oidc/                -- Supplemental OIDC client
    session/             -- Session data model and in-memory store
```

## Configuration

All configuration is loaded from environment variables. See `.env.example` for the full list with descriptions.

Required variables:
- `ENTRA_ISSUER` -- Expected issuer of Entra External ID tokens
- `ENTRA_AUDIENCE` -- Expected audience (SPA client ID)
- `ENTRA_JWKS_URI` -- Entra External ID JWKS endpoint
- `SUPPLEMENTAL_AUTHORIZE_ENDPOINT` -- Component 2 authorization endpoint
- `SUPPLEMENTAL_TOKEN_ENDPOINT` -- Component 2 token endpoint
- `SUPPLEMENTAL_JWKS_URI` -- Component 2 JWKS endpoint
- `SUPPLEMENTAL_CLIENT_ID` -- BFF's client ID at Component 2
- `SUPPLEMENTAL_CLIENT_SECRET` -- BFF's client secret at Component 2
- `SUPPLEMENTAL_REDIRECT_URI` -- BFF callback URL for Component 2
- `SPA_DIST_PATH` -- Path to the SPA's built `dist` directory

Optional variables (with defaults):
- `BFF_LISTENING_PORT` (default: 8080)
- `BFF_SESSION_COOKIE_NAME` (default: bff_session)
- `BFF_SESSION_COOKIE_SECURE` (default: true)

## Building

### Build the SPA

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

## Running Locally

### 1. Start the CORS Reverse Proxy

The reverse proxy forwards Entra External ID API calls from the SPA to avoid CORS issues.

```bash
cd ReverseProxy
node cors.js
```

This starts on port 3001.

### 2. Start the Stub Component 2

The stub implements minimal OIDC endpoints (authorize, token, JWKS) for local development. It generates an RSA key pair at startup, signs JWTs, and immediately redirects the authorize request back to the BFF callback with a hardcoded authorization code.

```bash
cd RelyingParty/BackendForFrontend
./stub_component2.exe
```

This starts on port 9090 by default. Override with `STUB_COMPONENT2_PORT`.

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

Open a browser and navigate to `http://localhost:8080`. The SPA will load from the BFF's static file server.

## End-to-End Flow

1. Navigate to `http://localhost:8080` -- the BFF serves the SPA.
2. Log in via Entra External ID native authentication (routed through the CORS proxy on port 3001).
3. After authentication, the SPA calls `POST /api/session` with the tokens from Entra External ID.
4. The SPA calls `GET /api/session/status`. The BFF responds with a supplemental authorization URL pointing to the stub Component 2.
5. The SPA redirects the browser to the stub Component 2's authorize endpoint.
6. The stub immediately redirects back to `GET /api/callback/supplemental` with an authorization code and the CSRF state.
7. The BFF exchanges the code at the stub's token endpoint, validates the returned JWT, correlates identities, merges supplemental claims, and redirects to `/`.
8. The SPA reloads, checks session status (now complete), and calls `GET /api/user` to display the merged identity context.

## Running Tests

```bash
cd RelyingParty/BackendForFrontend
go test ./...
```

Run with the race detector:

```bash
go test -race ./...
```

## Stub Component 2 Details

The stub (`cmd/stub_component2/main.go`) provides three endpoints:

- `GET /authorize` -- Reads `redirect_uri`, `state`, and `id_token_hint` from query parameters. Extracts the subject from the id_token_hint (without signature verification). Immediately redirects to the redirect_uri with `code` and `state` parameters.
- `POST /token` -- Accepts `grant_type=authorization_code` with the expected code. Returns a signed JWT id_token containing the subject from the earlier authorize request, plus sample supplemental claims (`department`, `membership_level`).
- `GET /.well-known/jwks.json` -- Returns the public key used to sign the stub's JWTs, enabling the BFF's token validator to verify signatures.

The stub generates a fresh RSA key pair on each startup. It is intended only for local development and testing.
