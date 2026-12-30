# Python tried to index a None value

Tested on 2026-12-30 with Python 3.15.3.
Written by `labs/run.sh`. Don't edit this file, change the case instead.

## 1. Cause the error
````sh
write app.py <<'E'
items = [3, 1, 2]
items = items.sort()
print(items[0])
E
````

## 2. Run the app
````sh
"$PYTHON" app.py
````

It fails with the real error:
````text
Traceback (most recent call last):
  File "/app/app.py", line 3, in <module>
    print(items[0])
          ~~~~~^^^
TypeError: 'NoneType' object is not subscriptable
````

## 3. What Oopsdex says
````text
❌ Python tried to index a None value
   TypeError: 'NoneType' object is not subscriptable
````

## 4. Step 3 of the fix

> 3. If you called `items = items.sort()` or `items.append(x)`, note that those
>    methods modify the list in place and return `None`—use `sorted(items)` instead.

````sh
# sort() gives back None. sorted() gives back the new list.
sed -i 's/items\.sort()/sorted(items)/' app.py
````

Ran with Python 3.15.3.
The error is gone:
````text
1
````
