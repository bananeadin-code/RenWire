import { useQuery } from "@tanstack/react-query";
import { getJSON } from "@/lib/api/client";
import type { Stats } from "@/lib/api/types";
import { config } from "@/config";

export function useStats() {
  return useQuery({
    queryKey: ["stats"],
    queryFn: ({ signal }) => getJSON<Stats>("/stats", signal),
    refetchInterval: config.pollIntervalMs,
  });
}