---
title: A visitor may be able to choose which file Node.js opens
files:
  - '*.js'
  - '*.jsx'
  - '*.ts'
  - '*.tsx'
  - '*.mjs'
  - '*.cjs'
match:
  - '(sendFile|download|readFile|readFileSync|createReadStream|writeFile|writeFileSync|unlink|unlinkSync)\(.*\breq\.(query|body|params)\b'
  - 'path\.(join|resolve)\(.*\breq\.(query|body|params)\b'
except: 'basename\(|root:|(Number|parseInt)\('
from: '^(?:req|request)\.(?:query|body|params)$'
clean:
  - '^(?:parseInt|parseFloat|Number|BigInt|Boolean|Number\.parseInt|Number\.parseFloat)$'
  - '(?:^|\.)basename$'
into:
  - '^(?:res|response)(?:\.\w+\(\))*\.(?:sendFile|download)$'
  - '^(?:(?:fs|fsp|fse|fsPromises|promises|fs\.promises|require\(\)|require\(\)\.promises)\.)?(?:readFile|readFileSync|createReadStream|writeFile|writeFileSync|unlink|unlinkSync)$'
checked:
  - '\.startsWith$'
  - '(?:^|\.)relative$'
unless: '\.(?:sendFile|download)\.root$'
unsafe:
  - 'res.sendFile(path.join(__dirname, "files", req.query.name));'
  - 'const file = path.join("files", req.params.name);'
  - 'fs.readFile(`files/${req.query.name}`, "utf8", done);'
  - 'res.download(`reports/${req.params.name}`);'
  - 'fs.createReadStream(path.resolve("files", req.body.file)).pipe(res);'
  - |
    const file = "./uploads/" + req.query.name;
    res.send(fs.readFileSync(file));
safe:
  - 'res.sendFile(req.query.name, { root: "files" });'
  - 'const file = path.join("files", path.basename(req.query.name));'
  - 'const file = path.join("invoices", `${Number(req.params.id)}.pdf`);'
  - 'res.sendFile(path.join(__dirname, "index.html"));'
  - |
    const name = path.basename(req.query.name);
    res.send(fs.readFileSync("./uploads/" + name));
  - |
    const options = { root: path.join(__dirname, "files") };
    const name = req.params.name;
    res.sendFile(name, options);
  - |
    const name = req.body.name;
    const file = path.resolve(folder, name);
    if (!file.startsWith(folder + path.sep)) return res.sendStatus(403);
    fs.unlinkSync(file);
links:
  - https://expressjs.com/en/api.html#res.sendFile
  - https://nodejs.org/api/path.html#pathbasenamepath-suffix
---

## Risk
With a name like `../.env`, a visitor can leave the folder you meant, and read your
passwords or delete files. `path.join` doesn't stop that. This is called path traversal.

## Fix
1. In Express, set `root`. A name that leaves this folder is then refused:
   `res.sendFile(req.query.name, { root: path.join(__dirname, "files") });`
2. With `fs`, keep only the last part of the name:
   `path.join("files", path.basename(req.query.name))`
3. Or don't use the visitor's name at all: save files under an ID that you create, and
   keep the original name in the database.
