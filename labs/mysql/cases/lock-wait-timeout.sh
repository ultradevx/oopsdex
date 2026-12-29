entry=mysql/lock-wait-timeout

cause() {
  start_mysql
  db --user=root shop -e "CREATE TABLE stock (id INT PRIMARY KEY, amount INT); INSERT INTO stock VALUES (1, 5)"
  db --user=root -e "SET GLOBAL innodb_lock_wait_timeout = 3" # 50 seconds would only waste time
  # Somebody changes the row and forgets to finish the transaction.
  { echo "BEGIN; UPDATE stock SET amount = 4 WHERE id = 1;"; sleep 600; } |
    db --user=root --unbuffered shop >/dev/null 2>&1 &
  echo $! >"$APP/../holder.pid"
  for _ in $(seq 100); do
    [ "$(db --user=root -N -e 'SELECT COUNT(*) FROM information_schema.innodb_trx')" = 0 ] || return 0
    sleep 0.1
  done
  echo "the other transaction didn't start"
  return 1
}

try() {
  db --user=root shop -e "UPDATE stock SET amount = amount - 1 WHERE id = 1"
}

fix() {
  db --user=root -e "SHOW PROCESSLIST"
  # The connection that only sleeps holds the row. Ending it rolls its transaction back.
  id=$(db --user=root -N -e "SELECT id FROM information_schema.processlist WHERE db = 'shop' AND command = 'Sleep'")
  db --user=root -e "KILL $id"
}
