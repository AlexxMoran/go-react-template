import { Box, CircularProgress } from "@mui/material";
import type { FC } from "react";

export const PageFallback: FC = () => (
  <Box py={8} display="flex" justifyContent="center">
    <CircularProgress />
  </Box>
);
