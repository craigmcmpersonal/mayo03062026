import { CLIENT_IDENTIFIER, ENVIRONMENT } from "./Configuration.ts";
import { postRequestAsync } from "./RequestClient";
import { type ChallengeRequest, type SignInStartRequest, type TokenRequestType, type TokenSignInType } from "./RequestTypes";
import { type SuccessResponseType, type TokenResponseType} from "./ResponseTypes";
import {
  CHALLENGE_TYPE_OUT_OF_BAND_PASSWORD_REDIRECT,
  CHALLENGE_TYPE_PASSWORD_REDIRECT, GRANT_TYPE_OUT_OF_BAND,
  GRANT_TYPE_PASSWORD,
  SCOPE_OPENID_OFFLINE_ACCESS
} from "./Constants.ts";

export const signInStartAsync = async ({ username }: { username: string }): Promise<SuccessResponseType> => {
  const payload: SignInStartRequest = {
    username,
    client_id: CLIENT_IDENTIFIER,
    challenge_type: CHALLENGE_TYPE_OUT_OF_BAND_PASSWORD_REDIRECT,
  };
  const result: SuccessResponseType = await postRequestAsync(ENVIRONMENT.resourceOAuthInitiation, payload);
  return result;
};

export const signInChallengeAsync = async ({ continuation_token }: { continuation_token: string }): Promise<SuccessResponseType> => {
  const payload: ChallengeRequest = {
    continuation_token,
    client_id: CLIENT_IDENTIFIER,
    challenge_type: CHALLENGE_TYPE_PASSWORD_REDIRECT,
  };
  const result: SuccessResponseType = await postRequestAsync(ENVIRONMENT.resourceOauthChallenge, payload);
  return result;
};

export const signInTokenRequestAsync = async (request: TokenSignInType): Promise<TokenResponseType> => {
  const payload: TokenRequestType = {
    ...request,
    client_id: CLIENT_IDENTIFIER,
    challenge_type: CHALLENGE_TYPE_PASSWORD_REDIRECT,
    scope: SCOPE_OPENID_OFFLINE_ACCESS,
  };
  switch (request.grant_type) {
    case GRANT_TYPE_PASSWORD:
      payload.password = request.password;
      break;
    case GRANT_TYPE_OUT_OF_BAND:
      payload.oob = request.oob;
      break;
  }
  const result: TokenResponseType = await postRequestAsync(ENVIRONMENT.resourceOauthToken, payload);
  return result;
};
