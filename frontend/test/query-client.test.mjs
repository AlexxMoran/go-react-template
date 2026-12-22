import { MutationObserver, QueryObserver, onlineManager } from "@tanstack/react-query";
import assert from "node:assert/strict";
import { afterEach, test } from "vitest";
import { clearSessionData, createQueryClient } from "../src/shared/api/query-client.ts";
import { privateKey } from "../src/shared/api/viewer.ts";

const settle = () => new Promise((resolve) => setTimeout(resolve, 20));
const failing = () => {
  let calls = 0;
  return {
    fn: async () => {
      calls++;
      throw new Error("lost");
    },
    calls: () => calls
  };
};
afterEach(() => onlineManager.setOnline(true));

test("a request made offline fails at once and is sent one time", async () => {
  onlineManager.setOnline(false);
  const client = createQueryClient(),
    query = failing(),
    mutation = failing();
  const observer = new QueryObserver(client, { queryKey: ["items"], queryFn: query.fn });
  const stop = observer.subscribe(() => {});
  const change = new MutationObserver(client, { mutationFn: mutation.fn });
  await assert.rejects(change.mutate(), /lost/);
  await settle();
  assert.equal(observer.getCurrentResult().status, "error");
  assert.deepEqual([query.calls(), mutation.calls()], [1, 1]);
  stop();
});

test("coming back online does not load open data again", async () => {
  const client = createQueryClient();
  let calls = 0;
  client.mount();
  const observer = new QueryObserver(client, { queryKey: ["form"], queryFn: async () => ++calls });
  const stop = observer.subscribe(() => {});
  await settle();
  onlineManager.setOnline(false);
  onlineManager.setOnline(true);
  await settle();
  assert.equal(calls, 1);
  stop();
  client.unmount();
});

test("the end of a session removes loaded data and ignores late answers", async () => {
  const client = createQueryClient();
  let answer;
  client.setQueryData(privateKey(1, "items"), ["item"]);
  const observer = new QueryObserver(client, {
    queryKey: privateKey(1, "items"),
    queryFn: () =>
      new Promise((resolve) => {
        answer = resolve;
      })
  });
  const stop = observer.subscribe(() => {});
  clearSessionData(client);
  stop();
  answer(["item"]);
  await settle();
  assert.equal(client.getQueryCache().getAll().length, 0);
});

test("an open screen stops showing private data as soon as the person changes", async () => {
  const client = createQueryClient();
  const observer = new QueryObserver(client, { queryKey: privateKey(1, "items"), queryFn: async () => ["item of 1"] });
  const stop = observer.subscribe(() => {});
  await settle();
  assert.deepEqual(observer.getCurrentResult().data, ["item of 1"]);
  observer.setOptions({ queryKey: privateKey(2, "items"), enabled: false });
  assert.equal(observer.getCurrentResult().data, undefined);
  stop();
});
