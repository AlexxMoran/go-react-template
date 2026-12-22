import { useSession } from "@entities/session";
import { ButtonBase, Stack, Typography } from "@mui/material";
import { House, UserCircle, type Icon } from "@phosphor-icons/react";
import { TAB_BAR_HEIGHT } from "@shared/config/layout";
import { activeNavigationSection } from "@shared/lib/navigation";
import { observer } from "mobx-react-lite";
import type { FC } from "react";
import { useTranslation } from "react-i18next";
import { Link as RouterLink, useLocation } from "react-router";

import { appNavigation, type TAppSection } from "./navigation";

const SECTION_ICONS: Record<TAppSection, Icon> = {
  home: House,
  profile: UserCircle
};

export const AppTabBar: FC = observer(() => {
  const { t } = useTranslation();
  const { pathname } = useLocation();
  const session = useSession();
  const { tabBar } = appNavigation(session.isAuthenticated);
  const active = activeNavigationSection(pathname, tabBar);

  return (
    <Stack
      component="nav"
      aria-label={t("nav_quickNavigation")}
      direction="row"
      sx={{
        display: tabBar.length > 0 ? { xs: "flex", sm: "none" } : "none",
        position: "fixed",
        insetInline: 0,
        bottom: 0,
        zIndex: (theme) => theme.zIndex.appBar,
        pb: "env(safe-area-inset-bottom)",
        bgcolor: "surface.header",
        backdropFilter: "blur(12px)",
        borderTop: 1,
        borderColor: "divider"
      }}
    >
      {tabBar.map((item) => {
        const SectionIcon = SECTION_ICONS[item.section];
        const isActive = item.section === active;
        return (
          <ButtonBase
            key={item.section}
            component={RouterLink}
            to={item.to}
            aria-current={isActive ? "page" : undefined}
            sx={{
              flex: 1,
              minWidth: 0,
              height: TAB_BAR_HEIGHT,
              flexDirection: "column",
              gap: 0.5,
              color: isActive ? "primary.main" : "text.secondary",
              transition: "color 120ms, transform 120ms",
              "&:active": { transform: "scale(0.94)" },
              "@media (prefers-reduced-motion: reduce)": { "&:active": { transform: "none" } }
            }}
          >
            <SectionIcon weight={isActive ? "fill" : "regular"} aria-hidden />
            <Typography component="span" variant="caption" noWrap sx={{ fontWeight: 600, maxWidth: "100%", px: 0.5 }}>
              {t(item.labelKey)}
            </Typography>
          </ButtonBase>
        );
      })}
    </Stack>
  );
});
