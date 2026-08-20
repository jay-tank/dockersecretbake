require_relative "lib/i18ndrift/version"

Gem::Specification.new do |spec|
  spec.name          = "i18ndrift"
  spec.version       = I18nDrift::VERSION
  spec.authors       = ["Jay"]
  spec.summary       = "Finds translation keys missing or blank across Rails I18n locale files."
  spec.description   = <<~DESC
    i18ndrift flattens Rails-convention locale YAML files (config/locales/*.yml)
    and compares every locale's key set against a base locale, reporting keys
    that are entirely missing (ID001) or present but blank (ID002). Catches the
    "added to en.yml, forgot fr.yml/de.yml" drift that otherwise silently
    falls back or renders "translation missing: ..." in production, currently
    caught only by manual review. Pure YAML/stdlib, no live Rails app required,
    so it runs as a CI gate or pre-commit check.
  DESC
  spec.homepage      = "https://github.com/jay-tank/i18ndrift"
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
