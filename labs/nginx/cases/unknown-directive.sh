entry=nginx/unknown-directive

cause() {
  start_app $((PORT + 1))
  nginx
  write conf.d/default.conf <<E
  server {
    listen 127.0.0.1:$PORT;
    location / {
      proxy_pas http://127.0.0.1:$((PORT + 1));
    }
  }
E
}

try() {
  nginx -t
}

fix_1_5() {
  sed -i 's/proxy_pas /proxy_pass /' conf.d/default.conf
  nginx -t
  nginx -s reload
}

works() {
  # nginx needs a moment for the new settings.
  page / --retry 5 --retry-connrefused | shows Welcome
}
