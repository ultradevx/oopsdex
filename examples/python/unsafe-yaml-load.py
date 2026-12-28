# Oopsdex example: Python loads YAML in a way that can run code
#
# Open this file in VS Code with the Oopsdex extension. The yaml.load line below is
# underlined. Move the mouse over it to read why, or press Ctrl+. (Cmd+. on a Mac)
# and choose "Fix it": Oopsdex changes the loader to yaml.SafeLoader.

import yaml
from flask import Flask, request

app = Flask(__name__)


@app.route("/settings", methods=["POST"])
def save_settings():
    settings = yaml.load(request.data, Loader=yaml.Loader)
    return {"saved": list(settings)}
