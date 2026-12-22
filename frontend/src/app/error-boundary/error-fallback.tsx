import { Box, Button, Stack } from "@mui/material";
import { EAppRoutes } from "@shared/constants/appRoutes";
import { FormCard } from "@shared/ui/form-card";
import type { FC } from "react";
import { useTranslation } from "react-i18next";
import { Link } from "react-router";

export const ErrorFallback: FC = () => {
  const { t } = useTranslation();

  return (
    <Box px={2}>
      <FormCard title={t("appErrorTitle")} subtitle={t("appErrorText")}>
        <Stack spacing={1}>
          <Button variant="contained" size="large" onClick={() => window.location.reload()}>
            {t("reloadPage")}
          </Button>
          <Button component={Link} to={EAppRoutes.Home}>
            {t("goHome")}
          </Button>
        </Stack>
      </FormCard>
    </Box>
  );
};
