import {
  Alert,
  Button,
  Dialog,
  DialogActions,
  DialogContent,
  DialogTitle,
  Paper,
  Stack,
  TextField,
  Typography
} from "@mui/material";
import { EAppRoutes } from "@shared/constants/appRoutes";
import { messageKeyOf } from "@shared/api/api-error";
import { useSession } from "@entities/session";
import { Form, Formik } from "formik";
import { useSnackbar } from "notistack";
import { useState } from "react";
import { useTranslation } from "react-i18next";
import { useNavigate } from "react-router";
import * as Yup from "yup";

export const DeleteAccount = () => {
  const { t } = useTranslation();
  const session = useSession();
  const navigate = useNavigate();
  const { enqueueSnackbar } = useSnackbar();
  const [open, setOpen] = useState(false);
  const [error, setError] = useState("");
  const word = t("deleteAccountWord");
  return (
    <Paper variant="section">
      <Stack spacing={2}>
        <Typography variant="h5">{t("deleteAccountTitle")}</Typography>
        <Typography>{t("deleteAccountNotice")}</Typography>
        <Button
          color="error"
          onClick={() => {
            setError("");
            setOpen(true);
          }}
        >
          {t("deleteAccountTitle")}
        </Button>
      </Stack>
      {open && (
        <Formik
          initialValues={{ confirmation: "", password: "" }}
          validationSchema={Yup.object({
            confirmation: Yup.string().oneOf([word]).required(),
            password: Yup.string().required()
          })}
          onSubmit={async ({ password }) => {
            setError("");
            try {
              await session.deleteAccount(password);
              setOpen(false);
              navigate(EAppRoutes.Home, { replace: true });
              enqueueSnackbar(t("deleteAccountSuccess"), { variant: "success" });
            } catch (cause) {
              setError(messageKeyOf(cause) || "failed");
            }
          }}
        >
          {({ values, handleChange, isSubmitting, submitForm }) => (
            <Dialog open onClose={isSubmitting ? undefined : () => setOpen(false)} fullWidth maxWidth="sm">
              <Form>
                <DialogTitle>{t("deleteAccountTitle")}</DialogTitle>
                <DialogContent>
                  <Stack spacing={2} sx={{ pt: 1 }}>
                    <Alert severity="warning">{t("deleteAccountNotice")}</Alert>
                    {error && (
                      <Alert severity="error">
                        {t(error === "invalid_credentials" ? "deleteAccountWrongPassword" : "deleteAccountFailed")}
                      </Alert>
                    )}
                    <TextField
                      name="confirmation"
                      label={t("deleteAccountConfirmation", { word })}
                      value={values.confirmation}
                      onChange={handleChange}
                      autoComplete="off"
                      fullWidth
                    />
                    <TextField
                      name="password"
                      label={t("profileCurrentPassword")}
                      type="password"
                      autoComplete="current-password"
                      value={values.password}
                      onChange={handleChange}
                      fullWidth
                    />
                  </Stack>
                </DialogContent>
                <DialogActions>
                  <Button disabled={isSubmitting} onClick={() => setOpen(false)}>
                    {t("cancel")}
                  </Button>
                  <Button
                    color="error"
                    variant="contained"
                    disabled={isSubmitting || values.confirmation !== word || !values.password}
                    onClick={() => void submitForm()}
                  >
                    {t("deleteAccountTitle")}
                  </Button>
                </DialogActions>
              </Form>
            </Dialog>
          )}
        </Formik>
      )}
    </Paper>
  );
};
