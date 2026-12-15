# Event contract v1

This document defines the format of the events the sensor sends to the brain. Both components must follow it exactly. When the code and this document disagree, this document is the reference and the code is the bug.

## Transport

Events travel as NDJSON over a TCP connection from the sensor to the brain. Each event is a single JSON object encoded in UTF-8 and terminated by a newline character. The brain listens on port 7070 by default. The sensor can also write the same stream to standard output for debugging.

The brain rejects any line longer than 1 MiB and closes the connection that sent it.

## Envelope

Every event shares the same envelope. The field v is the contract version, an integer that is 1 for this version. The field type is a string that identifies the kind of event and determines the shape of data. The field ts is the time the event refers to, written as an RFC 3339 timestamp in UTC with microsecond precision. The field sensor is a string that identifies the sensor that produced the event. The field seq is an unsigned integer that starts at zero when the sensor starts and increases by one with every event, so a consumer can detect lost events. The field data is an object whose content depends on type.

## Event type packet

A packet event describes one captured packet. Inside data, the field len is the original length of the packet on the wire in bytes. The field caplen is the number of bytes that were actually captured, which can be smaller than len. The field linktype is the pcap link type number of the capture, for example 1 for Ethernet. The field head contains the first bytes of the packet, at most 64, encoded as lowercase hexadecimal.

## Example

{"v":1,"type":"packet","ts":"2026-12-15T21:47:03.123456Z","sensor":"sensor-01","seq":42,"data":{"len":74,"caplen":74,"linktype":1,"head":"00155d01020300155d0405060800450000"}}

## Compatibility rules

Consumers must ignore fields they do not recognize and must skip, without failing, events whose type they do not recognize. New optional fields and new event types can be added without changing v. Removing a field, renaming it or changing its meaning requires a new version.