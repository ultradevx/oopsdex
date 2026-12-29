entry=js/typescript/implicitly-any

cause() {
  use_typescript
  write shop/app.ts <<'E'
  interface User { name: string }

  function greet(user) {
    return "Hello " + user.name;
  }

  console.log(greet({ name: "Ana" }));
E
}

try() {
  npx tsc
  node shop/app.ts
}

fix() {
  sed -i 's/greet(user)/greet(user: User)/' shop/app.ts
}
