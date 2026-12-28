# Oopsdex example: Flask's debug mode is switched on in the code
#
# Open this file in VS Code with the Oopsdex extension. The app.run line at the
# bottom is underlined. Move the mouse over it to read why, or press Ctrl+.
# (Cmd+. on a Mac) and choose "Fix it": Oopsdex changes debug=True to debug=False.

from flask import Flask, render_template

app = Flask(__name__)


@app.route("/")
def home():
    return render_template("home.html")


@app.route("/health")
def health():
    return {"status": "ok"}


if __name__ == "__main__":
    app.run(host="0.0.0.0", port=5000, debug=True)
