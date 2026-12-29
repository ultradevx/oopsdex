-- Explains an error with the program oopsdex, and shows the cause and the fix in a window next to
-- the cursor. See ../../README.md.
local M = {}

-- program returns the name or the path of oopsdex. People can set it: vim.g.oopsdex = { path = "…" }
function M.program()
  return (vim.g.oopsdex or {}).path or "oopsdex"
end

local function say(text, level)
  vim.notify("Oopsdex: " .. text, level or vim.log.levels.INFO)
end

-- terminal_lines returns the lines first to last of a terminal. A terminal cuts a long line at its
-- right side, and continues below. So this puts such parts together again, also the ones before and
-- after the given lines.
local function terminal_lines(first, last)
  local info = vim.fn.getwininfo(vim.api.nvim_get_current_win())[1]
  local width = info.width - info.textoff
  local all = vim.api.nvim_buf_get_lines(0, 0, -1, false)
  local function goes_on(line)
    return all[line] ~= nil and all[line + 1] ~= nil and vim.fn.strdisplaywidth(all[line]) >= width
  end
  while goes_on(first - 1) do
    first = first - 1
  end
  while goes_on(last) do
    last = last + 1
  end
  local lines, open = {}, false
  for number = first, last do
    if open then
      lines[#lines] = lines[#lines] .. all[number]
    else
      table.insert(lines, all[number])
    end
    open = goes_on(number)
  end
  return lines
end

-- error_text returns what the command is about.
local function error_text(command)
  if command.args ~= "" then
    return command.args
  end
  local first, last = command.line1, command.line2
  if vim.bo.buftype == "terminal" then
    return table.concat(terminal_lines(first, last), "\n")
  end
  if vim.bo.buftype == "quickfix" then
    -- The window shows the file in front of the message, and the list has only the message.
    local list = vim.fn.getwininfo(vim.api.nvim_get_current_win())[1].loclist == 1 and vim.fn.getloclist(0) or vim.fn.getqflist()
    local lines = {}
    for number = first, last do
      table.insert(lines, list[number] and list[number].text or "")
    end
    return table.concat(lines, "\n")
  end
  return table.concat(vim.api.nvim_buf_get_lines(0, first - 1, last, false), "\n")
end

-- page returns the text of the window, as Markdown.
local function page(findings)
  local parts = {}
  for _, finding in ipairs(findings) do
    table.insert(parts, table.concat({
      "# " .. finding.title,
      "**Cause**\n\n" .. finding.cause,
      "**Fix**\n\n" .. finding.fix,
      "https://oopsdex.ultradevx.dev/errors/" .. finding.id .. "/",
    }, "\n\n"))
  end
  return vim.split(table.concat(parts, "\n\n---\n\n"), "\n")
end

local function show(result)
  -- 0 = it knows the error, 1 = it doesn't, and everything else is a problem of the program.
  if result.code == 1 then
    return say("no known error here.")
  end
  local ok, findings = pcall(vim.json.decode, result.stdout or "")
  if result.code ~= 0 or not ok or type(findings) ~= "table" or #findings == 0 then
    local reason = vim.trim(result.stderr or "")
    return say(reason ~= "" and reason or "the program didn't answer.", vim.log.levels.ERROR)
  end
  vim.lsp.util.open_floating_preview(page(findings), "markdown", {
    border = "rounded",
    max_width = math.min(90, vim.o.columns - 4),
    focus_id = "oopsdex", -- the command once more, and the cursor goes into the window
  })
end

-- explain is the command :Oopsdex.
function M.explain(command)
  local text = error_text(command)
  if vim.trim(text) == "" then
    return say("there is no text on this line.")
  end
  -- The program reads the text from its input. So it can never be an option or the name of a file.
  local ok = pcall(vim.system, { M.program(), "explain", "--json" }, { stdin = text .. "\n", text = true }, vim.schedule_wrap(show))
  if not ok then
    say("can't start the program " .. M.program() .. ". Install it: https://oopsdex.ultradevx.dev/install/", vim.log.levels.ERROR)
  end
end

return M
