# The server got too many requests in a short time (429)

Tested on 2026-12-30 with Node.js 26.15.0, express 5.3.0, axios 1.23.0, express-rate-limit 8.7.6.
Written by `labs/run.sh`. Don't edit this file, change the case instead.

## 1. Cause the error
````sh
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
````

## 2. Run the app
````sh
serve node server.js
node search.js | shows 'shoes: Results'
````

It fails with the real error:
````text
s: Results
sh: Results
AxiosError: Request failed with status code 429
AxiosError: Request failed with status code 429
AxiosError: Request failed with status code 429
````

## 3. What Oopsdex says
````text
❌ The server got too many requests in a short time (429)
   Request failed with status code 429
````

## 4. Step 3 of the fix

> 3. For a search box, wait until the user stops typing:
>    `clearTimeout(t); t = setTimeout(search, 300)`

````sh
sed -i 's/^  search(text);/  clearTimeout(t); t = setTimeout(() => search(text), 300);/' search.js
````

Ran with Node.js 26.15.0, express 5.3.0, axios 1.23.0, express-rate-limit 8.7.6.
The error is gone:
````text
shoes: Results
````

## 5. Step 4 of the fix

> 4. Don't retry at once. Wait first. The `Retry-After` header of the answer can say how
>    many seconds, or give a date.

````sh
sed -i "s/} catch (error) {/&\n\
    const seconds = error.response?.headers['retry-after'];\n\
    if (seconds) {\n\
      await new Promise((done) => setTimeout(done, seconds * 1000));\n\
      return search(text);\n\
    }/" search.js
````

Ran with Node.js 26.15.0, express 5.3.0, axios 1.23.0, express-rate-limit 8.7.6.
The error is gone:
````text
s: Results
sh: Results
sho: Results
shoe: Results
shoes: Results
````
