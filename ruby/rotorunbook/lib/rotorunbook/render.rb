require "json"

module Rotorunbook
  module Render
    module_function

    def text(findings)
      return "No drift found." if findings.empty?

      findings.map do |f|
        "#{f.code} line #{f.line}: #{f.message}"
      end.join("\n")
    end

    def json(findings)
      JSON.pretty_generate(findings.map(&:to_h))
    end
  end
end
