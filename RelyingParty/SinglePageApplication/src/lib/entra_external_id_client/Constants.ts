
export const CHALLENGE_TYPE_OUT_OF_BAND: string = "oob";
export const CHALLENGE_TYPE_PASSWORD: string = "password";
export const CHALLENGE_TYPE_REDIRECT = "redirect"
export const CHALLENGE_TYPE_OUT_OF_BAND_REDIRECT: string = `${CHALLENGE_TYPE_OUT_OF_BAND} ${CHALLENGE_TYPE_REDIRECT}`;
export const CHALLENGE_TYPE_OUT_OF_BAND_PASSWORD_REDIRECT: string = `${CHALLENGE_TYPE_OUT_OF_BAND} ${CHALLENGE_TYPE_PASSWORD} ${CHALLENGE_TYPE_REDIRECT}`;
export const CHALLENGE_TYPE_PASSWORD_REDIRECT: string = `${CHALLENGE_TYPE_PASSWORD} ${CHALLENGE_TYPE_REDIRECT}`;
export const CHALLENGE_TYPE_PASSWORD_OUT_OF_BAND_REDIRECT: string = `${CHALLENGE_TYPE_PASSWORD} ${CHALLENGE_TYPE_OUT_OF_BAND_REDIRECT}`;

export const CONTENT_TYPE_FORM: string = "application/x-www-form-urlencoded";

export const EMPTY_STRING: string = "";

export const GRANT_TYPE_OUT_OF_BAND: string = "oob";
export const GRANT_TYPE_PASSWORD: string = "password";

export const HEADER_KEY_CONTENT_TYPE: string = "Content-Type";

export const HYPERTEXT_TRANSFER_PROTOCOL_METHOD_POST: string = "POST";

export const SCOPE_OPENID_OFFLINE_ACCESS: string = "openid offline_access"