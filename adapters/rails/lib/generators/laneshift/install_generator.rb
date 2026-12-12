require "rails/generators"

module Laneshift
  module Generators
    class InstallGenerator < ::Rails::Generators::Base
      source_root File.expand_path("templates", __dir__)

      def initializer
        template "laneshift.rb.tt", "config/initializers/laneshift.rb"
      end

      def ignore_export
        append_to_file ".gitignore", "\n# holds cookie keys\n/storage/laneshift/\n" if File.exist?(".gitignore")
      end
    end
  end
end
