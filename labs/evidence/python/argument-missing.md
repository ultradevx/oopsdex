# Python call is missing an argument

Tested on 2026-12-31 with Python 3.13.18.
Written by `labs/run.sh`. Don't edit this file, change the case instead.

## 1. Cause the error
````sh
write app.py <<'E'
class Cart:
    def add(self, item):
        if item is not None:
            print(item)

cart = Cart()
cart.add()
E
````

## 2. Run the app
````sh
"$PYTHON" app.py
````

It fails with the real error:
````text
Traceback (most recent call last):
  File "/app/app.py", line 7, in <module>
    cart.add()
    ~~~~~~~~^^
TypeError: Cart.add() missing 1 required positional argument: 'item'
````

## 3. What Oopsdex says
````text
❌ Python call is missing an argument
   missing 1 required positional argument: 'item'
````

## 4. Step 1 of the fix

> 1. Pass the missing value: `cart.add("apple")`

````sh
sed -i 's/cart.add()/cart.add("apple")/' app.py
````

Ran with Python 3.13.18.
The error is gone:
````text
apple
````

## 5. Step 3 of the fix

> 3. If the value is optional, give it a default: `def add(self, item=None):`

````sh
sed -i 's/def add(self, item):/def add(self, item=None):/' app.py
````

Ran with Python 3.13.18.
The error is gone:
````text
````
