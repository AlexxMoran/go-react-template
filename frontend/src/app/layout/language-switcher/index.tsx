import { ToggleButton, ToggleButtonGroup } from "@mui/material";
import { useLocale } from "@shared/config/i18n/locale";
import { rememberChosenLanguage } from "@shared/config/i18n/config";
import { useSession } from "@entities/session";
import type { FC } from "react";
import { useTranslation } from "react-i18next";

export const LanguageSwitcher: FC = () => {
  const { i18n, t } = useTranslation();
  const session = useSession();
  const currentLanguage = useLocale();

  const handleLanguageChange = (_: unknown, language: string | null) => {
    if (language !== "en" && language !== "ru") {
      return;
    }

    rememberChosenLanguage(language);
    void i18n.changeLanguage(language);
    void session.saveLocale(language);
  };

  return (
    <ToggleButtonGroup
      exclusive
      size="small"
      value={currentLanguage}
      onChange={handleLanguageChange}
      aria-label={t("language")}
      sx={{
        bgcolor: "surface.subtle",
        border: "1px solid",
        borderColor: "divider",
        borderRadius: 2,
        overflow: "hidden",
        "& .MuiToggleButton-root": {
          minWidth: 42,
          px: 1.25,
          py: 0.5,
          color: "text.secondary",
          border: 0,
          borderRadius: 0,
          fontWeight: 800
        },
        "& .Mui-selected": {
          bgcolor: "primary.main",
          color: "primary.contrastText"
        },
        "& .Mui-selected:hover": {
          bgcolor: "primary.dark"
        }
      }}
    >
      <ToggleButton value="en" aria-label={t("languageEn")}>
        EN
      </ToggleButton>
      <ToggleButton value="ru" aria-label={t("languageRu")}>
        RU
      </ToggleButton>
    </ToggleButtonGroup>
  );
};
