import { errorText } from "@shared/lib/error-text";
import { useSnackbar } from "notistack";
import { useCallback } from "react";

// For callers that took the message on themselves with errorNotice "caller".
export const useErrorNotice = () => {
  const { enqueueSnackbar } = useSnackbar();

  return useCallback(
    (error: unknown, fallbackKey: string) => {
      enqueueSnackbar(errorText(error, fallbackKey), { variant: "error" });
    },
    [enqueueSnackbar]
  );
};
