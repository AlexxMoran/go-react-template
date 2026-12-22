import type { CSSProperties } from "react";

// Kinds of card the pages use, so a page names the kind instead of repeating
// corners and padding: `section` is a block of a page, `tile` sits inside one.
declare module "@mui/material/Paper" {
  interface PaperPropsVariantOverrides {
    section: true;
    tile: true;
  }
}

declare module "@mui/material/Chip" {
  interface ChipPropsVariantOverrides {
    soft: true;
  }
}

declare module "@mui/material/Typography" {
  interface TypographyPropsVariantOverrides {
    eyebrow: true;
    data: true;
    brand: true;
  }
}

declare module "@mui/material/styles" {
  interface Palette {
    surface: { subtle: string; raised: string; header: string };
    // `brand` paints only the logo mark; `accent` is what pages use for emphasis.
    gradient: { brand: string; accent: string };
    // What waits for the person's action.
    attention: { main: string; contrastText: string };
  }
  interface PaletteOptions {
    surface?: Palette["surface"];
    gradient?: Palette["gradient"];
    attention?: Palette["attention"];
  }
  interface Theme {
    cardShadow: { resting: string; floating: string };
  }
  interface ThemeOptions {
    cardShadow?: Theme["cardShadow"];
  }
  interface TypographyVariants {
    eyebrow: CSSProperties;
    data: CSSProperties;
    brand: CSSProperties;
  }
  interface TypographyVariantsOptions {
    eyebrow?: CSSProperties;
    data?: CSSProperties;
    brand?: CSSProperties;
  }
}
