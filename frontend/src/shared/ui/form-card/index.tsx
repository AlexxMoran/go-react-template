import { Box, Paper, Stack, Typography } from "@mui/material";
import type { FC, PropsWithChildren } from "react";

interface IFormCardProps {
  title: string;
  subtitle?: string;
}

// A short form on its own: signing in, signing up, a new password; also the
// frame of the 404 and error screens.
export const FormCard: FC<PropsWithChildren<IFormCardProps>> = ({ title, subtitle, children }) => (
  <Box sx={{ maxWidth: 460, mx: "auto", pt: { xs: 2, md: 6 } }}>
    <Paper variant="section">
      <Stack spacing={3}>
        <Stack spacing={1}>
          <Typography variant="h4" component="h1">
            {title}
          </Typography>
          {subtitle && <Typography color="text.secondary">{subtitle}</Typography>}
        </Stack>
        {children}
      </Stack>
    </Paper>
  </Box>
);
