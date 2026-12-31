entry=mysql/foreign-key-fails

cause() {
  start_mysql
  db --user=root shop -e "CREATE TABLE users (id INT PRIMARY KEY)"
  db --user=root shop -e "CREATE TABLE orders (id INT AUTO_INCREMENT PRIMARY KEY, user_id INT NOT NULL, \
    CONSTRAINT fk_user FOREIGN KEY (user_id) REFERENCES users (id))"
  db --user=root shop -e "INSERT INTO users VALUES (7), (8); INSERT INTO orders (user_id) VALUES (7), (8)"
}

try() {
  # Error 1451: user 7 has an order.
  db --user=root shop -e "DELETE FROM users WHERE id = 7; SELECT user_id AS 'users with an order' FROM orders"
}

works() {
  # Only the order of user 7 is gone. User 8 still has theirs.
  [ "$(db --user=root shop -N -e "SELECT user_id FROM orders")" = 8 ]
}

fix_3() {
  db --user=root shop -e "DELETE FROM orders WHERE user_id = 7"
}

fix_4() {
  db --user=root shop -e "ALTER TABLE orders DROP FOREIGN KEY fk_user"
  db --user=root shop -e "ALTER TABLE orders ADD CONSTRAINT fk_user \
    FOREIGN KEY (user_id) REFERENCES users (id) ON DELETE CASCADE"
}
