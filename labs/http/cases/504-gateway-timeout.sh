entry=http/504-gateway-timeout

cause() {
  write routes.js <<'E'
  import fs from 'node:fs';
  import express from 'express';

  export function routes(app) {
    app.get('/api/reports', async (req, res) => {
      if (fs.existsSync('slow')) await new Promise((done) => setTimeout(done, 5000));
      res.send('The report');
    });
  }
E
  touch slow # like a query that reads far too much
  use_nginx "$((PORT + 1))" "proxy_read_timeout 2s;" # 60 seconds would only waste time
  echo '{"path":"/api/reports"}' > request.json
}

try() {
  ask_through_nginx
}

fix() {
  # Make the app fast. A longer limit in nginx would only hide the problem.
  rm slow
}
