# Oopsdex example: Python loads data from a visitor with pickle
#
# Open this file in VS Code with the Oopsdex extension. The pickle.loads line
# below is underlined. Move the mouse over it to read why: a cookie made by a
# visitor can run any code on the server when pickle loads it.

import base64
import pickle

from flask import Flask, request

app = Flask(__name__)


@app.route("/cart")
def show_cart():
    if "cart" not in request.cookies:
        return {"items": []}
    cart = pickle.loads(base64.b64decode(request.cookies["cart"]))
    return {"items": cart}
