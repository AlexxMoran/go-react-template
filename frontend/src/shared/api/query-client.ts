import { QueryClient } from "@tanstack/react-query";

export const createQueryClient = () =>
  new QueryClient({
    defaultOptions: {
      queries: {
        // Without this a request made offline waits silently instead of failing.
        networkMode: "always",
        retry: false,
        // Open forms and calendars must not change because a tab got the focus.
        refetchOnWindowFocus: false,
        refetchOnReconnect: false
      },
      mutations: { networkMode: "always", retry: false }
    }
  });

// Requests still in flight are cancelled first, so a late answer cannot refill
// the cleared cache.
export const clearSessionData = (queryClient: QueryClient) => {
  void queryClient.cancelQueries();
  queryClient.clear();
};
