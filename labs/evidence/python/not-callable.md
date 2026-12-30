# Python can't call this value like a function

Tested on 2026-12-30 with Python 3.15.3.
Written by `labs/run.sh`. Don't edit this file, change the case instead.

## 1. Cause the error
````sh
write app.py <<'E'
str = "hello"
print(str(5))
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
    print(str(5))
          ~~~^^^
TypeError: 'str' object is not callable
````

## 3. What Oopsdex says
````text
❌ Python can't call this value like a function
   TypeError: 'str' object is not callable
````

## 4. Step 1 of the fix

> 1. Look for a variable with the name of a function, and rename it:
>    ```python
>    str = "hello"   # wrong: now str(5) fails
>    text = "hello"  # right
>    ```
>    In a notebook, the wrong one is still there after that. Delete it with `del str`.

````sh
# The variable replaced the function str, so rename it.
sed -i 's/^str = /text = /' app.py
````

Ran with Python 3.15.3.
The error is gone:
````text
5
````
