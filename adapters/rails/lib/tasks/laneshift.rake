namespace :laneshift do
  desc "Write the route map and lane keys to storage/laneshift/config.json (or LANESHIFT_CONFIG)"
  task export: :environment do
    path = ENV["LANESHIFT_CONFIG"] || Rails.root.join("storage/laneshift/config.json").to_s
    puts "wrote #{Laneshift::Export.write(path)} (mode 0600: it holds cookie keys)"
  end
end
