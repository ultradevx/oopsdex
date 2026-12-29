# The program needs a newer Java

Tested on 2026-12-29 with Java 25.0.5.1, Spring Boot 4.2.1.
Written by `labs/run.sh`. Don't edit this file, change the case instead.

## 1. Cause the error
````sh
write Main.java <<'E'
public class Main {
    public static void main(String[] args) {
        System.out.println("Welcome");
    }
}
E
javac Main.java
````

## 2. Run the app
````sh
java17 Main
````

It fails with the real error:
````text
Error: LinkageError occurred while loading main class Main
	java.lang.UnsupportedClassVersionError: Main has been compiled by a more recent version of the Java Runtime (class file version 69.0), this version of the Java Runtime only recognizes class file versions up to 61.0
````

## 3. What Oopsdex says
````text
❌ The program needs a newer Java
   has been compiled by a more recent version of the Java Runtime (class file version 69.0), this version of the Java Runtime only recognizes class file versions u…
````

## 4. Apply the fix
````sh
javac --release 17 Main.java
````

## 5. Run it again
The error is gone:
````text
Welcome
````
