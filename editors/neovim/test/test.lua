-- Tests the plugin in a real Neovim, with the real program oopsdex in the PATH:
--   nvim --headless --clean --cmd "set rtp+=$PWD/editors/neovim" -c "luafile editors/neovim/test/test.lua"
local messages = {}
vim.notify = function(text)
  table.insert(messages, text)
end

local ERROR = "SQLSTATE[HY000] [2002] Connection refused"
local TITLE = "# Laravel can't reach the database server"

local function floating()
  for _, window in ipairs(vim.api.nvim_list_wins()) do
    if vim.api.nvim_win_get_config(window).relative ~= "" then
      return window
    end
  end
end

-- answer waits for the window, and returns its text.
local function answer()
  assert(vim.wait(10000, function() return floating() ~= nil or #messages > 0 end), "there is no answer")
  assert(floating(), "there is only a message: " .. vim.inspect(messages))
  return table.concat(vim.api.nvim_buf_get_lines(vim.api.nvim_win_get_buf(floating()), 0, -1, false), "\n")
end

local function message()
  assert(vim.wait(10000, function() return #messages > 0 end), "there is no message")
  assert(not floating(), "there is a window")
  return messages[1]
end

local function has(text, part)
  assert(text:find(part, 1, true), "want " .. part .. "\nin " .. text)
end

local function buffer(lines)
  vim.cmd("enew!")
  vim.api.nvim_buf_set_lines(0, 0, -1, false, lines)
end

-- health runs :checkhealth. Newer versions of Neovim fill its page a moment later.
local function health(want)
  vim.cmd("checkhealth oopsdex")
  local text
  vim.wait(10000, function()
    text = table.concat(vim.api.nvim_buf_get_lines(0, 0, -1, false), "\n")
    return text:find(want, 1, true) ~= nil
  end)
  has(text, want)
end

local tests = {
  ["the line under the cursor"] = function()
    buffer({ "Welcome", ERROR, "Bye" })
    vim.api.nvim_win_set_cursor(0, { 2, 0 })
    vim.cmd("Oopsdex")
    local text = answer()
    has(text, TITLE)
    has(text, "**Cause**")
    has(text, "**Fix**")
    has(text, "https://oopsdex.ultradevx.dev/errors/php/laravel/sqlstate-2002-connection-refused/")
  end,

  ["the selected lines"] = function()
    buffer({ "Welcome", "npm error code ERESOLVE", ERROR })
    vim.cmd("normal! ggVG")
    vim.api.nvim_feedkeys(":Oopsdex\r", "xt", false)
    local text = answer()
    has(text, TITLE)
    has(text, "https://oopsdex.ultradevx.dev/errors/js/npm/eresolve/")
  end,

  ["the text after the command"] = function()
    buffer({ "Welcome" })
    vim.cmd("Oopsdex " .. ERROR)
    has(answer(), TITLE)
  end,

  ["the window opens, gets the cursor and closes"] = function()
    buffer({ ERROR, "Bye" })
    local before = vim.api.nvim_get_current_win()
    vim.cmd("Oopsdex")
    answer()
    assert(vim.api.nvim_get_current_win() == before, "the cursor should stay in the text")
    vim.cmd("Oopsdex")
    assert(vim.wait(10000, function() return vim.api.nvim_get_current_win() == floating() end), "the cursor should be in the window")
    vim.api.nvim_feedkeys("q", "xt", false)
    assert(not floating(), "q should close the window")
  end,

  ["the quickfix list"] = function()
    vim.fn.setqflist({ { filename = "a.php", lnum = 3, text = "Welcome" }, { filename = "b.php", lnum = 5, text = ERROR } })
    vim.cmd("copen")
    vim.api.nvim_win_set_cursor(0, { 2, 0 })
    vim.cmd("Oopsdex")
    has(answer(), TITLE)
    vim.cmd("cclose")
  end,

  ["the location list"] = function()
    buffer({ "" })
    vim.fn.setloclist(0, { { filename = "a.php", lnum = 3, text = ERROR } })
    vim.cmd("lopen")
    vim.cmd("Oopsdex")
    has(answer(), TITLE)
    vim.cmd("lclose")
  end,

  ["a long line in a terminal"] = function()
    vim.cmd("enew!")
    -- The terminal cuts it in the middle of a word.
    local long = ("x"):rep(vim.o.columns - 12) .. " " .. ERROR
    vim.fn.termopen({ "printf", "%s\\n", "Welcome\n" .. long })
    assert(vim.wait(10000, function()
      return table.concat(vim.api.nvim_buf_get_lines(0, 0, -1, false)):find("refused", 1, true)
    end), "the terminal is empty")
    for _, line in ipairs({ 2, 3 }) do -- both parts of the line
      vim.api.nvim_win_set_cursor(0, { line, 0 })
      vim.cmd("Oopsdex")
      has(answer(), TITLE)
      vim.api.nvim_win_close(floating(), true)
    end
    vim.api.nvim_win_set_cursor(0, { 1, 0 })
    vim.cmd("Oopsdex")
    has(message(), "no known error here")
  end,

  ["an error that nobody knows"] = function()
    buffer({ "Welcome" })
    vim.cmd("Oopsdex")
    assert(message() == "Oopsdex: no known error here.", message())
  end,

  ["an empty line"] = function()
    buffer({ "" })
    vim.cmd("Oopsdex")
    has(message(), "no text on this line")
  end,

  ["text that looks like an option"] = function()
    buffer({ "--help" })
    vim.cmd("Oopsdex")
    has(message(), "no known error here")
  end,

  ["the program is missing"] = function()
    vim.g.oopsdex = { path = "/nowhere/oopsdex" }
    buffer({ ERROR })
    vim.cmd("Oopsdex")
    has(message(), "https://oopsdex.ultradevx.dev/install/")
    health("Can't start the program /nowhere/oopsdex")
  end,

  ["checkhealth"] = function()
    health("oopsdex v")
  end,

  ["the help"] = function()
    vim.cmd("helptags editors/neovim/doc")
    vim.cmd("help :Oopsdex")
    assert(vim.api.nvim_buf_get_name(0):find("oopsdex.txt", 1, true))
    vim.cmd("helpclose")
  end,
}

local failed = 0
for name, test in vim.spairs(tests) do
  messages = {}
  vim.g.oopsdex = nil
  local ok, problem = xpcall(test, debug.traceback)
  print((ok and "ok      " or "FAILED  ") .. name .. (ok and "" or "\n" .. problem) .. "\n")
  failed = failed + (ok and 0 or 1)
  if floating() then
    vim.api.nvim_win_close(floating(), true)
  end
end
vim.cmd(failed == 0 and "qall!" or "cquit 1")
