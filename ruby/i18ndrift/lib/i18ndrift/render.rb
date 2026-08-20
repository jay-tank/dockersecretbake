require "json"

module I18nDrift
  module Render
    module_function

    def text(findings)
      return "i18ndrift: no missing or blank translation keys found" if findings.empty?

      lines = findings.map { |f| "[#{f.code}] #{f.message}" }
      (["i18ndrift: #{findings.size} finding(s)"] + lines).join("\n")
    end

    def json(findings)
      JSON.generate(findings: findings.map(&:to_h))
    end
  end
end
