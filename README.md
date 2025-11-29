# PUQcloud WebProxy for Proxmox

`webproxy` is a Go application to proxy traffic between clients and Proxmox services in **PUQcloud**. It works with a load balancer and Nginx to provide web access to applications.

## Requirements
- Go 1.21+ installed  
- Nginx with dynamic module support and `nginx-module-vts` for traffic statistics  

## Compile
```bash
go build -o webproxy
```

## Run
```bash
./webproxy -puqcloud_ip=<PUQCLOUD_IP> -api_key=<API_KEY> [-port=8080] [-debug] [-v]
```
- `-puqcloud_ip` (required) — PUQcloud IP  
- `-api_key` (required) — API key  
- `-port` (optional, default 8080)  
- `-debug` (optional)  
- `-v` — show version  

Example:
```bash
./webproxy -puqcloud_ip=77.87.125.211 -api_key=QWEqwe123 -port=8080 -debug
```

## Install Nginx with VTS module
```bash
sudo apt update
sudo apt install build-essential libpcre3 libpcre3-dev zlib1g-dev libssl-dev wget git -y

wget http://nginx.org/download/nginx-1.25.2.tar.gz
tar -xzvf nginx-1.25.2.tar.gz
cd nginx-1.25.2

git clone https://github.com/vozlt/nginx-module-vts.git ../nginx-module-vts

./configure --with-compat --add-dynamic-module=../nginx-module-vts
make
sudo make install
```