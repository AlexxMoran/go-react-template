import { isReloadingIntoNewBuild } from "@app/stale-build-reload";
import * as Sentry from "@sentry/react";
import { ApiError } from "@shared/api/api-error";
import type { ErrorInfo } from "react";

// The password-reset link carries its token in the fragment.
const withoutFragment = (url: unknown) => (typeof url === "string" ? url.split("#")[0] : url);

// Without a DSN the SDK is never started and the calls below do nothing.
export const initErrorTracking = () => {
  const dsn = import.meta.env.VITE_SENTRY_DSN;
  if (!dsn) {
    return;
  }
  Sentry.init({
    dsn,
    release: import.meta.env.VITE_SENTRY_RELEASE || undefined,
    environment: import.meta.env.MODE,
    // Only the user id set below identifies a person; the SDK adds nothing of its own.
    dataCollection: {
      userInfo: false,
      cookies: false,
      httpHeaders: false,
      httpBodies: [],
      urlQueryParams: false
    },
    beforeBreadcrumb: (breadcrumb) => {
      if (breadcrumb.category === "navigation" && breadcrumb.data) {
        breadcrumb.data.from = withoutFragment(breadcrumb.data.from);
        breadcrumb.data.to = withoutFragment(breadcrumb.data.to);
      }
      return breadcrumb;
    },
    beforeSend: (event, hint) => {
      // The backend reports its own failures; 4xx and lost connections need no action.
      if (hint.originalException instanceof ApiError) {
        return null;
      }
      // The tab is leaving for the new build; its missing chunk is expected.
      if (isReloadingIntoNewBuild()) {
        return null;
      }
      if (event.request?.url) {
        event.request.url = withoutFragment(event.request.url) as string;
      }
      return event;
    }
  });
};

export const reportRenderError = (error: unknown, errorInfo: ErrorInfo) => {
  Sentry.captureReactException(error, errorInfo);
};

export const setErrorTrackingUser = (userId: number | undefined) => {
  Sentry.setUser(userId === undefined ? null : { id: String(userId) });
};
