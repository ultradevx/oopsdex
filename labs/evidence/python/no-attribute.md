# This Python value has another type than you think

Tested on 2026-12-30 with Python 3.15.3.
Written by `labs/run.sh`. Don't edit this file, change the case instead.

## 1. Cause the error
````sh
write app.py <<'E'
lines = ["red green"]
print(lines.split())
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
    print(lines.split())
          ^^^^^^^^^^^
AttributeError: 'list' object has no attribute 'split'
````

## 3. What Oopsdex says
````text
❌ This Python value has another type than you think
   AttributeError: 'list' object has no attribute 'split'
````

## 4. Step 4 of the fix

> 4. For `list`, you may want one item and not the whole list: `lines[0].split()`, or
>    `for line in lines:`

````sh
# One item of the list, not the whole list.
sed -i 's/lines\.split()/lines[0].split()/' app.py
````

Ran with Python 3.15.3.
The error is gone:
````text
['red', 'green']
````
