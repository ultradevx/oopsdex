entry=postgres/column-does-not-exist

cause() {
  start_postgres
  psql -c 'CREATE TABLE users ("userId" int, name text)' -c "INSERT INTO users VALUES (1, 'Ana')"
  echo "SELECT userId, name FROM users WHERE name = 'Ana';" > page.sql
}

try() {
  psql -v ON_ERROR_STOP=1 -f page.sql
}

fix() {
  psql -c '\d users'
  sed -i 's/userId/"userId"/' page.sql
}
