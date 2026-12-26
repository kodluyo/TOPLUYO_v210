#!/bin/bash

echo "[.] Database Installing"
sudo mariadb -e "CREATE DATABASE IF NOT EXISTS db CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci;"
sudo mariadb db < /web/install/db.sql

cd /complie/source/cdn
sudo bash /complie/build

cd /complie/source/static
sudo bash /complie/build


ENV_FILE="/web/.env"
mkdir -p "$(dirname "$ENV_FILE")"
if [[ ! -f "$ENV_FILE" ]]; then
  SALT=$(head -c 256 /dev/urandom | LC_ALL=C tr -dc 'A-Za-z0-9' | head -c 16)
  SIGNAL_SECRET=$(head -c 256 /dev/urandom | LC_ALL=C tr -dc 'A-Za-z0-9' | head -c 32)
  printf 'USER_PASS_SALT=%s\nDIRECT_SIGNAL_SECRET=%s\n' "$SALT" "$SIGNAL_SECRET" > "$ENV_FILE"
  chmod 600 "$ENV_FILE"
  echo "$ENV_FILE oluşturuldu."
else
  if ! grep -q '^DIRECT_SIGNAL_SECRET=' "$ENV_FILE"; then
    SIGNAL_SECRET=$(head -c 256 /dev/urandom | LC_ALL=C tr -dc 'A-Za-z0-9' | head -c 32)
    printf 'DIRECT_SIGNAL_SECRET=%s\n' "$SIGNAL_SECRET" >> "$ENV_FILE"
    chmod 600 "$ENV_FILE"
    echo "$ENV_FILE içine DIRECT_SIGNAL_SECRET eklendi."
  else
    echo "$ENV_FILE zaten mevcut. İşlem sonlandırıldı."
  fi
fi