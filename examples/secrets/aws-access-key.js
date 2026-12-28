// Oopsdex example: An AWS access key is in the code
//
// Open this file in VS Code with the Oopsdex extension. The accessKeyId line
// below is underlined. Move the mouse over it to read why.

import { S3Client, PutObjectCommand } from "@aws-sdk/client-s3";

const s3 = new S3Client({
  region: "eu-central-1",
  credentials: {
    accessKeyId: "AKIA0123456789ABCDEF",
    secretAccessKey: process.env.AWS_SECRET_ACCESS_KEY,
  },
});

export async function uploadInvoice(name, body) {
  await s3.send(
    new PutObjectCommand({ Bucket: "shop-invoices", Key: name, Body: body }),
  );
}
