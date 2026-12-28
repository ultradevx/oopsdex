# Oopsdex example: Python reads a login token without checking its signature
#
# Open this file in VS Code with the Oopsdex extension. The jwt.decode line below
# is underlined. Move the mouse over it to read why: anyone can write a token
# that says they are another user, and this code believes it.

import jwt
from flask import Flask, abort, request

app = Flask(__name__)


@app.route("/me")
def me():
    header = request.headers.get("Authorization", "")
    if not header.startswith("Bearer "):
        abort(401)
    token = header.removeprefix("Bearer ")
    data = jwt.decode(token, options={"verify_signature": False})
    return {"user_id": data["sub"]}
