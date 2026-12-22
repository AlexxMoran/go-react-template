import { SessionService, sessionApi } from "@entities/session";
import { configureHttpClient } from "@shared/api/http-client";
import i18n, { readChosenLanguage } from "@shared/config/i18n/config";
import { currentLocale } from "@shared/config/i18n/locale";
import { errorText, needsCommonNotice } from "@shared/lib/error-text";

interface ISessionEffects {
  alertError: (message: string) => void;
  onAccountChanged: () => void;
}

// The router of the page tells how to open the sign-in page once it exists.
let openLogin = () => {};

export const setLoginOpener = (opener: () => void) => {
  openLogin = opener;
};

// The one place where the session and the requests meet. The requests are
// connected to one session for the whole life of the page.
let pageSession: SessionService | null = null;

export const sessionOfPage = (effects: ISessionEffects) => {
  pageSession ??= createSession(effects);
  return pageSession;
};

const createSession = ({ alertError, onAccountChanged }: ISessionEffects) => {
  const session = new SessionService(
    sessionApi,
    {
      current: currentLocale,
      chosen: readChosenLanguage,
      apply: (locale) => void i18n.changeLanguage(locale)
    },
    { onAccountChanged }
  );
  configureHttpClient({
    getAccessToken: () => session.accessToken,
    getViewerId: () => session.me?.id ?? null,
    refreshToken: session.refreshToken,
    endSession: () => {
      session.endSession();
      openLogin();
    },
    notify: (error) => {
      if (needsCommonNotice(error)) alertError(errorText(error));
    }
  });
  return session;
};
