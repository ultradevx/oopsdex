# Contributing to Oopsdex

Thanks for helping! Oopsdex is built to be easy to contribute to, even if
this is your first open-source pull request or you've never written Go.

> Oopsdex is at an early stage. The guide for adding **error entries** (the
> main way to contribute) will be added here once the entry format is final.
> Ideas and feedback are very welcome in [Discussions](../../discussions).

## Quick setup

1. Install [Go](https://go.dev/dl/) 1.24+ and [Git](https://git-scm.com/).
2. Fork this repo on GitHub (the **Fork** button, top right), then clone
   **your fork**:
   ```sh
   git clone https://github.com/<your-username>/oopsdex.git
   cd oopsdex
   ```
3. Check that everything works:
   ```sh
   go test ./...
   go run . scan
   ```

## Making a change

1. Create a branch: `git checkout -b feat/short-description`
   (use `fix/` for bug fixes, `docs/` for documentation).
2. Make your change and commit it.
3. Push the branch to your fork: `git push -u origin feat/short-description`
4. On GitHub, open a pull request from your branch to `main` in
   `ultradevx/oopsdex`.
5. CI runs the tests automatically. A maintainer reviews and merges your PR.

## Adding a service to the outage check (an easy first contribution)

1. **Find the status page.** Most companies have one, like
   `https://status.example.com`.
2. **Check that it uses the standard format.** Open
   `https://status.example.com/api/v2/status.json` in your browser. If you see
   JSON with `"status":{"indicator":...}`, it works with Oopsdex. If not, say so
   in the issue, because that service needs a new checker (a bigger task).
3. **Add one entry to `services.go`:**
   ```go
   {
       ID: "example", Name: "Example", Page: "https://status.example.com",
       Files:    []string{"example.config.json"},     // files that mean "this project uses Example"
       Keywords: []string{"example-sdk", "EXAMPLE_API_KEY"}, // text found in package.json, requirements.txt, .env.example…
   },
   ```
   - `ID`: lowercase, no spaces, unique.
   - `Page`: starts with `https://`, with no trailing `/`.
   - Add at least one `Files` or `Keywords` entry so `oopsdex scan` can detect
     the service. Pick specific keywords like the SDK's package name, not
     common words that cause false matches.
4. **Test it:**
   ```sh
   go test ./...
   go run .
   ```
   Your service should appear with a real status.
5. **Open a pull request.** Mention the issue it closes, e.g. `Closes #12`.

## Other ways to help

- Fix a bug or pick an issue labeled `good first issue` or `help wanted`.
- Improve detection (new manifest files, fewer false positives).
- Improve docs, the dashboard design or error messages.
- Report a service that shows the wrong status.

For bigger changes, please open an issue first so we can agree on the
approach before you write a lot of code.

## Pull request checklist

- [ ] `go test ./...` passes
- [ ] Code is formatted with `gofmt -w .`
- [ ] One topic per pull request

## Code of conduct

Be kind and patient. Everyone here is volunteering their time. See
[CODE_OF_CONDUCT.md](CODE_OF_CONDUCT.md).
