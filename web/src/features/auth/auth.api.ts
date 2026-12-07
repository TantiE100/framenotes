import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { call, client } from "@/lib/api.ts";
import { ApiError } from "@/lib/errors.ts";
import { keys } from "@/lib/keys.ts";
import type { Account } from "@/lib/types.ts";

export function useMe() {
  return useQuery<Account | null>({
    queryKey: keys.me,
    queryFn: async () => {
      try {
        return await call(client.GET("/auth/me"));
      } catch (error) {
        if (error instanceof ApiError && error.is("invalid_session")) {
          return null;
        }
        throw error;
      }
    },
    staleTime: 60_000,
  });
}

export function useLogin() {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: (body: { email: string; password: string }) => call(client.POST("/auth/login", { body })),
    onSuccess: (account) => {
      queryClient.clear();
      queryClient.setQueryData(keys.me, account);
    },
  });
}

export function useSignup() {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: (body: { name: string; email: string; password: string }) =>
      call(client.POST("/auth/signup", { body })),
    onSuccess: (account) => {
      queryClient.clear();
      queryClient.setQueryData(keys.me, account);
    },
  });
}

export function useLogout() {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: () => call(client.POST("/auth/logout")),
    onSuccess: () => {
      queryClient.clear();
      queryClient.setQueryData(keys.me, null);
    },
  });
}
