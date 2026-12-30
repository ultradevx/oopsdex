# A small API with the newest Express, asked with the newest Axios, which names each
# error like a web app does. nginx stands in front of it for 413, 502 and 504.
unset NODE_OPTIONS NODE_PATH # settings of this computer that would change the results

setup() {
  type -P nginx || { as_admin apt-get update && as_admin apt-get install -y nginx; }
  npm init -y
  npm pkg set type=module
  npm install express axios express-rate-limit
  # Each case writes its own app.js.
  write server.js <<'E'
  import { app } from './app.js';

  app.listen(Number(process.env.PORT), '127.0.0.1', (error) => {
    if (error) throw error;
  });
E
  # client.js sends the request of request.js, like a web page would.
  write client.js <<'E'
  import axios from 'axios';
  import { request } from './request.js';

  const { method, path, headers, body } = request;
  try {
    const answer = await axios({
      method,
      url: `http://127.0.0.1:${process.env.PORT}${path}`,
      headers,
      // fetch sends an object as text too: "[object Object]".
      data: body instanceof FormData ? body : body && String(body),
      transformRequest: [(data) => data], // don't turn it into JSON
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
  # Only a few cases use nginx, but more entries talk about it.
  if [ -f nginx.conf ]; then command nginx -v 2>&1 | sed 's/.*nginx\//nginx /; s/ (.*//'; fi
}

# ask starts the app and sends the request of request.js to it.
ask() {
  serve node server.js
  node client.js
}

# On a server, it is only "nginx". Here, it uses the settings in the folder of the app.
nginx() { command nginx -p "$APP/" -c nginx.conf -e error.log "$@"; }

# start_nginx starts an nginx that passes each request on to port $1 of this computer. $2 is
# for one more setting. It runs until the case ends.
start_nginx() {
  write nginx.conf <<E
  pid ../nginx.pid;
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
      location / {
        proxy_pass http://127.0.0.1:$1;
        ${2:-}
      }
    }
  }
E
  nginx
}

# ask_through_nginx starts the app on the next port, asks nginx, and shows the log of nginx.
ask_through_nginx() {
  : >error.log
  PORT=$((PORT + 1)) serve node server.js
  local result=0
  node client.js || result=$?
  cat error.log
  return $result
}
