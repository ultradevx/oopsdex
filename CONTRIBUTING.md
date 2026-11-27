# Contributing to Pulse

Thanks for helping! Pulse is built to be easy to contribute to, even if this
is your first open-source pull request or you've never written Go.

## Quick setup

1. Install [Go](https://go.dev/dl/) 1.24+ and [Git](https://git-scm.com/).
2. Fork this repo on GitHub, then clone your fork:
   ```sh
   git clone https://github.com/<your-username>/pulse.git
   cd pulse
   ```
3. Check that everything works:
   ```sh
   go test ./...
   go run . scan
   ```

## Adding a service (the easiest first contribution)

1. **Find the status page.** Most companies have one, like
   `https://status.example.com`.
2. **Check that it uses the standard format.** Open
   `https://status.example.com/api/v2/status.json` in your browser. If you see
   JSON with `"status":{"indicator":...}`, it works with Pulse. If not, say so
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
   - Add at least one `Files` or `Keywords` entry so `pulse scan` can detect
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
