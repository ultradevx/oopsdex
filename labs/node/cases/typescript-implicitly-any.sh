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

fix_1() {
  sed -i 's/greet(user)/greet(user: User)/' shop/app.ts
}

fix_5() {
  write shop/app.ts <<'E'
  function greet(user: unknown) {
    if (user && typeof user === "object" && "name" in user) return "Hello " + user.name;
    return "Hello guest";
  }

  console.log(greet({ name: "Ana" }));
E
}
