# Flask's debug mode is switched on in the code

Tested on 2026-12-30 with Flask 3.1.3, PyYAML 6.0.5, gunicorn 27.0.1, Python 3.14.6.
Written by `labs/run.sh`. Don't edit this file, change the case instead.

## 1. The unsafe code
````sh
write app.py <<'E'
import os
from flask import Flask

app = Flask(__name__)

@app.get('/')
def home():
    return 'Welcome'

@app.get('/pay')
def pay():
    url = 'https://internal-payments.example.com'  # only for developers
    raise Exception('The payment failed')

if __name__ == '__main__':
    app.run(port=int(os.environ['PORT']), debug=True)
E
echo '.venv/bin/python app.py' > start.sh
````

## 2. Attack it
````sh
serve bash start.sh
# The error page shows our source code to every visitor.
page /pay >page.html
grep -o -m1 'internal-payments.example.com' page.html || { cat page.html; return 1; }
````

The attack works:
````text
internal-payments.example.com
````

## 3. What Oopsdex finds
````text
app.py:16
  app.run(port=int(os.environ['PORT']), debug=True)
````

## 4. Steps 1 and 2 of the fix

> 1. Remove `debug=True`. On your own computer, switch it on in the command instead:
>    `flask --app hello run --debug`

> 2. Online, don't use `app.run()` at all. It starts a server that is only made for
>    development. Use a production server, like Gunicorn or Waitress.

````sh
sed -i 's/, debug=True//' app.py
# Online, use a production server.
echo '.venv/bin/python -m gunicorn --bind "127.0.0.1:$PORT" app:app' > start.sh
````

Ran with Flask 3.1.3, gunicorn 27.0.1, Python 3.14.6.
The attack fails, the app still works, and Oopsdex no longer reports the code:
````text
<!doctype html>
<html lang=en>
<title>500 Internal Server Error</title>
<h1>Internal Server Error</h1>
<p>The server encountered an internal error and was unable to complete your request. Either the server is overloaded or there is an error in the application.</p>
````

## 5. Step 1 of the fix

> 1. Remove `debug=True`. On your own computer, switch it on in the command instead:
>    `flask --app hello run --debug`

````sh
sed -i 's/, debug=True//' app.py
````

Ran with Flask 3.1.3, Python 3.14.6.
The attack fails, the app still works, and Oopsdex no longer reports the code:
````text
<!doctype html>
<html lang=en>
<title>500 Internal Server Error</title>
<h1>Internal Server Error</h1>
<p>The server encountered an internal error and was unable to complete your request. Either the server is overloaded or there is an error in the application.</p>
````
