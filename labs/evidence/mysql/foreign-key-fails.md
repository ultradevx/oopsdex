# A foreign key stops the change (MySQL)

Tested on 2026-12-30 with MySQL 26.10.0.
Written by `labs/run.sh`. Don't edit this file, change the case instead.

## 1. Cause the error
````sh
start_mysql
db --user=root shop -e "CREATE TABLE users (id INT PRIMARY KEY)"
db --user=root shop -e "CREATE TABLE orders (id INT AUTO_INCREMENT PRIMARY KEY, user_id INT NOT NULL, \
  CONSTRAINT fk_user FOREIGN KEY (user_id) REFERENCES users (id))"
db --user=root shop -e "INSERT INTO users VALUES (7), (8); INSERT INTO orders (user_id) VALUES (7), (8)"
````

## 2. Run the app
````sh
# Error 1451: user 7 has an order.
db --user=root shop -e "DELETE FROM users WHERE id = 7; SELECT user_id AS 'users with an order' FROM orders"
````

It fails with the real error:
````text
ERROR 1451 (23000) at line 1: Cannot delete or update a parent row: a foreign key constraint fails (`shop`.`orders`, CONSTRAINT `fk_user` FOREIGN KEY (`user_id`) REFERENCES `users` (`id`))
````

## 3. What Oopsdex says
````text
❌ A foreign key stops the change (MySQL)
   a foreign key constraint fails (`shop`.`orders`, CONSTRAINT `fk_user` FOREIGN KEY (`user_id`) REFERENCES `users` (`id`))
````

## 4. Step 3 of the fix

> 3. For 1451, delete the rows that point to it first.

````sh
db --user=root shop -e "DELETE FROM orders WHERE user_id = 7"
````

Ran with MySQL 26.10.0.
The error is gone:
````text
users with an order
8
````

## 5. Step 4 of the fix

> 4. If they should go together, define the key with `ON DELETE CASCADE`

````sh
db --user=root shop -e "ALTER TABLE orders DROP FOREIGN KEY fk_user"
db --user=root shop -e "ALTER TABLE orders ADD CONSTRAINT fk_user \
  FOREIGN KEY (user_id) REFERENCES users (id) ON DELETE CASCADE"
````

Ran with MySQL 26.10.0.
The error is gone:
````text
users with an order
8
````
