# Oopsdex example: An AWS access key is in the code
#
# Open this file in VS Code with the Oopsdex extension. The access_key line
# below is underlined. Move the mouse over it to read why.

provider "aws" {
  region     = "eu-central-1"
  access_key = "AKIA4Q7RJ2XKLM9PZT3N"
  secret_key = var.aws_secret_key
}

resource "aws_s3_bucket" "invoices" {
  bucket = "shop-invoices"
}
