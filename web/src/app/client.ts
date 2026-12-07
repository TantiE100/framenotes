import { QueryClient } from "@tanstack/react-query";
import { ApiError } from "@/lib/errors.ts";

const maxRetries = 1;

export const queryClient = new QueryClient({
  defaultOptions: {
    queries: {
      refetchOnWindowFocus: false,
      staleTime: 15_000,
      retry: (count, error) =>
        !(error instanceof ApiError && error.status < 500 && error.status !== 0) && count < maxRetries,
    },
  },
});
