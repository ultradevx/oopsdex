# A Python function calls itself too many times

Tested on 2026-12-30 with Python 3.15.3.
Written by `labs/run.sh`. Don't edit this file, change the case instead.

## 1. Cause the error
````sh
write app.py <<'E'
def total(n):
    if n == 0:
        return 0
    return n + total(n - 1)

print(total(-1))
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
    print(total(-1))
          ~~~~~^^^^
  File "/app/app.py", line 4, in total
    return n + total(n - 1)
               ~~~~~^^^^^^^
  File "/app/app.py", line 4, in total
    return n + total(n - 1)
               ~~~~~^^^^^^^
  File "/app/app.py", line 4, in total
    return n + total(n - 1)
               ~~~~~^^^^^^^
  [Previous line repeated 996 more times]
RecursionError: maximum recursion depth exceeded
````

## 3. What Oopsdex says
````text
❌ A Python function calls itself too many times
   RecursionError: maximum recursion depth exceeded
````

## 4. Step 2 of the fix

> 2. Give it an end, and check that every call gets closer to it. With `if n == 0`, a
>    negative number never gets there, so `n <= 0` is safer:
>    ```python
>    def total(n):
>        if n <= 0:
>            return 0
>        return n + total(n - 1)
>    ```

````sh
# A negative number never gets to 0, so also stop below it.
sed -i 's/if n == 0:/if n <= 0:/' app.py
````

Ran with Python 3.15.3.
The error is gone:
````text
0
````
