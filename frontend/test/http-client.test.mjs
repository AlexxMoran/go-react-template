import { AxiosError } from "axios";
import assert from "node:assert/strict";
import { afterEach, beforeEach, test } from "vitest";
import { ApiError } from "../src/shared/api/api-error.ts";
import { configureHttpClient, httpClient } from "../src/shared/api/http-client.ts";
import i18n, { i18nReady } from "../src/shared/config/i18n/config.ts";
import { errorText, needsCommonNotice } from "../src/shared/lib/error-text.ts";

let sent, notices, refreshes, ended, viewer, refresh;
const answer = (reply) =>
  httpClient.setAdapter(async (config) => {
    sent.push({ url: config.url, token: config.headers.Authorization });
    const { status, key, message, code } = await reply(config, sent.length);
    if (code) throw new AxiosError(code, code, config);
    const response = {
      status,
      data: key ? { error: { message: message ?? "Words of the server", message_key: key } } : {},
      headers: {},
      config
    };
    if (status >= 400) throw new AxiosError("failed", "ERR", config, {}, response);
    return response;
  });
beforeEach(async () => {
  await i18nReady;
  sent = [];
  notices = [];
  refreshes = 0;
  ended = 0;
  viewer = 1;
  refresh = async () => "new";
  configureHttpClient({
    getAccessToken: () => "old",
    getViewerId: () => viewer,
    refreshToken: () => {
      refreshes++;
      return refresh();
    },
    endSession: () => {
      ended++;
    },
    notify: (error) => notices.push(error)
  });
});
afterEach(() => i18n.changeLanguage("en"));
const invalid = { status: 401, key: "invalid_token" };

test("a request is repeated once with the new session", async () => {
  answer((config, count) => (count === 1 ? invalid : { status: 200 }));
  assert.equal((await httpClient.get("/items")).status, 200);
  assert.deepEqual([sent.length, refreshes, ended, notices.length], [2, 1, 0, 0]);
});
test("a request rejected again ends the session and is told about once", async () => {
  answer(() => invalid);
  await assert.rejects(httpClient.get("/items"), ApiError);
  assert.deepEqual([sent.length, refreshes, ended, notices.length], [2, 1, 1, 1]);
});
test("a repeated request that fails for another reason is told about once", async () => {
  answer((config, count) => (count === 1 ? invalid : { status: 500 }));
  await assert.rejects(httpClient.get("/items"), (error) => error.kind === "server");
  assert.deepEqual([sent.length, ended, notices.length], [2, 0, 1]);
});
test("a refresh that never reached the server fails the request and keeps the session", async () => {
  answer(() => invalid);
  refresh = async () => {
    throw new ApiError("network");
  };
  await assert.rejects(httpClient.get("/items"), (error) => error.kind === "network");
  assert.deepEqual([sent.length, ended, notices.length], [1, 0, 1]);
});
test("a refused refresh ends the session", async () => {
  answer(() => invalid);
  refresh = async () => undefined;
  await assert.rejects(httpClient.get("/items"), ApiError);
  assert.deepEqual([sent.length, ended], [1, 1]);
});
test("a request of the previous person is never repeated for the next one", async () => {
  answer(() => {
    viewer = 2;
    return invalid;
  });
  await assert.rejects(httpClient.post("/items"), ApiError);
  assert.deepEqual([sent.length, refreshes, ended], [1, 0, 0]);
  sent = [];
  viewer = 1;
  answer(() => invalid);
  refresh = async () => {
    viewer = 2;
    return "new";
  };
  await assert.rejects(httpClient.post("/items"), ApiError);
  assert.equal(sent.length, 1);
});
test("requests of the refresh itself do not wait for it and can go without a token", async () => {
  answer(() => invalid);
  await assert.rejects(
    httpClient.post("/auth/refresh", {}, { skipSessionRefresh: true, withoutToken: true, errorNotice: "caller" }),
    ApiError
  );
  assert.deepEqual([refreshes, sent[0].token, notices.length], [0, undefined, 0]);
});
test("a caller that shows its own message gets no second one", async () => {
  answer(() => ({ status: 409, key: "email_taken" }));
  await assert.rejects(httpClient.post("/items", {}, { errorNotice: "caller" }), ApiError);
  await assert.rejects(httpClient.post("/items", {}, { handledErrorKeys: ["email_taken"] }), ApiError);
  assert.equal(notices.length, 0);
  await assert.rejects(httpClient.post("/items", {}, { handledErrorKeys: ["other"] }), ApiError);
  assert.equal(notices.length, 1);
});
test("a lost connection and a cancelled request are told apart", async () => {
  answer(() => ({ code: "ERR_NETWORK" }));
  await assert.rejects(httpClient.get("/items"), (error) => error.kind === "network" && needsCommonNotice(error));
  answer(() => ({ code: "ERR_CANCELED" }));
  await assert.rejects(httpClient.get("/items"), (error) => error.kind === "cancelled" && !needsCommonNotice(error));
});
test("a wrong field gets no common notice", () => {
  assert.equal(needsCommonNotice(new ApiError("request", 422)), false);
  assert.equal(needsCommonNotice(new ApiError("request", 409)), true);
});
test("failures are told in the language of the site, the reason first", async () => {
  const body = (message_key) => ({ message: "Words of the server", message_key });
  await i18n.changeLanguage("ru");
  for (const error of [
    new ApiError("network"),
    new ApiError("server", 500, body("x")),
    new ApiError("request", 409, body("email_taken")),
    new ApiError("request", 400)
  ])
    assert.match(errorText(error), /[А-Яа-я]/);
  assert.equal(
    errorText(new ApiError("request", 409, body("email_taken")), "error_unexpected"),
    i18n.t("apiError_email_taken")
  );
  assert.equal(
    errorText(new ApiError("request", 409, body("unknown")), "error_unexpected"),
    i18n.t("error_unexpected")
  );
  assert.equal(errorText(new ApiError("request", 409, body("unknown"))), "Words of the server");
});
