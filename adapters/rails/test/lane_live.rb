# Live, through laneshift-proxy: a real Laravel origin and a Rails lane, one route moved there and back.
#   (cd laravel && composer install) && REDIS_URL=redis://127.0.0.1:6379/0 ruby lane_live.rb   (needs go, php, puma)
require_relative "laravel/origin"

dir = Dir.mktmpdir("lane")
proxy = File.join(dir, "laneshift-proxy")
system("go", "build", "-o", proxy, ".", chdir: File.expand_path("../../../proxy", __dir__), exception: true)

$failures = 0
def check(what, ok, detail = nil)
  $failures += 1 unless ok
  puts "#{ok ? 'ok  ' : 'FAIL'} #{what}#{" (#{detail})" unless ok}"
end

env = Origin.env
env["DB_DATABASE"] = File.join(env["APP_BASE"], "db.sqlite")
Origin.database(env["DB_DATABASE"])

Origin.serve(env) do |php|
  rails, port = Origin.free_port, Origin.free_port
  config = File.join(dir, "config.json")
  move = lambda do |lane|
    File.write("#{config}.tmp", JSON.generate(
      "origin" => "php", "lanes" => { "php" => { "url" => "http://127.0.0.1:#{php}" }, "rails" => { "url" => "http://127.0.0.1:#{rails}" } },
      "routes" => [ { "path" => "/api/*", "lane" => lane } ], "allow_force_lane" => true))
    File.rename("#{config}.tmp", config)
  end
  move.("rails")
  pids = [
    spawn(env.merge("LANESHIFT_CONFIG" => config, "RAILS_ENV" => "production"), "puma", "-b", "tcp://127.0.0.1:#{rails}", File.join(__dir__, "laravel/lane.ru"), %i[out err] => File.join(dir, "rails.log")),
    spawn(proxy, "--listen", "127.0.0.1:#{port}", "--config", config, "--access-log", "off", %i[out err] => File.join(dir, "proxy.log"))
  ]
  begin
    Origin.wait(rails)
    Origin.wait(port)
    browser = Origin::Browser.new(port)
    whoami = ->(headers = {}) { res = browser.get("/api/whoami", headers: headers); [ res["x-laneshift-lane"], res.code == "200" ? JSON.parse(res.body) : {}, res.code ] }

    health = JSON.parse(Net::HTTP.get(URI("http://127.0.0.1:#{rails}/__laneshift/health")))
    check "rails lane health", health == { "ok" => true, "lane" => "rails" }, health
    by, body, code = whoami.()
    check "guest on the rails lane", by == "rails" && code == "200" && body["user"].nil?, [ by, code, body ]

    token = JSON.parse(browser.get("/login?user=7").body).fetch("token")
    by, body, code = whoami.()
    check "signed in on Laravel, read by Rails", by == "rails" && body["user"] == 7, [ by, code, body ]
    check "rails adopts the proxy's request id", body["request_id"].to_s != "" && File.read(File.join(dir, "rails.log")).include?(body["request_id"].to_s)

    res = browser.post("/api/visit", headers: { "x-csrf-token" => token })
    check "rails lane accepts Laravel's token", res.code == "200" && res["x-laneshift-lane"] == "rails", res.code
    res = browser.post("/api/visit", headers: { "x-xsrf-token" => URI.decode_uri_component(browser.cookies["XSRF-TOKEN"]) })
    check "rails lane accepts Laravel's XSRF cookie", res.code == "200", res.code
    check "rails lane rejects a missing token", browser.post("/api/visit").code == "419"

    %w[php rails].each do |lane|
      by, body, = whoami.("x-laneshift-force-lane" => lane)
      check "forced to #{lane}: same user", by == lane && body["user"] == 7, [ by, body ]
    end

    %w[php rails].each do |lane|
      move.(lane)
      50.times { break if whoami.()[0] == lane; sleep 0.2 }
      by, body, = whoami.()
      check "route moved to #{lane}: same session", by == lane && body["user"] == 7, [ by, body ]
      res = browser.post("/api/visit", headers: { "x-csrf-token" => token })
      check "route moved to #{lane}: same token still posts", res.code == "200" && res["x-laneshift-lane"] == lane, res.code
    end
  ensure
    pids.each { |pid| Process.kill("TERM", pid) }
    pids.each { |pid| Process.wait(pid) }
    %w[rails proxy].each { |n| puts File.read(File.join(dir, "#{n}.log")).lines.last(15) } if $failures.positive? || $!
  end
end

puts $failures.zero? ? "all checks passed" : "#{$failures} FAILED"
exit $failures.zero?
