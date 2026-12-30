# PHP printed something before it sent the headers

Tested on 2026-12-30 with Laravel 13.50.0, PHP 8.3.6.
Written by `labs/run.sh`. Don't edit this file, change the case instead.

## 1. Cause the error
````sh
# Plain PHP, without Laravel. There are empty lines after the ?> in config.php.
printf '<?php\n$home = "/home";\n?>\n\n\n' > public/config.php
write public/login.php <<'E'
<?php
require 'config.php';
header("Location: $home");
exit;
E
````

## 2. Run the app
````sh
serve php -d display_errors=1 -d output_buffering=0 -S "127.0.0.1:$PORT" -t public
page /login.php -i | shows '302 Found' # a redirect
````

It fails with the real error:
````text
HTTP/1.1 200 OK
Host: 127.0.0.1:25602
Date: Wed, 30 Dec 2026 18:35:01 GMT
Connection: close
X-Powered-By: PHP/8.3.6
Content-type: text/html; charset=UTF-8
<br />
<b>Warning</b>:  Cannot modify header information - headers already sent by (output started at /app/public/config.php:4) in <b>/app/public/login.php</b> on line <b>3</b><br />
````

## 3. What Oopsdex says
````text
❌ PHP printed something before it sent the headers
   Cannot modify header information - headers already sent by (output started at /app/public/config.php:4) in <b>/app/public/login.php</b> on line <b>3</b><br />
````

## 4. Step 3 of the fix

> 3. If it's the end of a file with only PHP code, delete the `?>` at the end and
>    the empty lines after it. PHP doesn't need it.

````sh
# Delete the ?> and the empty lines after it.
sed -i '/^?>/,$d' public/config.php
````

Ran with Laravel 13.50.0, PHP 8.3.6.
The error is gone:
````text
HTTP/1.1 302 Found
Host: 127.0.0.1:25602
Date: Wed, 30 Dec 2026 18:35:01 GMT
Connection: close
X-Powered-By: PHP/8.3.6
Location: /home
Content-type: text/html; charset=UTF-8
````
