import { Button } from "@mui/material";
import { EAppRoutes } from "@shared/constants/appRoutes";
import { FormCard } from "@shared/ui/form-card";
import type { FC } from "react";
import { useTranslation } from "react-i18next";
import { Link } from "react-router";

export const NotFoundPage: FC = () => {
  const { t } = useTranslation();

  return (
    <FormCard title="404" subtitle={t("notFound")}>
      <Button component={Link} to={EAppRoutes.Home} variant="contained" size="large">
        {t("goHome")}
      </Button>
    </FormCard>
  );
};
