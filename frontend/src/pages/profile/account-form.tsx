import { Button, Paper, Stack, TextField, Typography } from "@mui/material";
import { useErrorNotice } from "@shared/hooks/use-error-notice";
import { useSession } from "@entities/session";
import { Form, Formik } from "formik";
import { observer } from "mobx-react-lite";
import { useSnackbar } from "notistack";
import { useState, type FC } from "react";
import { useTranslation } from "react-i18next";
import * as Yup from "yup";

import { ChangePasswordDialog } from "./change-password-dialog";

interface IAccountFormValues {
  firstName: string;
  lastName: string;
}

export const AccountForm: FC = observer(() => {
  const { t } = useTranslation();
  const { enqueueSnackbar } = useSnackbar();
  const noticeError = useErrorNotice();
  const session = useSession();
  const { me } = session;
  const [isPasswordDialogOpen, setIsPasswordDialogOpen] = useState(false);

  const validationSchema = Yup.object({
    firstName: Yup.string().trim().max(100).required(t("firstNameRequired")),
    lastName: Yup.string().max(100)
  });

  const initialValues: IAccountFormValues = {
    firstName: me?.first_name ?? "",
    lastName: me?.last_name ?? ""
  };

  return (
    <Paper variant="section">
      <Formik
        enableReinitialize
        initialValues={initialValues}
        validationSchema={validationSchema}
        onSubmit={async (values) => {
          try {
            await session.editMe({
              first_name: values.firstName.trim(),
              last_name: values.lastName.trim()
            });
            enqueueSnackbar(t("profileSaved"), { variant: "success" });
          } catch (error) {
            noticeError(error, "profileSaveFailed");
          }
        }}
      >
        {({ errors, touched, values, handleChange, isSubmitting }) => (
          <Form>
            <Stack spacing={2.5}>
              <Stack spacing={0.5}>
                <Typography variant="h5">{t("profileAccountTitle")}</Typography>
                <Typography color="text.secondary">{t("profileAccountDescription")}</Typography>
              </Stack>

              <TextField
                label={t("profileEmail")}
                value={me?.email ?? ""}
                helperText={t("profileEmailLocked")}
                fullWidth
                disabled
              />
              <TextField
                name="firstName"
                label={t("profileFirstName")}
                value={values.firstName}
                onChange={handleChange}
                error={touched.firstName && !!errors.firstName}
                helperText={touched.firstName ? errors.firstName : ""}
                fullWidth
                required
              />
              <TextField
                name="lastName"
                label={t("profileLastName")}
                value={values.lastName}
                onChange={handleChange}
                error={touched.lastName && !!errors.lastName}
                helperText={touched.lastName ? errors.lastName : ""}
                fullWidth
              />

              <Stack direction={{ xs: "column", sm: "row" }} spacing={1.5} sx={{ alignSelf: "flex-start" }}>
                <Button type="submit" variant="contained" size="large" disabled={isSubmitting}>
                  {t("save")}
                </Button>

                <Button type="button" variant="outlined" size="large" onClick={() => setIsPasswordDialogOpen(true)}>
                  {t("profileChangePassword")}
                </Button>
              </Stack>
            </Stack>
          </Form>
        )}
      </Formik>

      <ChangePasswordDialog open={isPasswordDialogOpen} onClose={() => setIsPasswordDialogOpen(false)} />
    </Paper>
  );
});
