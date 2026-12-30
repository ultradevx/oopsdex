entry=nginx/bind

cause() {
  start_app $PORT # another program has the port
  write conf.d/default.conf <<E
  server {
    listen 127.0.0.1:$PORT;
    root html;
  }
E
}

try() {
  nginx
  # The other program shows the same website, so check that nginx answers.
  curl -sS --include "$(sed -n 's/.*listen \(.*\);/\1/p' conf.d/default.conf)" | shows 'Server: nginx'
}

fix_1_4() {
  ss -ltnp | grep ":$PORT "
  sed -i "s/listen .*/listen 127.0.0.1:$((PORT + 1));/" conf.d/default.conf
}
