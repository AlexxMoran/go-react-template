import { useEffect } from "react";
import { useTranslation } from "react-i18next";

// The tab title follows the language.
export const useAppTitle = () => {
  const { i18n, t } = useTranslation();

  useEffect(() => {
    document.title = t("appTitle");
  }, [i18n.language, t]);
};
