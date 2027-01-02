---
title: A React input started with an undefined value
match: 'changing an uncontrolled input to be controlled'
example: 'A component is changing an uncontrolled input to be controlled. This is likely caused by the value changing from undefined to a defined value, which should not happen.'
links: https://react.dev/reference/react-dom/components/input#controlling-an-input-with-a-state-variable
---

## Cause
The `value` (or `checked` for a checkbox) of an input was `undefined` on the first
render and later changed to a string or boolean. React treats `undefined` as
uncontrolled, and switching modes causes bugs.

## Fix
1. Give `useState` an empty string instead of leaving it empty:
   `const [name, setName] = useState("");`
2. When the value comes from a server or prop that may be missing, provide a fallback:
   `<input value={user.name ?? ""} onChange={...} />`
3. For a checkbox, initialize `checked` with `false`:
   `<input type="checkbox" checked={agreed ?? false} onChange={...} />`
