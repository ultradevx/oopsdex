# Python can't turn this text into a whole number

Tested on 2026-12-30 with Python 3.15.3.
Written by `labs/run.sh`. Don't edit this file, change the case instead.

## 1. Cause the error
````sh
write app.py <<'E'
text = input("Amount: ")
amount = int(text)
print("Thank you for", amount)
E
````

## 2. Run the app
````sh
# Somebody types 12,50. If the app asks again, they type 13.
printf '%s\n' 12,50 13 | "$PYTHON" app.py
````

It fails with the real error:
````text
Amount: Traceback (most recent call last):
  File "/app/app.py", line 2, in <module>
    amount = int(text)
ValueError: invalid literal for int() with base 10: '12,50'
````

## 3. What Oopsdex says
````text
❌ Python can't turn this text into a whole number
   ValueError: invalid literal for int() with base 10: '12,50'
````

## 4. Step 3 of the fix

> 3. Python needs a point for decimals. If the comma in `12,50` means decimals:
>    `Decimal(text.replace(",", "."))`
>    If the comma in `1,000` only separates thousands: `int(text.replace(",", ""))`

````sh
sed -i 's/int(text)/Decimal(text.replace(",", "."))/; 1i from decimal import Decimal\n' app.py
````

Ran with Python 3.15.3.
The error is gone:
````text
Amount: Thank you for 12.50
````

## 5. Step 4 of the fix

> 4. If people type the value, wrong text is normal. Catch the error and ask again:
>    ```python
>    try:
>        amount = int(text)
>    except ValueError:
>        print("Please enter a whole number.")
>    ```

````sh
write app.py <<'E'
while True:
    text = input("Amount: ")
    try:
        amount = int(text)
        break
    except ValueError:
        print("Please enter a whole number.")
print("Thank you for", amount)
E
````

Ran with Python 3.15.3.
The error is gone:
````text
Amount: Please enter a whole number.
Amount: Thank you for 13
````
