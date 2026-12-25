# PostgreSQL has no free connection left

Tested on 2026-12-25 with PostgreSQL 19.0, Node.js 26.15.0, pg 8.23.1.
Written by `labs/run.sh`. Don't edit this file, change the case instead.

## 1. Cause the error
````sh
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
````

## 2. Run the app
````sh
serve node server.mjs
# 120 people open the page. PostgreSQL allows 100 connections.
for _ in $(seq 120); do page / --fail >/dev/null || { cat server.log; return 1; }; done
psql -c "SELECT application_name, state, count(*) FROM pg_stat_activity
  WHERE client_port IS NOT NULL GROUP BY 1, 2"
````

It fails with the real error:
````text
curl: (22) The requested URL returned error: 500
error: sorry, too many clients already
````

## 3. What Oopsdex says
````text
❌ PostgreSQL has no free connection left
   sorry, too many clients already
````

## 4. Apply the fix
````sh
# Create one pool when the app starts, and not one for each request.
sed -i '/new Pool/d' server.mjs
sed -i 's/^http.createServer/const pool = new Pool({ max: 10 });\n&/' server.mjs
````

## 5. Run it again
The error is gone:
````text
 application_name | state  | count 
------------------+--------+-------
 psql             | active |     1
                  | idle   |     1
(2 rows)
````
