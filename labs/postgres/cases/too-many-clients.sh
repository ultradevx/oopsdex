entry=postgres/too-many-clients

cause() {
  start_postgres
  npm install pg
  write server.mjs <<'E'
  import http from 'node:http';
  import { Pool } from 'pg';

  http.createServer(async (request, response) => {
    try {
      const pool = new Pool({ max: 10 });
      const { rows } = await pool.query("SELECT 'Welcome' AS page");
      response.end(rows[0].page);
    } catch (error) {
      console.log(String(error));
      response.writeHead(500).end();
    }
  }).listen(process.env.PORT);
E
}

try() {
  serve node server.mjs
  # 120 people open the page. PostgreSQL allows 100 connections.
  for _ in $(seq 120); do page / --fail >/dev/null || { cat server.log; return 1; }; done
  psql -c "SELECT application_name, state, count(*) FROM pg_stat_activity
    WHERE client_port IS NOT NULL GROUP BY 1, 2"
}

fix_3() {
  # Create one pool when the app starts, and not one for each request.
  sed -i '/new Pool/d' server.mjs
  sed -i 's/^http.createServer/const pool = new Pool({ max: 10 });\n&/' server.mjs
}
