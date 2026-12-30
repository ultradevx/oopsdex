# Java can't find a class while the program runs

Tested on 2026-12-30 with Java 25.0.5.1.
Written by `labs/run.sh`. Don't edit this file, change the case instead.

## 1. Cause the error
````sh
write Main.java <<'E'
import java.sql.DriverManager;

public class Main {
    public static void main(String[] args) throws Exception {
        Class.forName("org.h2.Driver");
        System.out.println(DriverManager.getConnection("jdbc:h2:mem:").getMetaData().getDatabaseProductName());
    }
}
E
javac Main.java
cp "$(find ~/.m2 -name 'h2-*.jar' | head -1)" h2.jar
echo 'java Main' > start.sh
````

## 2. Run the app
````sh
sh start.sh
````

It fails with the real error:
````text
Exception in thread "main" java.lang.ClassNotFoundException: org.h2.Driver
	at java.base/jdk.internal.loader.BuiltinClassLoader.loadClass(BuiltinClassLoader.java:580)
	at java.base/java.lang.ClassLoader.loadClass(ClassLoader.java:490)
	at java.base/java.lang.Class.forName0(Native Method)
	at java.base/java.lang.Class.forName(Class.java:467)
	at java.base/java.lang.Class.forName(Class.java:458)
	at Main.main(Main.java:5)
````

## 3. What Oopsdex says
````text
❌ Java can't find a class while the program runs
   ClassNotFoundException: org.h2.Driver
````

## 4. Step 2 of the fix

> 2. Without Maven or Gradle, name the file after `-cp`, and your own folder `.` too:
>    `java -cp .:mysql-connector-j-9.4.0.jar Main`
>    On Windows, write `;` instead of `:`, and put it all in quotes.

````sh
echo 'java -cp .:h2.jar Main' > start.sh
````

Ran with Java 25.0.5.1.
The error is gone:
````text
H2
````
