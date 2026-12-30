entry=php/could-not-find-driver

cause() {
  # An Ubuntu server without PHP's driver for SQLite. The file has the commands that its owner ran.
  echo 'apt-get remove -y "php[0-9.]*-sqlite3"' > server.sh
}

try() {
  echo 'php -r '\''new PDO("sqlite::memory:"); echo "Connected\n";'\' > app.sh
  in_copy sh -ec "$(cat server.sh app.sh)" >all.log 2>&1 || { tail -5 all.log; return 1; }
  tail -3 all.log | shows Connected
}

fix_2() {
  echo 'apt-get update; apt-get install -y php-sqlite3' >> server.sh
}

# in_copy <command...> runs it in a copy of this whole computer. The changes are only in memory
# and gone at the end, so nothing is removed or installed for real.
in_copy() {
  mkdir -p copy
  as_admin unshare --mount bash -euc '
    mount -t tmpfs tmpfs copy
    mkdir copy/changes copy/work copy/all
    mount -t overlay overlay -o "lowerdir=/,upperdir=$PWD/copy/changes,workdir=$PWD/copy/work" copy/all
    mount --rbind /dev copy/all/dev
    mount -t proc proc copy/all/proc
    cp --remove-destination -L /etc/resolv.conf copy/all/etc/
    DEBIAN_FRONTEND=noninteractive chroot copy/all "$@"' - "$@"
}
