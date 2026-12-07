import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { call, client } from "@/lib/api.ts";
import { ApiError } from "@/lib/errors.ts";
import { keys } from "@/lib/keys.ts";
import type { Account } from "@/lib/types.ts";

export function useMe() {
  return useQuery({
    queryKey: keys.me,
    staleTime: Number.POSITIVE_INFINITY,
    queryFn: async (): Promise<Account | null> => {
      try {
        return await call(client.GET("/auth/me"));
      } catch (error) {
        if (error instanceof ApiError && error.status === 401) {
          return null;
        }
        throw error;
      }
    },
  });
}

type Credentials = { email: string; password: string };

export function useLogin() {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: (body: Credentials) => call(client.POST("/auth/login", { body })),
    onSuccess: (account) => queryClient.setQueryData(keys.me, account),
  });
}

export function useSignup() {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: (body: Credentials & { name: string }) => call(client.POST("/auth/signup", { body })),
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
    onSettled: () => {
      queryClient.clear();
      queryClient.setQueryData(keys.me, null);
    },
  });
}
