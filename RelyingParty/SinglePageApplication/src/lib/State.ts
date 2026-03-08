import {log} from "./Logging.ts";
import {type UserResponse} from "./BackendForFrontendClient.ts";
import {EMPTY_STRING} from "./entra_external_id_client/Constants.ts";
import {type SuccessResponseType, type TokenResponseType} from "./entra_external_id_client/ResponseTypes.ts";
import {
    type ICustomAuthPublicClientApplication,
} from "@azure/msal-browser/custom-auth";

export interface IAction {
    type: string;
    payload: any;
}
export interface IState {
    customAuthenticationApplication: ICustomAuthPublicClientApplication|null
    loggingIn: boolean;
    password: string;
    passwordSignInInitiation: SuccessResponseType|null;
    revealPasswordValue: boolean;
    sessionError: string|null;
    sessionStatus: string|null;
    supplementalAuthorizationUrl: string|null;
    token: TokenResponseType|null;
    userErrorMessage: string|null;
    userName: string;
    userResponse: UserResponse|null;
}
export const ACTION_APPLICATION_INITIALIZED: string = "APPLICATION_INITIALIZED";
export const ACTION_PASSWORD_SIGN_IN_INITIATED: string = "PASSWORD_SIGN_IN_INITIATED";
export const ACTION_SESSION_COMPLETE: string = "SESSION_COMPLETE";
export const ACTION_SESSION_ERROR: string = "SESSION_ERROR";
export const ACTION_SESSION_ESTABLISHED: string = "SESSION_ESTABLISHED";
export const ACTION_SESSION_ESTABLISHING: string = "SESSION_ESTABLISHING";
export const ACTION_SET_PASSWORD: string = "SET_PASSWORD";
export const ACTION_SET_USER_ERROR_MESSAGE: string = "SET_USER_ERROR_MESSAGE";
export const ACTION_SET_USER_NAME: string = "SET_USER_NAME";
export const ACTION_SET_USER_RESPONSE: string = "SET_USER_RESPONSE";
export const ACTION_SIGNED_IN: string = "SIGNED_IN";
export const ACTION_TOGGLE_LOGGING_IN: string = "TOGGLE_LOGGING_IN";
export const ACTION_TOGGLE_REVEAL_PASSWORD_VALUE: string = "TOGGLE_REVEAL_PASSWORD";

const doReduceState = (state: IState, action: IAction): IState => {
    switch (action.type) {
        case ACTION_APPLICATION_INITIALIZED: {
            const result: IState = {...state};
            result.customAuthenticationApplication = action.payload;
            return result;
        }
        case ACTION_PASSWORD_SIGN_IN_INITIATED: {
            const result: IState = {...state};
            result.passwordSignInInitiation = action.payload;
            return result;
        }
        case ACTION_SESSION_COMPLETE: {
            const result: IState = {...state};
            result.sessionStatus = action.payload;
            result.supplementalAuthorizationUrl = null;
            return result;
        }
        case ACTION_SESSION_ERROR: {
            const result: IState = {...state};
            result.sessionError = action.payload;
            return result;
        }
        case ACTION_SESSION_ESTABLISHED: {
            const result: IState = {...state};
            result.sessionStatus = action.payload.sessionStatus;
            result.supplementalAuthorizationUrl = action.payload.supplementalAuthorizationUrl;
            return result;
        }
        case ACTION_SESSION_ESTABLISHING: {
            const result: IState = {...state};
            result.sessionError = null;
            result.sessionStatus = action.payload;
            return result;
        }
        case ACTION_SET_PASSWORD: {
            const result: IState = {...state};
            result.password = action.payload;
            return result;
        }
        case ACTION_SET_USER_ERROR_MESSAGE: {
            const result: IState = {...state};
            result.userErrorMessage = action.payload;
            return result;
        }
        case ACTION_SET_USER_NAME: {
            const result: IState = {...state};
            result.userName = action.payload;
            return result;
        }
        case ACTION_SET_USER_RESPONSE: {
            const result: IState = {...state};
            result.userResponse = action.payload;
            return result;
        }
        case ACTION_SIGNED_IN: {
            const result: IState = {...state};
            result.token = action.payload;
            result.passwordSignInInitiation = null;
            return result;
        }
        case ACTION_TOGGLE_LOGGING_IN: {
            const result: IState = {...state};
            result.loggingIn = action.payload;
            return result;
        }
        case ACTION_TOGGLE_REVEAL_PASSWORD_VALUE: {
            const result: IState = {...state};
            result.revealPasswordValue = action.payload;
            return result;
        }
        default: {
            const result: IState = {...state};
            return result;
        }
    }
}

export const initializeState = (): IState => {
    const result: IState = {
        customAuthenticationApplication: null,
        loggingIn: false,
        password: EMPTY_STRING,
        passwordSignInInitiation: null,
        revealPasswordValue: false,
        sessionError: null,
        sessionStatus: null,
        supplementalAuthorizationUrl: null,
        token: null,
        userErrorMessage: null,
        userName: EMPTY_STRING,
        userResponse: null,
    };
    return result;
}

export const reduceState = (state: IState, action: IAction): IState => {
    log(reduceState.name, action.type)
    const result: IState = doReduceState(state, action);
    log(reduceState.name, result)
    return result;
}