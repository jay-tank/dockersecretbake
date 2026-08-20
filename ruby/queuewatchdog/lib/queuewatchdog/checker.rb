module QueueWatchdog
  # Implements the two v0.1 blocker checks:
  #
  #   QW001 - the claim's owning process has no heartbeat within `stale_after`
  #           seconds of `now` (the process is presumed dead; the job is orphaned).
  #   QW002 - the claim has been held longer than `max_duration` seconds, even
  #           though its process is still alive (the job is likely hung).
  #
  # A claim referencing an unknown process_id is treated the same as a stale
  # process (there's no way to prove it's alive), and reported as QW001.
  class Checker
    def initialize(processes:, claimed_executions:, now:, stale_after:, max_duration:)
      @processes_by_id = processes.each_with_object({}) { |p, h| h[p[:id]] = p }
      @claimed_executions = claimed_executions
      @now = now
      @stale_after = stale_after
      @max_duration = max_duration
    end

    def call
      claimed_executions.filter_map { |claim| check_claim(claim) }
    end

    private

    attr_reader :processes_by_id, :claimed_executions, :now, :stale_after, :max_duration

    def check_claim(claim)
      process = processes_by_id[claim[:process_id]]

      if process.nil? || stale?(process)
        return Finding.new(
          code: "QW001",
          job_id: claim[:job_id],
          process_id: claim[:process_id],
          message: stale_message(claim, process)
        )
      end

      if hung?(claim)
        return Finding.new(
          code: "QW002",
          job_id: claim[:job_id],
          process_id: claim[:process_id],
          message: hung_message(claim)
        )
      end

      nil
    end

    def stale?(process)
      (now - process[:last_heartbeat_at]) > stale_after
    end

    def hung?(claim)
      (now - claim[:created_at]) > max_duration
    end

    def stale_message(claim, process)
      if process.nil?
        "job #{claim[:job_id]} is claimed by unknown process #{claim[:process_id]}"
      else
        age = (now - process[:last_heartbeat_at]).to_i
        "job #{claim[:job_id]} is claimed by process #{claim[:process_id]}, " \
          "whose last heartbeat was #{age}s ago (stale_after=#{stale_after}s)"
      end
    end

    def hung_message(claim)
      age = (now - claim[:created_at]).to_i
      "job #{claim[:job_id]} has been claimed for #{age}s (max_duration=#{max_duration}s), " \
        "though process #{claim[:process_id]} is alive"
    end
  end
end
