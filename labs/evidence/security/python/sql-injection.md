# A Python variable is put directly into an SQL query

Tested on 2026-12-30 with Django 6.1.4, Python 3.13.18.
Written by `labs/run.sh`. Don't edit this file, change the case instead.

## 1. The unsafe code
````sh
add_users
route users users
write shop/views.py <<'E'
from django.db import connection
from django.http import JsonResponse

def users(request):
    name = request.GET['name']
    with connection.cursor() as cursor:
        cursor.execute(f"SELECT username, email FROM auth_user WHERE username = '{name}'")
        return JsonResponse(dict(cursor.fetchall()))
E
````

## 2. Attack it
````sh
start_django
# Search for: x' or '1'='1
page "/users?name=x'+or+'1'='1" | shows secret-boss@example.com
````

The attack works:
````text
{"ana": "ana@example.com", "boss": "secret-boss@example.com"}
````

## 3. What Oopsdex finds
````text
shop/views.py:7
  cursor.execute(f"SELECT username, email FROM auth_user WHERE username = '{name}'")
````

## 4. Step 1 of the fix

> 1. Use the ORM: `User.objects.filter(name=name)`

````sh
sed -i -e '/cursor/d' -e 's/^from django.db import connection/from django.contrib.auth.models import User/' shop/views.py
echo "    return JsonResponse(dict(User.objects.filter(username=name).values_list('username', 'email')))" >>shop/views.py
````

Ran with Django 6.1.4, Python 3.13.18.
The attack fails, the app still works, and Oopsdex no longer reports the code:
````text
{}
````

## 5. Step 2 of the fix

> 2. In raw SQL, write `%s` and pass the values as a list, after a comma:
>    `cursor.execute("... WHERE id = %s", [user_id])`

````sh
sed -i 's/cursor.execute(.*/cursor.execute("SELECT username, email FROM auth_user WHERE username = %s", [name])/' shop/views.py
````

Ran with Django 6.1.4, Python 3.13.18.
The attack fails, the app still works, and Oopsdex no longer reports the code:
````text
{}
````
