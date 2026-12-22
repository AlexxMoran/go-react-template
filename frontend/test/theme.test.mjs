import assert from "node:assert/strict";
import { test } from "vitest";

import { APP_THEME } from "../src/shared/config/theme/index.ts";
import { contrastRatio } from "../src/shared/lib/contrast.ts";

test("contrast ratio follows WCAG", () => {
  assert.equal(Math.round(contrastRatio("#000000", "#FFFFFF")), 21);
  assert.equal(contrastRatio("#777777", "#777777"), 1);
});

test("app theme text meets WCAG AA", () => {
  const { palette } = APP_THEME;
  const pairs = [
    [palette.text.primary, palette.background.default],
    [palette.text.primary, palette.background.paper],
    [palette.text.secondary, palette.background.default],
    [palette.text.secondary, palette.background.paper],
    [palette.primary.contrastText, palette.primary.main],
    [palette.attention.contrastText, palette.attention.main],
    [palette.error.main, palette.background.paper],
    [palette.success.main, palette.background.paper],
    [palette.secondary.main, palette.background.paper]
  ];
  for (const [foreground, background] of pairs) {
    assert.ok(contrastRatio(foreground, background) >= 4.5, `${foreground} on ${background}`);
  }
});
