import { Box, Typography } from "@mui/material";
import type { FC } from "react";
import { Link as RouterLink } from "react-router";

interface IBrandProps {
  to: string;
  // Only the mark, for phone bars.
  compact?: boolean;
}

const APP_NAME = "goapp";

export const Brand: FC<IBrandProps> = ({ to, compact = false }) => (
  <Typography
    component={RouterLink}
    to={to}
    variant="brand"
    aria-label={APP_NAME}
    sx={{
      color: "text.primary",
      textDecoration: "none",
      display: "inline-flex",
      alignItems: "center",
      gap: 1,
      "&:hover": { textDecoration: "none" }
    }}
  >
    <Box
      component="span"
      sx={{
        width: 22,
        height: 22,
        borderRadius: "6px",
        flex: "none",
        background: (theme) => theme.palette.gradient.brand
      }}
    />
    {!compact && APP_NAME}
  </Typography>
);
