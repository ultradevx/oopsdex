# A Ruby variable is put into a system command

Tested on 2026-12-30 with Rails 8.1.4.1, Ruby 4.1.0.
Written by `labs/run.sh`. Don't edit this file, change the case instead.

## 1. The unsafe code
````sh
write app/controllers/lookup_controller.rb <<'E'
require "open3"

class LookupController < ApplicationController
  def index
    output, status = Open3.capture2e("getent hosts #{params[:host]}")
    render plain: output
  end
end
E
sed -i 's/^Rails.application.routes.draw do/&\n  get "lookup", to: "lookup#index"/' config/routes.rb
````

## 2. Attack it
````sh
start_rails
# Look up: localhost; echo hacked-$((40+2))
page '/lookup?host=localhost;echo+hacked-$((40%2B2))' -g | shows hacked-42
````

The attack works:
````text
::1             localhost ip6-localhost ip6-loopback
hacked-42
````

## 3. What Oopsdex finds
````text
app/controllers/lookup_controller.rb:5
  output, status = Open3.capture2e("getent hosts #{params[:host]}")
````

## 4. Step 2 of the fix

> 2. If you need the output, use `Open3` and not backticks:
>    ```ruby
>    require "open3"
>
>    output, status = Open3.capture2e("ping", "-c", "1", host)
>    ```

````sh
sed -i 's/Open3.capture2e(.*/Open3.capture2e("getent", "hosts", params[:host])/' app/controllers/lookup_controller.rb
````

Ran with Rails 8.1.4.1, Ruby 4.1.0.
The attack fails, the app still works, and Oopsdex no longer reports the code:
````text
````

## 5. Step 4 of the fix

> 4. If you really need a shell, wrap every variable: `Shellwords.escape(host)`

````sh
sed -i 's/#{params\[:host\]}/#{Shellwords.escape(params[:host])}/' app/controllers/lookup_controller.rb
````

Ran with Rails 8.1.4.1, Ruby 4.1.0.
The attack fails, the app still works, and Oopsdex no longer reports the code:
````text
````
