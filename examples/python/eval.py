# Oopsdex example: Text is run as Python code
#
# Open this file in VS Code with the Oopsdex extension. The eval line below is
# underlined. Move the mouse over it to read why: a visitor can send any Python
# code as the formula, and the server runs it.

from flask import Flask, request

app = Flask(__name__)


@app.route("/calculate")
def calculate():
    result = eval(request.args["formula"])
    return {"result": result}
