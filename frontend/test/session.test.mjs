import assert from "node:assert/strict";
import { test } from "vitest";
import { ApiError } from "../src/shared/api/api-error.ts";
import { SessionService } from "../src/entities/session/model/session-service.ts";

const rejected = (status, messageKey = "invalid_token") =>
  new ApiError(status >= 500 ? "server" : "request", status, { message: messageKey, message_key: messageKey });
const lost = () => new ApiError("network");
const token = (id) => `header.${Buffer.from(JSON.stringify({ sub: String(id) })).toString("base64url")}.signature`;
const signedIn = (api, options) => {
  const service = new SessionService(api, undefined, options);
  service.me = { id: 1 };
  service.accessToken = token(1);
  return service;
};

test("only a refusal of the server ends the session", async () => {
  for (const failure of [lost(), rejected(503), rejected(429)]) {
    const service = signedIn({
      refreshToken: async () => {
        throw failure;
      }
    });
    await assert.rejects(service.refreshToken());
    assert.equal(service.me.id, 1);
  }
  const service = signedIn({
    refreshToken: async () => {
      throw rejected(401, "token_revoked");
    }
  });
  assert.equal(await service.refreshToken(), undefined);
  assert.equal(service.me, null);
});

test("a session of another person from another tab is never used in place of the current one", async () => {
  let changed = 0;
  const service = signedIn(
    { refreshToken: async () => ({ data: { access_token: token(2) } }) },
    {
      onAccountChanged: () => {
        changed++;
      }
    }
  );
  assert.equal(await service.refreshToken(), undefined);
  assert.deepEqual([changed, service.me, service.accessToken], [1, null, null]);
});

test("the profile request of a refresh cannot wait for that same refresh", async () => {
  let config;
  const service = new SessionService({
    refreshToken: async () => ({ data: { access_token: token(1) } }),
    getMe: async (value) => {
      config = value;
      throw rejected(401);
    }
  });
  assert.equal(await service.refreshToken(), undefined);
  assert.equal(config.skipSessionRefresh, true);
});

test("the session ends here even when the server could not be told", async () => {
  const service = signedIn({
    logout: async () => {
      throw lost();
    }
  });
  await assert.rejects(service.logout());
  assert.deepEqual([service.me, service.accessToken, service.isAuthenticated], [null, null, false]);
});
