entry=nginx/no-such-file

cause() {
  write conf.d/default.conf <<E
  server {
    listen 127.0.0.1:$PORT;
    location / {
      root html;
    }
  }
E
  nginx
}

try() {
  # Somebody reloads a page of a React app. Only the browser knows this address.
  page /about --fail || { cat error.log; return 1; }
}

fix_2() {
  sed -i 's#root html;#& try_files $uri /index.html;#' conf.d/default.conf
  nginx -s reload
  sleep 1
}
