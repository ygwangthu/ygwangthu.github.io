#!/bin/bash
set -euo pipefail
cd /opt/homepage
tmp=$(mktemp)
trap 'rm -f "$tmp"' EXIT
curl --max-time 300 -fsSL "https://download.db-ip.com/free/dbip-city-lite-$(date +%Y-%m).mmdb.gz" | gzip -dc > "$tmp"
test "$(stat -c%s "$tmp")" -gt 10000000
grep -aq MaxMind.com "$tmp"
install -m644 "$tmp" city.next
mv city.next city.mmdb
