# Oopsdex example: Python doesn't check who it is talking to (httpx)
#
# Open this file in VS Code with the Oopsdex extension. The httpx.get line
# below is underlined. Move the mouse over it to read why:
# anybody between you and the server can pretend to be the server.

import httpx


def load_prices():
    response = httpx.get("https://api.example.com/prices", verify=False, timeout=10)
    response.raise_for_status()
    return response.json()
