Gem::Specification.new do |s|
  s.name = "laneshift-rails"
  s.version = "0.1.0"
  s.summary = "Send selected Rails routes to Rust or Go lanes behind laneshift-proxy"
  s.authors = [ "dply.io" ]
  s.license = "MIT"
  s.homepage = "https://github.com/dply-io/laneshift"
  s.required_ruby_version = ">= 3.2"
  s.files = Dir[File.join(__dir__, "lib/**/*.{rb,rake,tt}")].map { |f| f.delete_prefix("#{__dir__}/") }
  s.add_dependency "railties", ">= 8.1", "< 8.2"
end
