require "json"
require "time"
require "optparse"

module QueueWatchdog
  module CLI
    module_function

    def run(argv, out: $stdout, err: $stderr)
      command, *rest = argv

      case command
      when "check"
        check(rest, out: out, err: err)
      else
        err.puts "usage: queuewatchdog check --processes FILE --claimed FILE [--json]"
        2
      end
    end

    def check(argv, out:, err:)
      options = { json: false, stale_after: 300, max_duration: 1800 }

      parser = OptionParser.new do |opts|
        opts.banner = "usage: queuewatchdog check --processes FILE --claimed FILE [--json]"
        opts.on("--processes FILE", "JSON file of processes") { |v| options[:processes] = v }
        opts.on("--claimed FILE", "JSON file of claimed executions") { |v| options[:claimed] = v }
        opts.on("--stale-after SECONDS", Integer, "default 300") { |v| options[:stale_after] = v }
        opts.on("--max-duration SECONDS", Integer, "default 1800") { |v| options[:max_duration] = v }
        opts.on("--json", "emit JSON instead of text") { options[:json] = true }
      end

      begin
        parser.parse!(argv)
      rescue OptionParser::ParseError => e
        err.puts "queuewatchdog: #{e.message}"
        return 2
      end

      unless options[:processes] && options[:claimed]
        err.puts parser.banner
        return 2
      end

      processes = load_processes(options[:processes])
      claimed_executions = load_claimed_executions(options[:claimed])

      findings = QueueWatchdog.check(
        processes: processes,
        claimed_executions: claimed_executions,
        stale_after: options[:stale_after],
        max_duration: options[:max_duration]
      )

      out.puts(options[:json] ? Render.json(findings) : Render.text(findings))

      findings.empty? ? 0 : 1
    end

    def load_processes(path)
      JSON.parse(File.read(path), symbolize_names: true).map do |p|
        p.merge(last_heartbeat_at: Time.parse(p[:last_heartbeat_at]))
      end
    end

    def load_claimed_executions(path)
      JSON.parse(File.read(path), symbolize_names: true).map do |c|
        c.merge(created_at: Time.parse(c[:created_at]))
      end
    end
  end
end
