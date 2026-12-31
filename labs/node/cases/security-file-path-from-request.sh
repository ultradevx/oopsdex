entry=security/js/node/file-path-from-request

unsafe() {
  echo 'SECRET_KEY=only-for-the-server' >.env
  mkdir -p files && echo 'Shoes: 50' >files/prices.txt
  write server.js <<'E'
  import path from 'node:path';
  import express from 'express';

  const app = express();
  app.get('/download', (req, res) => {
    const file = path.resolve('files', req.query.name);
    res.sendFile(file, { dotfiles: 'allow' });
  });
  app.listen(process.env.PORT);
E
}

works() {
  serve node server.js
  page '/download?name=prices.txt' | shows 'Shoes: 50'
}

attack() {
  serve node server.js
  # Leave the folder "files".
  page '/download?name=../.env' | shows only-for-the-server
}

safe_1() {
  sed -i '/const file/d' server.js
  sed -i "s/res.sendFile(.*/res.sendFile(req.query.name, { root: path.join(import.meta.dirname, 'files'), dotfiles: 'allow' });/" server.js
}

safe_2() {
  sed -i "1i import fs from 'node:fs';" server.js
  sed -i "s/const file = .*/const file = path.join('files', path.basename(req.query.name));/" server.js
  sed -i "s/res.sendFile(.*/fs.readFile(file, 'utf8', (error, text) => error ? res.sendStatus(404) : res.send(text));/" server.js
}
