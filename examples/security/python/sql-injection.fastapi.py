# Oopsdex example: A Python variable is put directly into an SQL query
#
# Open this file in VS Code with the Oopsdex extension. The cursor.execute line
# below is underlined. Move the mouse over it to read why: a user name like
# "x' OR 1=1--" changes the query and returns every user.

from fastapi import FastAPI, Request
import sqlite3

app = FastAPI()


@app.get("/user")
def get_user(request: Request):
    name = request.query_params["name"]
    connection = sqlite3.connect("app.db")
    cursor = connection.cursor()
    cursor.execute(f"SELECT * FROM users WHERE name = '{name}'")
    row = cursor.fetchone()
    connection.close()
    return {"user": row}
