import { Button, Stack, TextField } from "@mui/material";
import { ApiError, errorBodyOf } from "@shared/api/api-error";
import { errorText } from "@shared/lib/error-text";
import { Form, Formik, type FormikHelpers } from "formik";
import { useSnackbar } from "notistack";
import type { FC } from "react";
import { useTranslation } from "react-i18next";

import {
  EMPTY_REGISTRATION,
  fieldErrorsOf,
  registrationSchema,
  type IRegistrationValues
} from "../model/registration-schema";

export type IRegistration = IRegistrationValues;

interface IRegistrationFormProps {
  onRegister: (registration: IRegistration) => Promise<unknown>;
}

export const RegistrationForm: FC<IRegistrationFormProps> = ({ onRegister }) => {
  const { t } = useTranslation();
  const { enqueueSnackbar } = useSnackbar();

  const submit = async (values: IRegistrationValues, { setErrors }: FormikHelpers<IRegistrationValues>) => {
    try {
      await onRegister({ ...values, email: values.email.trim(), first_name: values.first_name.trim() });
    } catch (error) {
      const fieldErrors = fieldErrorsOf(t, errorBodyOf(error)?.fields);
      if (Object.keys(fieldErrors).length > 0) {
        setErrors(fieldErrors);
      } else if (error instanceof ApiError && error.status === 422) {
        enqueueSnackbar(errorText(error, "authFailed"), { variant: "error" });
      }
    }
  };

  return (
    <Formik initialValues={EMPTY_REGISTRATION} validationSchema={registrationSchema(t)} onSubmit={submit}>
      {({ errors, touched, values, handleChange, isSubmitting }) => (
        <Form>
          <Stack spacing={2.5}>
            <TextField
              name="email"
              type="email"
              label={t("email")}
              value={values.email}
              onChange={handleChange}
              error={touched.email && !!errors.email}
              helperText={touched.email ? errors.email : ""}
              fullWidth
            />
            <TextField
              name="first_name"
              label={t("firstName")}
              value={values.first_name}
              onChange={handleChange}
              error={touched.first_name && !!errors.first_name}
              helperText={touched.first_name ? errors.first_name : ""}
              fullWidth
              required
            />
            <TextField
              name="password"
              label={t("password")}
              type="password"
              value={values.password}
              onChange={handleChange}
              error={touched.password && !!errors.password}
              helperText={touched.password ? errors.password : ""}
              fullWidth
            />
            <Button type="submit" variant="contained" size="large" disabled={isSubmitting}>
              {t("register")}
            </Button>
          </Stack>
        </Form>
      )}
    </Formik>
  );
};
