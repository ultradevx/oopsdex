entry=java/spring/port-already-in-use

cause() {
  build_shop
  # The Spring Boot app from before still runs, in another terminal.
  cp target/shop-0.0.1-SNAPSHOT.jar earlier.jar
  java -jar earlier.jar >earlier.log 2>&1 &
  echo $! >"$APP/../earlier.pid"
  for _ in $(seq 150); do if answers; then return; fi; sleep 0.2; done
  cat earlier.log
  return 1
}

try() {
  starts
}

fix_2_3() {
  lsof -nP -iTCP:$PORT -sTCP:LISTEN
  pid=$(lsof -nP -iTCP:$PORT -sTCP:LISTEN -t)
  ps -p $pid -o pid,args | grep earlier.jar
  kill $pid
  # It needs a moment to stop.
  while ps -p $pid >/dev/null; do sleep 0.1; done
}

fix_4() {
  sed -i "s/^server.port=.*/server.port=$((PORT + 1))/" src/main/resources/application.properties
  build_shop
}
