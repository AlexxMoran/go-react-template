import { Button, Stack, TextField } from "@mui/material";
import { FormCard } from "@shared/ui/form-card";
import { EAppRoutes } from "@shared/constants/appRoutes";
import { useSession } from "@entities/session";
import { passwordCharactersPattern } from "@entities/session";
import { Form, Formik } from "formik";
import type { FC } from "react";
import { useEffect, useState } from "react";
import { useTranslation } from "react-i18next";
import { Link, useLocation, useNavigate } from "react-router";
import { useSnackbar } from "notistack";
import * as Yup from "yup";

export const ForgotPasswordPage: FC = () => {
  const { t } = useTranslation();
  const session = useSession();
  const [submitted, setSubmitted] = useState(false);

  if (submitted) {
    return <PasswordResetNotice title={t("passwordResetEmailSentTitle")} text={t("passwordResetEmailSentText")} />;
  }

  return (
    <FormCard title={t("forgotPasswordTitle")} subtitle={t("forgotPasswordText")}>
      <Formik
        initialValues={{ email: "" }}
        validationSchema={Yup.object({
          email: Yup.string().email().required()
        })}
        onSubmit={async (values) => {
          await session.requestPasswordReset(values);
          setSubmitted(true);
        }}
      >
        {({ errors, touched, values, handleChange, isSubmitting }) => (
          <Form>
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
              <Button type="submit" variant="contained" size="large" disabled={isSubmitting}>
                {t("sendPasswordResetEmail")}
              </Button>
            </Stack>
          </Form>
        )}
      </Formik>
      <Link to={EAppRoutes.Login}>{t("backToLogin")}</Link>
    </FormCard>
  );
};

export const ResetPasswordPage: FC = () => {
  const { t } = useTranslation();
  const navigate = useNavigate();
  const location = useLocation();
  const { enqueueSnackbar } = useSnackbar();
  const session = useSession();
  const tokenFromState = (location.state as { resetToken?: string } | null)?.resetToken;
  const token = tokenFromState ?? new URLSearchParams(location.hash.slice(1)).get("token") ?? "";

  useEffect(() => {
    if (location.hash) {
      navigate(EAppRoutes.ResetPassword, {
        replace: true,
        state: { resetToken: token }
      });
    }
  }, [location.hash, navigate, token]);

  if (!token) {
    return <PasswordResetNotice title={t("passwordResetInvalidTitle")} text={t("passwordResetInvalidText")} />;
  }

  return (
    <FormCard title={t("resetPasswordTitle")} subtitle={t("resetPasswordText")}>
      <Formik
        initialValues={{ password: "", passwordConfirmation: "" }}
        validationSchema={Yup.object({
          password: Yup.string()
            .matches(passwordCharactersPattern, t("passwordLatinOnly"))
            .min(8)
            .max(32, t("passwordTooLong"))
            .required(),
          passwordConfirmation: Yup.string()
            .oneOf([Yup.ref("password")], t("passwordsMustMatch"))
            .required()
        })}
        onSubmit={async (values) => {
          await session.confirmPasswordReset({
            token,
            password: values.password
          });
          enqueueSnackbar(t("passwordResetSuccess"), { variant: "success" });
          navigate(EAppRoutes.Login, { replace: true });
        }}
      >
        {({ errors, touched, values, handleChange, isSubmitting }) => (
          <Form>
            <Stack spacing={2.5}>
              <TextField
                name="password"
                label={t("newPassword")}
                type="password"
                value={values.password}
                onChange={handleChange}
                error={touched.password && !!errors.password}
                helperText={touched.password ? errors.password : ""}
                fullWidth
              />
              <TextField
                name="passwordConfirmation"
                label={t("confirmPassword")}
                type="password"
                value={values.passwordConfirmation}
                onChange={handleChange}
                error={touched.passwordConfirmation && !!errors.passwordConfirmation}
                helperText={touched.passwordConfirmation ? errors.passwordConfirmation : ""}
                fullWidth
              />
              <Button type="submit" variant="contained" size="large" disabled={isSubmitting}>
                {t("saveNewPassword")}
              </Button>
            </Stack>
          </Form>
        )}
      </Formik>
    </FormCard>
  );
};

const PasswordResetNotice: FC<{ title: string; text: string }> = ({ title, text }) => {
  const { t } = useTranslation();

  return (
    <FormCard title={title} subtitle={text}>
      <Button component={Link} to={EAppRoutes.Login} variant="contained">
        {t("backToLogin")}
      </Button>
    </FormCard>
  );
};
