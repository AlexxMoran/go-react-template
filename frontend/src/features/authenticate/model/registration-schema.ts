import { passwordCharactersPattern } from "@entities/session";
import type { TFunction } from "i18next";
import * as Yup from "yup";

export interface IRegistrationValues {
  email: string;
  password: string;
  first_name: string;
}

export const EMPTY_REGISTRATION: IRegistrationValues = {
  email: "",
  password: "",
  first_name: ""
};

export const registrationSchema = (t: TFunction) =>
  Yup.object({
    email: Yup.string().trim().email(t("emailInvalid")).required(),
    password: Yup.string()
      .matches(passwordCharactersPattern, t("passwordLatinOnly"))
      .min(8, t("passwordTooShort"))
      .max(32, t("passwordTooLong"))
      .required(),
    first_name: Yup.string().trim().max(50).required(t("firstNameRequired"))
  });

export const loginSchema = Yup.object({
  email: Yup.string().trim().email().required(),
  password: Yup.string().min(8).required()
});

// Fields the server refused, in words of the form.
export const fieldErrorsOf = (t: TFunction, fields: Record<string, unknown> | undefined) => ({
  ...(fields?.first_name ? { first_name: t("firstNameRequired") } : {}),
  ...(fields?.email ? { email: t("emailInvalid") } : {}),
  ...(fields?.password ? { password: t("passwordTooShort") } : {})
});
