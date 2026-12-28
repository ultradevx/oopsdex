# A Python function uses its variable before it has a value

Tested on 2026-12-28 with Python 3.15.3.
Written by `labs/run.sh`. Don't edit this file, change the case instead.

## 1. Cause the error
````sh
write app.py <<'E'
count = 0

def add_one():
    count += 1

add_one()
print(count)
E
````

## 2. Run the app
````sh
"$PYTHON" app.py
````

It fails with the real error:
````text
Traceback (most recent call last):
  File "/app/app.py", line 6, in <module>
    add_one()
    ~~~~~~~^^
  File "/app/app.py", line 4, in add_one
    count += 1
    ^^^^^
UnboundLocalError: cannot access local variable 'count' where it is not associated with a value
````

## 3. What Oopsdex says
````text
❌ A Python function uses its variable before it has a value
   UnboundLocalError: cannot access local variable 'count' where it is not associated with a value
````

## 4. Apply the fix
````sh
write app.py <<'E'
def add_one(count):
    return count + 1

count = add_one(0)
print(count)
E
````

## 5. Run it again
The error is gone:
````text
1
````
