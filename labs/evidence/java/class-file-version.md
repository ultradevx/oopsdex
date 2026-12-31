# The program needs a newer Java

Tested on 2026-12-30 with Java 25.0.5.1.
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
# The program starts with an older Java than the one that built it.
echo "JAVA_HOME=$(java17 -XshowSettings:properties -version 2>&1 | sed -n 's/.*java.home = //p')" > java.env
echo 'PATH=$JAVA_HOME/bin:$PATH' >> java.env
````

## 2. Run the app
````sh
source java.env
java Main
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

## 4. Step 2 of the fix

> 2. Best: start it with the newer Java. Install it, and let `JAVA_HOME` and `PATH` point to
>    it. An editor and a server like Tomcat often have their own setting for this.

````sh
newer=$(java -XshowSettings:properties -version 2>&1 | sed -n 's/.*java.home = //p')
sed -i "s#^JAVA_HOME=.*#JAVA_HOME=$newer#" java.env
````

Ran with Java 25.0.5.1.
The error is gone:
````text
Welcome
````

## 5. Step 3 of the fix

> 3. If the older Java must stay, build your code for it (here Java 17):
>    - `javac --release 17 Main.java`
>    - Maven, in the properties of `pom.xml`:
>      `<maven.compiler.release>17</maven.compiler.release>`
>    - Gradle: `tasks.withType(JavaCompile) { options.release = 17 }`
>
>    Then delete the old build and build again, like `mvn clean package`.

````sh
javac --release 17 Main.java
````

Ran with Java 25.0.5.1.
The error is gone:
````text
Welcome
````
