import { createAppTheme } from "./create-app-theme";

const body = 'system-ui, -apple-system, "Segoe UI", Roboto, "Helvetica Neue", Arial, sans-serif';

export const APP_THEME = createAppTheme({
  palette: {
    mode: "light",
    primary: { main: "#4338CA", light: "#6366F1", dark: "#3730A3", contrastText: "#FFFFFF" },
    secondary: { main: "#0E7490", contrastText: "#FFFFFF" },
    success: { main: "#15803D" },
    error: { main: "#B91C1C" },
    warning: { main: "#B45309" },
    info: { main: "#0E7490" },
    background: { default: "#F8FAFC", paper: "#FFFFFF" },
    text: { primary: "#0F172A", secondary: "#475569" },
    divider: "#E2E8F0",
    surface: { subtle: "#F1F5F9", raised: "#FFFFFF", header: "rgba(255, 255, 255, 0.92)" },
    gradient: {
      brand: "linear-gradient(135deg, #4338CA 0%, #0E7490 100%)",
      accent: "linear-gradient(135deg, #4338CA 0%, #6366F1 100%)"
    },
    attention: { main: "#FBBF24", contrastText: "#0F172A" }
  },
  fonts: {
    body,
    heading: body,
    data: "ui-monospace, SFMono-Regular, Menlo, Consolas, monospace",
    brand: body
  },
  headings: {
    h1: { fontWeight: 700, lineHeight: 1.1 },
    h2: { fontWeight: 700, lineHeight: 1.1 },
    h3: { fontWeight: 700, lineHeight: 1.15 },
    h4: { fontWeight: 700, lineHeight: 1.2 },
    h5: { fontWeight: 700 },
    h6: { fontWeight: 700 }
  },
  radius: { tile: 12, section: 16, button: 10 },
  cardShadow: {
    resting: "0 1px 2px rgba(15, 23, 42, 0.06)",
    floating: "0 12px 32px -12px rgba(15, 23, 42, 0.25)"
  }
});
