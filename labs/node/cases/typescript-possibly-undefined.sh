entry=js/typescript/possibly-undefined

cause() {
  use_typescript
  write shop/app.ts <<'E'
  const users = [{ id: 1, name: "Ana" }];

  const user = users.find((u) => u.id === 1);
  console.log("Hello", user.name);
E
}

try() {
  npx tsc
  node shop/app.ts
}

fix_1() {
  sed -i '/^console.log/i if (!user) throw new Error("User not found");' shop/app.ts
}

fix_2() {
  sed -i 's/user.name/user?.name ?? "guest"/' shop/app.ts
}
