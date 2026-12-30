entry=mysql/lock-wait-timeout

cause() {
  start_mysql
  db --user=root shop -e "CREATE TABLE stock (id INT PRIMARY KEY, amount INT); INSERT INTO stock VALUES (1, 5)"
  db --user=root -e "SET GLOBAL innodb_lock_wait_timeout = 3" # 50 seconds would only waste time
  # Somebody changes the row and forgets to finish the transaction.
  # The client reads what they write into this file.
  echo "BEGIN; UPDATE stock SET amount = 4 WHERE id = 1;" > other.sql
  (echo "$BASHPID" >"$APP/../holder.pid"; exec tail -n +1 -f other.sql) |
    db --user=root --unbuffered shop >/dev/null 2>&1 &
  for _ in $(seq 100); do
    [ "$(db --user=root -N -e 'SELECT COUNT(*) FROM information_schema.innodb_trx')" = 0 ] || return 0
    sleep 0.1
  done
  echo "the other transaction didn't start"
  return 1
}

try() {
  db --user=root shop -e "UPDATE stock SET amount = amount - 1 WHERE id = 1; SELECT amount FROM stock"
}

fix_1_2() {
  # The connection that only sleeps is the forgotten transaction. It has to end it.
  db --user=root -e "SHOW PROCESSLIST" | grep Sleep
  echo "COMMIT;" >> other.sql
}

fix_1_3() {
  db --user=root -e "SHOW PROCESSLIST" | tee list.txt
  id=$(awk '/Sleep/ { print $1 }' list.txt)
  db --user=root -e "KILL $id;"
}
