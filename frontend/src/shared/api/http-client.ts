import { messageKeyOf, toApiError } from "@shared/api/api-error";
import axios, { type AxiosRequestConfig, type InternalAxiosRequestConfig } from "axios";

export interface IRequestConfig extends AxiosRequestConfig {
  // Who tells the person about a failure: the client in common words, or the
  // caller, which then must show its own message.
  errorNotice?: "common" | "caller";
  // Errors the caller reacts to itself; any other one still gets the notice.
  handledErrorKeys?: string[];
  // For requests made by the refresh itself: waiting for it would never end.
  skipSessionRefresh?: boolean;
  withoutToken?: boolean;
}

type TSentConfig = IRequestConfig & InternalAxiosRequestConfig & { viewerId?: number | null; isSessionRetry?: boolean };

export interface IHttpClientHandlers {
  getAccessToken: () => string | null;
  getViewerId: () => number | null;
  // Resolves without a token when the session is over, rejects when the server
  // could not be reached and the session may still be alive.
  refreshToken: () => Promise<string | undefined>;
  endSession: () => void;
  notify: (error: unknown) => void;
}

const client = axios.create({ baseURL: "/api", withCredentials: true, paramsSerializer: { indexes: null } });

let handlers: IHttpClientHandlers | null = null;

// The client knows nothing about the session: the application connects them.
export const configureHttpClient = (newHandlers: IHttpClientHandlers) => {
  handlers = newHandlers;
};

// The stream reader opens its own connection with the same session.
export const httpClientHandlers = () => handlers;

client.interceptors.request.use((config) => {
  const sent = config as TSentConfig;
  const token = handlers?.getAccessToken();
  sent.viewerId ??= handlers?.getViewerId() ?? null;
  if (token && !sent.withoutToken) {
    sent.headers.Authorization = `Bearer ${token}`;
  }
  return sent;
});

// Repeats the request once with a new token or throws what went wrong.
const repeatWithNewSession = async (error: unknown, config: TSentConfig) => {
  const isTokenRejected =
    axios.isAxiosError(error) && error.response?.status === 401 && messageKeyOf(toApiError(error)) === "invalid_token";
  // A request of the previous person must never be repeated for the next one.
  const isSamePerson = () => config.viewerId === (handlers?.getViewerId() ?? null);

  if (!handlers || !isTokenRejected || config.skipSessionRefresh || !isSamePerson()) {
    throw error;
  }
  if (config.isSessionRetry) {
    handlers.endSession();
    throw error;
  }
  const token = await handlers.refreshToken();
  if (!token) {
    handlers.endSession();
    throw error;
  }
  if (!isSamePerson()) {
    throw error;
  }
  config.isSessionRetry = true;
  return client.request(config);
};

const needsNotice = (error: unknown, config: TSentConfig) => {
  const { errorNotice, handledErrorKeys } = config;
  const messageKey = messageKeyOf(error);
  return errorNotice !== "caller" && !(messageKey !== undefined && handledErrorKeys?.includes(messageKey));
};

client.interceptors.response.use(undefined, async (error: unknown) => {
  const config = axios.isAxiosError(error) ? (error.config as TSentConfig | undefined) : undefined;
  if (!config) {
    throw toApiError(error);
  }
  try {
    return await repeatWithNewSession(error, config);
  } catch (failure) {
    const apiError = toApiError(failure);
    // The repeated request has already told about its own failure.
    if (!config.isSessionRetry || failure === error) {
      if (needsNotice(apiError, config)) {
        handlers?.notify(apiError);
      }
    }
    throw apiError;
  }
});

export const httpClient = {
  get: <TResponse>(url: string, config?: IRequestConfig) => client.get<TResponse>(url, config),
  post: <TResponse>(url: string, body?: unknown, config?: IRequestConfig) => client.post<TResponse>(url, body, config),
  put: <TResponse>(url: string, body?: unknown, config?: IRequestConfig) => client.put<TResponse>(url, body, config),
  patch: <TResponse>(url: string, body?: unknown, config?: IRequestConfig) =>
    client.patch<TResponse>(url, body, config),
  delete: <TResponse>(url: string, config?: IRequestConfig) => client.delete<TResponse>(url, config),
  // For tests: answers requests instead of the network.
  setAdapter: (adapter: AxiosRequestConfig["adapter"]) => {
    client.defaults.adapter = adapter;
  }
};
