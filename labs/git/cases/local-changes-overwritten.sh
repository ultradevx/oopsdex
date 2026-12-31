entry=git/local-changes-overwritten

cause() {
  # A page with several lines, so both changes fit together.
  printf 'Welcome\n\n\n\n\n\nOpen on Monday\n' > page.txt
  git commit -am 'Add the opening day'
  # The server is a folder here.
  git clone --bare . server.git
  git remote add origin ./server.git
  git fetch origin
  git branch --set-upstream-to=origin/main
  # Somebody else changes the first line and pushes.
  git clone server.git colleague
  sed -i 's/^Welcome$/Welcome to the shop/' colleague/page.txt
  git -C colleague commit -am 'Change the greeting'
  git -C colleague push
  # We change the last line and don't commit it.
  sed -i 's/Monday/Tuesday/' page.txt
}

try() {
  git pull
  git log --oneline
}

works() {
  # Nobody's change is lost.
  grep 'Welcome to the shop' page.txt
  grep 'Open on Tuesday' page.txt
}

fix_2() {
  git commit -am "Describe the change"
  git pull --rebase
}

fix_3() {
  git stash
  git pull
  git stash pop
}
