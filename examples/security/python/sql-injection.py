# Oopsdex example: A Python variable is put directly into an SQL query
#
# Open this file in VS Code with the Oopsdex extension. The cursor.execute line
# below is underlined. Move the mouse over it to read why: a user id like
# "1 OR 1=1" changes the query and returns every user.

import sqlite3

from flask import Flask, request

app = Flask(__name__)


@app.route("/user")
def get_user():
    user_id = request.args["id"]
    connection = sqlite3.connect("app.db")
    cursor = connection.cursor()
    cursor.execute("SELECT * FROM users WHERE id = " + user_id)
    row = cursor.fetchone()
    connection.close()
    return {"user": row}
