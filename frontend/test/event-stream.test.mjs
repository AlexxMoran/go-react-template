import assert from "node:assert/strict";
import { afterEach, beforeEach, test } from "vitest";
import { ApiError } from "../src/shared/api/api-error.ts";
import { parseEventStream, streamEvents } from "../src/shared/api/event-stream.ts";
import { configureHttpClient } from "../src/shared/api/http-client.ts";

const realFetch = globalThis.fetch;
let token, refreshes, ended, calls;

// A response whose body arrives in the given chunks.
const streamed = (chunks, { status = 200 } = {}) => {
  const encoder = new TextEncoder();
  return new Response(
    new ReadableStream({
      start(controller) {
        for (const chunk of chunks) controller.enqueue(encoder.encode(chunk));
        controller.close();
      }
    }),
    { status, headers: { "Content-Type": "text/event-stream" } }
  );
};

const refused = (status, key) =>
  new Response(JSON.stringify({ error: { message: "Words of the server", message_key: key } }), {
    status,
    headers: { "Content-Type": "application/json" }
  });

const answerFetch = (reply) => {
  globalThis.fetch = async (url, init) => {
    calls.push({ url, authorization: init.headers.Authorization, method: init.method });
    return reply(calls.length, init);
  };
};

beforeEach(() => {
  token = "token1";
  refreshes = 0;
  ended = 0;
  calls = [];
  configureHttpClient({
    getAccessToken: () => token,
    getViewerId: () => 1,
    refreshToken: async () => {
      refreshes++;
      token = "token2";
      return token;
    },
    endSession: () => {
      ended++;
    },
    notify: () => {}
  });
});
afterEach(() => {
  globalThis.fetch = realFetch;
});

test("parser joins an event split across two chunks", () => {
  const parser = parseEventStream();
  assert.deepEqual(parser.push('event: tick\ndata: {"n"'), []);
  assert.deepEqual(parser.push(":1}\n\n"), [{ name: "tick", data: { n: 1 } }]);
});

test("parser skips keep-alive comments", () => {
  const parser = parseEventStream();
  assert.deepEqual(parser.push(": keep-alive\n\ndata: 5\n\n"), [{ name: "message", data: 5 }]);
});

test("stream sends the bearer token and delivers events in order", async () => {
  answerFetch(() => streamed(['event: tick\ndata: {"n":1}\n\n', 'event: tick\ndata: {"n":2}\n\n']));
  const events = [];
  await streamEvents("/dev/stream", { signal: new AbortController().signal, onEvent: (event) => events.push(event) });

  assert.deepEqual(calls[0], { url: "/api/dev/stream", authorization: "Bearer token1", method: "GET" });
  assert.deepEqual(
    events.map((event) => event.data.n),
    [1, 2]
  );
});

test("stream retries once after invalid_token", async () => {
  answerFetch((call) => (call === 1 ? refused(401, "invalid_token") : streamed(['data: "ok"\n\n'])));
  const events = [];
  await streamEvents("/dev/stream", { signal: new AbortController().signal, onEvent: (event) => events.push(event) });

  assert.equal(refreshes, 1);
  assert.equal(calls[1].authorization, "Bearer token2");
  assert.deepEqual(events, [{ name: "message", data: "ok" }]);
});

test("stream ends the session on a second invalid_token", async () => {
  answerFetch(() => refused(401, "invalid_token"));
  await assert.rejects(
    streamEvents("/dev/stream", { signal: new AbortController().signal, onEvent: () => {} }),
    (error) => error instanceof ApiError && error.status === 401
  );
  assert.equal(refreshes, 1);
  assert.equal(ended, 1);
});

test("error event rejects with ApiError carrying its message_key", async () => {
  answerFetch(() =>
    streamed(['data: 1\n\nevent: error\ndata: {"message":"Gone","message_key":"not_found"}\n\ndata: 2\n\n'])
  );
  const events = [];
  await assert.rejects(
    streamEvents("/dev/stream", { signal: new AbortController().signal, onEvent: (event) => events.push(event) }),
    (error) => error instanceof ApiError && error.body?.message_key === "not_found"
  );
  assert.deepEqual(events, [{ name: "message", data: 1 }]);
});

test("abort resolves without calling onEvent again", async () => {
  const controller = new AbortController();
  let push;
  globalThis.fetch = async (_url, init) =>
    new Response(
      new ReadableStream({
        start(streamController) {
          push = (text) => streamController.enqueue(new TextEncoder().encode(text));
          init.signal.addEventListener("abort", () =>
            streamController.error(new DOMException("Aborted", "AbortError"))
          );
        }
      }),
      { status: 200 }
    );
  const events = [];
  const done = streamEvents("/dev/stream", { signal: controller.signal, onEvent: (event) => events.push(event) });
  await new Promise((resolve) => setTimeout(resolve, 0));
  push("data: 1\n\n");
  await new Promise((resolve) => setTimeout(resolve, 0));
  controller.abort();
  await done;
  assert.deepEqual(events, [{ name: "message", data: 1 }]);
});
