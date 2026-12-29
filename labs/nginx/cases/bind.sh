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
  page / | shows Welcome
}

fix() {
  ss -ltnp "sport = :$PORT"
  kill "$(cat ../app.pid)" # nobody needs the other program
  while answers; do sleep 0.1; done
}
