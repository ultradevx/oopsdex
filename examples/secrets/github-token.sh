#!/bin/sh
# Oopsdex example: A GitHub token is in the code
#
# Open this file in VS Code with the Oopsdex extension. The git clone line
# below is underlined. Move the mouse over it to read why.

set -e

rm -rf /srv/app
git clone https://ghp_0123456789abcdefghij0123456789@github.com/me/app.git /srv/app

cd /srv/app
npm ci
npm run build
systemctl restart app
