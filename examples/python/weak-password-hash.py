# Oopsdex example: Python saves passwords with md5 or sha1
#
# Open this file in VS Code with the Oopsdex extension. The hashlib.md5 line below
# is underlined. Move the mouse over it to read why: md5 is so fast that stolen
# hashes can be guessed in minutes.

import hashlib
import sqlite3


def create_user(email, password):
    password_hash = hashlib.md5(password.encode()).hexdigest()
    connection = sqlite3.connect("app.db")
    connection.execute(
        "INSERT INTO users (email, password_hash) VALUES (?, ?)",
        (email, password_hash),
    )
    connection.commit()
    connection.close()
