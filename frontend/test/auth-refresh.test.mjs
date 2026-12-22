import assert from "node:assert/strict";
import { test } from "vitest";
import { ApiError } from "../src/shared/api/api-error.ts";
import { SessionService } from "../src/entities/session/model/session-service.ts";
const deferred = () => {
  let resolve, reject;
  const promise = new Promise((done, fail) => {
    resolve = done;
    reject = fail;
  });
  return { promise, resolve, reject };
};

test("parallel refreshes share one request so rotation cannot revoke the session", async () => {
  const refresh = deferred();
  let calls = 0;
  const service = new SessionService({
    refreshToken: () => {
      calls++;
      return refresh.promise;
    }
  });
  service.me = { id: 1 };
  service.accessToken = "old";
  const first = service.refreshToken();
  const second = service.refreshToken();
  refresh.resolve({ data: { access_token: "new" } });
  assert.deepEqual(await Promise.all([first, second]), ["new", "new"]);
  assert.equal(calls, 1);
  assert.equal(service.accessToken, "new");
  assert.equal(service.me.id, 1);
});
test("a refresh after the previous one settled sends a new request", async () => {
  let calls = 0;
  const service = new SessionService({ refreshToken: async () => ({ data: { access_token: `token-${++calls}` } }) });
  service.me = { id: 1 };
  assert.equal(await service.refreshToken(), "token-1");
  assert.equal(await service.refreshToken(), "token-2");
  assert.equal(calls, 2);
});
test("a failed shared refresh ends the session once for every waiting caller", async () => {
  const refresh = deferred();
  let calls = 0;
  const service = new SessionService({
    refreshToken: () => {
      calls++;
      return refresh.promise;
    }
  });
  service.me = { id: 1 };
  service.accessToken = "old";
  const first = service.refreshToken();
  const second = service.refreshToken();
  refresh.reject(new ApiError("request", 401));
  assert.deepEqual(await Promise.all([first, second]), [undefined, undefined]);
  assert.equal(calls, 1);
  assert.equal(service.accessToken, null);
  assert.equal(service.me, null);
});
