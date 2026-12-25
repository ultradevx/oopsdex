entry=postgres/transaction-aborted

cause() {
  start_postgres
  psql -c 'CREATE TABLE customers (email text UNIQUE)' -c 'CREATE TABLE orders (email text)' \
    -c "INSERT INTO customers VALUES ('ana@example.com')"
  write order.sql <<'E'
  BEGIN;
  INSERT INTO customers VALUES ('ana@example.com');
  INSERT INTO orders VALUES ('ana@example.com');
  COMMIT;
  SELECT 'Orders: ' || count(*) FROM orders;
E
}

try() {
  psql -f order.sql 2>&1 | shows 'Orders: 1'
}

fix() {
  # Ana may already be a customer. Then go back to this point, and save the order.
  write order.sql <<'E'
  BEGIN;
  SAVEPOINT before_insert;
  INSERT INTO customers VALUES ('ana@example.com');
  \if :ERROR
    ROLLBACK TO before_insert;
    \echo Ana is already a customer. That is fine.
  \endif
  INSERT INTO orders VALUES ('ana@example.com');
  COMMIT;
  SELECT 'Orders: ' || count(*) FROM orders;
E
}
