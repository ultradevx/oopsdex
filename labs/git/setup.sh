# A small project in Git.
# Settings of this computer would change the results, so each app has its own.
export GIT_CONFIG_GLOBAL=$APP/.git/settings-of-ana GIT_CONFIG_SYSTEM=/dev/null
export GIT_AUTHOR_NAME=Ana GIT_AUTHOR_EMAIL=ana@example.com GIT_COMMITTER_NAME=Ana GIT_COMMITTER_EMAIL=ana@example.com

setup() {
  git init --initial-branch=main .
  echo 'Welcome' > page.txt
  git add .
  git commit -m 'Add the page'
}

versions() {
  git --version | sed 's/^git version \([^ ]*\).*/Git \1/'
}
