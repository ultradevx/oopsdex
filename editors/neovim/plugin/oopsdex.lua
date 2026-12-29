if vim.g.loaded_oopsdex then
  return
end
vim.g.loaded_oopsdex = true

vim.api.nvim_create_user_command("Oopsdex", function(command)
  require("oopsdex").explain(command)
end, {
  range = true,
  nargs = "*",
  desc = "Explain the error on this line, in the selected lines, or after the command",
})
