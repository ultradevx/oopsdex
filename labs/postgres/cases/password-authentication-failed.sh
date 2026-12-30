entry=postgres/password-authentication-failed

cause() {
  start_postgres
  echo "DATABASE_URL=postgres://postgres:forgotten@127.0.0.1:$PGPORT/postgres" > .env
}

try() {
  source .env
  psql "$DATABASE_URL" -c "SELECT 'Welcome' AS page"
}

fix_1() {
  # Somebody still knows the password.
  sed -i 's/forgotten/right-password/' .env
}

fix_6() {
  unset PGPASSWORD # nobody knows the old password
  # Let this computer in without a password, but only for a moment.
  sed -i '/127.0.0.1/s/scram-sha-256/trust/' data/pg_hba.conf
  pg_ctl reload
  # Without setsid, psql would wait for somebody to type the password.
  printf '%s\n' new-password new-password | setsid --wait psql -c '\password postgres'
  sed -i '/127.0.0.1/s/trust/scram-sha-256/' data/pg_hba.conf
  pg_ctl reload
  sed -i 's/forgotten/new-password/' .env
  # A wrong password must not work anymore.
  if PGPASSWORD=wrong psql -c 'SELECT 1'; then return 1; fi
}
