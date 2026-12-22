import { useSession } from "@entities/session";
import { Paper, Stack, Typography } from "@mui/material";
import { observer } from "mobx-react-lite";
import type { FC } from "react";
import { useTranslation } from "react-i18next";

// The first screen after signing in. A project replaces it with its own.
export const HomePage: FC = observer(() => {
  const { t } = useTranslation();
  const { me } = useSession();

  return (
    <Stack spacing={3}>
      <Typography variant="h3" component="h1">
        {t("homeGreeting", { name: me?.first_name || me?.email })}
      </Typography>
      <Paper variant="section">
        <Typography color="text.secondary">{t("homeDescription")}</Typography>
      </Paper>
    </Stack>
  );
});
