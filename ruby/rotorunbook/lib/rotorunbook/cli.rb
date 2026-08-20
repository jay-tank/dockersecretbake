require "optparse"
require "yaml"

module Rotorunbook
  module CLI
    module_function

    def run(argv, out: $stdout, err: $stderr)
      command, *rest = argv

      case command
      when "check"
        check(rest, out: out, err: err)
      else
        err.puts "usage: rotorunbook check RUNBOOK.md --manifest MANIFEST.yml [--json]"
        2
      end
    end

    def check(argv, out:, err:)
      options = { json: false }

      parser = OptionParser.new do |opts|
        opts.banner = "usage: rotorunbook check RUNBOOK.md --manifest MANIFEST.yml [--json]"
        opts.on("--manifest FILE", "YAML manifest of env_vars/repo_root/tools") { |v| options[:manifest] = v }
        opts.on("--json", "emit JSON instead of text") { options[:json] = true }
      end

      begin
        parser.parse!(argv)
      rescue OptionParser::ParseError => e
        err.puts "rotorunbook: #{e.message}"
        return 2
      end

      runbook_path = argv.first

      unless runbook_path && options[:manifest]
        err.puts parser.banner
        return 2
      end

      unless File.exist?(runbook_path)
        err.puts "rotorunbook: no such runbook: #{runbook_path}"
        return 2
      end

      unless File.exist?(options[:manifest])
        err.puts "rotorunbook: no such manifest: #{options[:manifest]}"
        return 2
      end

      runbook_text = File.read(runbook_path)
      manifest = YAML.safe_load(File.read(options[:manifest])) || {}

      findings = Rotorunbook.check(runbook_text, manifest: manifest)

      out.puts(options[:json] ? Render.json(findings) : Render.text(findings))

      findings.empty? ? 0 : 1
    end
  end
end
