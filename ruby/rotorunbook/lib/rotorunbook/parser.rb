module Rotorunbook
  # Parses a Markdown runbook into the pieces the checker cares about:
  # fenced shell code blocks (with their commands/flags) and every
  # environment-variable / file-path reference, each tagged with its
  # 1-based source line number.
  module Parser
    module_function

    SHELL_LANGS = %w[bash sh shell zsh console].freeze

    ENV_VAR_RE = /\$\{?([A-Z][A-Z0-9_]{2,})\}?/.freeze
    # Backtick-quoted, path-looking tokens: at least one "/" and no whitespace,
    # OR a bare dotfile/relative config-like name with a known extension.
    FILE_PATH_RE = %r{`((?:/|\.\./|\./)?[\w.\-]+(?:/[\w.\-]+)+)`}.freeze

    CommandRef  = Struct.new(:line, :command, :flags, :raw, keyword_init: true)
    EnvVarRef   = Struct.new(:line, :name, keyword_init: true)
    FilePathRef = Struct.new(:line, :path, keyword_init: true)

    Parsed = Struct.new(:commands, :env_vars, :file_paths, keyword_init: true)

    def call(text)
      commands = []
      env_vars = []
      file_paths = []

      in_fence = false
      fence_lang = nil

      text.each_line.with_index(1) do |raw_line, lineno|
        line = raw_line.chomp

        if (m = line.match(/\A\s*```\s*([A-Za-z0-9_+-]*)\s*\z/))
          if in_fence
            in_fence = false
            fence_lang = nil
          else
            in_fence = true
            fence_lang = m[1].to_s.downcase
          end
          next
        end

        if in_fence && SHELL_LANGS.include?(fence_lang)
          extract_commands(line, lineno, commands)
        end

        extract_env_vars(line, lineno, env_vars)
        extract_file_paths(line, lineno, file_paths)
      end

      Parsed.new(commands: commands, env_vars: env_vars, file_paths: file_paths)
    end

    def extract_commands(line, lineno, out)
      stripped = line.strip
      return if stripped.empty? || stripped.start_with?("#")

      stripped.split(/&&|\|\||;|\|/).each do |segment|
        words = segment.strip.split(/\s+/)
        next if words.empty?

        # Skip leading shell assignments like FOO=bar before the command.
        words.shift while words.first&.match?(/\A[A-Za-z_][A-Za-z0-9_]*=/)
        next if words.empty?

        command = words.first
        flags = words.select { |w| w.start_with?("-") }
        out << CommandRef.new(line: lineno, command: command, flags: flags, raw: segment.strip)
      end
    end

    def extract_env_vars(line, lineno, out)
      line.scan(ENV_VAR_RE) do |(name)|
        out << EnvVarRef.new(line: lineno, name: name)
      end
    end

    def extract_file_paths(line, lineno, out)
      line.scan(FILE_PATH_RE) do |(path)|
        out << FilePathRef.new(line: lineno, path: path)
      end
    end
  end
end
