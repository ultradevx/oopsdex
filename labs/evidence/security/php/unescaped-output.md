# A PHP page prints a visitor's input without escaping it (XSS)

Tested on 2026-12-30 with Laravel 13.50.0, PHP 8.5.4.
Written by `labs/run.sh`. Don't edit this file, change the case instead.

## 1. The unsafe code
````sh
# Plain PHP, without Laravel. The second line has no quotes around the value.
write public/search.php <<'E'
<p>You searched for: <?= $_GET['q'] ?? '' ?></p>
<input name="q" value=<?= $_GET['q'] ?? '' ?>>
E
````

## 2. Attack it
````sh
serve php -S "127.0.0.1:$PORT" -t public
# Search for: <script>steal()</script>
# Or for: x onfocus=steal()
# The second one needs no < and no quote. It gives the <input> one more attribute.
page '/search.php?q=<script>steal()</script>' --globoff | shows '<script>steal()</script>' ||
  page '/search.php?q=x+onfocus=steal()' | shows 'value=x onfocus=steal()'
````

The attack works:
````text
<p>You searched for: <script>steal()</script></p>
<input name="q" value=<script>steal()</script>>
````

## 3. What Oopsdex finds
````text
public/search.php:1
  <p>You searched for: <?= $_GET['q'] ?? '' ?></p>
public/search.php:2
  <input name="q" value=<?= $_GET['q'] ?? '' ?>>
````

## 4. Steps 1 and 2 of the fix

> 1. Escape the value where you print it. The browser then shows the text and never runs
>    it: `<?= htmlspecialchars($_GET["name"] ?? "") ?>`

> 2. Inside an HTML attribute, also put quotes around it:
>    `<input value="<?= htmlspecialchars($_GET["name"] ?? "") ?>">`

````sh
sed -i "s/\$_GET\['q'\] ?? ''/htmlspecialchars(&)/; s/value=\(<?=.*?>\)>/value=\"\1\">/" public/search.php
````

Ran with Laravel 13.50.0, PHP 8.5.4.
The attack fails, the app still works, and Oopsdex no longer reports the code:
````text
<p>You searched for: &lt;script&gt;steal()&lt;/script&gt;</p>
<input name="q" value="&lt;script&gt;steal()&lt;/script&gt;">
<p>You searched for: x onfocus=steal()</p>
<input name="q" value="x onfocus=steal()">
````
