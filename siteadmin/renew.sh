#!/bin/bash
set -euo pipefail
export PATH=/usr/sbin:/usr/bin:/sbin:/bin
certbot renew -n --cert-name yangangwang.com --deploy-hook 'nginx -t && systemctl reload nginx'
# Retry a missed reload even if Certbot sees no need to renew today.
disk=$(openssl x509 -in /etc/letsencrypt/live/yangangwang.com/fullchain.pem -noout -serial)
live=$(openssl s_client -connect 127.0.0.1:443 -servername www.yangangwang.com </dev/null 2>/dev/null | openssl x509 -noout -serial)
if [[ "$disk" != "$live" ]]; then nginx -t && systemctl reload nginx; fi
openssl x509 -checkend 1209600 -noout -in /etc/letsencrypt/live/yangangwang.com/fullchain.pem
