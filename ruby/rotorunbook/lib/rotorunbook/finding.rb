module Rotorunbook
  # A single detected drift between a runbook's content and the current
  # environment/tooling manifest it was checked against.
  #
  # code:    "RR001" (unknown env var), "RR002" (missing referenced file),
  #          or "RR003" (stale/removed CLI flag)
  # line:    1-based line number in the runbook where the reference occurs
  # subject: the env var name, file path, or "tool flag" string in question
  # message: a human-readable description
  Finding = Struct.new(:code, :line, :subject, :message, keyword_init: true) do
    def to_h
      { code: code, line: line, subject: subject, message: message }
    end
  end
end
