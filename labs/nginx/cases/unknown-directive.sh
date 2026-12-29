entry=nginx/unknown-directive

cause() {
  write conf.d/default.conf <<E
  server {
    listen 127.0.0.1:$PORT;
    location / {
      proxy_pas http://127.0.0.1:3000;
    }
  }
E
}

try() {
  nginx -t
}

fix() {
  sed -i 's/proxy_pas /proxy_pass /' conf.d/default.conf
}
