---
title: Go doesn't check who it is talking to
files: '*.go'
match: 'InsecureSkipVerify\s*[:=]\s*true'
except: '\bVerify(Connection|PeerCertificate)\s*:\s*\w'
unsafe:
  - 'TLSClientConfig: &tls.Config{InsecureSkipVerify: true},'
  - 'config.InsecureSkipVerify = true'
safe:
  - 'TLSClientConfig: &tls.Config{RootCAs: pool},'
  - 'InsecureSkipVerify: false,'
  - 'if config.InsecureSkipVerify == true {'
  - 'config := &tls.Config{InsecureSkipVerify: true, VerifyConnection: checkCompanyCertificate}'
fix:
  title: Check the certificate again
  replace: '(InsecureSkipVerify\s*[:=]\s*)true\b'
  with: '${1}false'
  fixed:
    - unsafe: 'TLSClientConfig: &tls.Config{InsecureSkipVerify: true},'
      fixed: 'TLSClientConfig: &tls.Config{InsecureSkipVerify: false},'
    - unsafe: 'config.InsecureSkipVerify = true'
      fixed: 'config.InsecureSkipVerify = false'
links: https://pkg.go.dev/crypto/tls#Config
---

## Risk
The connection is encrypted, but it could be with anyone. Somebody on the
network can pretend to be the other server, and read or change everything,
including passwords.

## Fix
1. Remove the setting. If the certificate is out of date, renew it.
2. If the other server uses your company's own certificate, trust only that one:
   add it with `pool.AppendCertsFromPEM(pem)` and set `RootCAs: pool`.
