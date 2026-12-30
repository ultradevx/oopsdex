# TypeScript doesn't know this option in the object

Tested on 2026-12-30 with Node.js 26.15.1, npm 11.21.3, express 5.3.0, react 19.3.1, react-dom 19.3.1, @electric-sql/pglite 0.6.4, webpack 5.114.5, z3-solver 5.5.0, typescript 7.1.2.
Written by `labs/run.sh`. Don't edit this file, change the case instead.

## 1. Cause the error
````sh
use_typescript
write shop/app.ts <<'E'
interface Options { color?: string }

function paint(options: Options) {
  return `The shoes are ${options.color ?? "white"}`;
}

console.log(paint({ colour: "red" }));
E
````

## 2. Run the app
````sh
npx tsc
node shop/app.ts | shows 'The shoes are red'
````

It fails with the real error:
````text
shop/app.ts(7,21): error TS2561: Object literal may only specify known properties, but 'colour' does not exist in type 'Options'. Did you mean to write 'color'?
````

## 3. What Oopsdex says
````text
❌ TypeScript doesn't know this option in the object
   Object literal may only specify known properties, but 'colour' does not exist in type 'Options'. Did you mean to write 'color'?
````

## 4. Step 1 of the fix

> 1. Check the spelling. TypeScript often says "Did you mean" with the right name.

````sh
sed -i 's/colour/color/' shop/app.ts
````

Ran with Node.js 26.15.1, typescript 7.1.2.
The error is gone:
````text
The shoes are red
````

## 5. Step 5 of the fix

> 5. If it's your own type and the property is right, add it: `colour?: string`

````sh
# Both names are fine from now on, also inside the function.
sed -i -e 's/color?: string/&; colour?: string/' -e 's/options.color/& ?? options.colour/' shop/app.ts
````

Ran with Node.js 26.15.1, typescript 7.1.2.
The error is gone:
````text
The shoes are red
````
