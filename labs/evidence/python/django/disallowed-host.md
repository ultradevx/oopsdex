# Django doesn't accept this host name

Tested on 2026-12-30 with Django 6.1.4, Python 3.13.18.
Written by `labs/run.sh`. Don't edit this file, change the case instead.

## 1. Cause the error
````sh
route '' home
write shop/views.py <<'E'
from django.http import HttpResponse

def home(request):
    return HttpResponse('Welcome')
E
````

## 2. Run the app
````sh
start_django
# Open the app with its real name. Django's error page is very long, so this prints
# only the error from the log.
page / -H 'Host: www.example.com' --fail-with-body -o page.html || { grep '^django' server.log | tail -1; return 1; }
cat page.html
````

It fails with the real error:
````text
curl: (22) The requested URL returned error: 400
django.core.exceptions.DisallowedHost: Invalid HTTP_HOST header: 'www.example.com'. You may need to add 'www.example.com' to ALLOWED_HOSTS.
````

## 3. What Oopsdex says
````text
❌ Django doesn't accept this host name
   Invalid HTTP_HOST header: 'www.example.com'. You may need to add 'www.example.com' to ALLOWED_HOSTS.
````

## 4. Step 1 of the fix

> 1. If the name in the error is yours, add it in `settings.py`, without `https://`:
>    ```python
>    ALLOWED_HOSTS = ['www.example.com']
>    ```
>    `'.example.com'` allows this domain and all its subdomains. Then restart the app.

````sh
sed -i "s/^ALLOWED_HOSTS = .*/ALLOWED_HOSTS = ['www.example.com']/" mysite/settings.py
````

Ran with Django 6.1.4, Python 3.13.18.
The error is gone:
````text
Welcome
````
