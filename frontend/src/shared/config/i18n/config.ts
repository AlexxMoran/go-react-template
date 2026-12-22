import i18next, { type BackendModule } from "i18next";
import { initReactI18next } from "react-i18next";

const languageStorageKey = "appLanguage";

// The language picked in this browser, or null when the visitor never chose one.
export const readChosenLanguage = (): "ru" | "en" | null => {
  if (typeof window === "undefined") return null;
  const savedLanguage = window.localStorage.getItem(languageStorageKey);
  return savedLanguage === "ru" || savedLanguage === "en" ? savedLanguage : null;
};

export const rememberChosenLanguage = (language: "ru" | "en") => {
  window.localStorage.setItem(languageStorageKey, language);
};

// Only the language that is shown gets loaded; a change of language first loads
// the new one, so the interface never shows bare keys.
const languageFiles: BackendModule = {
  type: "backend",
  init: () => {},
  read: (language, _namespace, callback) => {
    const file =
      language === "ru"
        ? import("./ru").then((module) => module.translationRu)
        : import("./en").then((module) => module.translationEn);
    file.then(
      (texts) => callback(null, texts),
      (error: Error) => callback(error, false)
    );
  }
};

const i18nextInstance = i18next.createInstance();

// Resolved when the interface can be shown.
export const i18nReady = i18nextInstance
  .use(languageFiles)
  .use(initReactI18next)
  .init({
    lng: readChosenLanguage() ?? "en",
    supportedLngs: ["en", "ru"],
    fallbackLng: false,
    interpolation: { escapeValue: false },
    react: { useSuspense: false }
  });

export default i18nextInstance;
