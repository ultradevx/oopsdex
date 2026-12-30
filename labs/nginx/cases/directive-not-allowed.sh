entry=nginx/directive-not-allowed

cause() {
  nginx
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

fix_1() {
  # The old file has the right order. Put the server into its http { }.
  sed -i -e '/include/ { r nginx.conf' -e 'd; }' nginx.conf.old
  mv nginx.conf.old nginx.conf
  cat nginx.conf
  nginx -s reload
}

fix_2_5() {
  # A file that starts with "server" belongs into conf.d.
  mv nginx.conf conf.d/default.conf
  mv nginx.conf.old nginx.conf
  nginx -t
  nginx -s reload
}

works() {
  # nginx needs a moment for the new settings.
  page / --retry 5 --retry-connrefused | shows Welcome
}
