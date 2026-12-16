use std::fmt::Write;
use std::time::Duration;

use chrono::{DateTime, SecondsFormat, Utc};
use serde::Serialize;

pub const CONTRACT_VERSION: u8 = 1;
pub const HEAD_BYTES: usize = 64;

#[derive(Debug, Serialize)]
pub struct Envelope<'a> {
    pub v: u8,
    pub ts: String,
    pub sensor: &'a str,
    pub seq: u64,
    #[serde(flatten)]
    pub event: Event,
}

#[derive(Debug, Serialize)]
#[serde(tag = "type", content = "data", rename_all = "snake_case")]
pub enum Event {
    Packet(PacketData),
}

#[derive(Debug, Serialize)]
pub struct PacketData {
    pub len: u32,
    pub caplen: u32,
    pub linktype: u32,
    pub head: String,
}

impl<'a> Envelope<'a> {
    pub fn new(sensor: &'a str, seq: u64, ts: Duration, event: Event) -> Self {
        Self {
            v: CONTRACT_VERSION,
            ts: format_ts(ts),
            sensor,
            seq,
            event,
        }
    }
}

impl PacketData {
    pub fn from_bytes(data: &[u8], orig_len: u32, linktype: u32) -> Self {
        let head_len = data.len().min(HEAD_BYTES);
        Self {
            len: orig_len,
            caplen: data.len() as u32,
            linktype,
            head: to_hex(&data[..head_len]),
        }
    }
}

pub fn format_ts(ts: Duration) -> String {
    let secs = ts.as_secs() as i64;
    let datetime = DateTime::<Utc>::from_timestamp(secs, ts.subsec_nanos()).unwrap_or_default();
    datetime.to_rfc3339_opts(SecondsFormat::Micros, true)
}

pub fn to_hex(bytes: &[u8]) -> String {
    let mut out = String::with_capacity(bytes.len() * 2);
    for byte in bytes {
        let _ = write!(out, "{byte:02x}");
    }
    out
}

#[cfg(test)]
mod tests {
    use super::*;
    use serde_json::json;

    #[test]
    fn hex_is_lowercase_and_zero_padded() {
        assert_eq!(to_hex(&[0x00, 0x0a, 0xff]), "000aff");
    }

    #[test]
    fn head_is_truncated_to_limit() {
        let data = vec![0xab; 100];
        let packet = PacketData::from_bytes(&data, 1500, 1);
        assert_eq!(packet.head.len(), HEAD_BYTES * 2);
        assert_eq!(packet.caplen, 100);
        assert_eq!(packet.len, 1500);
    }

    #[test]
    fn packet_event_matches_contract() {
        let ts = Duration::new(1_797_371_223, 123_456_000);
        let packet = PacketData::from_bytes(&[0x45, 0x00], 74, 1);
        let envelope = Envelope::new("sensor-01", 42, ts, Event::Packet(packet));

        let value = serde_json::to_value(&envelope).unwrap();

        assert_eq!(
            value,
            json!({
                "v": 1,
                "type": "packet",
                "ts": "2026-12-15T21:47:03.123456Z",
                "sensor": "sensor-01",
                "seq": 42,
                "data": {
                    "len": 74,
                    "caplen": 2,
                    "linktype": 1,
                    "head": "4500"
                }
            })
        );
    }
}
