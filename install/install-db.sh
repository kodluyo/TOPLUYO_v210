#!/bin/bash

echo "[.] Database Installing"
sudo mariadb -e "CREATE DATABASE IF NOT EXISTS db CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci;"
sudo mariadb db < /web/install/db.sql

cd /complie/source/cdn
sudo bash /complie/build

cd /complie/source/static
sudo bash /complie/build


ENV_FILE="/web/.env"
if [[ -f "$ENV_FILE" ]]; then
  echo "$ENV_FILE zaten mevcut. İşlem sonlandırıldı."
  exit 0
fi
mkdir -p "$(dirname "$ENV_FILE")"
SALT=$(head -c 256 /dev/urandom | LC_ALL=C tr -dc 'A-Za-z0-9' | head -c 16)
printf 'USER_PASS_SALT=%s\n' "$SALT" > "$ENV_FILE"
chmod 600 "$ENV_FILE"
echo "$ENV_FILE oluşturuldu."