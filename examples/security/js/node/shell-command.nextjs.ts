// Oopsdex example: A JavaScript variable is put into a system command (Next.js)
//
// Open this file in VS Code with the Oopsdex extension. The exec line
// below is underlined. Move the mouse over it to read why:
// a host like "example.com; rm -rf ~" makes the shell run a second command.

import { exec } from 'node:child_process';
import type { NextApiRequest, NextApiResponse } from 'next';

export default function handler(req: NextApiRequest, res: NextApiResponse) {
  const host = req.query.host;
  exec(`ping -c 1 ${host}`, (error, stdout) => {
    if (error) {
      res.status(502).json({ error: 'ping failed' });
      return;
    }
    res.status(200).json({ output: stdout });
  });
}
