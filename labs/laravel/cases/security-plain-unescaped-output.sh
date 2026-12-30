entry=security/php/unescaped-output

unsafe() {
  # Plain PHP, without Laravel. The second line has no quotes around the value.
  write public/search.php <<'E'
  <p>You searched for: <?= $_GET['q'] ?? '' ?></p>
  <input name="q" value=<?= $_GET['q'] ?? '' ?>>
E
}

works() {
  serve php -S "127.0.0.1:$PORT" -t public
  page '/search.php?q=shoes' | shows 'You searched for: shoes'
}

attack() {
  serve php -S "127.0.0.1:$PORT" -t public
  # Search for: <script>steal()</script>
  # Or for: x onfocus=steal()
  # The second one needs no < and no quote. It gives the <input> one more attribute.
  page '/search.php?q=<script>steal()</script>' --globoff | shows '<script>steal()</script>' ||
    page '/search.php?q=x+onfocus=steal()' | shows 'value=x onfocus=steal()'
}

safe_1_2() {
  sed -i "s/\$_GET\['q'\] ?? ''/htmlspecialchars(&)/; s/value=\(<?=.*?>\)>/value=\"\1\">/" public/search.php
}
