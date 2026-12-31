entry=nginx/arguments

cause() {
  nginx
  write conf.d/default.conf <<E
  server {
    listen 127.0.0.1:$PORT;
    root html
    index index.html;
  }
E
}

try() {
  nginx -t
}

fix_1_4() {
  # The line above the one in the message has no ";" at its end.
  sed -i 's/root html$/root html;/' conf.d/default.conf
  nginx -t
  nginx -s reload
}

works() {
  # nginx needs a moment for the new settings.
  page / --retry 5 --retry-connrefused | shows Welcome
}
