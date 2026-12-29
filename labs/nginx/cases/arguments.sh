entry=nginx/arguments

cause() {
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

fix() {
  # The line above the one in the message has no ";" at its end.
  sed -i 's/root html$/root html;/' conf.d/default.conf
}
