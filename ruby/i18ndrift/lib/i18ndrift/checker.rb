module I18nDrift
  # Implements the two v0.1 checks, comparing every non-base locale's flattened
  # key set against the base locale's:
  #
  #   ID001 (blocker) - a key present in the base locale is entirely absent
  #                      from another locale (Rails will fall back to the
  #                      base locale, or render "translation missing: ...").
  #   ID002 (warn)     - a key is present in a locale but its value is blank
  #                      (nil or an empty/whitespace-only string), which
  #                      renders as nothing where real copy is expected.
  #
  # Input is already-flattened per-locale key => value hashes (see
  # Flattener), so this class has no knowledge of YAML or the filesystem.
  class Checker
    def initialize(flat_locales:, base_locale:)
      @flat_locales = flat_locales
      @base_locale = base_locale
      @base_keys = flat_locales.fetch(base_locale, {})
    end

    def call
      other_locales.flat_map { |locale, keys| check_locale(locale, keys) }
    end

    private

    attr_reader :flat_locales, :base_locale, :base_keys

    def other_locales
      flat_locales.reject { |locale, _| locale == base_locale }
    end

    def check_locale(locale, keys)
      missing = base_keys.keys - keys.keys

      missing_findings = missing.map do |key|
        Finding.new(
          code: "ID001",
          locale: locale,
          key: key,
          message: "key \"#{key}\" exists in \"#{base_locale}\" but is missing from \"#{locale}\""
        )
      end

      blank_findings = keys.filter_map do |key, value|
        next unless base_keys.key?(key)
        next unless blank?(value)

        Finding.new(
          code: "ID002",
          locale: locale,
          key: key,
          message: "key \"#{key}\" has a blank value in \"#{locale}\""
        )
      end

      missing_findings + blank_findings
    end

    def blank?(value)
      value.nil? || (value.is_a?(String) && value.strip.empty?)
    end
  end
end
