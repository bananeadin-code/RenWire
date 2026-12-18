import { useQuery } from "@tanstack/react-query";
import { getJSON } from "@/lib/api/client";
import type { PacketsResponse } from "@/lib/api/types";
import { config } from "@/config";

export function usePackets() {
  return useQuery({
    queryKey: ["packets", config.packetsLimit],
    queryFn: ({ signal }) =>
      getJSON<PacketsResponse>(`/packets?limit=${config.packetsLimit}`, signal),
    refetchInterval: config.pollIntervalMs,
  });
}