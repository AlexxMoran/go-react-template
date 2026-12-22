import assert from "node:assert/strict";
import { test } from "vitest";
import { SessionService } from "../src/entities/session/model/session-service.ts";
const settle = () => new Promise((resolve) => setTimeout(resolve, 0));
const browserLanguage = (chosen, applied = []) => ({
  current: () => applied.at(-1) ?? chosen ?? "en",
  chosen: () => chosen,
  apply: (locale) => {
    applied.push(locale);
  }
});
const signedIn = (locale, api, language = browserLanguage("ru")) => {
  const service = new SessionService({ getMe: async () => ({ data: { data: { id: 1, locale } } }), ...api }, language);
  service.accessToken = "token";
  return service;
};

test("restoring a session saves the interface language when the stored one differs", async () => {
  const saved = [];
  const service = signedIn("en", {
    updateLocale: async (locale) => {
      saved.push(locale);
    }
  });
  await service.getMe();
  await settle();
  assert.deepEqual(saved, ["ru"]);
  assert.equal(service.me.locale, "ru");
});
test("restoring a session sends nothing when the stored language already matches", async () => {
  let calls = 0;
  const service = signedIn("ru", {
    updateLocale: async () => {
      calls++;
    }
  });
  await service.getMe();
  await settle();
  assert.equal(calls, 0);
});
test("a browser with no chosen language follows the stored one instead of overwriting it", async () => {
  let calls = 0;
  const applied = [];
  const service = signedIn(
    "ru",
    {
      updateLocale: async () => {
        calls++;
      }
    },
    browserLanguage(null, applied)
  );
  await service.getMe();
  await settle();
  assert.equal(calls, 0);
  assert.deepEqual(applied, ["ru"]);
  assert.equal(service.me.locale, "ru");
});
test("a browser with no chosen language leaves a matching interface alone", async () => {
  const applied = [];
  const service = signedIn(
    "en",
    {
      updateLocale: async () => {
        throw new Error("unexpected save");
      }
    },
    browserLanguage(null, applied)
  );
  await service.getMe();
  await settle();
  assert.deepEqual(applied, []);
});
test("switching the language without a session does not reach the server", async () => {
  let calls = 0;
  const service = new SessionService({
    updateLocale: async () => {
      calls++;
    }
  });
  await service.saveLocale("ru");
  assert.equal(calls, 0);
});
test("a failed save keeps the previous stored language and does not throw", async () => {
  const service = signedIn("en", {
    updateLocale: async () => {
      throw new Error("offline");
    }
  });
  await service.getMe();
  await settle();
  await service.saveLocale("ru");
  assert.equal(service.me.locale, "en");
});
test("registration sends the interface language", async () => {
  let registered;
  const service = new SessionService(
    {
      register: async (params) => {
        registered = params;
      },
      login: async () => ({ data: { access_token: "token" } }),
      getMe: async () => ({ data: { data: { id: 1, locale: "ru" } } })
    },
    browserLanguage("ru")
  );
  await service.registerAndLogin({
    email: "ada@example.com",
    password: "password123",
    first_name: "Ada"
  });
  assert.equal(registered.locale, "ru");
});
test("quick switches save one at a time and the server ends on the latest choice", async () => {
  const sent = [];
  const pending = [];
  let inFlight = 0;
  const service = signedIn(
    "en",
    {
      updateLocale: (locale) => {
        sent.push(locale);
        inFlight++;
        assert.equal(inFlight, 1);
        return new Promise((resolve) =>
          pending.push(() => {
            inFlight--;
            resolve();
          })
        );
      }
    },
    browserLanguage("en")
  );
  await service.getMe();
  await settle();
  const saves = [service.saveLocale("ru"), service.saveLocale("en"), service.saveLocale("ru")];
  await settle();
  assert.deepEqual(sent, ["ru"]);
  pending.shift()();
  await settle();
  assert.deepEqual(sent, ["ru", "ru"]);
  pending.shift()();
  await Promise.all(saves);
  assert.equal(service.me.locale, "ru");
});
test("a save queued while the session ended is not sent", async () => {
  const sent = [];
  let release;
  const service = signedIn(
    "en",
    {
      updateLocale: (locale) => {
        sent.push(locale);
        return new Promise((resolve) => {
          release = resolve;
        });
      },
      logout: async () => {}
    },
    browserLanguage("en")
  );
  await service.getMe();
  await settle();
  const first = service.saveLocale("ru");
  service.saveLocale("en");
  await service.logout();
  release();
  await first;
  await settle();
  assert.deepEqual(sent, ["ru"]);
});
