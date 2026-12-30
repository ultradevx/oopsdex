entry=http/429-too-many-requests

cause() {
  write app.js <<'E'
  import express from 'express';
  import { rateLimit } from 'express-rate-limit';

  export const app = express();
  // Three requests in five seconds, to see it quickly.
  app.use(rateLimit({ windowMs: 5_000, limit: 3 }));
  app.get('/api/search', (req, res) => res.send('Results'));
E
  write search.js <<'E'
  import axios from 'axios';

  async function search(text) {
    try {
      const url = `http://127.0.0.1:${process.env.PORT}/api/search?q=${text}`;
      const answer = await axios.get(url, { proxy: false });
      console.log(`${text}: ${answer.data}`);
    } catch (error) {
      console.log(`${error}`);
      process.exitCode = 1;
    }
  }

  let t;
  function typed(text) {
    search(text);
  }

  // Somebody types "shoes" into the search box.
  for (const text of ['s', 'sh', 'sho', 'shoe', 'shoes']) {
    typed(text);
    await new Promise((done) => setTimeout(done, 100));
  }
E
}

try() {
  serve node server.js
  node search.js | shows 'shoes: Results'
}

fix_3() {
  sed -i 's/^  search(text);/  clearTimeout(t); t = setTimeout(() => search(text), 300);/' search.js
}

fix_4() {
  sed -i "s/} catch (error) {/&\n\
      const seconds = error.response?.headers['retry-after'];\n\
      if (seconds) {\n\
        await new Promise((done) => setTimeout(done, seconds * 1000));\n\
        return search(text);\n\
      }/" search.js
}
