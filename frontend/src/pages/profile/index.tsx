import { Stack, Typography } from "@mui/material";
import { observer } from "mobx-react-lite";
import type { FC } from "react";
import { useTranslation } from "react-i18next";

import { DeleteAccount } from "./delete-account";
import { AccountForm } from "./account-form";

export const ProfilePage: FC = observer(() => {
  const { t } = useTranslation();

  return (
    <Stack spacing={3}>
      <Stack spacing={1}>
        <Typography variant="h3" component="h1">
          {t("profileTitle")}
        </Typography>
        <Typography color="text.secondary" sx={{ maxWidth: 640 }}>
          {t("profileDescription")}
        </Typography>
      </Stack>

      <Stack spacing={3} sx={{ maxWidth: 720 }}>
        <AccountForm />
        <DeleteAccount />
      </Stack>
    </Stack>
  );
});
