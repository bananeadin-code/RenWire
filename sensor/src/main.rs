mod event;

use std::fs::File;
use std::io::{self, BufReader, BufWriter, Write};
use std::path::PathBuf;

use anyhow::{Context, Result};
use clap::Parser;
use pcap_file::pcap::PcapReader;

use crate::event::{Envelope, Event, PacketData};

#[derive(Parser)]
#[command(version, about = "RenWire passive network sensor")]
struct Args {
    #[arg(short, long)]
    read: PathBuf,

    #[arg(long, default_value = "sensor-01")]
    sensor_id: String,
}

fn main() -> Result<()> {
    let args = Args::parse();

    let file =
        File::open(&args.read).with_context(|| format!("cannot open {}", args.read.display()))?;
    let mut reader = PcapReader::new(BufReader::new(file)).context("not a valid pcap file")?;
    let linktype = u32::from(reader.header().datalink);

    let stdout = io::stdout();
    let mut out = BufWriter::new(stdout.lock());
    let mut seq: u64 = 0;

    while let Some(packet) = reader.next_packet() {
        let packet = packet.with_context(|| format!("corrupted packet record after seq {seq}"))?;
        let data = PacketData::from_bytes(packet.data(), packet.orig_len(), linktype);
        let envelope = Envelope::new(
            &args.sensor_id,
            seq,
            packet.timestamp(),
            Event::Packet(data),
        );

        serde_json::to_writer(&mut out, &envelope)?;
        out.write_all(b"\n")?;
        seq += 1;
    }

    out.flush()?;
    eprintln!("renwire-sensor: emitted {seq} events");
    Ok(())
}
