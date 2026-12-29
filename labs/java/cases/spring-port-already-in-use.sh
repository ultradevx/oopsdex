entry=java/spring/port-already-in-use

cause() {
  build_shop
  cp target/shop-0.0.1-SNAPSHOT.jar earlier.jar
}

try() {
  # The app from before still runs.
  serve java -jar earlier.jar
  starts
}

fix() {
  sed -i "s/^server.port=.*/server.port=$((PORT + 1))/" src/main/resources/application.properties
  build_shop
}
