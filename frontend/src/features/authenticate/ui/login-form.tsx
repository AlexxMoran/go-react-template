import { Button, Stack, TextField } from "@mui/material";
import { ApiError } from "@shared/api/api-error";
import { useErrorNotice } from "@shared/hooks/use-error-notice";
import { Form, Formik } from "formik";
import type { FC, ReactNode } from "react";
import { useTranslation } from "react-i18next";

import { loginSchema } from "../model/registration-schema";

interface ILoginFormProps {
  onLogin: (credentials: { email: string; password: string }) => Promise<unknown>;
  formId?: string;
  children?: ReactNode;
}

// A refused sign-in is told about by the common notice; the form stays as it is.
export const LoginForm: FC<ILoginFormProps> = ({ onLogin, formId, children }) => {
  const { t } = useTranslation();
  const noticeError = useErrorNotice();

  return (
    <Formik
      initialValues={{ email: "", password: "" }}
      validationSchema={loginSchema}
      onSubmit={async ({ email, password }) => {
        await onLogin({ email: email.trim(), password }).catch((error: unknown) => {
          // The common notice leaves a refused value to the form.
          if (error instanceof ApiError && error.status === 422) {
            noticeError(error, "authFailed");
          }
        });
      }}
    >
      {({ errors, touched, values, handleChange, isSubmitting }) => (
        <Form id={formId}>
          <Stack spacing={2.5}>
            <TextField
              name="email"
              label={t("email")}
              value={values.email}
              onChange={handleChange}
              error={touched.email && !!errors.email}
              helperText={touched.email ? errors.email : ""}
              fullWidth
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
            {!formId && (
              <Button type="submit" variant="contained" size="large" disabled={isSubmitting}>
                {t("login")}
              </Button>
            )}
            {children}
          </Stack>
        </Form>
      )}
    </Formik>
  );
};
