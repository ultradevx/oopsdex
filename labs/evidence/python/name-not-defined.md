# Python doesn't know this name

Tested on 2026-12-30 with Python 3.15.3.
Written by `labs/run.sh`. Don't edit this file, change the case instead.

## 1. Cause the error
````sh
write app.py <<'E'
def add(prices):
    total = sum(prices)

add([5, 7])
print(total)
E
````

## 2. Run the app
````sh
"$PYTHON" app.py
````

It fails with the real error:
````text
Traceback (most recent call last):
  File "/app/app.py", line 5, in <module>
    print(total)
          ^^^^^
NameError: name 'total' is not defined
````

## 3. What Oopsdex says
````text
❌ Python doesn't know this name
   NameError: name 'total' is not defined
````

## 4. Step 5 of the fix

> 5. A variable from inside a function doesn't exist outside. Give it back with `return`:
>    ```python
>    def add(prices):
>        total = sum(prices)
>        return total
>
>    total = add([5, 7])
>    ```

````sh
# Give the value back with "return", and keep it.
sed -i 's/^    total = sum(prices)$/&\n    return total/; s/^add(\[5, 7\])$/total = add([5, 7])/' app.py
````

Ran with Python 3.15.3.
The error is gone:
````text
12
````
