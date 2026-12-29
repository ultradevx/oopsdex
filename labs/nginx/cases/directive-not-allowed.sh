entry=nginx/directive-not-allowed

cause() {
  cp nginx.conf nginx.conf.old
  write nginx.conf <<E
  server {
    listen 127.0.0.1:$PORT;
    root html;
  }
E
}

try() {
  nginx -t
}

fix() {
  # A file that starts with "server" belongs into conf.d.
  mv nginx.conf conf.d/default.conf
  mv nginx.conf.old nginx.conf
}
