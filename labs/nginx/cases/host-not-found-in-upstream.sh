entry=nginx/host-not-found-in-upstream

cause() {
  start_app $((PORT + 1))
  write conf.d/default.conf <<E
  server {
    listen 127.0.0.1:$PORT;
    location / {
      # The name of a service in Docker, but this nginx doesn't run in Docker.
      proxy_pass http://app:$((PORT + 1));
    }
  }
E
}

try() {
  nginx
  page / | shows Welcome
}

fix_5() {
  sed -i 's#http://app:#http://127.0.0.1:#' conf.d/default.conf
}
