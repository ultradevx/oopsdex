# Python can't go through this value like a list

Tested on 2026-12-30 with Python 3.15.3.
Written by `labs/run.sh`. Don't edit this file, change the case instead.

## 1. Cause the error
````sh
write app.py <<'E'
names = ["Bo", "Ana"]
for name in names.sort():
    print(name)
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
    for name in names.sort():
                ~~~~~~~~~~^^
TypeError: 'NoneType' object is not iterable
````

## 3. What Oopsdex says
````text
❌ Python can't go through this value like a list
   TypeError: 'NoneType' object is not iterable
````

## 4. Step 2 of the fix

> 2. `sort()`, `append()` and `reverse()` change the list and give back `None`:
>    ```python
>    for name in names.sort():   # wrong
>    for name in sorted(names):  # right
>    ```

````sh
sed -i 's/names\.sort()/sorted(names)/' app.py
````

Ran with Python 3.15.3.
The error is gone:
````text
Ana
Bo
````
