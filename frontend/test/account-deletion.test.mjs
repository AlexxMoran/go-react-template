import assert from "node:assert/strict";
import { test } from "vitest";
import { SessionService } from "../src/entities/session/model/session-service.ts";
const deferred = () => {
  let resolve;
  const promise = new Promise((done) => {
    resolve = done;
  });
  return { promise, resolve };
};

test("deleted session cannot be restored by pending profile or refresh responses", async () => {
  const profile = deferred();
  const refresh = deferred();
  const service = new SessionService({
    getMe: () => profile.promise,
    refreshToken: () => refresh.promise,
    deleteAccount: async () => {}
  });
  service.me = { id: 1 };
  service.accessToken = "old";
  const profileRequest = service.getMe();
  const refreshRequest = service.refreshToken();
  await service.deleteAccount("password");
  profile.resolve({ data: { data: { id: 1 } } });
  refresh.resolve({ data: { access_token: "late" } });
  await Promise.all([profileRequest, refreshRequest]);
  assert.equal(service.me, null);
  assert.equal(service.accessToken, null);
});
test("failed deletion keeps the session so cleanup can be retried", async () => {
  const service = new SessionService({
    deleteAccount: async () => {
      throw new Error("failed");
    }
  });
  service.me = { id: 1 };
  service.accessToken = "old";
  await assert.rejects(service.deleteAccount("password"));
  assert.equal(service.me.id, 1);
  assert.equal(service.accessToken, "old");
});
