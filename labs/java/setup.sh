# The newest Spring Boot, exactly as start.spring.io gives a new project, with a real database
# in memory. The cases build it with its own Maven.
export MAVEN_ARGS="--batch-mode --no-transfer-progress --quiet" SPRING_MAIN_BANNER_MODE=off

setup() {
  local java
  java=$(javac -version 2>&1 | sed 's/^javac \([0-9]*\).*/\1/')
  curl -fsS https://start.spring.io/starter.tgz -d type=maven-project -d "javaVersion=$java" \
    -d groupId=shop -d artifactId=shop -d packageName=shop -d name=shop -d dependencies=web,jdbc,h2 | tar -xz
  echo 'server.port=${PORT}' >> src/main/resources/application.properties
  # Build it once. Maven keeps the packages, so the cases are much faster then.
  ./mvnw package -DskipTests
}

versions() {
  javac -version 2>&1 | sed 's/^javac/Java/'
  sed -n '/<parent>/,/<\/parent>/s/.*<version>\(.*\)<\/version>.*/Spring Boot \1/p' pom.xml
}

# java17 starts a second, older Java. GitHub's computers have it. On yours, it's the one of
# Ubuntu's package openjdk-17-jre-headless, or JAVA_HOME_17_X64 says where it is.
java17() { "${JAVA_HOME_17_X64:-/usr/lib/jvm/java-17-openjdk-amd64}/bin/java" "$@"; }

# build_shop makes the program, as you would for a real server.
build_shop() { ./mvnw package -DskipTests; }

# start_shop builds the web server and starts it.
start_shop() {
  build_shop
  serve java -jar target/shop-0.0.1-SNAPSHOT.jar
}

# starts says whether the program starts, prints what it wrote, and stops it.
starts() {
  java -jar target/shop-0.0.1-SNAPSHOT.jar >start.log 2>&1 &
  local pid=$! result=1
  for _ in $(seq 300); do
    if grep -q 'Started ShopApplication in' start.log; then result=0; break; fi
    if ! kill -0 "$pid" 2>/dev/null; then break; fi
    sleep 0.1
  done
  kill "$pid" 2>/dev/null || true
  wait "$pid" 2>/dev/null || true
  cat start.log
  return $result
}

# visit <path> opens a page. If it fails, it prints the error from the log.
visit() {
  start_shop
  local code
  code=$(page "$1" -o page.txt -w '%{http_code}')
  echo "GET $1: HTTP $code"
  if [ "$code" -ge 400 ]; then
    grep -A4 'Exception' server.log
    return 1
  fi
  cat page.txt
}

# with_users adds a table with two users, which the app fills at each start.
with_users() {
  echo "CREATE TABLE users (name VARCHAR(50), email VARCHAR(50));" > src/main/resources/schema.sql
  echo "INSERT INTO users VALUES ('Ana', 'ana@example.com'), ('Boss', 'secret-boss@example.com');" > src/main/resources/data.sql
}
