entry=js/typescript/property-does-not-exist

cause() {
  use_typescript
  write shop/app.ts <<'E'
  interface User { name: string }

  const user: User = JSON.parse('{ "name": "Ana", "age": 30 }');
  console.log(user.name, "is", user.age);
E
}

try() {
  npx tsc
  node shop/app.ts
}

fix_2() {
  # The data really has this field, so the type needs it.
  sed -i 's/{ name: string }/{ name: string; age?: number }/' shop/app.ts
}
