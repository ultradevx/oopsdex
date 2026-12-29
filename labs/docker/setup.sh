# Docker with small images. Every container of these cases is removed when its case ends.
#
# docker/pull-rate-limit has no case: for that, we would have to use up the limit of Docker Hub
# on purpose. Others share our address in CI, and couldn't download anything for hours.

setup() {
  docker pull alpine
}

versions() {
  docker version --format 'Docker {{.Server.Version}}'
  docker run --rm alpine cat /etc/alpine-release | sed 's/^/Alpine Linux /'
}
