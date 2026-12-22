import { useSession } from "@entities/session";
import { AppBar, Button, Stack, Toolbar, useMediaQuery, useTheme } from "@mui/material";
import { EAppRoutes } from "@shared/constants/appRoutes";
import { activeNavigationSection } from "@shared/lib/navigation";
import { observer } from "mobx-react-lite";
import type { FC } from "react";
import { useTranslation } from "react-i18next";
import { Link as RouterLink, useLocation } from "react-router";

import { AccountMenu } from "../account-menu";
import { Brand } from "../brand";
import { appNavigation } from "./navigation";

export const AppHeader: FC = observer(() => {
  const { t } = useTranslation();
  const { pathname } = useLocation();
  const session = useSession();
  const { header } = appNavigation(session.isAuthenticated);
  const active = activeNavigationSection(pathname, header);
  // On a phone the wordmark gives its room to the account or sign-up button.
  const isPhone = useMediaQuery(useTheme().breakpoints.down("sm"));

  return (
    <AppBar
      position="sticky"
      color="transparent"
      elevation={0}
      sx={{ borderBottom: 1, borderColor: "divider", backdropFilter: "blur(12px)", bgcolor: "surface.header" }}
    >
      <Toolbar sx={{ gap: 3 }}>
        <Brand to={EAppRoutes.Home} compact={isPhone} />
        <Stack
          component="nav"
          aria-label={t("nav_mainNavigation")}
          direction="row"
          spacing={0.5}
          sx={{ display: { xs: "none", md: "flex" }, mr: "auto" }}
        >
          {header.map((item) => (
            <Button
              key={item.section}
              component={RouterLink}
              to={item.to}
              color="inherit"
              aria-current={item.section === active ? "page" : undefined}
              sx={{
                color: item.section === active ? "text.primary" : "text.secondary",
                bgcolor: item.section === active ? "surface.raised" : "transparent",
                boxShadow: (theme) =>
                  item.section === active ? `inset 0 -2px 0 ${theme.palette.primary.main}` : "none",
                "&:hover": { color: "text.primary", bgcolor: "surface.subtle" }
              }}
            >
              {t(item.labelKey)}
            </Button>
          ))}
        </Stack>

        <Stack direction="row" spacing={1} alignItems="center" sx={{ ml: "auto" }}>
          {session.isAuthenticated ? (
            <AccountMenu />
          ) : (
            <>
              <Button
                component={RouterLink}
                to={EAppRoutes.Login}
                color="inherit"
                sx={{ display: { xs: "none", sm: "inline-flex" } }}
              >
                {t("login")}
              </Button>
              <Button component={RouterLink} to={EAppRoutes.Register} variant="contained">
                {t("register")}
              </Button>
            </>
          )}
        </Stack>
      </Toolbar>
    </AppBar>
  );
});
