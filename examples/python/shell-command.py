# Oopsdex example: A Python variable is put into a system command
#
# Open this file in VS Code with the Oopsdex extension. The subprocess.run line
# below is underlined. Move the mouse over it to read why: a host like
# "example.com; rm -rf /" runs a second command on the server.

import subprocess

from flask import Flask, request

app = Flask(__name__)


@app.route("/ping")
def ping():
    host = request.args.get("host", "localhost")
    result = subprocess.run("ping -c 1 " + host, shell=True, capture_output=True, text=True)
    return {"output": result.stdout}
