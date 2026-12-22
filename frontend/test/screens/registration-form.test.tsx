// @vitest-environment jsdom
import { fireEvent, screen, waitFor } from "@testing-library/react";
import assert from "node:assert/strict";
import { test } from "vitest";

import { RegistrationForm, type IRegistration } from "../../src/features/authenticate";
import { ApiError } from "../../src/shared/api/api-error";
import { renderWithApp } from "./render-with-app";

const type = (label: RegExp, value: string) => fireEvent.change(screen.getByLabelText(label), { target: { value } });

const fillIn = () => {
  type(/^email/i, " anna@example.com ");
  type(/first name/i, " Anna ");
  type(/^password/i, "password123");
};

test("an account is asked for with trimmed fields", async () => {
  const registrations: IRegistration[] = [];
  await renderWithApp(<RegistrationForm onRegister={async (registration) => void registrations.push(registration)} />);
  fillIn();
  fireEvent.click(screen.getByRole("button", { name: /register/i }));

  await waitFor(() => assert.equal(registrations.length, 1));
  assert.deepEqual(registrations[0], { email: "anna@example.com", first_name: "Anna", password: "password123" });
});

test("a field the server refused is marked on the form", async () => {
  await renderWithApp(
    <RegistrationForm
      onRegister={async () => {
        throw new ApiError("request", 422, {
          message: "",
          message_key: "validation_failed",
          fields: { email: "taken" }
        });
      }}
    />
  );
  fillIn();
  fireEvent.click(screen.getByRole("button", { name: /register/i }));

  await screen.findByText(/valid email/i);
});
