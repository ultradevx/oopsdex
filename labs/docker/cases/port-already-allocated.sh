entry=docker/port-already-allocated

cause() {
  # An older project still runs. The container ends with this command, at the latest after the case.
  setsid docker run --rm --init -p $PORT:80 alpine sleep 600 >old.log 2>&1 &
  echo $! >../old.pid
  for _ in $(seq 150); do # half a minute, if the container can't start
    [ -n "$(docker ps --quiet --filter publish=$PORT)" ] && break
    sleep 0.2
  done
}

try() {
  docker run --rm -p $PORT:80 alpine echo "The new project runs"
}

fix() {
  docker ps --filter publish=$PORT
  docker stop "$(docker ps --quiet --filter publish=$PORT)"
}
