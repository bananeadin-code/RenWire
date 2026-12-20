import { deriveBrainStatus, type BrainStatus } from "./brainStatus";
import { useStats } from "./useStats";

export function useBrainStatus(): BrainStatus {
  const { dataUpdatedAt, errorUpdatedAt } = useStats();
  return deriveBrainStatus(dataUpdatedAt, errorUpdatedAt);
}