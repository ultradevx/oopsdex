# Check a download

Every release after v0.23.0 has a proof from GitHub: which workflow built a file, from which
commit. Nobody can change that together with the file, not even somebody who could change the
files and `checksums.txt` of a release.

You need [GitHub's program `gh`](https://cli.github.com), and have to be logged in there
(`gh auth login`). Then ask it about the file you downloaded:

```sh
gh attestation verify oopsdex_linux_amd64 --repo ultradevx/oopsdex \
  --signer-workflow ultradevx/oopsdex/.github/workflows/release.yml
```

- **`Verification succeeded!`** The file comes from the release workflow of this project, and
  nobody changed it since.
- **An error.** Don't start the file. Delete it, download it again from the
  [releases page](https://github.com/ultradevx/oopsdex/releases/latest), and
  [tell us](../SECURITY.md) if it still fails.

It works for every file of a release, also for the desktop app (like `Oopsdex-setup.exe`), `oopsdex.mcpb`, `oopsdex.vsix`,
`oopsdex-browser.zip` and `oopsdex.json`.

## Without an account

Every release after v0.24.0 also has a signature from [Sigstore](https://www.sigstore.dev) for each
file. It says the same: the release workflow of this project made the file. You need
[cosign](https://docs.sigstore.dev/cosign/system_config/installation/), and next to the file its
signature. That is the file with `.sigstore.json` at the end, from the same
[release](https://github.com/ultradevx/oopsdex/releases/latest).

```sh
cosign verify-blob oopsdex_linux_amd64 --bundle oopsdex_linux_amd64.sigstore.json \
  --certificate-identity-regexp '^https://github\.com/ultradevx/oopsdex/\.github/workflows/release\.yml@refs/(heads/main|tags/v[0-9.]+)$' \
  --certificate-oidc-issuer https://token.actions.githubusercontent.com
```

It says `Verified OK`, or gives an error. With an error, don't start the file.

There is no secret key that somebody could steal. GitHub proves to Sigstore which workflow signs a
file, and Sigstore writes that into the signature and into a public list.

## Only the checksum

`checksums.txt` of the release shows whether the download is complete. It is in the same place
as the files, so it can't show whether somebody changed both. `oopsdex update --install`, and the
command that `oopsdex update` shows, check it for you before they change the program.

```sh
sha256sum --check --ignore-missing checksums.txt      # Linux
shasum -a 256 --check --ignore-missing checksums.txt  # macOS
```

In PowerShell, compare the text yourself: `Get-FileHash oopsdex_windows_amd64.exe`

## Build the same file yourself

You don't have to trust GitHub either. The files of a release are the same on every computer,
byte by byte. On Linux or macOS, with [Go](https://go.dev/dl/), [Node.js](https://nodejs.org) 24 or
newer, `jq` and `unzip`, this builds a version again and compares every file with the published one:

```sh
git clone https://github.com/ultradevx/oopsdex
cd oopsdex
scripts/rebuild.sh v0.24.0
```

It says for each file whether it is the same, except for the `.deb` and `.rpm` packages and
the desktop app. After each release,
[a workflow](https://github.com/ultradevx/oopsdex/actions/workflows/rebuild.yml) does this on a
computer with Linux and one with macOS, and fails if a file differs.

If you only want the programs, Go and Bash are enough: run `scripts/build-release.sh v0.24.0` in the
code of that version (`git switch --detach v0.24.0`), and compare `dist/checksums.txt` with the one
of the release. The scripts use the version of Go that is in `go.mod`, because another one makes
other files.
