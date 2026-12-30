# Oopsdex example: A Ruby variable is put into a system command (Rails)
#
# Open this file in VS Code with the Oopsdex extension. The system line
# below is underlined. Move the mouse over it to read why:
# a host like "example.com; rm -rf ~" makes the shell run a second command.

class PingsController < ApplicationController
  def show
    host = params[:host]
    ok = system("ping -c 1 #{host}")
    render json: { reachable: ok }
  end
end
