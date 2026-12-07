import { useInfiniteQuery } from "@tanstack/react-query";
import { call, client } from "@/lib/api.ts";
import { keys } from "@/lib/keys.ts";
import { limits } from "@/lib/limits.gen.ts";

const pollMs = 2000;

export function useMeetings() {
  return useInfiniteQuery({
    queryKey: keys.meetings,
    initialPageParam: undefined as string | undefined,
    queryFn: ({ pageParam }) =>
      call(client.GET("/meetings", { params: { query: pageParam === undefined ? {} : { before: pageParam } } })),
    getNextPageParam: (page) => page.next_cursor ?? undefined,
    refetchInterval: (query) =>
      query.state.data?.pages.some((page) => page.items.some((item) => item.status === "processing")) ? pollMs : false,
  });
}

export function useSearch(query: string) {
  const enabled = query.length >= limits.SearchQuery.q.minLength;
  return useInfiniteQuery({
    queryKey: keys.search(query),
    enabled,
    initialPageParam: undefined as string | undefined,
    queryFn: ({ pageParam }) =>
      call(
        client.GET("/search", {
          params: { query: pageParam === undefined ? { q: query } : { q: query, before: pageParam } },
        }),
      ),
    getNextPageParam: (page) => page.next_cursor ?? undefined,
  });
}
