import assert from "node:assert/strict";
import { test } from "vitest";
import i18n, { i18nReady } from "../src/shared/config/i18n/config.ts";
import { translationEn } from "../src/shared/config/i18n/en.ts";
import { translationRu } from "../src/shared/config/i18n/ru.ts";

const base = (key) => key.replace(/_(one|other|few|many)$/, "");

test("both languages have the same texts", () => {
  const keys = (texts) => [...new Set(Object.keys(texts).map(base))].sort();
  assert.deepEqual(keys(translationRu), keys(translationEn));
});
test("only the shown language is loaded and a change loads the other one first", async () => {
  await i18nReady;
  assert.equal(i18n.hasResourceBundle("ru", "translation"), false);
  await i18n.changeLanguage("ru");
  assert.equal(i18n.t("error_network"), translationRu.error_network);
  await i18n.changeLanguage("en");
  assert.equal(i18n.t("error_network"), translationEn.error_network);
});
