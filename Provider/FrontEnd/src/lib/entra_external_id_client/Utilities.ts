import {EMPTY_STRING} from "./Constants.ts";

export const parseJwt = (token: string):any =>  {
  const base64UrlEncoded = token.split(".")[1];
  const base64 = base64UrlEncoded.replace(/-/g, "+").replace(/_/g, "/");
  const jsonPayload = decodeURIComponent(
    window
      .atob(base64)
      .split(EMPTY_STRING)
      .map(function (c) {
        return "%" + ("00" + c.charCodeAt(0).toString(16)).slice(-2);
      })
      .join(EMPTY_STRING)
  );
  const result: any = JSON.parse(jsonPayload);
  return result;
}

export const validateEmail = (email: string): boolean => {
    const regularExpression: RegExp = /^[^\s@]+@[^\s@]+\.[^\s@]+$/;
    const normalized: string = String(email).toLowerCase();
    const result: boolean = regularExpression.test(normalized);
    return result
}
