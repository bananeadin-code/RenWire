export type BrainStatus = "connecting" | "connected" | "disconnected";

export function deriveBrainStatus(dataUpdatedAt: number, errorUpdatedAt: number): BrainStatus {
  if (dataUpdatedAt === 0 && errorUpdatedAt === 0) {
    return "connecting";
  }
  return dataUpdatedAt >= errorUpdatedAt ? "connected" : "disconnected";
}