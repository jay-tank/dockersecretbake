require_relative "parser"

module Rotorunbook
  # Checks a runbook's parsed content against a manifest describing the
  # environment/tooling it assumes:
  #
  #   env_vars:   ["DB_HOST", "DB_PASSWORD", ...]   # known-valid env vars
  #   repo_root:  "/path/to/repo"                    # for file-existence checks
  #   tools:
  #     aws:
  #       stale_flags: ["--old-flag"]                # flags known removed/renamed
  #
  # Every check is opt-in: omit `env_vars` to skip RR001, `repo_root` to skip
  # RR002, `tools` to skip RR003.
  class Checker
    def initialize(runbook_text, manifest: {})
      @parsed = Parser.call(runbook_text)
      @manifest = manifest
    end

    def call
      findings = []
      findings.concat(check_env_vars) if manifest.key?("env_vars") || manifest.key?(:env_vars)
      findings.concat(check_file_paths) if manifest.key?("repo_root") || manifest.key?(:repo_root)
      findings.concat(check_stale_flags) if manifest.key?("tools") || manifest.key?(:tools)
      findings.sort_by(&:line)
    end

    private

    attr_reader :parsed, :manifest

    def fetch(key)
      manifest[key.to_s] || manifest[key.to_sym]
    end

    def check_env_vars
      known = (fetch(:env_vars) || []).map(&:to_s)
      parsed.env_vars.reject { |ref| known.include?(ref.name) }.uniq { |r| [r.line, r.name] }.map do |ref|
        Finding.new(
          code: "RR001",
          line: ref.line,
          subject: ref.name,
          message: "references env var #{ref.name}, not found in the env manifest"
        )
      end
    end

    def check_file_paths
      root = fetch(:repo_root)
      parsed.file_paths.reject { |ref| File.exist?(File.join(root, ref.path)) || File.exist?(ref.path) }
                        .uniq { |r| [r.line, r.path] }
                        .map do |ref|
        Finding.new(
          code: "RR002",
          line: ref.line,
          subject: ref.path,
          message: "references file `#{ref.path}`, not found under #{root}"
        )
      end
    end

    def check_stale_flags
      tools = fetch(:tools) || {}
      findings = []

      parsed.commands.each do |cmd|
        tool_config = tools[cmd.command] || tools[cmd.command.to_s]
        next unless tool_config

        stale = tool_config["stale_flags"] || tool_config[:stale_flags] || []
        (cmd.flags & stale).each do |flag|
          findings << Finding.new(
            code: "RR003",
            line: cmd.line,
            subject: "#{cmd.command} #{flag}",
            message: "command `#{cmd.raw}` uses #{flag}, flagged stale for `#{cmd.command}` in the tools manifest"
          )
        end
      end

      findings.uniq { |f| [f.line, f.subject] }
    end
  end
end
