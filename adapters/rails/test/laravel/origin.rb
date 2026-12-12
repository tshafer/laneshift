# Starts app.php and talks to it. Shared by the vector generator and the live proxy test.
require "net/http"
require "json"
require "socket"
require "tmpdir"
require "uri"

module Origin
  KEY = "base64:#{[ 'laneshift-fixture-key-new-000000' ].pack('m0')}".freeze
  OLD = "base64:#{[ 'laneshift-fixture-key-old-000000' ].pack('m0')}".freeze
  COOKIE = "lane_fixture_session".freeze

  def self.env(extra = {})
    { "APP_BASE" => Dir.mktmpdir("laravel"), "APP_KEY" => KEY, "APP_DEBUG" => "true", "APP_ENV" => "local", "LOG_CHANNEL" => "stderr",
      "SESSION_COOKIE" => COOKIE, "SESSION_DRIVER" => "redis", "SESSION_SERIALIZATION" => "php", "CACHE_STORE" => "redis",
      "CACHE_PREFIX" => "lanefix_#{Process.pid}_", "REDIS_CLIENT" => "phpredis", "REDIS_PREFIX" => "", "REDIS_DB" => "0",
      "REDIS_URL" => ENV.fetch("REDIS_URL"), "DB_CONNECTION" => "sqlite" }.merge(extra)
  end

  # Sessions (for SESSION_DRIVER=database) and the two users who sign in.
  def self.database(path)
    require "sqlite3"
    db = SQLite3::Database.new(path)
    db.execute("CREATE TABLE sessions (id TEXT PRIMARY KEY, user_id INTEGER, ip_address TEXT, user_agent TEXT, payload TEXT, last_activity INTEGER)")
    db.execute("CREATE TABLE users (id INTEGER PRIMARY KEY, password TEXT)")
    db.execute("INSERT INTO users VALUES (7, 'x'), (8, 'x')")
    db
  end

  def self.free_port = TCPServer.open("127.0.0.1", 0) { |s| s.addr[1] }

  def self.wait(port)
    100.times do
      return TCPSocket.new("127.0.0.1", port).close
    rescue Errno::ECONNREFUSED
      sleep 0.1
    end
    abort "nothing listening on #{port}"
  end

  # Yields the port of a running origin configured by `env`.
  def self.serve(env, port: free_port)
    pid = spawn(env, "php", "-S", "127.0.0.1:#{port}", File.join(__dir__, "app.php"), %i[out err] => File.join(env["APP_BASE"], "php.log"))
    wait(port)
    yield port
  ensure
    if pid
      Process.kill("TERM", pid)
      Process.wait(pid)
    end
  end

  # A cookie jar that keeps values exactly as the server sent them.
  class Browser
    attr_accessor :cookies

    def initialize(port)
      @port = port
      @cookies = {}
    end

    def request(method, path, form: nil, headers: {})
      req = Net::HTTPGenericRequest.new(method, !!form, true, path, headers)
      req["cookie"] = cookies.map { |k, v| "#{k}=#{v}" }.join("; ") unless cookies.empty?
      if form
        req.body = URI.encode_www_form(form)
        req["content-type"] = "application/x-www-form-urlencoded"
      end
      res = Net::HTTP.start("127.0.0.1", @port) { |h| h.request(req) }
      Array(res.get_fields("set-cookie")).each do |c|
        name, value = c.split(";").first.split("=", 2)
        cookies[name] = value
      end
      res
    end

    def get(path, **) = request("GET", path, **)
    def post(path, **) = request("POST", path, **)
  end
end
