// @vitest-environment jsdom
import { fireEvent, render, screen, waitFor } from "@testing-library/react";
import assert from "node:assert/strict";
import { Route, Routes, MemoryRouter, useLocation } from "react-router";
import { test } from "vitest";

import { App } from "../../src/app";
import { Pages } from "../../src/app/routes";
import { SessionContext, type SessionService } from "../../src/entities/session";
import { RegisterPage } from "../../src/pages/register";
import { i18nReady } from "../../src/shared/config/i18n/config";
import { answerRequests, renderWithApp } from "./render-with-app";

// Shows where the screen led and what it passed along.
const Where = () => {
  const { pathname, state } = useLocation();
  return <output>{`${pathname} ${JSON.stringify(state ?? null)}`}</output>;
};

const type = (label: RegExp, value: string) => fireEvent.change(screen.getByLabelText(label), { target: { value } });

test("signing up from a protected page passes the way back to the sign-in page", async () => {
  answerRequests(() => ({ status: 201, data: { data: {} } }));
  await renderWithApp(
    <Routes>
      <Route path="/register" element={<RegisterPage />} />
      <Route path="*" element={<Where />} />
    </Routes>,
    { pathname: "/register", state: { from: "/profile" } }
  );
  type(/^email/i, "anna@example.com");
  type(/first name/i, "Anna");
  type(/^password/i, "password123");
  fireEvent.click(screen.getByRole("button", { name: /register/i }));

  const where = await screen.findByRole("status");
  assert.equal(where.textContent, '/login {"from":"/profile"}');
});

test("anonymous visitor on / lands on /login", async () => {
  const session = { isAuthenticated: false } as SessionService;
  await renderWithApp(
    <SessionContext.Provider value={session}>
      <Pages />
    </SessionContext.Provider>,
    { pathname: "/" }
  );
  await screen.findByRole("heading", { name: /login/i });
});

test("signed-in person on / sees the home greeting with their first name", async () => {
  const session = {
    isAuthenticated: true,
    me: { id: 1, first_name: "Ada", email: "ada@example.com" }
  } as SessionService;
  await renderWithApp(
    <SessionContext.Provider value={session}>
      <Pages />
    </SessionContext.Provider>,
    { pathname: "/" }
  );
  await screen.findByRole("heading", { name: /Ada/ });
});

test("a failure while the site opens is shown with a way to try again", async () => {
  let fails = true;
  const sent = answerRequests(() => (fails ? { status: 503, data: {} } : { status: 401, data: {} }));
  await i18nReady;
  render(
    <MemoryRouter>
      <App />
    </MemoryRouter>
  );
  await screen.findByText("The site could not be loaded");
  const sentBeforeRetry = sent.length;

  fails = false;
  fireEvent.click(screen.getByRole("button", { name: /try again/i }));
  await waitFor(() => assert.equal(screen.queryByText("The site could not be loaded"), null));
  assert.ok(sent.length > sentBeforeRetry);
});
