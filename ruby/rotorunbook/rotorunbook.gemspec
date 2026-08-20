require_relative "lib/rotorunbook/version"

Gem::Specification.new do |spec|
  spec.name          = "rotorunbook"
  spec.version       = Rotorunbook::VERSION
  spec.authors       = ["Jay"]
  spec.summary       = "Lints operational runbooks (Markdown) for drift against env vars, file paths, and CLI tooling."
  spec.description   = <<~DESC
    rotorunbook parses an ops runbook (rotation/incident/DR procedures
    written as Markdown) and checks its content against a small manifest
    of ground truth: env vars it references that no longer exist, file
    paths it points at that are missing, and CLI flags in its fenced
    shell commands that are known-stale for the tool version your team
    actually runs. Catches the kind of silent drift that makes a runbook
    actively misleading during an incident.
  DESC
  spec.homepage      = "https://github.com/jay-tank/rotorunbook"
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
