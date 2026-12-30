entry=docker/cannot-connect-to-daemon

cause() {
  # Left over from a program that isn't installed anymore.
  echo "export DOCKER_HOST=unix://$HOME/.old-docker/docker.sock" > profile.sh
}

try() {
  source profile.sh
  docker run --rm alpine echo Welcome
}

fix_2() {
  source profile.sh
  docker context ls # it says that DOCKER_HOST is set
  sed -i '/DOCKER_HOST/d' profile.sh
}
