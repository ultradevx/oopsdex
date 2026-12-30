# An empty database of the newest PostgreSQL on this computer. Its server has its own
# folder and port, so another PostgreSQL server that runs here is never touched.
# The case too-many-clients also needs Node.js.

# Ubuntu and Debian don't have the programs of the server in PATH.
newest=$(printf '%s\n' /usr/lib/postgresql/*/bin/initdb | sort -V | tail -1)
if [ -f "$newest" ]; then PATH=$(dirname "$newest"):$PATH; fi

# Settings of this computer could change the results, or lead to another server.
unset "${!PG@}"
export PGPASSFILE=$APP/no-file PGSERVICEFILE=$APP/no-file PSQLRC=$APP/no-file LC_ALL=C
# With these, all PostgreSQL programs use the server of this test.
export PGDATA=$APP/data PGHOST=127.0.0.1 PGPORT=$((PORT + 1)) PGUSER=postgres PGDATABASE=postgres
export PGPASSWORD=right-password

setup() {
  echo right-password >password.txt
  initdb --username=postgres --pwfile=password.txt --auth=scram-sha-256 --encoding=UTF8 --no-sync
  rm password.txt
}

versions() {
  postgres --version | sed 's/^postgres (PostgreSQL) \([^ ]*\).*/PostgreSQL \1/'
  if [ -d node_modules/pg ]; then
    echo "Node.js $(node --version | tr -d v)"
    echo "pg $(node -p 'require("pg/package.json").version')"
  fi
}

# start_postgres starts the server on port $PGPORT, with the user "postgres" and the
# password "right-password". It runs until the case ends.
start_postgres() {
  # The server of the fix before this one may still be stopping. It deletes this file at the end.
  for _ in $(seq 100); do if [ -f ../postgres.pid ]; then sleep 0.1; fi; done
  cat >>data/postgresql.conf <<CONF
listen_addresses = '127.0.0.1'
port = $PGPORT
unix_socket_directories = ''
external_pid_file = '$APP/../postgres.pid'
CONF
  if ! pg_ctl start --wait --log=postgres.log; then cat postgres.log; return 1; fi
}
