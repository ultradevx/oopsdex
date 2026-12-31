# A Python function uses its variable before it has a value

Tested on 2026-12-30 with Python 3.15.3.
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

## 4. Step 1 of the fix

> 1. If the value comes from outside, like with `count += 1`, give it to the function and
>    take the result back. This is the best way:
>    ```python
>    def add_one(count):
>        return count + 1
>
>    count = add_one(count)
>    ```

````sh
write app.py <<'E'
count = 0

def add_one(count):
    return count + 1

count = add_one(count)
print(count)
E
````

Ran with Python 3.15.3.
The error is gone:
````text
1
````

## 5. Step 3 of the fix

> 3. If the function must change the variable outside, say so in its first line:
>    `global count`
>    For a variable of a function around it, it's `nonlocal count`. Use this rarely: it gets
>    hard to see who changes the value.

````sh
sed -i 's/^def add_one():$/&\n    global count/' app.py
````

Ran with Python 3.15.3.
The error is gone:
````text
1
````
