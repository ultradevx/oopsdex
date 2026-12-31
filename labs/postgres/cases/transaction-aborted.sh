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

fix_1() {
  # The first error comes from the customer: Ana already is one.
  sed -i "s/^INSERT INTO customers .*)/& ON CONFLICT DO NOTHING/" order.sql
}

fix_2() {
  # Go on with a new transaction.
  write order.sql <<'E'
  BEGIN;
  INSERT INTO customers VALUES ('ana@example.com');
  \if :ERROR
    ROLLBACK;
    BEGIN;
  \endif
  INSERT INTO orders VALUES ('ana@example.com');
  COMMIT;
  SELECT 'Orders: ' || count(*) FROM orders;
E
}

fix_3() {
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
