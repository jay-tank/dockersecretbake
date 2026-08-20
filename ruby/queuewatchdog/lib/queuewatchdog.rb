require_relative "queuewatchdog/version"
require_relative "queuewatchdog/finding"
require_relative "queuewatchdog/checker"
require_relative "queuewatchdog/render"

module QueueWatchdog
  class << self
    # Checks Solid Queue's process/claimed-execution state for stuck jobs.
    #
    # @param processes [Array<Hash>] each with :id, :name, :last_heartbeat_at (Time)
    # @param claimed_executions [Array<Hash>] each with :job_id, :process_id, :created_at (Time)
    # @param now [Time] injectable current time, defaults to Time.now
    # @param stale_after [Numeric] seconds without a heartbeat before a process is dead
    # @param max_duration [Numeric] seconds a claim may be held before it's hung
    # @return [Array<QueueWatchdog::Finding>]
    def check(processes:, claimed_executions:, now: Time.now, stale_after: 300, max_duration: 1800)
      Checker.new(
        processes: processes,
        claimed_executions: claimed_executions,
        now: now,
        stale_after: stale_after,
        max_duration: max_duration
      ).call
    end
  end
end
