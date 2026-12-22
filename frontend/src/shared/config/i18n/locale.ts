import i18n from "@shared/config/i18n/config";
import { useTranslation } from "react-i18next";

export type TLocale = "en" | "ru";

const localeOf = (language: string | undefined): TLocale => (language === "ru" ? "ru" : "en");

export const currentLocale = () => localeOf(i18n.language);

export const useLocale = () => localeOf(useTranslation().i18n.language);
