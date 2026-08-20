require "json"

module QueueWatchdog
  module Render
    module_function

    def text(findings)
      return "queuewatchdog: no stuck or orphaned jobs found" if findings.empty?

      lines = findings.map { |f| "[#{f.code}] #{f.message}" }
      (["queuewatchdog: #{findings.size} finding(s)"] + lines).join("\n")
    end

    def json(findings)
      JSON.generate(findings: findings.map(&:to_h))
    end
  end
end
