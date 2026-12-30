# PHP printed something before it sent the headers

Tested on 2026-12-30 with Laravel 13.50.0, PHP 8.5.4.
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
Host: 127.0.0.1:25610
Date: Wed, 30 Dec 2026 22:23:21 GMT
Connection: close
X-Powered-By: PHP/8.5.4
Content-type: text/html; charset=UTF-8
<br />
<font size='1'><table class='xdebug-error xe-warning' dir='ltr' border='1' cellspacing='0' cellpadding='1'>
<tr><th align='left' bgcolor='#f57900' colspan="5"><span style='background-color: #cc0000; color: #fce94f; font-size: x-large;'>( ! )</span> Warning: Cannot modify header information - headers already sent by (output sta
<tr><th align='left' bgcolor='#e9b96e' colspan='5'>Call Stack</th></tr>
<tr><th align='center' bgcolor='#eeeeec'>#</th><th align='left' bgcolor='#eeeeec'>Time</th><th align='left' bgcolor='#eeeeec'>Memory</th><th align='left' bgcolor='#eeeeec'>Function</th><th align='left' bgcolor='#eeeeec'>
<tr><td bgcolor='#eeeeec' align='center'>1</td><td bgcolor='#eeeeec' align='center'>0.0000</td><td bgcolor='#eeeeec' align='right'>419112</td><td bgcolor='#eeeeec'>{main}(  )</td><td title='/app/public/login.php' bgcolor
<tr><td bgcolor='#eeeeec' align='center'>2</td><td bgcolor='#eeeeec' align='center'>0.0001</td><td bgcolor='#eeeeec' align='right'>419536</td><td bgcolor='#eeeeec'><a href='http://www.php.net/function.header' target='_ne
</table></font>
````

## 3. What Oopsdex says
````text
❌ PHP printed something before it sent the headers
   Cannot modify header information - headers already sent by (output started at /app/public/config.php:4) in /app/public/login.php on line <i>3</i></th></tr>
````

## 4. Step 3 of the fix

> 3. If it's the end of a file with only PHP code, delete the `?>` at the end and
>    the empty lines after it. PHP doesn't need it.

````sh
# Delete the ?> and the empty lines after it.
sed -i '/^?>/,$d' public/config.php
````

Ran with Laravel 13.50.0, PHP 8.5.4.
The error is gone:
````text
HTTP/1.1 302 Found
Host: 127.0.0.1:25610
Date: Wed, 30 Dec 2026 22:23:21 GMT
Connection: close
X-Powered-By: PHP/8.5.4
Location: /home
Content-type: text/html; charset=UTF-8
````
