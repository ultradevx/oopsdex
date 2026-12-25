entry=postgres/relation-does-not-exist

cause() {
  start_postgres
  psql -c 'CREATE DATABASE shop'
  echo 'CREATE TABLE orders (id int, product text);' > migration.sql
  # This creates the table in the database "postgres", and the app uses "shop".
  psql -f migration.sql
}

try() {
  psql shop -c 'SELECT count(*) FROM orders'
}

fix() {
  psql shop -c '\conninfo' -c '\dt *.*'
  psql shop -f migration.sql
}
