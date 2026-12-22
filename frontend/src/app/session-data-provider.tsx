import { SessionContext, type SessionService } from "@entities/session";
import { clearSessionData, createQueryClient } from "@shared/api/query-client";
import { ViewerContext } from "@shared/api/viewer";
import { QueryClientProvider } from "@tanstack/react-query";
import { reaction } from "mobx";
import { observer } from "mobx-react-lite";
import { useEffect, useState, type FC, type PropsWithChildren } from "react";

interface ISessionDataProviderProps {
  session: SessionService;
}

// Everything loaded for a person lives here and leaves together with the session.
export const SessionDataProvider: FC<PropsWithChildren<ISessionDataProviderProps>> = observer(
  ({ session, children }) => {
    const [queryClient] = useState(createQueryClient);

    useEffect(
      () =>
        reaction(
          () => session.me?.id,
          (_viewerId, previousViewerId) => {
            if (previousViewerId === undefined) return;
            clearSessionData(queryClient);
          }
        ),
      [session, queryClient]
    );

    return (
      <SessionContext value={session}>
        <QueryClientProvider client={queryClient}>
          <ViewerContext value={session.isAuthenticated ? (session.me?.id ?? null) : null}>{children}</ViewerContext>
        </QueryClientProvider>
      </SessionContext>
    );
  }
);
