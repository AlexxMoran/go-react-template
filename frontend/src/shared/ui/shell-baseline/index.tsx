import { GlobalStyles } from "@mui/material";
import type { FC } from "react";

// Page-wide styles of the theme: text, links and the focus ring follow it
// everywhere, menus and dialogs included.
export const ShellBaseline: FC = () => (
  <GlobalStyles
    styles={(theme) => ({
      // Native scrollbars, inputs and the browser's own surfaces follow the look.
      ":root": { colorScheme: theme.palette.mode },
      body: {
        color: theme.palette.text.primary,
        backgroundColor: theme.palette.background.default,
        fontFamily: theme.typography.fontFamily
      },
      a: { color: theme.palette.secondary.main, textDecoration: "none" },
      // An icon next to wrapping text keeps its size instead of being squeezed.
      svg: { flexShrink: 0 },
      "a:hover": { textDecoration: "underline" },
      // MUI buttons clear their outline and mark keyboard focus with a class
      // instead; the doubled class outweighs their reset.
      ":focus-visible, .MuiButtonBase-root.Mui-focusVisible": {
        outline: `2px solid ${theme.palette.secondary.main}`,
        outlineOffset: 2
      },
      // Containers MUI focuses itself when a dialog, sheet or menu opens are not
      // something the person moved to, so they get no ring. Tabs and menu items
      // with tabindex -1 keep theirs.
      ".MuiDialog-container:focus-visible, .MuiDrawer-paper:focus-visible, .MuiPopover-paper:focus-visible": {
        outline: "none"
      }
    })}
  />
);
