# Java doesn't know a name in your code

Tested on 2026-12-30 with Java 25.0.5.1.
Written by `labs/run.sh`. Don't edit this file, change the case instead.

## 1. Cause the error
````sh
write src/main/java/shop/Cart.java <<'E'
package shop;

class Cart {
    List<String> products = List.of("Tea", "Cup");
}
E
````

## 2. Run the app
````sh
build_shop
````

It fails with the real error:
````text
[ERROR] COMPILATION ERROR : 
[ERROR] /app/src/main/java/shop/Cart.java:[4,5] cannot find symbol
  symbol:   class List
  location: class shop.Cart
[ERROR] /app/src/main/java/shop/Cart.java:[4,29] cannot find symbol
  symbol:   variable List
  location: class shop.Cart
[ERROR] Failed to execute goal org.apache.maven.plugins:maven-compiler-plugin:3.16.0:compile (default-compile) on project shop: Compilation failure: Compilation failure: 
[ERROR] /app/src/main/java/shop/Cart.java:[4,5] cannot find symbol
[ERROR]   symbol:   class List
[ERROR]   location: class shop.Cart
[ERROR] /app/src/main/java/shop/Cart.java:[4,29] cannot find symbol
[ERROR]   symbol:   variable List
[ERROR]   location: class shop.Cart
[ERROR] -> [Help 1]
[ERROR] 
[ERROR] To see the full stack trace of the errors, re-run Maven with the -e switch.
[ERROR] Re-run Maven using the -X switch to enable full debug logging.
[ERROR] 
[ERROR] For more information about the errors and possible solutions, please read the following articles:
[ERROR] [Help 1] http://cwiki.apache.org/confluence/display/MAVEN/MojoFailureException
````

## 3. What Oopsdex says
````text
❌ Java doesn't know a name in your code
   .java:[4,5] cannot find symbol
````

## 4. Step 2 of the fix

> 2. If it says `class List` or `class Scanner`, the import is missing. Write it at the top
>    of the file: `import java.util.List;`
>    Your editor can do it: Alt+Enter in IntelliJ, and Ctrl+. in VS Code.

````sh
sed -i 's/^package shop;/package shop;\n\nimport java.util.List;/' src/main/java/shop/Cart.java
````

Ran with Java 25.0.5.1.
The error is gone:
````text
````
