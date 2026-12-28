# Python can't go through this value like a list

Tested on 2026-12-28 with Python 3.15.3.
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

## 4. Apply the fix
````sh
sed -i 's/names\.sort()/sorted(names)/' app.py
````

## 5. Run it again
The error is gone:
````text
Ana
Bo
````
