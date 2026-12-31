entry=mysql/syntax-error

cause() {
  start_mysql
  db --user=root shop -e 'CREATE TABLE list (id INT, `order` INT); INSERT INTO list VALUES (1, 5)'
  write query.sql <<'SQL'
  SELECT order FROM list;
SQL
}

try() {
  db --user=root shop < query.sql
}

fix_3() {
  # "order" is a reserved word, so it needs a backtick before and after it.
  sed -i 's/SELECT order /SELECT `order` /' query.sql
}
