import { isRefusal } from "@shared/api/api-error";
import type {
  IRequestConfig,
  IChangePasswordDto,
  IEditUserDto,
  ILoginDto,
  IPasswordResetConfirmDto,
  IPasswordResetRequestDto,
  IRegisterDto,
  IUserDto,
  TSessionApi,
  TUserLocale
} from "../api/session-api";
import type { TMaybe } from "@shared/types/main.types";
import { makeAutoObservable, runInAction } from "mobx";

// The interface language as the session sees it, kept outside so the service
// does not depend on i18n.
export interface IInterfaceLanguage {
  current: () => TUserLocale;
  // Null until the visitor picks a language in this browser.
  chosen: () => TMaybe<TUserLocale>;
  apply: (locale: TUserLocale) => void;
}

const defaultInterfaceLanguage: IInterfaceLanguage = {
  current: () => "en",
  chosen: () => null,
  apply: () => {}
};

interface ISessionServiceOptions {
  onAccountChanged?: () => void;
}

// Read only to notice that another tab signed in as someone else; the server
// decides what the token allows.
const accountIdOf = (accessToken: string): TMaybe<number> => {
  try {
    const payload = accessToken.split(".")[1].replace(/-/g, "+").replace(/_/g, "/");
    return Number((JSON.parse(atob(payload)) as { sub?: string }).sub) || null;
  } catch {
    return null;
  }
};

export class SessionService {
  private sessionRevision = 0;
  // The backend rotates the refresh token on every call, so parallel refreshes
  // would revoke each other and the losers would end the session.
  private pendingRefresh: TMaybe<Promise<string | undefined>> = null;
  private pendingLocaleSave: TMaybe<Promise<void>> = null;
  private queuedLocale: TMaybe<TUserLocale> = null;

  accessToken: TMaybe<string> = null;
  me: TMaybe<IUserDto> = null;

  constructor(
    private sessionApi: TSessionApi,
    private interfaceLanguage: IInterfaceLanguage = defaultInterfaceLanguage,
    private options: ISessionServiceOptions = {}
  ) {
    makeAutoObservable<this, "pendingRefresh" | "pendingLocaleSave" | "queuedLocale">(this, {
      pendingRefresh: false,
      pendingLocaleSave: false,
      queuedLocale: false
    });
  }

  get isAuthenticated() {
    return Boolean(this.me && this.accessToken);
  }

  setMe = (me: IUserDto) => {
    this.me = me;
  };

  login = async (params: ILoginDto) => {
    const revision = this.sessionRevision;
    const { data } = await this.sessionApi.login(params);
    if (revision !== this.sessionRevision) return;
    runInAction(() => {
      this.accessToken = data.access_token;
    });
    await this.getMe();
  };

  registerAndLogin = async (params: IRegisterDto) => {
    await this.sessionApi.register({ ...params, locale: this.interfaceLanguage.current() });
    await this.login({ email: params.email, password: params.password });
  };

  requestPasswordReset = async (params: IPasswordResetRequestDto) => {
    await this.sessionApi.requestPasswordReset(params);
  };

  confirmPasswordReset = async (params: IPasswordResetConfirmDto) => {
    await this.sessionApi.confirmPasswordReset(params);
  };

  editMe = async (params: IEditUserDto) => {
    const revision = this.sessionRevision;
    const { data } = await this.sessionApi.editMe(params);
    if (revision !== this.sessionRevision) return;
    runInAction(() => {
      this.me = data.data;
    });
    return data.data;
  };

  changePassword = async (params: IChangePasswordDto) => {
    const revision = this.sessionRevision;
    const { data } = await this.sessionApi.changePassword(params);
    if (revision !== this.sessionRevision) return;
    runInAction(() => {
      this.accessToken = data.access_token;
    });
  };

  // The server copy only decides the language of emails, so a failed save is
  // ignored and never changes the interface. Saves run one at a time and only
  // the latest choice waits, so a slow request cannot land after a newer one.
  saveLocale = (locale: TUserLocale) => {
    if (!this.isAuthenticated) return Promise.resolve();
    this.queuedLocale = locale;
    if (!this.pendingLocaleSave) {
      this.pendingLocaleSave = this.saveQueuedLocales().finally(() => {
        this.pendingLocaleSave = null;
        if (this.queuedLocale) void this.saveLocale(this.queuedLocale);
      });
    }
    return this.pendingLocaleSave;
  };

  private saveQueuedLocales = async () => {
    const revision = this.sessionRevision;
    while (this.queuedLocale && revision === this.sessionRevision) {
      const locale = this.queuedLocale;
      this.queuedLocale = null;
      try {
        await this.sessionApi.updateLocale(locale);
      } catch {
        continue;
      }
      if (revision !== this.sessionRevision) return;
      runInAction(() => {
        if (this.me) this.me.locale = locale;
      });
    }
  };

  deleteAccount = async (password: string) => {
    const revision = this.sessionRevision;
    await this.sessionApi.deleteAccount(password);
    if (revision !== this.sessionRevision) return;
    this.endSession();
  };

  endSession = () => {
    this.sessionRevision++;
    this.me = null;
    this.accessToken = null;
  };

  logout = async () => {
    this.sessionRevision++;
    try {
      await this.sessionApi.logout();
    } finally {
      this.endSession();
    }
  };

  refreshToken = () => {
    if (!this.pendingRefresh) {
      this.pendingRefresh = this.requestRefresh().finally(() => {
        this.pendingRefresh = null;
      });
    }
    return this.pendingRefresh;
  };

  private requestRefresh = async () => {
    const revision = this.sessionRevision;
    try {
      const { data } = await this.sessionApi.refreshToken();
      if (revision !== this.sessionRevision) return;
      const accountId = accountIdOf(data.access_token);
      if (this.me && accountId !== null && accountId !== this.me.id) {
        this.endSession();
        this.options.onAccountChanged?.();
        return;
      }
      runInAction(() => {
        this.accessToken = data.access_token;
      });

      if (!this.me) {
        await this.loadMe({ skipSessionRefresh: true, errorNotice: "caller" });
      }

      if (revision !== this.sessionRevision) return;
      return data.access_token;
    } catch (error) {
      if (revision !== this.sessionRevision) return;
      if (!isRefusal(error)) throw error;
      this.endSession();
      return undefined;
    }
  };

  getMe = async () => {
    try {
      await this.loadMe();
    } catch {
      return;
    }
  };

  private loadMe = async (config?: IRequestConfig) => {
    const revision = this.sessionRevision;
    const { data } = await this.sessionApi.getMe(config);
    if (revision !== this.sessionRevision) return;
    runInAction(() => {
      this.me = data.data;
    });
    const savedLocale = this.me?.locale;
    if (!savedLocale) return;
    // A language picked in this browser wins and is saved for emails; a browser
    // with no choice of its own follows the saved one instead of overwriting it
    // with the default.
    const chosenLocale = this.interfaceLanguage.chosen();
    if (chosenLocale === null) {
      if (savedLocale !== this.interfaceLanguage.current()) this.interfaceLanguage.apply(savedLocale);
    } else if (savedLocale !== chosenLocale) {
      void this.saveLocale(chosenLocale);
    }
  };
}
