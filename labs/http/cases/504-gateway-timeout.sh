entry=http/504-gateway-timeout

cause() {
  write app.js <<'E'
  import express from 'express';

  export const app = express();
  const url = `http://127.0.0.1:${process.env.PORT}/slow`;
  app.get('/slow', (req, res) => setTimeout(() => res.send('sunny'), 10_000)); // like the API of somebody else
  app.get('/api/weather', async (req, res) => {
    const answer = await fetch(url);
    res.send(`The weather is ${await answer.text()}`);
  });
E
  write request.js <<'E'
  export const request = { path: '/api/weather' };
E
  # Without this setting, nginx waits 60 seconds. That would only waste time here.
  start_nginx $((PORT + 1)) 'proxy_read_timeout 7s;'
}

try() {
  ask_through_nginx
}

fix_4() {
  sed -i "s/const answer = .*/let answer;\n\
    try {\n\
      answer = await fetch(url, { signal: AbortSignal.timeout(5000) });\n\
    } catch {\n\
      return res.send('We cannot show the weather right now');\n\
    }/" app.js
}

fix_6() {
  sed -i 's/proxy_read_timeout .*/proxy_read_timeout 120s;/' nginx.conf
  nginx -s reload
  sleep 1
}
