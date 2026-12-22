import { useSession } from "@entities/session";
import { LoginForm } from "@features/authenticate";
import { Typography } from "@mui/material";
import { FormCard } from "@shared/ui/form-card";
import { EAppRoutes } from "@shared/constants/appRoutes";
import { returnPathFrom, signInDestination } from "@shared/lib/navigation";
import { observer } from "mobx-react-lite";
import { useSnackbar } from "notistack";
import type { FC } from "react";
import { useTranslation } from "react-i18next";
import { Link, Navigate, useLocation, useNavigate } from "react-router";

export const LoginPage: FC = observer(() => {
  const { t } = useTranslation();
  const { enqueueSnackbar } = useSnackbar();
  const navigate = useNavigate();
  const location = useLocation();
  const session = useSession();
  const returnPath = returnPathFrom(location.state);
  const destination = signInDestination(location.state);

  if (session.isAuthenticated) {
    return <Navigate to={destination} replace />;
  }

  return (
    <FormCard title={t("login")} subtitle={t("subtitle")}>
      <LoginForm
        onLogin={async (credentials) => {
          await session.login(credentials);
          enqueueSnackbar(t("loginSuccess"), { variant: "success" });
          navigate(destination, { replace: true });
        }}
      >
        <Link to={EAppRoutes.ForgotPassword}>{t("forgotPassword")}</Link>
      </LoginForm>
      <Typography color="text.secondary">
        <Link to={EAppRoutes.Register} state={returnPath ? { from: returnPath } : undefined}>
          {t("register")}
        </Link>
      </Typography>
    </FormCard>
  );
});
