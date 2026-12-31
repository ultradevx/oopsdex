entry=python/invalid-literal-for-int

cause() {
  write app.py <<'E'
  text = input("Amount: ")
  amount = int(text)
  print("Thank you for", amount)
E
}

try() {
  # Somebody types 12,50. If the app asks again, they type 13.
  printf '%s\n' 12,50 13 | "$PYTHON" app.py
}

works() {
  # The app must not lose the decimals, or it must ask again.
  try | grep -E 'Thank you for (12\.50|13)$'
}

fix_3() {
  sed -i 's/int(text)/Decimal(text.replace(",", "."))/; 1i from decimal import Decimal\n' app.py
}

fix_4() {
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
}
