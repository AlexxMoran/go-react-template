import { sessionApi } from "@entities/session";
import { RegistrationForm, type IRegistration } from "@features/authenticate";
import { Typography } from "@mui/material";
import { FormCard } from "@shared/ui/form-card";
import { useLocale } from "@shared/config/i18n/locale";
import { EAppRoutes } from "@shared/constants/appRoutes";
import { returnPathFrom } from "@shared/lib/navigation";
import { useSnackbar } from "notistack";
import type { FC } from "react";
import { useTranslation } from "react-i18next";
import { Link, useLocation, useNavigate } from "react-router";

export const RegisterPage: FC = () => {
  const { t } = useTranslation();
  const locale = useLocale();
  const { enqueueSnackbar } = useSnackbar();
  const navigate = useNavigate();
  const returnPath = returnPathFrom(useLocation().state);
  const loginState = returnPath ? { from: returnPath } : {};

  const register = async (registration: IRegistration) => {
    await sessionApi.register({ ...registration, locale });
    enqueueSnackbar(t("registrationSuccess"), { variant: "success" });
    navigate(EAppRoutes.Login, { state: loginState });
  };

  return (
    <FormCard title={t("register")} subtitle={t("subtitle")}>
      <RegistrationForm onRegister={register} />
      <Typography color="text.secondary">
        <Link to={EAppRoutes.Login} state={loginState}>
          {t("backToLogin")}
        </Link>
      </Typography>
    </FormCard>
  );
};
