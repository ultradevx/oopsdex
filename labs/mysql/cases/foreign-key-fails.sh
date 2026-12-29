entry=mysql/foreign-key-fails

cause() {
  start_mysql
  db --user=root shop -e "CREATE TABLE users (id INT PRIMARY KEY)"
  db --user=root shop -e "CREATE TABLE orders (id INT AUTO_INCREMENT PRIMARY KEY, user_id INT NOT NULL, \
    CONSTRAINT fk_user FOREIGN KEY (user_id) REFERENCES users (id))"
}

try() {
  db --user=root shop -e "INSERT INTO orders (user_id) VALUES (7)"
}

fix() {
  # Error 1452: add the missing row first.
  db --user=root shop -e "INSERT INTO users (id) VALUES (7)"
}
