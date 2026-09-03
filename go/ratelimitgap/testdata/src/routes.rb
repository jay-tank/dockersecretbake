Rails.application.routes.draw do
  post '/login', to: 'sessions#create'
  get '/password/reset', to: 'passwords#new'
end
