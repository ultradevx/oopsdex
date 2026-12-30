# Oopsdex example: A Python variable is put into a system command (FastAPI)
#
# Open this file in VS Code with the Oopsdex extension. The subprocess.run line
# below is underlined. Move the mouse over it to read why:
# a host like "example.com; rm -rf ~" makes the shell run a second command.

import subprocess

from fastapi import FastAPI

app = FastAPI()


@app.get("/ping")
def ping(host: str):
    result = subprocess.run(f"ping -c 1 {host}", shell=True, capture_output=True, text=True)
    return {"output": result.stdout}
