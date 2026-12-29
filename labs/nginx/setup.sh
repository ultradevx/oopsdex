# The newest nginx with one small website. It has its own folder and port, so another nginx
# that runs on this computer is never touched. It needs no root rights.

# On a server, it is only "nginx". Here, it uses the settings in the folder of the app.
nginx() { command nginx -p "$APP/" -c nginx.conf -e error.log "$@"; }

setup() {
  write html/index.html <<'E'
  <h1>Welcome</h1>
E
  mkdir conf.d temp
  write nginx.conf <<'E'
  pid ../nginx.pid;
  events {}
  http {
    access_log access.log;
    client_body_temp_path temp/body;
    proxy_temp_path       temp/proxy;
    fastcgi_temp_path     temp/fastcgi;
    uwsgi_temp_path       temp/uwsgi;
    scgi_temp_path        temp/scgi;
    include conf.d/*.conf;
  }
E
}

versions() { command nginx -v 2>&1 | sed 's#^nginx version: nginx/#nginx #'; }

# start_app <port> starts an app that isn't nginx. It runs until the case ends.
start_app() {
  setsid python3 -m http.server "$1" --bind 127.0.0.1 --directory html >app.log 2>&1 &
  echo $! >../app.pid
  until curl -s -o /dev/null "http://127.0.0.1:$1/"; do sleep 0.1; done
}
