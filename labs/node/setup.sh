# A small shop with the newest Express, React and webpack, and PostgreSQL inside
# Node.js (PGlite).
unset NODE_OPTIONS NODE_PATH # settings of this computer that would change the results

setup() {
  command -v lsof || as_admin apt-get install -y lsof
  npm init -y
  npm pkg set type=module scripts.start='node server.js' scripts.build='webpack --mode=production'
  npm install express react react-dom @electric-sql/pglite
  npm install --save-dev webpack webpack-cli esbuild
  npm install --save-dev z3-solver # for the attack in security-predictable-token
  npm install --save-dev typescript @types/node
  write server.js <<'E'
  import express from 'express';

  const app = express();
  const port = process.env.PORT;
  app.get('/', (req, res) => res.send('Welcome'));
  app.listen(port, (error) => {
    if (error) throw error;
    console.log(`The shop is open on port ${port}`);
  });
E
  write src/index.js <<'E'
  import { createElement } from 'react';
  import { createRoot } from 'react-dom/client';

  createRoot(document.body).render(createElement('h1', null, 'Welcome'));
E
}

versions() {
  echo "Node.js $(node --version | tr -d v)"
  echo "npm $(npm --version)"
  local package
  for package in express react react-dom @electric-sql/pglite webpack z3-solver typescript \
    bcrypt isomorphic-dompurify jsdom jsonwebtoken mathjs mingo; do
    # The packages of the second line are only there if the case installed them.
    if [ ! -f "node_modules/$package/package.json" ]; then continue; fi
    # The TypeScript cases don't use React, even if their entry talks about it.
    if [ -f tsconfig.json ] && [[ $package == react* ]]; then continue; fi
    echo "$package $(node -p 'JSON.parse(fs.readFileSync(`node_modules/${process.argv[1]}/package.json`)).version' "$package")"
  done
}

# use_typescript writes the settings of TypeScript. Only its own cases have them, because
# esbuild reads them too. Node.js runs the .ts files itself, but doesn't check any types.
use_typescript() {
  write tsconfig.json <<'E'
  {
    "compilerOptions": {
      "strict": true,
      "target": "esnext",
      "module": "nodenext",
      "types": ["node"],
      "noEmit": true,
      "allowImportingTsExtensions": true
    },
    "include": ["shop"]
  }
E
}

# visit <path> starts the shop and opens a page. If it doesn't start, it prints the
# error.
visit() {
  serve node server.js
  page "$1"
}
