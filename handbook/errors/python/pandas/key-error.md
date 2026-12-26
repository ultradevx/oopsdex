---
title: pandas can't find this column in the table
match: 'raise KeyError\(key\) from err'
example: 'raise KeyError(key) from err'
links:
  - https://pandas.pydata.org/docs/user_guide/indexing.html#basics
  - https://pandas.pydata.org/docs/reference/api/pandas.read_csv.html
---

## Cause
The code reads `df["name"]`, but the table has no column with exactly this name. The last
line of the error shows the name, like `KeyError: 'name'`. Often there is a space in the
real name, or it has other capital letters.

## Fix
1. Look at the real names: `print(df.columns.tolist())`
2. If you see spaces, like `'name '`, remove them after you read the file:
   `df.columns = df.columns.str.strip()`
3. If all names are in one text, like `['name;age']`, the file uses another separator:
   `df = pd.read_csv("users.csv", sep=";")`
4. If the first row of your data is there instead of names, the file has no header. Give
   the names yourself: `pd.read_csv("users.csv", header=None, names=["name", "age"])`
5. If the column was there before, look for `groupby`, `set_index` or `drop` above this
   line. After `groupby` or `set_index`, the name is the index and no longer a column.
   `df.reset_index()` changes it back.
6. If you want a row and not a column, use `df.loc["ana"]`, or `df.iloc[0]` for the first.
