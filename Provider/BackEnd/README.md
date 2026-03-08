# Supplemental OIDC Provider (Component 2)

A Go OIDC provider that acts as Component 2 in the supplemental claims scenario. The BFF (Backend for Frontend) is its relying party. This provider serves a React SPA front-end that collects supplemental information from the user. The collected information becomes supplemental claims in the ID token returned to the BFF.

## Prerequisites

- Go 1.25 or later
- The React SPA front-end built into a `dist` directory (see `../FrontEnd/`)
- An Entra External ID tenant (for `id_token_hint` validation)

## Configuration

All configuration is provided via environment variables. An optional `.env` file is loaded automatically if present.

| Variable | Required | Default | Description |
|---|---|---|---|
| `PROVIDER_ISSUER` | Yes | | The external URL for this provider |
| `PROVIDER_CLIENT_ID` | Yes | | The client ID the BFF uses |
| `PROVIDER_CLIENT_SECRET` | Yes | | The client secret the BFF uses |
| `PROVIDER_LISTEN_ADDRESS` | No | `:8082` | Local listen address |
| `PROVIDER_KEY_FILE` | No | | Path to persist the RSA private key (PEM) |
| `PROVIDER_SPA_DIST_PATH` | Yes | | Path to the SPA's built `dist` directory |
| `PROVIDER_INTERACTION_COOKIE_NAME` | No | `provider_interaction` | Name of the interaction cookie |
| `HINT_JWKS_URI` | Yes | | JWKS endpoint for validating the `id_token_hint` |
| `HINT_EXPECTED_ISSUER` | Yes | | Expected issuer of the `id_token_hint` |
| `HINT_EXPECTED_AUDIENCE` | No | | Expected audience of the `id_token_hint` |

Copy `.env.example` to `.env` and fill in the values for your environment.

## Running

```bash
cp .env.example .env
# Edit .env with your values

go run ./cmd/server
```

The server starts on the configured listen address (default `:8082`) and logs startup information including the issuer URL, key identifier, and SPA distribution path.

The server shuts down gracefully on SIGINT or SIGTERM, allowing in-flight requests to complete within a ten-second timeout.

## Endpoints

### OIDC Endpoints (called by the BFF)

| Method | Path | Description |
|---|---|---|
| GET | `/.well-known/openid-configuration` | OIDC discovery document |
| GET | `/.well-known/jwks.json` | JSON Web Key Set |
| GET | `/authorize` | Authorization endpoint (redirects browser to SPA) |
| POST | `/token` | Token endpoint (exchanges authorization code for ID token) |

### SPA API Endpoints (called by the React SPA)

| Method | Path | Description |
|---|---|---|
| GET | `/api/interaction` | Retrieve the user's identity context from the `id_token_hint` |
| POST | `/api/interaction/submit` | Submit collected supplemental information |

### SPA Static Files

All other paths serve the React SPA from the configured `dist` directory, with `index.html` fallback for client-side routing.

## Testing

```bash
go test ./...
```

Tests cover configuration loading, cryptography, hint validation, interaction session management, OIDC authorization and token logic, and a full integration test exercising the complete authorization code flow.

## Project Structure

```
cmd/server/main.go                        Entry point
internal/
  configuration/
    configuration.go                      Configuration loading
    environment_file.go                   .env file parsing
  cryptography/
    key_manager.go                        RSA key pair, certificate, JWKS
  hint/
    hint_validator.go                     id_token_hint JWT validation
  interaction/
    interaction.go                        Interaction data structure
    interaction_store.go                  In-memory interaction session store
  oidc/
    authorization.go                      Authorization request validation
    code_store.go                         Authorization code storage
    discovery.go                          OIDC discovery document
    token.go                              Token generation with supplemental claims
  server/
    handlers.go                           HTTP handlers for OIDC endpoints
    interaction_handlers.go               HTTP handlers for SPA API endpoints
    routes.go                             Route registration
    spa.go                                SPA static file serving with fallback
```
