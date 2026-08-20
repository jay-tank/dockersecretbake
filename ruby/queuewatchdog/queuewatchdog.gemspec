require_relative "lib/queuewatchdog/version"

Gem::Specification.new do |spec|
  spec.name          = "queuewatchdog"
  spec.version       = QueueWatchdog::VERSION
  spec.authors       = ["Jay"]
  spec.summary       = "Detects stuck and orphaned Solid Queue jobs (stale-process and hung-execution checks)."
  spec.description   = <<~DESC
    queuewatchdog checks Rails 8 Solid Queue's process/claimed-execution
    state for jobs claimed by a dead process (stale heartbeat) or jobs held
    far longer than expected (hung), and reports them. Operates on
    already-fetched data (no live DB connection required) so it can run as
    a scheduled CI/cron check or feed an alerting pipeline.
  DESC
  spec.homepage      = "https://github.com/jay-tank/queuewatchdog"
  spec.license       = "MIT"
  spec.required_ruby_version = ">= 3.0.0"

  spec.metadata["homepage_uri"]    = spec.homepage
  spec.metadata["source_code_uri"] = spec.homepage

  spec.files = Dir.chdir(File.expand_path(__dir__)) do
    `git ls-files -z`.split("\x0").reject do |f|
      f.match(%r{\A(?:test|spec|features)/}) || f.match(%r{\A\.github/})
    end
  end
  spec.bindir        = "exe"
  spec.executables   = spec.files.grep(%r{\Aexe/}) { |f| File.basename(f) }
  spec.require_paths = ["lib"]

  spec.add_development_dependency "rspec", "~> 3.13"
end
