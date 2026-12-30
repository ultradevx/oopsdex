entry=postgres/duplicate-key

cause() {
  start_postgres
  psql -c 'CREATE TABLE orders (id serial PRIMARY KEY, product text)'
  # An import that brings its own IDs. The counter for new IDs doesn't notice it.
  printf '%s\n' 1,Shoes 2,Shirt 3,Hat > orders.csv
  psql -c '\copy orders FROM orders.csv CSV'
}

try() {
  psql -c "INSERT INTO orders (product) VALUES ('Jacket') RETURNING id"
}

fix_3() {
  psql -c "SELECT setval(pg_get_serial_sequence('orders', 'id'), (SELECT max(id) FROM orders))"
}
