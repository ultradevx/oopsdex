# Python expects spaces at the start of a line

Tested on 2026-12-30 with Python 3.15.3.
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

## 4. Step 1 of the fix

> 1. Go to the line that the message names, and put four spaces before the code that
>    belongs to it:
>    ```python
>    if user:
>        print("Hello")
>    ```

````sh
# Four spaces before the line that belongs to the "if".
sed -i 's/^print/    print/' app.py
````

Ran with Python 3.15.3.
The error is gone:
````text
Hello Ana
````

## 5. Step 2 of the fix

> 2. If you want to write the code later, put `pass` there:
>    ```python
>    def send_email():
>        pass  # comes later
>    ```

````sh
# What belongs to the "if" comes later.
sed -i 's/^if user:$/&\n    pass  # comes later/' app.py
````

Ran with Python 3.15.3.
The error is gone:
````text
Hello Ana
````
