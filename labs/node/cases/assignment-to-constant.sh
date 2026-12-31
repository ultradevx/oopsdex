entry=js/assignment-to-constant

cause() {
  write count.js <<'E'
  const count = 0;
  count += 1;
  console.log(`count: ${count}`);
E
}

try() {
  node count.js
}

works() {
  node count.js | shows '1'
}

fix_1() {
  sed -i 's/^const count/let count/' count.js
}

fix_2() {
  write count.js <<'E'
  const count = 0;
  const nextCount = count + 1;
  console.log(`count: ${count}, next: ${nextCount}`);
E
}
