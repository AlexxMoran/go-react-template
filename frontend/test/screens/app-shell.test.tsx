// @vitest-environment jsdom
import { fireEvent, screen, waitFor } from "@testing-library/react";
import assert from "node:assert/strict";
import { Route, Routes, useLocation } from "react-router";
import { test } from "vitest";

import { AppLayout } from "../../src/app/layout/app-layout";
import { SessionContext, type SessionService } from "../../src/entities/session";
import i18n from "../../src/shared/config/i18n/config";
import { renderWithApp } from "./render-with-app";

const Where = () => <output>{useLocation().pathname}</output>;

const signedIn = (overrides: Partial<SessionService> = {}) =>
  ({
    isAuthenticated: true,
    me: { id: 1, first_name: "Ada", email: "ada@example.com" },
    logout: async () => undefined,
    saveLocale: async () => undefined,
    ...overrides
  }) as unknown as SessionService;

const renderShell = (session: SessionService) =>
  renderWithApp(
    <SessionContext.Provider value={session}>
      <Routes>
        <Route element={<AppLayout />}>
          <Route path="/" element={<p>home content</p>} />
          <Route path="*" element={<Where />} />
        </Route>
      </Routes>
    </SessionContext.Provider>,
    { pathname: "/" }
  );

test("account menu signs out and returns to /login", async () => {
  let loggedOut = false;
  await renderShell(signedIn({ logout: async () => void (loggedOut = true) }));
  fireEvent.click(screen.getByRole("button", { name: "Ada" }));
  fireEvent.click(await screen.findByRole("menuitem", { name: /logout/i }));

  assert.equal((await screen.findByRole("status")).textContent, "/login");
  assert.equal(loggedOut, true);
});

test("language switcher changes visible copy to Russian", async () => {
  await renderShell(signedIn());
  fireEvent.click(screen.getByRole("button", { name: "Ada" }));
  fireEvent.click(await screen.findByRole("button", { name: /russian/i }));

  await waitFor(() => assert.equal(i18n.language, "ru"));
  await screen.findByRole("menuitem", { name: "Выход" });
  await i18n.changeLanguage("en");
});
