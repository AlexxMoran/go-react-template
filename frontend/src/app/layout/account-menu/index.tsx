import { useSession } from "@entities/session";
import { Avatar, Box, ButtonBase, Divider, Menu, MenuItem, Typography } from "@mui/material";
import { EAppRoutes } from "@shared/constants/appRoutes";
import { observer } from "mobx-react-lite";
import { useState, type FC } from "react";
import { useTranslation } from "react-i18next";
import { Link as RouterLink, useNavigate } from "react-router";

import { LanguageSwitcher } from "../language-switcher";

const initialsOf = (name: string) =>
  name
    .split(/[\s@.]+/)
    .filter(Boolean)
    .slice(0, 2)
    .map((part) => part[0]!.toUpperCase())
    .join("");

// The signed-in person: profile, language and signing out.
// `showName` keeps the name next to the avatar on every screen size.
export const AccountMenu: FC<{ showName?: boolean }> = observer(({ showName = false }) => {
  const { t } = useTranslation();
  const navigate = useNavigate();
  const session = useSession();
  const [anchor, setAnchor] = useState<HTMLElement | null>(null);
  const name = session.me?.first_name || session.me?.email || t("title");

  const closeMenu = () => setAnchor(null);

  const handleLogout = async () => {
    closeMenu();
    // The session ends here even when the server could not be told.
    await session.logout().catch(() => undefined);
    navigate(EAppRoutes.Login);
  };

  return (
    <>
      <ButtonBase
        aria-controls={anchor ? "account-menu" : undefined}
        aria-expanded={anchor ? "true" : undefined}
        aria-haspopup="menu"
        aria-label={name}
        onClick={(event) => setAnchor(event.currentTarget)}
        sx={{
          gap: 1,
          borderRadius: 999,
          p: 0.5,
          pr: showName ? 1.5 : { md: 1.5 },
          alignSelf: showName ? "flex-start" : undefined,
          "&:hover": { bgcolor: "surface.subtle" }
        }}
      >
        <Avatar
          sx={{
            width: 34,
            height: 34,
            fontSize: 13,
            fontWeight: 700,
            bgcolor: "surface.raised",
            color: "text.primary"
          }}
        >
          {initialsOf(name)}
        </Avatar>
        <Typography
          component="span"
          noWrap
          sx={{
            display: showName ? "block" : { xs: "none", md: "block" },
            maxWidth: 160,
            fontWeight: 600,
            color: "text.primary"
          }}
        >
          {name}
        </Typography>
      </ButtonBase>
      <Menu id="account-menu" anchorEl={anchor} open={Boolean(anchor)} onClose={closeMenu}>
        <MenuItem component={RouterLink} to={EAppRoutes.Profile} onClick={closeMenu}>
          {t("profileTitle")}
        </MenuItem>
        <Divider />
        <Box sx={{ px: 2, py: 1 }}>
          <LanguageSwitcher />
        </Box>
        <Divider />
        <MenuItem onClick={() => void handleLogout()}>{t("logout")}</MenuItem>
      </Menu>
    </>
  );
});
