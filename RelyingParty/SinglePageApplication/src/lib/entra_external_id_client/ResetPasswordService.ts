import { CLIENT_IDENTIFIER, ENVIRONMENT } from "./Configuration.ts"
import { postRequestAsync } from "./RequestClient";
import { type ChallengeForm, type ChallengeRequest, type ResetPasswordStartRequest, type ResetPasswordSubmitForm, type ResetPasswordSubmitRequest } from "./RequestTypes";
import { type ChallengeResetResponse, type ChallengeResponse, type ResetPasswordSubmitResponse } from "./ResponseTypes";
import {
  CHALLENGE_TYPE_OUT_OF_BAND,
  CHALLENGE_TYPE_OUT_OF_BAND_REDIRECT,
  CHALLENGE_TYPE_PASSWORD_OUT_OF_BAND_REDIRECT
} from "./Constants.ts";

export const resetStartAsync = async ({ username }: { username: string }): Promise<unknown> => {
  const payload: ResetPasswordStartRequest = {
    username,
    client_id: CLIENT_IDENTIFIER,
    challenge_type: CHALLENGE_TYPE_PASSWORD_OUT_OF_BAND_REDIRECT,
  };
  const result: unknown = await postRequestAsync(ENVIRONMENT.resourceResetPasswordStart, payload);
  return result;
};

export const resetChallengeAsync = async ({ continuation_token }: { continuation_token: string }): Promise<ChallengeResponse> => {
  const payload: ChallengeRequest = {
    continuation_token,
    client_id: CLIENT_IDENTIFIER,
    challenge_type: CHALLENGE_TYPE_OUT_OF_BAND_REDIRECT,
  };
  const result: ChallengeResponse = await postRequestAsync(ENVIRONMENT.resourceResetPasswordChallenge, payload);
  return result;
};

export const resetSubmitOneTimePasscodeAsync = async (payload: ChallengeForm): Promise<ChallengeResetResponse> => {
  const effectivePayload = {
    client_id: CLIENT_IDENTIFIER,
    continuation_token: payload.continuation_token,
    oob: payload.oob,
    grant_type: CHALLENGE_TYPE_OUT_OF_BAND,
  };
  const result: ChallengeResetResponse = await postRequestAsync(ENVIRONMENT.resourceResetPasswordContinue, effectivePayload);
  return result;
};

export const resetSubmitNewPasswordAsync = async (payload: ResetPasswordSubmitForm): Promise<ResetPasswordSubmitResponse> => {
  const effectivePayload: ResetPasswordSubmitRequest = {
    client_id: CLIENT_IDENTIFIER,
    continuation_token: payload.continuation_token,
    new_password: payload.new_password,
  };
  const result: ResetPasswordSubmitResponse = await postRequestAsync(ENVIRONMENT.resourceResetPasswordSubmit, effectivePayload);
  return result;
};

export const resetPoll = async (continuation_token: string): Promise<ChallengeResetResponse> => {
  const effectivePayload = {
    client_id: CLIENT_IDENTIFIER,
    continuation_token,
  };
  const result: ChallengeResetResponse = await postRequestAsync(ENVIRONMENT.resourceResetPasswordPollCompletion, effectivePayload);
  return result;
};
