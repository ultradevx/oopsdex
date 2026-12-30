entry=mysql/access-denied

cause() {
  start_mysql
  db --user=root -e "CREATE USER 'shop'@'localhost' IDENTIFIED BY 'right-password'"
  db --user=root -e "GRANT ALL ON shop.* TO 'shop'@'localhost'"
  echo "DB_PASSWORD=forgotten" > .env
}

try() {
  source .env
  MYSQL_PWD=$DB_PASSWORD db --user=shop shop -e "SELECT 'Welcome' AS page"
}

fix_2() {
  # "using password: YES" means that the password or the user is wrong.
  echo "DB_PASSWORD=right-password" > .env
}
