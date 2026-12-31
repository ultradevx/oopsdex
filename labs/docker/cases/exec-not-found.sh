entry=docker/exec-not-found

cause() {
  write Dockerfile <<'E'
  FROM alpine
  CMD ["echo Welcome"]
E
}

try() {
  docker run --rm "$(docker build --quiet .)"
}

fix_2() {
  # Docker looks for one program with the name "echo Welcome".
  sed -i 's/"echo Welcome"/"echo", "Welcome"/' Dockerfile
}
