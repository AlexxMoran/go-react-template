import { ApiError, messageKeyOf } from "@shared/api/api-error";
import i18n from "@shared/config/i18n/config";

// One failure, one sentence: the reason in the language of the site, then what
// the screen calls it, then the words of the server.
export const errorText = (error: unknown, fallbackKey?: string): string => {
  if (error instanceof ApiError && error.kind === "network") {
    return i18n.t("error_network");
  }
  if (error instanceof ApiError && error.kind === "server") {
    return i18n.t("error_server");
  }
  const reasonKey = `apiError_${messageKeyOf(error)}`;
  if (i18n.exists(reasonKey)) {
    return i18n.t(reasonKey);
  }
  if (fallbackKey) {
    return i18n.t(fallbackKey);
  }
  return (error instanceof ApiError && error.body?.message) || i18n.t("error_unexpected");
};

// A cancelled request is not a failure, and a wrong field is told at the field.
export const needsCommonNotice = (error: unknown) =>
  !(error instanceof ApiError && (error.kind === "cancelled" || error.status === 422));
