# Regenerates laravel.json from a running Laravel app: the cookies it set, the session bytes it stored,
# and which CSRF submissions its own middleware accepted.
#   composer install && REDIS_URL=redis://127.0.0.1:6379/0 ruby vectors.rb
require_relative "origin"
require "redis"

redis = Redis.new(url: ENV.fetch("REDIS_URL"))

MODES = {
  "redis php" => {},
  "redis json" => { "SESSION_SERIALIZATION" => "json" },
  "database php" => { "SESSION_DRIVER" => "database" },
  "database json" => { "SESSION_DRIVER" => "database", "SESSION_SERIALIZATION" => "json" },
  "gcm" => { "APP_CIPHER" => "AES-256-GCM" },
  "previous key" => { "APP_KEY" => Origin::OLD },
  "encrypted session" => { "SESSION_ENCRYPT" => "true" }
}.freeze

cases = MODES.map do |name, extra|
  env = Origin.env(extra)
  database = File.join(env["APP_BASE"], "db.sqlite")
  env["DB_DATABASE"] = database
  db = Origin.database(database)

  Origin.serve(env) do |port|
    browser = Origin::Browser.new(port)
    token = JSON.parse(browser.get("/login?user=7").body).fetch("token")
    browser.get("/errors") # a ViewErrorBag object and a flashed string, as after a failed form
    other = Origin::Browser.new(port)
    other_token = JSON.parse(other.get("/login?user=8").body).fetch("token")
    session, xsrf = browser.cookies.values_at(Origin::COOKIE, "XSRF-TOKEN")

    # read now: the next request ages the flash away
    store = if env["SESSION_DRIVER"] == "database"
      { db: db.execute("SELECT id, payload FROM sessions").to_h }
    else
      { redis: redis.keys("#{env['CACHE_PREFIX']}*").to_h { |k| [ k, [ redis.get(k).b ].pack("m0") ] } }
    end
    submissions = {
      "X-CSRF-TOKEN" => { headers: { "x-csrf-token" => token } },
      "_token field" => { form: { "_token" => token } },
      "X-XSRF-TOKEN as sent" => { headers: { "x-xsrf-token" => xsrf } },
      "X-XSRF-TOKEN url-decoded" => { headers: { "x-xsrf-token" => URI.decode_uri_component(xsrf) } },
      "empty _token, good header" => { form: { "_token" => "" }, headers: { "x-csrf-token" => token } },
      "nothing" => {},
      "wrong token" => { headers: { "x-csrf-token" => "x" * 40 } },
      "another session's token" => { form: { "_token" => other_token } },
      "another session's XSRF cookie" => { headers: { "x-xsrf-token" => other.cookies["XSRF-TOKEN"] } },
      "bad _token beats a good header" => { form: { "_token" => "nope" }, headers: { "x-csrf-token" => token } },
      "session cookie as XSRF" => { headers: { "x-xsrf-token" => session } },
      "XSRF token unencrypted" => { headers: { "x-xsrf-token" => token } }
    }.map do |label, how|
      sender = Origin::Browser.new(port)
      sender.cookies = { Origin::COOKIE => session }
      status = sender.post("/api/visit", form: how[:form] || {}, headers: how[:headers] || {}).code.to_i
      abort "#{name}/#{label}: origin answered #{status}" unless [ 200, 419 ].include?(status) || name == "encrypted session"
      { name: label, form: how[:form], headers: how[:headers], accepted: status == 200 }
    end

    redis.keys("#{env['CACHE_PREFIX']}*").each { |k| redis.del(k) }

    { name: name, driver: env["SESSION_DRIVER"], cipher: env["APP_CIPHER"] || "AES-256-CBC", cache_prefix: env["CACHE_PREFIX"],
      token: token, cookie: session, xsrf_cookie: xsrf, submissions: submissions }.merge(store)
  end
end

File.write(File.join(__dir__, "laravel.json"),
           JSON.pretty_generate(framework: "laravel/framework 12", key: Origin::KEY, previous_key: Origin::OLD, cookie_name: Origin::COOKIE, cases: cases) << "\n")
puts "wrote #{cases.size} cases"
