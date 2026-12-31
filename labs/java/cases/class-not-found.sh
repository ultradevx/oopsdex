entry=java/class-not-found

cause() {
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
}

try() {
  sh start.sh
}

fix_2() {
  echo 'java -cp .:h2.jar Main' > start.sh
}
