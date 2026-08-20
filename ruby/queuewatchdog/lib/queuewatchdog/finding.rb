module QueueWatchdog
  # A single detected problem with a claimed execution.
  #
  # code:       "QW001" (stale process) or "QW002" (hung execution)
  # job_id:     the claimed execution's job_id
  # process_id: the process_id that (possibly no longer validly) owns the claim
  # message:    a human-readable description
  Finding = Struct.new(:code, :job_id, :process_id, :message, keyword_init: true) do
    def to_h
      { code: code, job_id: job_id, process_id: process_id, message: message }
    end
  end
end
