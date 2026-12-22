import { ApiError, type IApiErrorBody } from "@shared/api/api-error";
import { httpClientHandlers } from "@shared/api/http-client";

export interface IStreamEvent {
  name: string;
  data: unknown;
}

interface IStreamOptions {
  method?: "GET" | "POST";
  body?: unknown;
  signal: AbortSignal;
  onEvent: (event: IStreamEvent) => void;
}

// Turns chunks of a text/event-stream body into events. An event may arrive
// split across chunks; comment lines (keep-alives) are skipped.
export const parseEventStream = () => {
  let buffer = "";
  return {
    push(chunk: string): IStreamEvent[] {
      buffer += chunk.replace(/\r\n/g, "\n");
      const events: IStreamEvent[] = [];
      let boundary = buffer.indexOf("\n\n");
      while (boundary !== -1) {
        const block = buffer.slice(0, boundary);
        buffer = buffer.slice(boundary + 2);
        let name = "message";
        const data: string[] = [];
        for (const line of block.split("\n")) {
          if (line.startsWith(":")) continue;
          const separator = line.indexOf(":");
          const field = separator === -1 ? line : line.slice(0, separator);
          const value = separator === -1 ? "" : line.slice(separator + 1).replace(/^ /, "");
          if (field === "event") name = value;
          if (field === "data") data.push(value);
        }
        if (data.length > 0) {
          events.push({ name, data: JSON.parse(data.join("\n")) });
        }
        boundary = buffer.indexOf("\n\n");
      }
      return events;
    }
  };
};

const refusalOf = async (response: Response) => {
  const body = (await response.json().catch(() => undefined)) as { error?: IApiErrorBody } | undefined;
  return new ApiError(response.status >= 500 ? "server" : "request", response.status, body?.error);
};

const open = (path: string, { method = "GET", body, signal }: IStreamOptions) => {
  const token = httpClientHandlers()?.getAccessToken();
  return fetch(`/api${path}`, {
    method,
    signal,
    credentials: "include",
    headers: {
      Accept: "text/event-stream",
      ...(body === undefined ? {} : { "Content-Type": "application/json" }),
      ...(token ? { Authorization: `Bearer ${token}` } : {})
    },
    body: body === undefined ? undefined : JSON.stringify(body)
  });
};

// A token the server refuses is refreshed once; a second refusal ends the session.
const openWithSession = async (path: string, options: IStreamOptions) => {
  const response = await open(path, options);
  if (response.status !== 401) return response;
  const refusal = await refusalOf(response);
  const handlers = httpClientHandlers();
  if (refusal.body?.message_key !== "invalid_token" || !handlers) throw refusal;
  const token = await handlers.refreshToken();
  if (!token) {
    handlers.endSession();
    throw refusal;
  }
  const repeated = await open(path, options);
  if (repeated.status === 401) {
    handlers.endSession();
    throw await refusalOf(repeated);
  }
  return repeated;
};

const readEvents = async (body: NonNullable<Response["body"]>, onEvent: IStreamOptions["onEvent"]) => {
  const reader = body.pipeThrough(new TextDecoderStream()).getReader();
  const parser = parseEventStream();
  for (;;) {
    const { value, done } = await reader.read();
    if (done) return;
    for (const event of parser.push(value)) {
      if (event.name === "error") throw new ApiError("request", undefined, event.data as IApiErrorBody);
      onEvent(event);
    }
  }
};

// Opens a stream with the session's token and hands each event to onEvent.
// Aborting the signal ends the stream quietly; an "error" event rejects with
// the ApiError it carries. Like httpClient, only entities/*/api may import it.
export const streamEvents = async (path: string, options: IStreamOptions): Promise<void> => {
  try {
    const response = await openWithSession(path, options);
    if (!response.ok || !response.body) throw await refusalOf(response);
    await readEvents(response.body, options.onEvent);
  } catch (error) {
    if (options.signal.aborted) return;
    if (error instanceof ApiError) throw error;
    throw new ApiError("network");
  }
};
