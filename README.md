# <img src="sites/app.topluyo.com/backend/public/_logo.svg" alt="Topluyo Logosu" height="33" align="absmiddle" /> TOPLUYO_v210
Topluyo 2nd Year, single-server service, version 0

## INSTALL:
Linux Ubuntu 26.04 LTS
```
curl -fsSL https://kodluyo.github.io/complie/download.sh | sh;
sudo /complie/servers/manager/install;
# sudo /complie/servers/manager/start; # -> Start Manager Server

curl -fsSL "https://github.com/kodluyo/TOPLUYO_v210/archive/refs/heads/master.zip" -o /tmp/web.zip
sudo unzip -oq /tmp/web.zip -d /tmp/web_tmp
sudo cp -rf /tmp/web_tmp/*/. /web/
sudo rm -rf /tmp/web.zip /tmp/web_tmp

sudo bash /web/install/install-db.sh
sudo bash /web/install/install-services.sh
```

## ENV (`/web/.env`)
`install/install-db.sh` ilk kurulumda `/web/.env` dosyasını `USER_PASS_SALT` ve `DIRECT_SIGNAL_SECRET` değerleriyle oluşturur. Özel alan adı kurulumlarında WebSocket `Origin` listesi için `ALLOWED_ORIGINS` tanımlanabilir (örnek: `install/.env.example`).

## LEGAL 
This software has not undergone full testing; it is provided solely as open-source code. Responsibility for securing the software and its users rests with the person who installs it on the server. Neither the Topluyo Team nor the Kodluyo Team can be held liable.

---
## THANKS
[@nopen-admin](https://github.com/nopen-admin)

---

<div align="center">
  <img src="sites/app.topluyo.com/backend/public/_logo.svg" alt="Logo" height="40" />
</div>
