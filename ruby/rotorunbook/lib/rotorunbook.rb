require_relative "rotorunbook/version"
require_relative "rotorunbook/finding"
require_relative "rotorunbook/parser"
require_relative "rotorunbook/checker"
require_relative "rotorunbook/render"

module Rotorunbook
  class << self
    # Checks a runbook's Markdown content for drift against the given
    # manifest (env vars, repo root for file paths, tool stale-flag list).
    #
    # @param runbook_text [String] the runbook's raw Markdown
    # @param manifest [Hash] see Rotorunbook::Checker for keys
    # @return [Array<Rotorunbook::Finding>]
    def check(runbook_text, manifest: {})
      Checker.new(runbook_text, manifest: manifest).call
    end
  end
end
