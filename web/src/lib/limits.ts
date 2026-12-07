import { useQuery } from "@tanstack/react-query";
import { call, client } from "@/lib/api.ts";
import { keys } from "@/lib/keys.ts";
import type { Limits } from "@/lib/types.ts";

export function useLimits() {
  return useQuery<Limits>({
    queryKey: keys.limits,
    queryFn: () => call(client.GET("/limits")),
    staleTime: Number.POSITIVE_INFINITY,
  });
}

export function extensionOf(name: string): string {
  const dot = name.lastIndexOf(".");
  return dot === -1 ? "" : name.slice(dot + 1).toLowerCase();
}
