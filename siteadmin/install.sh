#!/bin/bash
# Initial install from a private staging directory on the personal site's host.
set -euo pipefail
cd "$(dirname "$0")"
cfg=/etc/nginx/nginx.conf
web=/usr/share/nginx/html
state=/var/lib/homepage
backup=/root/homepage-backup-$(date +%Y%m%d-%H%M%S)
mkdir -m700 "$backup"
echo "$backup"
cp -a "$cfg" "$web/index.html" "$web/modules/news.html" "$web/modules/publication.html" "$backup/"
cp -a /root/.acme.sh/yangangwang.com_ecc "$backup/"

python3 - <<'PY'
from pathlib import Path
import re
p=Path('/usr/share/nginx/html/index.html')
s=p.read_bytes()
for pattern in [rb'    <script>\s*var _hmt.*?</script>\r?\n',rb'    <!-- Cloudflare Web Analytics -->.*?<!-- End Cloudflare Web Analytics -->\r?\n']:
    s,n=re.subn(pattern,b'',s,flags=re.S)
    assert n==1
Path('clean.html').write_bytes(s.replace(b'He serves as an area chair for ACM MM2024-2025',b'He has been selected as an Area Chair for ACM Multimedia 2024&ndash;2027'))
for name in ('news.html','publication.html'):
    src=Path('/usr/share/nginx/html/modules',name).read_bytes()
    snapshot=Path(name).read_bytes()
    assert snapshot.split(b'<!-- end managed -->')[-1].strip() in src
PY
# Preserve existing certificate until the webroot challenge succeeds.
rollback(){
 cp -a "$backup/nginx.conf" "$cfg"
 cp -a "$backup/index.html" "$web/index.html"
 nginx -t && systemctl reload nginx
}
id homeweb >/dev/null 2>&1 || useradd -r -M -s /sbin/nologin homeweb
install -d -m755 /opt/homepage /var/lib/home-acme/.well-known/acme-challenge
install -d -o homeweb -g homeweb -m700 "$state" "$state/images"
install -d -m755 "$state/base"
install -m644 "$web/modules/news.html" "$web/modules/publication.html" "$state/base/"
if ! test -e "$state/entries.json"; then
 install -m600 -o homeweb -g homeweb initial.json "$state/entries.json"
fi
install -d "$web/papers/aaai2027-tokenhoi"
install -m644 teaser.jpg "$web/papers/aaai2027-tokenhoi/"

install -d -g homeweb -m750 /var/log/homepage
touch /var/log/homepage/requests.log
chmod 600 /var/log/homepage/requests.log
touch /var/log/homepage/signals.log
chown root:homeweb /var/log/homepage/signals.log
chmod 640 /var/log/homepage/signals.log
touch /var/log/homepage/views.log
chown root:homeweb /var/log/homepage/views.log
chmod 640 /var/log/homepage/views.log
install -m755 admin renew.sh geo.sh /opt/homepage/
install -m644 homepage.service /etc/systemd/system/
if ! test -s /etc/nginx/homepage.passwd; then
 (umask 077
 openssl rand -hex 18 > /root/homepage-admin.txt
 printf 'admin:%s\n' "$(openssl passwd -6 -stdin </root/homepage-admin.txt)" > /etc/nginx/homepage.passwd)
fi
systemctl daemon-reload
systemctl enable homepage
systemctl restart homepage
sleep 1
systemctl is-active homepage
test -S /run/homepage/admin.sock
trap rollback ERR
sed -e 's@/etc/letsencrypt/live/yangangwang.com/fullchain.pem@yangangwang.com.cer@g' -e 's@/etc/letsencrypt/live/yangangwang.com/privkey.pem@yangangwang.com.key@g' nginx.conf > "$cfg"
nginx -t
systemctl reload nginx
sleep 2
install -m644 clean.html "$web/index.html"
certbot certonly -n --webroot -w /var/lib/home-acme --cert-name yangangwang.com -d yangangwang.com -d www.yangangwang.com --keep-until-expiring
install -m644 nginx.conf "$cfg"
nginx -t
systemctl reload nginx
trap - ERR
cat >/etc/logrotate.d/homepage <<'EOF'
/var/log/homepage/views.log /var/log/homepage/signals.log {
 daily
 rotate 30
 maxage 29
 nocompress
 missingok
 create 0640 root homeweb
 postrotate
  /bin/kill -USR1 $(cat /run/nginx.pid)
 endscript
}
/var/log/homepage/requests.log {
 daily
 rotate 30
 maxage 29
 compress
 delaycompress
 missingok
 create 0600 root root
 postrotate
  /bin/kill -USR1 $(cat /run/nginx.pid)
 endscript
}
EOF
cat >/etc/cron.d/homepage <<'EOF'
PATH=/usr/sbin:/usr/bin:/sbin:/bin
17 3,15 * * * root /opt/homepage/renew.sh 2>&1 | /usr/bin/logger -t homepage-renew
42 4 6 * * root /opt/homepage/geo.sh 2>&1 | /usr/bin/logger -t homepage-geo
EOF
chmod 644 /etc/cron.d/homepage
/opt/homepage/geo.sh || echo "Geo update failed"
/root/.acme.sh/acme.sh --remove -d yangangwang.com --ecc
