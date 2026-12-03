# Deploy NIBA Student HTML Hosting

## Prerequisites

- Server: Ubuntu 22.04 LTS
- User: non-root dengan sudo access
- Domain: `portfolio.smkniba.sch.id` pointing ke IP server

---

## 1. Persiapan di Server

### 1.1 Buat user untuk aplikasi
```bash
sudo adduser portfolio
sudo usermod -aG www-data portfolio
```

### 1.2 Buat direktori
```bash
sudo mkdir -p /opt/portfolio-app
sudo mkdir -p /var/www/portfolio
sudo chown -R portfolio:www-data /var/www/portfolio
sudo chmod -R 755 /var/www/portfolio
```

### 1.3 Install dependencies
```bash
sudo apt update
sudo apt install -y gcc linux-libc-dev
```

---

## 2. Build Aplikasi di Local (Windows)

### 2.1 Set environment untuk production
Edit `.env` di komputer lokal:
```env
PORT=8080
HOST=0.0.0.0
DB_PATH=/opt/portfolio-app/database.sqlite
PORTFOLIO_DIR=/var/www/portfolio
ADMIN_USERNAME=admin
ADMIN_PASSWORD=ISI_PASSWORD_Kuat_DISINI
```

### 2.2 Build binary untuk Linux
```bash
# Di Windows/MINGW64
GOOS=linux GOARCH=amd64 go build -o portfolio-app main.go
```

### 2.3 Package semua file yang needed
```
portfolio-app/         <- binary hasil build
.env                  <- konfigurasi production
database.sqlite       <- database (kalau ada)
static/uploads/       <- folder uploads (kalau ada data)
```

---

## 3. Upload ke Server

### 3.1 Upload via SCP/SFTP
```bash
# Dari komputer lokal (MINGW64/WSL)
scp -r portfolio-app .env portfolio@<IP_SERVER>:/opt/portfolio-app/
```

### 3.2 Setup permissions
```bash
ssh portfolio@<IP_SERVER>

cd /opt/portfolio-app
chmod +x portfolio-app
chown portfolio:www-data portfolio-app .env
chmod 600 .env
```

---

## 4. Setup systemd Service

### 4.1 Buat service file
```bash
sudo nano /etc/systemd/system/portfolio.service
```

Isi:
```ini
[Unit]
Description=NIBA Student HTML Hosting
After=network.target

[Service]
Type=simple
User=portfolio
WorkingDirectory=/opt/portfolio-app
ExecStart=/opt/portfolio-app/portfolio-app
Restart=always
RestartSec=5

[Install]
WantedBy=multi-user.target
```

### 4.2 Enable dan start
```bash
sudo systemctl daemon-reload
sudo systemctl enable portfolio
sudo systemctl start portfolio
sudo systemctl status portfolio
```

---

## 5. Setup Nginx sebagai Reverse Proxy

### 5.1 Buat Nginx config
```bash
sudo nano /etc/nginx/sites-available/portfolio
```

Isi:
```nginx
server {
    listen 80;
    server_name portfolio.smkniba.sch.id;

    # Serve uploaded files directly
    location / {
        root /var/www/portfolio;
        try_files $uri $uri/ =404;
    }

    # Proxy API dan panel ke Go app
    location /panel {
        proxy_pass http://127.0.0.1:8080;
        proxy_http_version 1.1;
        proxy_set_header Upgrade $http_upgrade;
        proxy_set_header Connection 'upgrade';
        proxy_set_header Host $host;
        proxy_set_header X-Real-IP $remote_addr;
        proxy_cache_bypass $http_upgrade;
    }

    location /api {
        proxy_pass http://127.0.0.1:8080;
        proxy_http_version 1.1;
        proxy_set_header Host $host;
        proxy_set_header X-Real-IP $remote_addr;
    }
}
```

### 5.2 Enable site
```bash
sudo ln -s /etc/nginx/sites-available/portfolio /etc/nginx/sites-enabled/
sudo nginx -t
sudo systemctl reload nginx
```

---

## 6. Setup SSL (Let's Encrypt)

```bash
sudo apt install -y certbot python3-certbot-nginx
sudo certbot --nginx -d portfolio.smkniba.sch.id
```

Ikuti instruksi untuk setup SSL otomatis.

---

## 7. Update Firewall

```bash
sudo ufw allow 80/tcp
sudo ufw allow 443/tcp
sudo ufw status
```

---

## 8. Verifikasi

Akses:
- Panel siswa: `https://portfolio.smkniba.sch.id/panel`
- Admin login: `https://portfolio.smkniba.sch.id/panel/login`
- File upload: `https://portfolio.smkniba.sch.id/{custom-url}`

---

## Troubleshooting

### Cek logs
```bash
# Systemd logs
sudo journalctl -u portfolio -f

# Nginx logs
sudo tail -f /var/log/nginx/error.log
```

### Restart services
```bash
sudo systemctl restart portfolio
sudo systemctl restart nginx
```

### Cek apakah port 8080 listen
```bash
ss -tlnp | grep 8080
```
