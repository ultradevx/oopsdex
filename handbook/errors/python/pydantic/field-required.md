---
title: Pydantic didn't get a value that the model needs
match: 'Field required \[type=missing, '
example: 'Field required [type=missing, input_value={}, input_type=dict]'
links:
  - https://docs.pydantic.dev/latest/errors/validation_errors/#missing
  - https://docs.pydantic.dev/latest/concepts/pydantic_settings/
---

## Cause
The model has a field without a default, and the data doesn't have it. The line above
names the field, and `input_value` shows the data that came in. For a `Settings` class,
the environment variable isn't set or the `.env` file wasn't found.

## Fix
1. Compare the name of the field with the names in `input_value`. Upper and lower case
   counts: `Name` isn't `name`.
2. If the field may be missing, give it a default:
   `name: str | None = None`
   Only `str | None` isn't enough. The value may then be `None`, but it must be there.
3. If the data uses another name, like `userName`, tell the model:
   `user_name: str = Field(alias="userName")`
4. For settings, set the variable, or name the `.env` file in the class:
   ```python
   class Settings(BaseSettings):
       model_config = SettingsConfigDict(env_file=".env")
       api_key: str
   ```
   Pydantic looks for `.env` in the folder where you start the program.

Don't give a password or a key a made-up default. The program then starts without the real
one, and you notice it much later.
