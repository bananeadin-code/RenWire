const LINKTYPE_ETHERNET = 1;
const ETHERNET_HEADER_HEX = 28;

export function formatTime(ts: string): string {
  const match = /T(\d{2}:\d{2}:\d{2})(?:\.(\d+))?Z$/.exec(ts);
  if (!match) {
    return ts;
  }
  const fraction = (match[2] ?? "").padEnd(6, "0").slice(0, 6);
  return `${match[1]}.${fraction}`;
}

export function formatHead(head: string, linktype: number): string {
  if (linktype !== LINKTYPE_ETHERNET || head.length < ETHERNET_HEADER_HEX) {
    return head;
  }
  return [head.slice(0, 12), head.slice(12, 24), head.slice(24, 28), head.slice(28)].join(" ");
}