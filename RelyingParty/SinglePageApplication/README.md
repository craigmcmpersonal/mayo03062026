# Component 1: Relying Party Single Page Application

A React SPA that serves as the primary relying party in an OIDC authentication flow. Users authenticate via Entra External ID and optionally complete supplemental authentication with a secondary OIDC provider (Component 2). A Go Backend-for-Frontend (BFF) manages sessions and token exchange on the server side.

## Technology Stack

- **React 19** with TypeScript
- **Vite 7** for build and development
- **Ionic React 8** for UI components and mobile-ready styling
- **Capacitor 8** for native mobile deployment
- **Azure MSAL Browser 5** (custom-auth mode) for Entra External ID integration
- **Application Insights** for telemetry and structured logging

## Project Structure

```
src/
  main.tsx                        Application bootstrap; mounts the App component
  App.tsx                         Root component; session check, renders Login or User
  App.css                         App-level styling
  index.css                       Global styles and theme variables

  pages/
    Login.tsx                     Authentication flow orchestration and login form
    Login.css                     Mayo Clinic-branded login page styling
    User.tsx                      Post-authentication user and claims display

  lib/
    BackendForFrontendClient.ts   HTTP client for all BFF API calls
    Constants.ts                  Application-wide constants
    IComponentInterface.ts        Shared prop interface (state + dispatch)
    Logging.ts                    Structured logging with Application Insights
    Session.ts                    Client-side session tracking (UUID generation)
    State.ts                      Centralized state reducer and action constants
    Telemetry.ts                  Application Insights initialization
    Utilities.ts                  Type guards and value-formatting helpers
    customAuthenticationConfiguration.ts  MSAL custom-auth configuration

    entra_external_id_client/
      Configuration.ts            OIDC endpoint URLs and client identifier
      Constants.ts                Challenge types, grant types, HTTP constants
      RequestClient.ts            Form-encoded HTTP POST client for OIDC endpoints
      RequestTypes.ts             TypeScript interfaces for OIDC requests
      ResponseTypes.ts            TypeScript interfaces for OIDC responses
      ResetPasswordService.ts     Password reset flow functions
      SignInService.ts            Sign-in flow functions (start, challenge, token)
      SignUpService.ts            Sign-up flow functions
      Utilities.ts                JWT parsing and email validation
```

## Authentication Flow

### 1. Initial Load

`App.tsx` checks for an existing session on mount by calling `GET /api/session/status`. If the session is complete, the `User` component renders. Otherwise, the `Login` component renders.

### 2. Entra External ID Sign-In

The `Login` component drives a three-step native authentication flow against Entra External ID:

1. **Initiate** - User enters a username. The SPA calls `POST /oauth2/v2.0/initiate` with the client identifier and challenge types. Entra returns a continuation token.
2. **Challenge** - The SPA calls `POST /oauth2/v2.0/challenge` with the continuation token. Entra responds with the challenge type (password). The password input field appears.
3. **Token Exchange** - User enters a password. The SPA calls `POST /oauth2/v2.0/token` with the continuation token, password, and grant type. Entra returns an ID token and access token.

### 3. BFF Session Establishment

After obtaining tokens from Entra, the SPA sends them to the BFF:

- `POST /api/session` with `id_token` and `access_token`
- The BFF validates the tokens, creates a provisional session, and sets a secure session cookie.

### 4. Supplemental Authorization Check

The SPA calls `GET /api/session/status`. The BFF responds with:

- `session_status`: current session state
- `supplemental_authorization_url`: URL of the Component 2 authorization endpoint, or null

If a supplemental authorization URL is present, the SPA redirects the browser to Component 2. The user completes the supplemental interaction there, and Component 2 redirects back to the BFF callback. The BFF redeems the Component 2 authorization code, merges the supplemental claims into the session, and redirects the browser back to the SPA.

If no supplemental authorization is required, the session is marked complete immediately.

### 5. Authenticated Usage

Once the session is complete, the `User` component renders. It calls `GET /api/user` and displays:

- The subject (user identifier)
- The session status
- Primary claims from Entra External ID
- Supplemental claims from Component 2 (if any)

A log-out button calls `DELETE /api/session` to end the session.

## State Management

State is managed via React's `useReducer` hook with a centralized reducer in `src/lib/State.ts`. The `App` component creates the state and dispatch function and passes them down to child components via the `IComponentInterface` prop interface.

### State Shape

| Field                          | Type                  | Purpose                                         |
| ------------------------------ | --------------------- | ----------------------------------------------- |
| customAuthenticationApplication | object or null       | MSAL custom-auth client instance                |
| loggingIn                      | boolean               | Whether a login operation is in progress         |
| password                       | string                | Current password input value                     |
| passwordSignInInitiation       | object or null        | Response from sign-in initiation (continuation token) |
| revealPasswordValue            | boolean               | Toggle for password visibility                   |
| sessionError                   | string or null        | Error message from session establishment         |
| sessionStatus                  | string or null        | Current session state (null, establishing, established, complete) |
| supplementalAuthorizationUrl   | string or null        | Component 2 authorization endpoint URL           |
| token                          | object or null        | Tokens received from Entra (id_token, access_token) |
| userErrorMessage               | string or null        | Error message for the user page                  |
| userName                       | string                | Current username input value                     |
| userResponse                   | object or null        | User claims fetched from the BFF                 |

### Actions

| Action                                | Trigger                                      |
| ------------------------------------- | -------------------------------------------- |
| ACTION_APPLICATION_INITIALIZED        | MSAL custom-auth client created               |
| ACTION_PASSWORD_SIGN_IN_INITIATED     | Sign-in initiation response received          |
| ACTION_SESSION_COMPLETE               | Session fully established (no supplemental auth needed or already completed) |
| ACTION_SESSION_ERROR                  | Error during session establishment             |
| ACTION_SESSION_ESTABLISHED            | Session created, supplemental auth URL received |
| ACTION_SESSION_ESTABLISHING           | Session establishment request sent             |
| ACTION_SET_PASSWORD                   | Password input changed                         |
| ACTION_SET_USER_ERROR_MESSAGE         | Error fetching user data                       |
| ACTION_SET_USER_NAME                  | Username input changed                         |
| ACTION_SET_USER_RESPONSE              | User claims fetched successfully               |
| ACTION_SIGNED_IN                      | Tokens received from Entra                     |
| ACTION_TOGGLE_LOGGING_IN              | Login operation started or stopped             |
| ACTION_TOGGLE_REVEAL_PASSWORD_VALUE   | Password visibility toggled                    |

## BFF API Endpoints

All requests include `credentials: "include"` for cookie-based session management.

| Method | Endpoint             | Request Body                          | Response                                              |
| ------ | -------------------- | ------------------------------------- | ----------------------------------------------------- |
| POST   | `/api/session`       | `{ id_token, access_token }`          | `{ session_status, subject }`                         |
| GET    | `/api/session/status`| -                                     | `{ session_status, supplemental_authorization_url }`  |
| GET    | `/api/user`          | -                                     | `{ subject, session_status, primary_claims, supplemental_claims }` |
| DELETE | `/api/session`       | -                                     | Empty on success                                      |

## Entra External ID Endpoints

Requests use `application/x-www-form-urlencoded` encoding. The base URL is configured via the `VITE_SERVICE_BASE` environment variable.

| Endpoint                     | Purpose                         |
| ---------------------------- | ------------------------------- |
| `/oauth2/v2.0/initiate`     | Start sign-in with username      |
| `/oauth2/v2.0/challenge`    | Request authentication challenge |
| `/oauth2/v2.0/token`        | Exchange credentials for tokens  |
| `/signup/v1.0/start`        | Start sign-up                    |
| `/signup/v1.0/challenge`    | Sign-up challenge                |
| `/signup/v1.0/continue`     | Complete sign-up                 |
| `/resetpassword/v1.0/start` | Start password reset             |
| `/resetpassword/v1.0/challenge` | Password reset challenge     |
| `/resetpassword/v1.0/continue`  | Continue password reset      |
| `/resetpassword/v1.0/submit`    | Submit new password          |
| `/resetpassword/v1.0/poll_completion` | Poll reset completion  |

## Environment Variables

Set via `.env` files (not checked into source control). Vite exposes these at build time.

| Variable                                      | Purpose                               |
| --------------------------------------------- | ------------------------------------- |
| `VITE_AUTHENTICATION_CLIENT_IDENTIFIER`       | Entra External ID client identifier   |
| `VITE_SERVICE_BASE`                           | Entra External ID base URL            |
| `VITE_APPLICATION_INSIGHTS_CONNECTION_STRING` | Application Insights connection string |

## Running Locally

```bash
npm install
npm run dev
```

The Vite development server starts and serves the SPA. The BFF must be running separately for API calls to succeed.

## Building

```bash
npm run build
```

Runs TypeScript compilation followed by Vite production build. Output goes to the `dist/` directory.

## Testing

```bash
npm run test:unit    # Vitest unit tests
npm run test:e2e     # Cypress end-to-end tests
```
