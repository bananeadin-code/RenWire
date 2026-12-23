#!/bin/bash
set -euo pipefail

dnf install -y nftables

sysctl -w net.ipv4.ip_forward=1
echo "net.ipv4.ip_forward = 1" > /etc/sysctl.d/90-nat.conf

iface="$(ip -o route show default | awk '{print $5}')"

nft add table ip nat
nft add chain ip nat postrouting '{ type nat hook postrouting priority 100 ; }'
nft add rule ip nat postrouting oifname "$iface" masquerade

nft list ruleset > /etc/sysconfig/nftables.conf
systemctl enable --now nftables