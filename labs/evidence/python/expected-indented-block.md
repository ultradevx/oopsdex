# Python expects spaces at the start of a line

Tested on 2026-12-28 with Python 3.15.3.
Written by `labs/run.sh`. Don't edit this file, change the case instead.

## 1. Cause the error
````sh
write app.py <<'E'
user = "Ana"
if user:
print("Hello", user)
E
````

## 2. Run the app
````sh
"$PYTHON" app.py
````

It fails with the real error:
````text
  File "/app/app.py", line 3
    print("Hello", user)
    ^^^^^
IndentationError: expected an indented block after 'if' statement on line 2
````

## 3. What Oopsdex says
````text
❌ Python expects spaces at the start of a line
   expected an indented block after 'if' statement on line 2
````

## 4. Apply the fix
````sh
# Four spaces before the line that belongs to the "if".
sed -i 's/^print/    print/' app.py
````

## 5. Run it again
The error is gone:
````text
Hello Ana
````
