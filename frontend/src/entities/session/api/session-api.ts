import { httpClient, type IRequestConfig } from "@shared/api/http-client";
import type { components } from "@shared/api/schema";

type TSchemas = components["schemas"];
export type IUserDto = TSchemas["User"];
export type IRegisterDto = TSchemas["RegisterRequest"];
type ILoginDto = TSchemas["LoginRequest"];
type IEditUserDto = TSchemas["UpdateProfileRequest"];
type IChangePasswordDto = TSchemas["ChangePasswordRequest"];
export type TUserLocale = TSchemas["UserLocale"];
type IAccessToken = TSchemas["TokenResponse"];
interface IUserEnvelope {
  data: IUserDto;
}

const root = "/auth";

export const sessionApi = {
  login: (payload: ILoginDto) => httpClient.post<IAccessToken>(`${root}/login`, payload),

  register: (payload: IRegisterDto) => httpClient.post<IUserEnvelope>(`${root}/register`, payload),

  requestPasswordReset: (payload: TSchemas["PasswordResetRequest"]) =>
    httpClient.post<void>(`${root}/password-reset/request`, payload),

  confirmPasswordReset: (payload: TSchemas["PasswordResetConfirmRequest"]) =>
    httpClient.post<void>(`${root}/password-reset/confirm`, payload),

  getMe: (config?: IRequestConfig) => httpClient.get<IUserEnvelope>(`${root}/me`, config),

  editMe: (payload: IEditUserDto) => httpClient.patch<IUserEnvelope>(`${root}/me`, payload, { errorNotice: "caller" }),

  // Saving the language is background work: the interface has already changed.
  updateLocale: (locale: TUserLocale) =>
    httpClient.put<void>(`${root}/me/locale`, { locale }, { errorNotice: "caller" }),

  changePassword: (payload: IChangePasswordDto) =>
    httpClient.post<IAccessToken>(`${root}/me/password`, payload, { errorNotice: "caller" }),

  deleteAccount: (password: string) =>
    httpClient.delete<void>(`${root}/me`, { data: { password }, errorNotice: "caller" }),

  logout: () => httpClient.post<void>(`${root}/logout`, {}),

  refreshToken: () =>
    httpClient.post<IAccessToken>(
      `${root}/refresh`,
      {},
      { errorNotice: "caller", skipSessionRefresh: true, withoutToken: true }
    )
};

export type { IRequestConfig };
export type TSessionApi = typeof sessionApi;
export type { IChangePasswordDto, IEditUserDto, ILoginDto };
export type IPasswordResetRequestDto = TSchemas["PasswordResetRequest"];
export type IPasswordResetConfirmDto = TSchemas["PasswordResetConfirmRequest"];
