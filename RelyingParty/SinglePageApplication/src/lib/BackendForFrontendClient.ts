import {log} from "./Logging.ts";

const CONTENT_TYPE_APPLICATION_JSON: string = "application/json";
const ENDPOINT_SESSION: string = "/api/session";
const ENDPOINT_SESSION_STATUS: string = "/api/session/status";
const ENDPOINT_USER: string = "/api/user";
const HEADER_KEY_CONTENT_TYPE: string = "Content-Type";
const HYPERTEXT_TRANSFER_PROTOCOL_METHOD_DELETE: string = "DELETE";
const HYPERTEXT_TRANSFER_PROTOCOL_METHOD_GET: string = "GET";
const HYPERTEXT_TRANSFER_PROTOCOL_METHOD_POST: string = "POST";

export interface SessionEstablishmentResponse {
    session_status: string;
    subject: string;
}

export interface SessionStatusResponse {
    session_status: string;
    supplemental_authorization_url: string | null;
}

export interface UserResponse {
    primary_claims: Record<string, unknown>;
    session_status: string;
    subject: string;
    supplemental_claims: Record<string, unknown> | null;
}

async function executeRequest(
    endpoint: string,
    method: string,
    body: object | null
): Promise<Response> {
    const requestOptions: RequestInit = {
        credentials: "include",
        method: method,
    };
    if (body !== null) {
        requestOptions.headers = {
            [HEADER_KEY_CONTENT_TYPE]: CONTENT_TYPE_APPLICATION_JSON,
        };
        requestOptions.body = JSON.stringify(body);
    }
    const response: Response = await fetch(endpoint, requestOptions);
    return response;
}

export const deleteSessionAsync = async (): Promise<void> => {
    log(deleteSessionAsync.name, ENDPOINT_SESSION);
    const response: Response = await executeRequest(
        ENDPOINT_SESSION,
        HYPERTEXT_TRANSFER_PROTOCOL_METHOD_DELETE,
        null
    );
    if (!response.ok) {
        const errorText: string = await response.text();
        throw new Error(errorText);
    }
};

export const establishSessionAsync = async (
    idToken: string,
    accessToken: string
): Promise<SessionEstablishmentResponse> => {
    log(establishSessionAsync.name, ENDPOINT_SESSION);
    const requestBody: object = {
        id_token: idToken,
        access_token: accessToken,
    };
    const response: Response = await executeRequest(
        ENDPOINT_SESSION,
        HYPERTEXT_TRANSFER_PROTOCOL_METHOD_POST,
        requestBody
    );
    if (!response.ok) {
        const errorText: string = await response.text();
        throw new Error(errorText);
    }
    const result: SessionEstablishmentResponse = await response.json();
    return result;
};

export const fetchSessionStatusAsync = async (): Promise<SessionStatusResponse> => {
    log(fetchSessionStatusAsync.name, ENDPOINT_SESSION_STATUS);
    const response: Response = await executeRequest(
        ENDPOINT_SESSION_STATUS,
        HYPERTEXT_TRANSFER_PROTOCOL_METHOD_GET,
        null
    );
    if (!response.ok) {
        const errorText: string = await response.text();
        throw new Error(errorText);
    }
    const result: SessionStatusResponse = await response.json();
    return result;
};

export const fetchUserAsync = async (): Promise<UserResponse> => {
    log(fetchUserAsync.name, ENDPOINT_USER);
    const response: Response = await executeRequest(
        ENDPOINT_USER,
        HYPERTEXT_TRANSFER_PROTOCOL_METHOD_GET,
        null
    );
    if (!response.ok) {
        const errorText: string = await response.text();
        throw new Error(errorText);
    }
    const result: UserResponse = await response.json();
    return result;
};
