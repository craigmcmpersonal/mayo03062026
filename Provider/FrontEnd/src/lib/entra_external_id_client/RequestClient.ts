import { type ErrorResponseType } from "./ResponseTypes";
import {CONTENT_TYPE_FORM, EMPTY_STRING, HEADER_KEY_CONTENT_TYPE, HYPERTEXT_TRANSFER_PROTOCOL_METHOD_POST} from "./Constants.ts";

export const postRequestAsync = async (resource: string, payloadExtension: any): Promise<any> => {
  const body = new URLSearchParams(payloadExtension as any);
  const response = await fetch(resource, {

    method: HYPERTEXT_TRANSFER_PROTOCOL_METHOD_POST,
    headers: {
      [HEADER_KEY_CONTENT_TYPE]: CONTENT_TYPE_FORM,
    },
    body,
  });

  if (!response.ok) {
    try {
      const errorData: ErrorResponseType = await response.json();
      throw errorData;
    } catch (jsonError) {
      if (jsonError as ErrorResponseType) {
        throw jsonError
      } else {
        const errorData = {
          error: response.status,
          description: response.statusText,
          codes: [],
          timestamp: EMPTY_STRING,
          trace_id: EMPTY_STRING,
          correlation_id: EMPTY_STRING,
        };
        throw errorData;
      }
    }
  } else {
    const result: any = await response.json();
    return result;
  }
};
