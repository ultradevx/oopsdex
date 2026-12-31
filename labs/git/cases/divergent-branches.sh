entry=git/divergent-branches

cause() {
  # The server is a folder here.
  git clone --bare . server.git
  git remote add origin ./server.git
  git fetch origin
  git branch --set-upstream-to=origin/main
  # Somebody else pushes a commit.
  git clone server.git colleague
  echo 'Shoes: 50' > colleague/prices.txt
  git -C colleague add .
  git -C colleague commit -m 'Add the prices'
  git -C colleague push
  # We have a commit too.
  echo 'Welcome to the shop' > page.txt
  git commit -am 'Change the page'
}

try() {
  git pull
  git log --oneline
}

works() {
  # Nobody's work is lost.
  grep 'Welcome to the shop' page.txt
  grep 'Shoes: 50' prices.txt
}

fix_1() {
  git pull --rebase
}

fix_2() {
  git pull --no-rebase
}

fix_4() {
  git config --global pull.rebase true
}
