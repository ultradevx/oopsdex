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

It works for every file of a release, also for `oopsdex.mcpb` and `oopsdex.vsix`.

## Without an account

`checksums.txt` of the release shows whether the download is complete. It is in the same place
as the files, so it can't show whether somebody changed both.

```sh
sha256sum --check --ignore-missing checksums.txt      # Linux
shasum -a 256 --check --ignore-missing checksums.txt  # macOS
```

In PowerShell, compare the text yourself: `Get-FileHash oopsdex_windows_amd64.exe`

## Build the same file yourself

You don't have to trust GitHub either. The programs of a release are the same on every
computer, byte by byte. With [Go](https://go.dev/dl/) and Bash, build the version you have:

```sh
git clone --branch v0.24.0 https://github.com/ultradevx/oopsdex
cd oopsdex
scripts/build-release.sh v0.24.0
cat dist/checksums.txt
```

The six checksums must also be in `checksums.txt` of the release. The script uses the version of
Go that is in `go.mod`, because another one makes other files. `oopsdex.mcpb` and
`oopsdex.vsix` keep the time when they were packed, so those two always differ.
