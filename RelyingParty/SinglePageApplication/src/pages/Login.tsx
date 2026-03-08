import {
    IonContent,
    IonPage,
    IonInput,
    IonLabel,
    IonItem,
} from "@ionic/react";
import "./Login.css";
import {
    ACTION_PASSWORD_SIGN_IN_INITIATED,
    ACTION_SESSION_COMPLETE,
    ACTION_SESSION_ERROR,
    ACTION_SESSION_ESTABLISHED,
    ACTION_SESSION_ESTABLISHING,
    ACTION_SET_PASSWORD,
    ACTION_SET_USER_NAME,
    ACTION_SIGNED_IN,
    ACTION_TOGGLE_REVEAL_PASSWORD_VALUE
} from "../lib/State.ts";
import {
    establishSessionAsync,
    fetchSessionStatusAsync,
    type SessionEstablishmentResponse,
    type SessionStatusResponse
} from "../lib/BackendForFrontendClient.ts";
import {EMPTY_STRING, GRANT_TYPE_PASSWORD} from "../lib/entra_external_id_client/Constants.ts";
import {type IComponentInterface} from "../lib/IComponentInterface.ts";
import {log} from "../lib/Logging.ts";
import {
    signInChallengeAsync,
    signInStartAsync,
    signInTokenRequestAsync
} from "../lib/entra_external_id_client/SignInService.ts";
import {type SuccessResponseType, type TokenResponseType} from "../lib/entra_external_id_client/ResponseTypes.ts";
import {type TokenSignInType} from "../lib/entra_external_id_client/RequestTypes.ts";

const SESSION_STATUS_ESTABLISHING: string = "establishing";

export const Login = ({state, dispatchState}: IComponentInterface) => {
    const establishBackendSession = async (tokenResponse: TokenResponseType): Promise<void> => {
        dispatchState({type: ACTION_SESSION_ESTABLISHING, payload: SESSION_STATUS_ESTABLISHING});
        try {
            const establishmentResponse: SessionEstablishmentResponse = await establishSessionAsync(
                tokenResponse.id_token,
                tokenResponse.access_token
            );
            log(establishBackendSession.name, establishmentResponse);
            const statusResponse: SessionStatusResponse = await fetchSessionStatusAsync();
            log(establishBackendSession.name, statusResponse);
            if (statusResponse.supplemental_authorization_url !== null) {
                dispatchState({
                    type: ACTION_SESSION_ESTABLISHED,
                    payload: {
                        sessionStatus: statusResponse.session_status,
                        supplementalAuthorizationUrl: statusResponse.supplemental_authorization_url,
                    }
                });
                window.location.href = statusResponse.supplemental_authorization_url;
            } else {
                dispatchState({type: ACTION_SESSION_COMPLETE, payload: statusResponse.session_status});
            }
        } catch (error: unknown) {
            const errorMessage: string = error instanceof Error ? error.message : String(error);
            log(establishBackendSession.name, errorMessage);
            dispatchState({type: ACTION_SESSION_ERROR, payload: errorMessage});
        }
    };
    const onLoginClick = async (): Promise<void> => {
        if ((!state.passwordSignInInitiation) && state.userName) {
            const signInInitiationResponse: SuccessResponseType = await signInStartAsync({username: state.userName});
            const challengeResponse: SuccessResponseType = await signInChallengeAsync({
                continuation_token: signInInitiationResponse.continuation_token as string
            });
            dispatchState({type: ACTION_PASSWORD_SIGN_IN_INITIATED, payload: challengeResponse});
        } else if (state.passwordSignInInitiation) {
            const tokenSignInRequest: TokenSignInType = {
                continuation_token: state.passwordSignInInitiation?.continuation_token as string,
                grant_type: GRANT_TYPE_PASSWORD,
                password: state.password
            };
            const tokenResponse: TokenResponseType = await signInTokenRequestAsync(tokenSignInRequest);
            dispatchState({type: ACTION_SIGNED_IN, payload: tokenResponse});
            await establishBackendSession(tokenResponse);
        }
    };
    const onToggleShowPasswordValue = (): void => {
        dispatchState({type: ACTION_TOGGLE_REVEAL_PASSWORD_VALUE, payload: !state.revealPasswordValue});
    };
    const onPasswordInput = (event: unknown): void => {
        // @ts-expect-error unknown type
        dispatchState({type: ACTION_SET_PASSWORD, payload: event.detail.value ?? EMPTY_STRING});
    };
    const onUserNameInput = (event: unknown): void => {
        // @ts-expect-error unknown type
        dispatchState({type: ACTION_SET_USER_NAME, payload: event.detail.value ?? EMPTY_STRING});
    };

    return (
        <IonPage className="login-ion-page">
            <IonContent className="login-ion-content" scrollY={true}>
                {/* ── Header ── */}
                <header>
                    <div className="login-mayo-logo">
                        <div className="login">
                            <img
                                src="https://www.mayoclinic.org/~/media/images/mayologo.png"
                                alt="Mayo Clinic"
                            />
                            <h1>Welcome</h1>
                            <p>
                                Log in to&nbsp;
                                <span className="mc-color-text-action-default">
                                  Mayo Clinic Laboratories
                                </span>
                            </p>
                        </div>
                    </div>
                </header>
                {/* ── Main content ── */}
                <div className="content">
                    <div className="body-containers">
                        <div className="body-container-1">
                            {/* Login form card */}
                            <div className="login-form">
                                {/* Username */}
                                <div className="entry-item">
                                    <IonLabel className="form-label" position="stacked">
                                        <span className="label-sub">Professional </span>Username
                                    </IonLabel>
                                    <IonItem lines="none" className="input-item">
                                        <IonInput
                                            type="text"
                                            id="signInName"
                                            value={state.userName}
                                            onIonInput={onUserNameInput}
                                            autocomplete="username"
                                            aria-label="Professional Username"
                                        />
                                    </IonItem>
                                </div>
                                {/* Password */}
                                {state.passwordSignInInitiation && state.userName &&
                                    <div className="entry-item">
                                        <IonLabel className="form-label" position="stacked">
                                            Password
                                        </IonLabel>
                                        <div className="pwWrapper">
                                            <IonItem lines="none" className="input-item">
                                                <IonInput
                                                    type={state.revealPasswordValue ? "text" : "password"}
                                                    id="password"
                                                    value={state.password}
                                                    onIonInput={onPasswordInput}
                                                    autocomplete="current-password"
                                                    aria-label="Password"
                                                />
                                            </IonItem>
                                            <button
                                                type="button"
                                                className="btn-show-pw"
                                                onClick={onToggleShowPasswordValue}
                                                aria-label={state.revealPasswordValue ? "Hide password" : "Show password"}
                                            >
                                                {state.revealPasswordValue ? "HIDE" : "SHOW"}
                                            </button>
                                        </div>
                                    </div>
                                }
                                {/* Session status */}
                                {state.sessionStatus === SESSION_STATUS_ESTABLISHING && (
                                    <p>Establishing session...</p>
                                )}
                                {state.sessionError !== null && (
                                    <p style={{color: "red"}}>{state.sessionError}</p>
                                )}
                                {/* Log-in button */}
                                <div className="buttons">
                                    <button
                                        type="button"
                                        id="next"
                                        className="login-btn-primary"
                                        onClick={onLoginClick}
                                        disabled={!state.userName || state.sessionStatus === SESSION_STATUS_ESTABLISHING}
                                    >
                                        Log in
                                    </button>
                                </div>
                                {/* Secondary links */}
                                <ul className="secondary-actions-list">
                                    <li>
                                        <a
                                            href="https://profile.mayoclinic.org/recovery"
                                            target="_blank"
                                            rel="noreferrer"
                                        >
                                            Forgot username or password?&nbsp;
                                            <svg
                                                className="icon-external-link"
                                                xmlns="http://www.w3.org/2000/svg"
                                                viewBox="0 0 24 24"
                                                width="14"
                                                height="14"
                                                fill="currentColor"
                                                aria-hidden="true"
                                            >
                                                <path d="M14 3h7v7h-2V6.41l-9.29 9.3-1.42-1.42L17.59 5H14V3zM5 5h6V3H5C3.9 3 3 3.9 3 5v14c0 1.1.9 2 2 2h14c1.1 0 2-.9 2-2v-6h-2v6H5V5z" />
                                            </svg>
                                        </a>
                                    </li>
                                    <li>
                    <span>
                      Don't have an account?&nbsp;
                        <a
                            href="https://www.mayocliniclabs.com/register/index.php"
                            target="_blank"
                            rel="noreferrer"
                        >
                        Create one now.
                      </a>
                    </span>
                                    </li>
                                </ul>
                                {/* Employee login */}
                                <button
                                    type="button"
                                    className="btn-secondary employee-btn"
                                >
                                    Mayo Clinic Employee Log in
                                </button>
                            </div>
                            {/* Account help */}
                            <div className="account-help">
                                <p>
                                    Online support can be found under&nbsp;
                                    <a
                                        href="https://profile.mayoclinic.org/help"
                                        target="_blank"
                                        rel="noreferrer"
                                    >
                                        Account help
                                    </a>
                                    .
                                </p>
                            </div>
                        </div>
                    </div>
                </div>
                {/* ── Footer ── */}
                <footer>
                    <div className="row">
                        <ul>
                            <li>
                                <a
                                    href="https://www.mayoclinic.org/global"
                                    target="_blank"
                                    rel="noreferrer"
                                >
                                    Legal restrictions and terms of use applicable to this site
                                </a>
                            </li>
                            <li>Use of this site signifies your agreement to the terms of use.</li>
                            <li>
                                © 1998 –&nbsp;{new Date().getFullYear()} Mayo Foundation for Medical
                                Education and Research. All rights reserved.
                            </li>
                        </ul>
                    </div>
                </footer>
            </IonContent>
        </IonPage>
    );
};
