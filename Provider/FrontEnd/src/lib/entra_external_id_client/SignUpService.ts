import { CLIENT_IDENTIFIER, ENVIRONMENT } from "./Configuration.ts";
import { postRequestAsync } from "./RequestClient";
import { type ChallengeForm, type SignUpChallengeRequest, type SignUpFormPassword, type SignUpStartRequest } from "./RequestTypes";
import { type ChallengeResponse } from "./ResponseTypes";
import {CHALLENGE_TYPE_PASSWORD_OUT_OF_BAND_REDIRECT, GRANT_TYPE_OUT_OF_BAND, GRANT_TYPE_PASSWORD} from "./Constants.ts";

export const signupStart = async (payload: SignUpFormPassword): Promise<any> => {
  const effectivePayload: SignUpStartRequest = {
    attributes: {
      givenName: payload.name,
      surname: payload.surname,
    },
    username: payload.username,
    password: payload.password,
    client_id: CLIENT_IDENTIFIER,
    challenge_type: CHALLENGE_TYPE_PASSWORD_OUT_OF_BAND_REDIRECT,
  };
  const result: any = await postRequestAsync(ENVIRONMENT.resourceSignupStart, effectivePayload);
  return result;
};

export const signupChallengeAsync = async (payload: ChallengeForm):Promise<ChallengeResponse> => {
  const effectivePayload: SignUpChallengeRequest = {
    client_id: CLIENT_IDENTIFIER,
    challenge_type: CHALLENGE_TYPE_PASSWORD_OUT_OF_BAND_REDIRECT,
    continuation_token: payload.continuation_token,
  };
  const result: any = await postRequestAsync(ENVIRONMENT.resourceSignupChallenge, effectivePayload);
  return result;
};

export const signUpSubmitOneTimePasscodeAsync = async (payload: ChallengeForm): Promise<any> => {
  const effectivePayload = {
    client_id: CLIENT_IDENTIFIER,
    continuation_token: payload.continuation_token,
    oob: payload.oob,
    grant_type: GRANT_TYPE_OUT_OF_BAND,
  };
  const result: any = await postRequestAsync(ENVIRONMENT.resourceSignupContinue, effectivePayload);
  return result;
};

export const signUpSubmitPasswordAsync = async (payload: ChallengeForm): Promise<any> => {
  const effectivePayload = {
    client_id: CLIENT_IDENTIFIER,
    continuation_token: payload.continuation_token,
    password: payload.password,
    grant_type: GRANT_TYPE_PASSWORD,
  };
  const result: any = await postRequestAsync(ENVIRONMENT.resourceSignupContinue, effectivePayload);
  return result;
};
