# Oopsdex example: A Ruby variable is put directly into an SQL query
#
# Open this file in VS Code with the Oopsdex extension. The User.where line below
# is underlined. Move the mouse over it to read why: a name like "' OR '1'='1"
# changes the query and returns every user.

class UsersController < ApplicationController
  before_action :authenticate_user!

  def index
    @users = User.order(:name).limit(50)
  end

  def search
    @users = User.where("name = '#{params[:name]}'")
    render :index
  end
end
