export interface Stats {
  events: number;
  packets: number;
  unknown_types: number;
  invalid: number;
  lost: number;
}

export interface PacketRecord {
  id: number;
  ts: string;
  sensor: string;
  seq: number;
  len: number;
  caplen: number;
  linktype: number;
  head: string;
}

export interface PacketsResponse {
  packets: PacketRecord[];
}