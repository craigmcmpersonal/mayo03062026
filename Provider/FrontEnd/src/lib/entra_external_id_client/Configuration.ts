export const CLIENT_IDENTIFIER = import.meta.env.VITE_AUTHENTICATION_CLIENT_IDENTIFIER;

const SERVICE_BASE = import.meta.env.VITE_SERVICE_BASE;

export const ENVIRONMENT = {
    resourceOAuthInitiation: `${SERVICE_BASE}/oauth2/v2.0/initiate`,
    resourceOauthChallenge: `${SERVICE_BASE}/oauth2/v2.0/challenge`,
    resourceOauthToken: `${SERVICE_BASE}/oauth2/v2.0/token`,

    resourceSignupStart: `${SERVICE_BASE}/signup/v1.0/start`,
    resourceSignupChallenge: `${SERVICE_BASE}/signup/v1.0/challenge`,
    resourceSignupContinue: `${SERVICE_BASE}/signup/v1.0/continue`,

    resourceResetPasswordStart: `${SERVICE_BASE}/resetpassword/v1.0/start`,
    resourceResetPasswordChallenge: `${SERVICE_BASE}/resetpassword/v1.0/challenge`,
    resourceResetPasswordContinue: `${SERVICE_BASE}/resetpassword/v1.0/continue`,
    resourceResetPasswordSubmit: `${SERVICE_BASE}/resetpassword/v1.0/submit`,
    resourceResetPasswordPollCompletion: `${SERVICE_BASE}/resetpassword/v1.0/poll_completion`,
};