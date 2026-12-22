import type { components } from "@shared/api/schema";
import { isAxiosError } from "axios";

export type IApiErrorBody = components["schemas"]["ErrorBody"];

// "network": no answer; "server": the service broke; "request": it refused;
// "cancelled": nobody waits for the answer any more.
export type TApiErrorKind = "network" | "server" | "request" | "cancelled";

export class ApiError extends Error {
  constructor(
    readonly kind: TApiErrorKind,
    readonly status?: number,
    readonly body?: IApiErrorBody
  ) {
    super(body?.message ?? kind);
    this.name = "ApiError";
  }
}

const kindOf = (status: number | undefined): TApiErrorKind =>
  status === undefined ? "network" : status >= 500 ? "server" : "request";

export const toApiError = (error: unknown): unknown => {
  if (!isAxiosError<{ error?: IApiErrorBody }>(error)) {
    return error;
  }
  if (error.code === "ERR_CANCELED") {
    return new ApiError("cancelled");
  }
  return new ApiError(kindOf(error.response?.status), error.response?.status, error.response?.data?.error);
};

export const errorBodyOf = (error: unknown) => (error instanceof ApiError ? error.body : undefined);

export const messageKeyOf = (error: unknown) => errorBodyOf(error)?.message_key;

// The server refused for good, so trying the same again cannot help.
export const isRefusal = (error: unknown) =>
  error instanceof ApiError && error.kind === "request" && error.status !== 408 && error.status !== 429;
