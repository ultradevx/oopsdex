entry=java/class-file-version

cause() {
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
}

try() {
  source java.env
  java Main
}

fix_2() {
  newer=$(java -XshowSettings:properties -version 2>&1 | sed -n 's/.*java.home = //p')
  sed -i "s#^JAVA_HOME=.*#JAVA_HOME=$newer#" java.env
}

fix_3() {
  javac --release 17 Main.java
}
