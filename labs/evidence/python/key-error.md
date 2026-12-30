# Python can't find this key in a dictionary

Tested on 2026-12-30 with Python 3.15.3.
Written by `labs/run.sh`. Don't edit this file, change the case instead.

## 1. Cause the error
````sh
write app.py <<'E'
user = {"id": 5}
print("Hello", user["name"])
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
    print("Hello", user["name"])
                   ~~~~^^^^^^^^
KeyError: 'name'
````

## 3. What Oopsdex says
````text
❌ Python can't find this key in a dictionary
   KeyError: 'name'
````

## 4. Step 2 of the fix

> 2. If the key can be missing, use a default: `user.get("name", "Guest")`

````sh
sed -i 's/user\["name"\]/user.get("name", "Guest")/' app.py
````

Ran with Python 3.15.3.
The error is gone:
````text
Hello Guest
````
