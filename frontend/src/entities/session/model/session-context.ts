import { createContext, useContext } from "react";

import type { SessionService } from "./session-service";

export const SessionContext = createContext<SessionService | null>(null);

// Components that show something from the session must be observers.
export const useSession = (): SessionService => {
  const session = useContext(SessionContext);
  if (!session) {
    throw new Error("The session is used outside of its provider");
  }
  return session;
};
