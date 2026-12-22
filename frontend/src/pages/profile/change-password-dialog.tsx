import { Alert, Button, Dialog, DialogActions, DialogContent, DialogTitle, Stack, TextField } from "@mui/material";
import { messageKeyOf } from "@shared/api/api-error";
import { useErrorNotice } from "@shared/hooks/use-error-notice";
import { useSession } from "@entities/session";
import { passwordCharactersPattern } from "@entities/session";
import { Form, Formik } from "formik";
import { observer } from "mobx-react-lite";
import { useSnackbar } from "notistack";
import type { FC } from "react";
import { useTranslation } from "react-i18next";
import * as Yup from "yup";

interface IChangePasswordDialogProps {
  open: boolean;
  onClose: () => void;
}

interface IChangePasswordFormValues {
  currentPassword: string;
  newPassword: string;
  repeatPassword: string;
}

const emptyValues: IChangePasswordFormValues = {
  currentPassword: "",
  newPassword: "",
  repeatPassword: ""
};

export const ChangePasswordDialog: FC<IChangePasswordDialogProps> = observer(({ open, onClose }) => {
  const { t } = useTranslation();
  const { enqueueSnackbar } = useSnackbar();
  const noticeError = useErrorNotice();
  const session = useSession();

  const validationSchema = Yup.object({
    currentPassword: Yup.string().required(t("profileCurrentPasswordRequired")),
    newPassword: Yup.string()
      .matches(passwordCharactersPattern, t("passwordLatinOnly"))
      .min(8, t("profilePasswordTooShort"))
      .max(32, t("passwordTooLong"))
      .notOneOf([Yup.ref("currentPassword")], t("profilePasswordMustDiffer"))
      .required(t("profileNewPasswordRequired")),
    repeatPassword: Yup.string()
      .oneOf([Yup.ref("newPassword")], t("profilePasswordsMustMatch"))
      .required(t("profileRepeatPasswordRequired"))
  });

  return (
    <Dialog open={open} onClose={onClose} fullWidth maxWidth="sm">
      <Formik
        initialValues={emptyValues}
        validationSchema={validationSchema}
        onSubmit={async (values, { resetForm }) => {
          try {
            await session.changePassword({
              current_password: values.currentPassword,
              new_password: values.newPassword
            });
            resetForm();
            enqueueSnackbar(t("profilePasswordChanged"), { variant: "success" });
            onClose();
          } catch (error) {
            // The common text for this reason speaks of signing in with an email.
            if (messageKeyOf(error) === "invalid_credentials") {
              enqueueSnackbar(t("profilePasswordChangeFailed"), { variant: "error" });
            } else {
              noticeError(error, "profilePasswordChangeFailed");
            }
          }
        }}
      >
        {({ errors, touched, values, handleChange, isSubmitting, resetForm }) => {
          const handleClose = () => {
            if (isSubmitting) {
              return;
            }
            resetForm();
            onClose();
          };

          return (
            <Form>
              <DialogTitle sx={{ fontWeight: 700 }}>{t("profileChangePassword")}</DialogTitle>
              <DialogContent>
                <Stack spacing={2.5} sx={{ pt: 1 }}>
                  <Alert severity="info">{t("profilePasswordSessionsNotice")}</Alert>

                  <TextField
                    name="currentPassword"
                    type="password"
                    autoComplete="current-password"
                    label={t("profileCurrentPassword")}
                    value={values.currentPassword}
                    onChange={handleChange}
                    error={touched.currentPassword && !!errors.currentPassword}
                    helperText={touched.currentPassword ? errors.currentPassword : ""}
                    fullWidth
                    autoFocus
                  />
                  <TextField
                    name="newPassword"
                    type="password"
                    autoComplete="new-password"
                    label={t("profileNewPassword")}
                    value={values.newPassword}
                    onChange={handleChange}
                    error={touched.newPassword && !!errors.newPassword}
                    helperText={touched.newPassword ? errors.newPassword : ""}
                    fullWidth
                  />
                  <TextField
                    name="repeatPassword"
                    type="password"
                    autoComplete="new-password"
                    label={t("profileRepeatPassword")}
                    value={values.repeatPassword}
                    onChange={handleChange}
                    error={touched.repeatPassword && !!errors.repeatPassword}
                    helperText={touched.repeatPassword ? errors.repeatPassword : ""}
                    fullWidth
                  />
                </Stack>
              </DialogContent>
              <DialogActions>
                <Button onClick={handleClose} color="inherit" disabled={isSubmitting}>
                  {t("cancel")}
                </Button>
                <Button type="submit" variant="contained" disabled={isSubmitting}>
                  {t("profileChangePassword")}
                </Button>
              </DialogActions>
            </Form>
          );
        }}
      </Formik>
    </Dialog>
  );
});
