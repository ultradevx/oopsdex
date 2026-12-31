entry=git/unrelated-histories

cause() {
  # A new repository on the server with only a README. A folder plays the server.
  git init --initial-branch=main server
  echo '# Shop' > server/README.md
  git -C server add .
  git -C server commit -m 'Add the README'
  git remote add origin ./server
  git fetch origin
}

try() {
  git pull --no-rebase origin main
  git log --oneline
}

works() {
  # Both projects are there.
  grep 'Welcome' page.txt
  grep 'Shop' README.md
}

fix_2() {
  git pull --no-rebase --allow-unrelated-histories origin main
}
