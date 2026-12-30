# PostgreSQL rejected the username or password

Tested on 2026-12-30 with PostgreSQL 19.0.
Written by `labs/run.sh`. Don't edit this file, change the case instead.

## 1. Cause the error
````sh
start_postgres
echo "DATABASE_URL=postgres://postgres:forgotten@127.0.0.1:$PGPORT/postgres" > .env
````

## 2. Run the app
````sh
source .env
psql "$DATABASE_URL" -c "SELECT 'Welcome' AS page"
````

It fails with the real error:
````text
psql: error: connection to server at "127.0.0.1", port 21007 failed: FATAL:  password authentication failed for user "postgres"
````

## 3. What Oopsdex says
````text
❌ PostgreSQL rejected the username or password
   password authentication failed for user "postgres"
````

## 4. Step 1 of the fix

> 1. Check the user, password, host and port in your settings, often `DATABASE_URL` in
>    `.env`. If two PostgreSQL servers run on this computer, the port decides which one.

````sh
# Somebody still knows the password.
sed -i 's/forgotten/right-password/' .env
````

Ran with PostgreSQL 19.0.
The error is gone:
````text
  page   
---------
 Welcome
(1 row)
````

## 5. Step 6 of the fix

> 6. If not, open `pg_hba.conf` on the server. In the line for your connection, change
>    `scram-sha-256` to `trust` and reload the server. Run `\password postgres` in `psql`.
>    Then change the line back and reload again.

````sh
unset PGPASSWORD # nobody knows the old password
# Let this computer in without a password, but only for a moment.
sed -i '/127.0.0.1/s/scram-sha-256/trust/' data/pg_hba.conf
pg_ctl reload
# Without setsid, psql would wait for somebody to type the password.
printf '%s\n' new-password new-password | setsid --wait psql -c '\password postgres'
sed -i '/127.0.0.1/s/trust/scram-sha-256/' data/pg_hba.conf
pg_ctl reload
sed -i 's/forgotten/new-password/' .env
# A wrong password must not work anymore.
if PGPASSWORD=wrong psql -c 'SELECT 1'; then return 1; fi
````

Ran with PostgreSQL 19.0.
The error is gone:
````text
  page   
---------
 Welcome
(1 row)
````
