-- For :checkhealth oopsdex
local M = {}

function M.check()
  vim.health.start("oopsdex")
  if vim.fn.has("nvim-0.10") == 0 then
    vim.health.error("This needs Neovim 0.10 or newer")
  end
  local program = require("oopsdex").program()
  local ok, job = pcall(vim.system, { program, "version" }, { text = true })
  local result = ok and job:wait(5000)
  if result and result.code == 0 then
    vim.health.ok(vim.trim(result.stdout) .. " (" .. vim.fn.exepath(program) .. ")")
  else
    vim.health.error("Can't start the program " .. program, {
      "Install it: https://oopsdex.ultradevx.dev/install/",
      'Or say where it is: vim.g.oopsdex = { path = "/path/to/oopsdex" }',
    })
  end
end

return M
