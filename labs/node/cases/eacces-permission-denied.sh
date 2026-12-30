entry=js/npm/eacces-permission-denied

# Its own home folder and its own settings file, so the test doesn't change the npm of this
# computer. HOME alone isn't enough: a computer can set the settings file with a variable.
unset npm_config_userconfig
export HOME=$APP/home NPM_CONFIG_USERCONFIG=$APP/home/.npmrc

cause() {
  write price-tag/package.json <<'E'
  { "name": "price-tag", "version": "1.0.0", "bin": "price-tag.js" }
E
  write price-tag/price-tag.js <<'E'
  #!/usr/bin/env node
  console.log('Shoes: 50');
E
  mkdir home
  touch ~/.bashrc
  # A folder that this user can't write to, like /usr/local/lib.
  mkdir system
  chmod a-w system
  npm config set prefix "$PWD/system"
  echo 'npm install -g ./price-tag && price-tag' >prices.sh
}

try() {
  source ~/.bashrc
  bash prices.sh
}

fix_1() {
  echo 'npm install --save-dev ./price-tag && npx price-tag' >prices.sh
}

fix_2() {
  npm config set prefix ~/.npm-global
  echo 'export PATH="$HOME/.npm-global/bin:$PATH"' >>~/.bashrc
}
