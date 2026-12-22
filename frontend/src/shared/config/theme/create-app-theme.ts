import {
  alpha,
  createTheme,
  responsiveFontSizes,
  type PaletteOptions,
  type Theme,
  type TypographyVariantsOptions
} from "@mui/material";

import "./declarations";

// The structure every theme shares; a theme only brings its values.
export interface IThemeTokens {
  palette: PaletteOptions & Required<Pick<PaletteOptions, "surface" | "gradient" | "attention">>;
  fonts: { body: string; heading: string; data: string; brand: string };
  headings: Pick<TypographyVariantsOptions, "h1" | "h2" | "h3" | "h4" | "h5" | "h6">;
  // Corners in px: `section` is a block of a page, `tile` a card inside one.
  radius: { tile: number; section: number; button: number };
  cardShadow: Theme["cardShadow"];
}

export const createAppTheme = ({ palette, fonts, headings, radius, cardShadow }: IThemeTokens): Theme => {
  const base = createTheme({
    palette,
    cardShadow,
    shape: { borderRadius: 4 },
    typography: {
      fontFamily: fonts.body,
      ...headings,
      // A short label in capitals above a group, such as a group of settings.
      eyebrow: {
        fontSize: "0.75rem",
        lineHeight: 1.66,
        letterSpacing: "0.06em",
        fontWeight: 700,
        textTransform: "uppercase",
        fontFamily: fonts.data
      },
      // Figures and short facts: counts, dates, times, identifiers.
      data: { fontFamily: fonts.data, fontSize: "0.8125rem", fontWeight: 600, lineHeight: 1.5 },
      brand: { fontFamily: fonts.brand, fontWeight: 900, fontSize: "1.125rem", letterSpacing: "0.02em" },
      button: { textTransform: "none", fontWeight: 700 }
    }
  });

  // Headings shrink on phones instead of breaking into a word per line.
  return responsiveFontSizes(
    createTheme(base, {
      components: {
        MuiPaper: {
          styleOverrides: {
            root: {
              backgroundImage: "none",
              border: `1px solid ${base.palette.divider}`,
              boxShadow: cardShadow.resting
            }
          },
          variants: [
            {
              props: { variant: "section" },
              style: {
                borderRadius: radius.section,
                padding: base.spacing(3),
                [base.breakpoints.up("md")]: { padding: base.spacing(4) }
              }
            },
            {
              props: { variant: "tile" },
              style: {
                borderRadius: radius.tile,
                padding: base.spacing(2.5),
                [base.breakpoints.up("md")]: { padding: base.spacing(3) }
              }
            }
          ]
        },
        MuiDialog: {
          styleOverrides: { paper: { borderRadius: radius.section } }
        },
        MuiButton: {
          styleOverrides: {
            root: {
              borderRadius: radius.button,
              paddingInline: 20,
              transition: base.transitions.create(["background-color", "box-shadow", "transform"], { duration: 120 }),
              "&:active": { transform: "scale(0.97)" },
              "@media (prefers-reduced-motion: reduce)": { transition: "none", "&:active": { transform: "none" } }
            }
          }
        },
        MuiChip: {
          styleOverrides: { root: { fontWeight: 600 } },
          variants: [
            {
              props: { variant: "soft", color: "success" },
              style: {
                backgroundColor: alpha(base.palette.success.main, 0.14),
                color: base.palette.success.main,
                fontWeight: 700
              }
            }
          ]
        },
        MuiTypography: {
          defaultProps: { variantMapping: { eyebrow: "span", data: "span", brand: "span" } }
        }
      }
    })
  );
};
