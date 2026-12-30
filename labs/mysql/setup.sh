# An empty server of the newest MySQL on this computer. It has its own folder and port, so
# another MySQL server that runs here is never touched.

# The workflow unpacks the newest MySQL here. Otherwise the one in PATH is used.
if [ -x /opt/mysql/bin/mysqld ]; then PATH=/opt/mysql/bin:$PATH; fi

# Settings of this computer could change the results, or lead to another server.
unset "${!MYSQL@}"
export MYSQL_HISTFILE=/dev/null LC_ALL=C
export DB_PORT=$((PORT + 1))

# db [options] runs the MySQL client against the server of this test.
db() { mysql --no-defaults --protocol=tcp --host=127.0.0.1 --port="$DB_PORT" "$@"; }

setup() {
  mysqld --no-defaults --initialize-insecure --datadir="$PWD/data" --log-error="$PWD/init.log" || {
    cat init.log
    return 1
  }
}

versions() {
  mysqld --no-defaults --version | sed 's/.*Ver \([0-9.]*\).*/MySQL \1/'
}

# start_mysql starts the server on port $DB_PORT, with the user "root" without a password
# and an empty database "shop". It runs until the case ends.
start_mysql() {
  local data
  # The server from the test of the last fix may still be stopping.
  for _ in $(seq 100); do [ -e "$APP/../mysql.pid" ] || break; sleep 0.1; done
  # The app is deleted after each fix, maybe before its server has stopped. So the data is not in it.
  data=$(mktemp -d "$APP/../data.XXXXXX")
  mv "$APP/data" "$data"
  mysqld --no-defaults --datadir="$data/data" --bind-address=127.0.0.1 --port="$DB_PORT" \
    --mysqlx=OFF --socket="$APP/../mysql.sock" --pid-file="$APP/../mysql.pid" \
    --log-error="$APP/mysql.log" >/dev/null 2>&1 &
  for _ in $(seq 300); do
    if db --user=root -e 'SELECT 1' >/dev/null 2>&1; then
      db --user=root -e 'CREATE DATABASE IF NOT EXISTS shop'
      return
    fi
    sleep 0.2
  done
  echo "MySQL didn't start:"
  cat mysql.log
  return 1
}
