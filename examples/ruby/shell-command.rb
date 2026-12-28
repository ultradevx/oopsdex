# Oopsdex example: A Ruby variable is put into a system command
#
# Open this file in VS Code with the Oopsdex extension. The Open3.capture2e line
# below is underlined. Move the mouse over it to read why: a host like
# "example.com; rm -rf ~" runs a second command.

require "open3"

hosts = ARGV.empty? ? ["localhost"] : ARGV

hosts.each do |host|
  out, status = Open3.capture2e("ping -c 1 #{host}")
  if status.success?
    puts "#{host} is up"
  else
    puts "#{host} is down:"
    puts out
  end
end
