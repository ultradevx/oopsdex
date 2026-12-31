entry=js/npm/ci-needs-lock-file

export GIT_AUTHOR_NAME=Ana GIT_AUTHOR_EMAIL=ana@example.com GIT_COMMITTER_NAME=Ana GIT_COMMITTER_EMAIL=ana@example.com

cause() {
  # The lock file is only missing in Git, so everything works on the computer of the developer.
  echo node_modules >.gitignore
  git init --quiet
  git add . ':!package-lock.json'
  git commit --quiet -m 'Open the shop'
}

try() {
  # Like a CI service: get the project from Git, and install it.
  rm -rf ci
  git clone --quiet . ci
  cd ci
  npm ci
}

fix_1() {
  npm install
  git add package-lock.json
  git commit -m 'Add the lock file'
}
