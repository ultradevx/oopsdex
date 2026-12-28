# Python can't turn this text into a whole number

Tested on 2026-12-28 with Python 3.15.3.
Written by `labs/run.sh`. Don't edit this file, change the case instead.

## 1. Cause the error
````sh
write app.py <<'E'
text = "12,50"
print(int(text))
E
````

## 2. Run the app
````sh
"$PYTHON" app.py
````

It fails with the real error:
````text
Traceback (most recent call last):
  File "/app/app.py", line 2, in <module>
    print(int(text))
          ~~~^^^^^^
ValueError: invalid literal for int() with base 10: '12,50'
````

## 3. What Oopsdex says
````text
❌ Python can't turn this text into a whole number
   ValueError: invalid literal for int() with base 10: '12,50'
````

## 4. Apply the fix
````sh
write app.py <<'E'
from decimal import Decimal

text = "12,50"
print(Decimal(text.replace(",", ".")))
E
````

## 5. Run it again
The error is gone:
````text
12.50
````
