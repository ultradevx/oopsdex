---
title: The form has no valid security token
match: 'ActionController::InvalidAuthenticityToken'
example:
  - 'ActionController::InvalidAuthenticityToken (ActionController::InvalidAuthenticityToken):'
  - 'ActionController::InvalidAuthenticityToken (Can''t verify CSRF token authenticity.):'
links:
  - https://guides.rubyonrails.org/security.html#cross-site-request-forgery-csrf
  - https://guides.rubyonrails.org/working_with_javascript_in_rails.html
---

## Cause
Rails puts a secret token into each form. So it knows that the form came from your own
site, and not from a stranger's. This request had no token, or an old one.

## Fix
1. Make forms with `form_with`, not with `<form>` by hand. It adds the token.
2. If you send it with JavaScript, add it yourself. Your layout needs
   `<%= csrf_meta_tags %>` in the `<head>`:
   ```js
   const token = document.querySelector('meta[name="csrf-token"]').content
   fetch('/posts', {
     method: 'POST',
     headers: { 'X-CSRF-Token': token, 'Content-Type': 'application/json' },
     body: JSON.stringify({ title: 'Hello' }),
   })
   ```
3. If it happens once in a while, the page was open for a long time, or the person signed
   out in another tab. Loading the page again helps.
4. If it happens to everybody on the server, look at the proxy. It must pass on the real
   host and `X-Forwarded-Proto`. The page with the form also mustn't be in a cache.
5. For an API that signs people in with a token in a header, and not with cookies, use
   `ActionController::API`. It doesn't need this check.

Don't write `skip_forgery_protection` into a normal controller. Other websites can then do
things in the name of your users.
