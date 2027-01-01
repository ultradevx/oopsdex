---
title: A React Router hook is used outside the router
match: 'use(Navigate|Location|Params)\(\) may be used only in the context of a <Router> component'
example: 'useNavigate() may be used only in the context of a <Router> component.'
links:
  - https://reactrouter.com/api/hooks/useNavigate
  - https://reactrouter.com/start/declarative/installation
---

## Cause
A hook such as `useNavigate` asks the router around it for the address. The component that
calls it isn't inside any router.

## Fix
1. Put a router around the whole app, usually in `main.jsx`:
   `<BrowserRouter><App /></BrowserRouter>`
2. Don't call the hook in the same component that renders `<BrowserRouter>`. Move the call
   into a component that is rendered inside it.
3. In a test, wrap the component in a router that needs no browser:
   `<MemoryRouter><Home /></MemoryRouter>`
4. If a router is already there, check that the app and its libraries use one copy of
   React Router with `npm ls react-router react-router-dom`, and import from one package.
