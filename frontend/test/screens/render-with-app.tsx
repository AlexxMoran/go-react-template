import { ThemeProvider, type Theme } from "@mui/material";
import { QueryClientProvider } from "@tanstack/react-query";
import { cleanup, render } from "@testing-library/react";
import { SnackbarProvider } from "notistack";
import type { ReactNode } from "react";
import { I18nextProvider } from "react-i18next";
import { MemoryRouter } from "react-router";
import { afterEach } from "vitest";

import { httpClient } from "../../src/shared/api/http-client";
import { createQueryClient } from "../../src/shared/api/query-client";
import i18n, { i18nReady } from "../../src/shared/config/i18n/config";
import { APP_THEME } from "../../src/shared/config/theme";

afterEach(cleanup);

type TReply = (config: { url?: string; method?: string; data?: string }) => { status?: number; data: unknown };

// Answers the requests of the screen instead of the server.
export const answerRequests = (reply: TReply) => {
  const sent: { url?: string; method?: string; body: unknown }[] = [];
  httpClient.setAdapter(async (config) => {
    sent.push({ url: config.url, method: config.method, body: config.data ? JSON.parse(config.data) : undefined });
    const { status = 200, data } = reply(config);
    const response = { status, data, headers: {}, config, statusText: "" };
    if (status >= 400) {
      throw Object.assign(new Error("refused"), { isAxiosError: true, response, config });
    }
    return response;
  });
  return sent;
};

// `at` is the address the screen opens on, with the state another page passed.
// The providers stay in place when a test calls `rerender` with a new screen.
export const renderWithApp = async (
  screen: ReactNode,
  at: { pathname: string; state?: unknown } = { pathname: "/" },
  { theme = APP_THEME }: { theme?: Theme } = {}
) => {
  await i18nReady;
  await i18n.changeLanguage("en");
  const queryClient = createQueryClient();
  const Providers = ({ children }: { children: ReactNode }) => (
    <ThemeProvider theme={theme}>
      <I18nextProvider i18n={i18n}>
        <QueryClientProvider client={queryClient}>
          <SnackbarProvider>
            <MemoryRouter initialEntries={[at]}>{children}</MemoryRouter>
          </SnackbarProvider>
        </QueryClientProvider>
      </I18nextProvider>
    </ThemeProvider>
  );
  return render(screen, { wrapper: Providers });
};
