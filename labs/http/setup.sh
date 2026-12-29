# A small API with the newest Express, asked with the newest Axios, which names each
# error like a web app does. nginx stands in front of it for 413, 502 and 504.
unset NODE_OPTIONS NODE_PATH # settings of this computer that would change the results

setup() {
  command -v nginx >/dev/null || { as_admin apt-get update && as_admin apt-get install -y nginx; }
  npm init -y
  npm pkg set type=module
  npm install express axios express-rate-limit
  write server.js <<'E'
  import fs from 'node:fs';
  import express from 'express';
  import { routes } from './routes.js';

  const app = express();
  routes(app);
  app.listen(Number(process.env.APP_PORT), '127.0.0.1', (error) => {
    if (error) throw error;
    fs.writeFileSync('app.ready', '');
  });
E
  # client.js sends the request of request.json, like a web page would.
  write client.js <<'E'
  import fs from 'node:fs';
  import axios from 'axios';

  const request = JSON.parse(fs.readFileSync('request.json'));
  const data = request.bytes ? Buffer.alloc(request.bytes, 'a') : request.body;
  try {
    const answer = await axios({
      method: request.method ?? 'GET',
      url: `http://127.0.0.1:${process.env.PORT}${request.path}`,
      headers: request.headers,
      data,
      transformRequest: [(body) => body], // send the body exactly as it is
      maxBodyLength: Infinity,
      proxy: false,
    });
    console.log(answer.status, answer.data);
  } catch (error) {
    console.log(`${error}`);
    process.exitCode = 1;
  }
E
}

versions() {
  echo "Node.js $(node --version | tr -d v)"
  local package
  for package in express axios express-rate-limit; do
    echo "$package $(node -p 'JSON.parse(fs.readFileSync(`node_modules/${process.argv[1]}/package.json`)).version' "$package")"
  done
  nginx -v 2>&1 | sed 's/.*nginx\//nginx /; s/ .*(.*//'
}

# ask starts the app and sends the request of request.json to it.
ask() {
  APP_PORT=$PORT serve node server.js
  node client.js
}

# use_nginx writes the settings of an nginx that passes each request on to port $1 of
# this computer. $2 is for more settings.
use_nginx() {
  write nginx.conf <<E
  daemon off;
  pid nginx.pid;
  error_log error.log;
  events {}
  http {
    access_log off;
    client_body_temp_path temp;
    proxy_temp_path temp;
    fastcgi_temp_path temp;
    uwsgi_temp_path temp;
    scgi_temp_path temp;
    server {
      listen 127.0.0.1:$PORT;
      $2
      location / {
        proxy_pass http://127.0.0.1:$1;
      }
    }
  }
E
}

# ask_through_nginx starts the app and nginx, sends the request and shows the log of nginx.
ask_through_nginx() {
  write start.sh <<'E'
  APP_PORT=$((PORT + 1)) node server.js &
  for _ in $(seq 100); do [ -f app.ready ] && break; sleep 0.1; done
  exec nginx -p "$PWD" -c nginx.conf -e error.log
E
  rm -f error.log app.ready
  serve bash start.sh
  local result=0
  node client.js || result=$?
  cat error.log 2>/dev/null
  return $result
}
