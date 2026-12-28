# Python can't call this value like a function

Tested on 2026-12-28 with Python 3.15.3.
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

## 4. Apply the fix
````sh
# The variable replaced the function str, so rename it.
sed -i 's/^str = /text = /' app.py
````

## 5. Run it again
The error is gone:
````text
5
````
