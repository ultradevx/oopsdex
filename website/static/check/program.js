// Starts the worker, which runs the Go program beside the page. The pages check/ and share/ and the start
// page use it.

// startProgram returns ask, which gives the worker something to do, and ready, which fails if the worker
// couldn't start. stopped is what to say if the program breaks.
export function startProgram(stopped) {
  // A worker from a normal file would not get the policy of the page, so it could send code to
  // every website. A worker from a blob: address gets it. browser.test.js checks this.
  const start = `import(${JSON.stringify(new URL("worker.js", import.meta.url).href)}).catch((e) => postMessage({ broken: e.message }));`;
  const worker = new Worker(URL.createObjectURL(new Blob([start], { type: "text/javascript" })), { type: "module" });

  const waiting = new Map();
  let last = 0;
  let notReady;
  const stop = () => {
    const error = new Error(stopped);
    notReady(error);
    for (const { reject } of waiting.values()) reject(error);
    waiting.clear();
  };
  const ready = new Promise((resolve, reject) => {
    notReady = reject;
    worker.addEventListener("message", ({ data: { ready, broken, id, read, result, error } }) => {
      if (ready) return resolve();
      if (broken) return stop();
      const job = waiting.get(id);
      if (read) return job?.progress(read);
      waiting.delete(id);
      if (error) job?.reject(new Error(error));
      else job?.resolve(result);
    });
  });
  worker.addEventListener("error", stop);
  ready.catch(() => {}); // ask says it too

  const ask = async (job, rest = {}, progress = () => {}) => {
    await ready;
    const id = ++last;
    const answer = new Promise((resolve, reject) => waiting.set(id, { resolve, reject, progress }));
    worker.postMessage({ id, job, ...rest });
    return answer;
  };
  return { ready, ask };
}
