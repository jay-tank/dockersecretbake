require "optparse"

module I18nDrift
  module CLI
    module_function

    def run(argv, out: $stdout, err: $stderr)
      command, *rest = argv

      case command
      when "check"
        check(rest, out: out, err: err)
      else
        err.puts "usage: i18ndrift check --base LOCALE FILE [FILE...] [--json]"
        2
      end
    end

    def check(argv, out:, err:)
      options = { json: false, base: "en" }

      parser = OptionParser.new do |opts|
        opts.banner = "usage: i18ndrift check --base LOCALE FILE [FILE...] [--json]"
        opts.on("--base LOCALE", "base locale to compare against (default: en)") { |v| options[:base] = v }
        opts.on("--json", "emit JSON instead of text") { options[:json] = true }
      end

      begin
        parser.parse!(argv)
      rescue OptionParser::ParseError => e
        err.puts "i18ndrift: #{e.message}"
        return 2
      end

      files = argv

      if files.empty?
        err.puts parser.banner
        return 2
      end

      flat_locales = Loader.load_files(files)

      unless flat_locales.key?(options[:base])
        err.puts "i18ndrift: base locale \"#{options[:base]}\" not found in the given files " \
          "(found: #{flat_locales.keys.join(', ')})"
        return 2
      end

      findings = I18nDrift.check(flat_locales: flat_locales, base_locale: options[:base])

      out.puts(options[:json] ? Render.json(findings) : Render.text(findings))

      findings.empty? ? 0 : 1
    end
  end
end
