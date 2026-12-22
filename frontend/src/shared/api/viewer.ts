import { createContext, useContext } from "react";

// The id of the signed-in person, null for a guest. Keys of private data start
// with it, so one person can never be shown what was loaded for another.
export type TViewerId = number | null;

export const ViewerContext = createContext<TViewerId>(null);

export const useViewerId = () => useContext(ViewerContext);

export const privateKey = (viewerId: TViewerId, ...key: readonly unknown[]) => ["private", viewerId, ...key] as const;
