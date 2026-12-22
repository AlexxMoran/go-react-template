import { AppErrorBoundary } from "@app/error-boundary";
import { setErrorTrackingUser } from "@app/error-tracking";
import { sessionOfPage, setLoginOpener } from "@app/create-session";
import { Pages } from "@app/routes";
import { SessionDataProvider } from "@app/session-data-provider";
import { Button, CssBaseline, CircularProgress, Stack, ThemeProvider, Typography } from "@mui/material";
import i18nextInstance from "@shared/config/i18n/config";
import { EAppRoutes } from "@shared/constants/appRoutes";
import { APP_THEME } from "@shared/config/theme";
import { reaction } from "mobx";
import { SnackbarProvider, enqueueSnackbar } from "notistack";
import { useCallback, useEffect, useState, type FC } from "react";
import { I18nextProvider } from "react-i18next";
import { useLocation, useNavigate } from "react-router";

export const App: FC = () => {
  const navigate = useNavigate();

  useEffect(
    () =>
      setLoginOpener(() => {
        const { pathname, search, hash } = window.location;
        navigate(EAppRoutes.Login, { state: { from: `${pathname}${search}${hash}` } });
      }),
    [navigate]
  );

  const { pathname } = useLocation();
  const [startState, setStartState] = useState<"loading" | "ready" | "failed">("loading");
  // React may call this twice in development; both calls get the same session.
  const [session] = useState(() =>
    sessionOfPage({
      alertError: (message) => enqueueSnackbar(message, { variant: "error" }),
      // Another tab signed in as someone else: nothing loaded here may stay.
      onAccountChanged: () => window.location.replace(EAppRoutes.Home)
    })
  );

  useEffect(
    () =>
      reaction(() => session.me?.id, setErrorTrackingUser, {
        fireImmediately: true
      }),
    [session]
  );

  const start = useCallback(
    () =>
      session.refreshToken().then(
        () => setStartState("ready"),
        () => setStartState("failed")
      ),
    [session]
  );

  useEffect(() => {
    void start();
  }, [start]);

  const retryStart = () => {
    setStartState("loading");
    void start();
  };

  return (
    <SnackbarProvider
      maxSnack={3}
      autoHideDuration={3500}
      // At the top, so a notice never hides the tab bar at the bottom of a phone.
      anchorOrigin={{ vertical: "top", horizontal: "center" }}
    >
      <ThemeProvider theme={APP_THEME}>
        <I18nextProvider i18n={i18nextInstance}>
          <CssBaseline />
          <SessionDataProvider session={session}>
            {startState === "failed" ? (
              <Stack minHeight="100vh" spacing={2} alignItems="center" justifyContent="center">
                <Typography>{i18nextInstance.t("error_startFailed")}</Typography>
                <Button variant="contained" onClick={retryStart}>
                  {i18nextInstance.t("error_retry")}
                </Button>
              </Stack>
            ) : startState === "loading" ? (
              <Stack minHeight="100vh" alignItems="center" justifyContent="center">
                <CircularProgress />
              </Stack>
            ) : (
              <AppErrorBoundary resetKey={pathname}>
                <Pages />
              </AppErrorBoundary>
            )}
          </SessionDataProvider>
        </I18nextProvider>
      </ThemeProvider>
    </SnackbarProvider>
  );
};
