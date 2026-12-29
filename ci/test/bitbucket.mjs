// Stands in for the proxy that Bitbucket has in each pipeline, and keeps the reports in a file.
// It accepts only what Bitbucket's documentation allows.
// https://support.atlassian.com/bitbucket-cloud/docs/code-insights/
// Usage: node ci/test/bitbucket.mjs <file> [refuse]
import fs from "node:fs";
import http from "node:http";

const [file, refuse] = process.argv.slice(2);
const address = "http://api.bitbucket.org/2.0/repositories/ana/shop/commit/0a1b2c/reports/oopsdex";
let report = null;

http.createServer((req, res) => {
  let body = "";
  req.on("data", (part) => { body += part; });
  req.on("end", () => {
    const answer = (status, value) => {
      fs.writeFileSync(file, JSON.stringify(report, null, 2));
      res.writeHead(status, { "Content-Type": "application/json" }).end(JSON.stringify(value));
    };
    if (refuse) return answer(403, { error: { message: "Not allowed" } });
    switch (`${req.method} ${req.url}`) {
      case `DELETE ${address}`:
        report = null;
        return answer(204, {});
      case `PUT ${address}`:
        report = { ...JSON.parse(body), annotations: [] };
        return answer(200, { uuid: "{1}" });
      case `POST ${address}/annotations`: {
        const list = JSON.parse(body);
        const right = list.length > 0 && list.length <= 100 && list.every((a) => a.line >= 1 && a.summary.length <= 450 && a.details.length <= 2000);
        if (!report || !right) return answer(400, { error: { message: "This list isn't right" } });
        report.annotations.push(...list);
        return answer(200, list);
      }
    }
    answer(404, { error: { message: `Unknown: ${req.method} ${req.url}` } });
  });
}).listen(29418, "127.0.0.1");
