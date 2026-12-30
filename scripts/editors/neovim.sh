#!/usr/bin/env bash
# Opens a file with a problem in Neovim, looks at the fix, and adds oopsdex:ignore.
. "$(dirname "$0")/project.sh"

mkdir "$XDG_CONFIG_HOME/nvim"
settings lua > "$XDG_CONFIG_HOME/nvim/init.lua"
cat > "$HOME/test.lua" <<'END'
local function wait(what, test)
  assert(vim.wait(10000, test, 50), what .. " never happened: " .. vim.inspect(vim.diagnostic.get(0)))
end
wait("the problem", function() return #vim.diagnostic.get(0) == 1 end)
local problem = vim.diagnostic.get(0)[1]
assert(problem.lnum == 1 and problem.col == 0 and problem.code == "security/js/node/sql-injection", vim.inspect(problem))
print(problem.message .. "\n")

vim.api.nvim_win_set_cursor(0, { 2, 3 })
vim.lsp.buf.hover()
wait("the window with the fix", function() return #vim.api.nvim_list_wins() == 2 end)
vim.api.nvim_win_close(vim.api.nvim_list_wins()[2], true)

vim.lsp.buf.code_action({ apply = true, filter = function(a) return a.title:find("oopsdex:ignore") ~= nil end })
wait("the comment", function() return vim.api.nvim_buf_get_lines(0, 1, 2, false)[1]:find("; // oopsdex:ignore$") ~= nil end)
wait("the end of the problem", function() return #vim.diagnostic.get(0) == 0 end)
vim.api.nvim_buf_set_lines(0, 0, 0, false, { 'el.innerHTML = location.hash;' })
wait("the next problem", function() return #vim.diagnostic.get(0) == 1 and vim.diagnostic.get(0)[1].lnum == 0 end)
print("Neovim: ok\n")
vim.cmd("qall!")
END
nvim --version | head -1
timeout 60 nvim --headless app.js -c "lua local ok, problem = pcall(dofile, '$HOME/test.lua') if not ok then print(problem) vim.cmd('cquit 1') end"
