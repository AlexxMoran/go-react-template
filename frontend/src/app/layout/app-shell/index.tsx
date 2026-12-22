import { Box, Container } from "@mui/material";
import type { FC, PropsWithChildren, ReactNode } from "react";

import { TAB_BAR_ROOM } from "@shared/config/layout";

import { useAppTitle } from "../use-app-title";

interface IAppShellProps {
  header: ReactNode;
  // Fixed to the bottom of a phone; the page keeps room for it.
  tabBar: ReactNode;
}

export const AppShell: FC<PropsWithChildren<IAppShellProps>> = ({ header, tabBar, children }) => {
  useAppTitle();

  return (
    <Box
      minHeight="100vh"
      sx={{
        backgroundColor: "background.default",
        pb: { xs: TAB_BAR_ROOM, sm: 0 }
      }}
    >
      {header}
      <Container component="main" maxWidth="lg" sx={{ py: { xs: 3, md: 6 } }}>
        {children}
      </Container>
      {tabBar}
    </Box>
  );
};
