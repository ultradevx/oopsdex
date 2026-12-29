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
}

try() {
  java17 Main
}

fix() {
  javac --release 17 Main.java
}
