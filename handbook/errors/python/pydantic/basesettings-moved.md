---
title: BaseSettings is now in another package
match: '`BaseSettings` has been moved to the `pydantic-settings` package'
example: 'pydantic.errors.PydanticImportError: `BaseSettings` has been moved to the `pydantic-settings` package.'
links: https://docs.pydantic.dev/latest/concepts/pydantic_settings/
---

## Cause
Pydantic 2 moved `BaseSettings` out of `pydantic` into its own package.

## Fix
1. Install it: `pip install pydantic-settings`
2. Change the import: `from pydantic_settings import BaseSettings`
3. If an old library raises it, upgrade that library.
