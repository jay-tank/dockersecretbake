require_relative "i18ndrift/version"
require_relative "i18ndrift/finding"
require_relative "i18ndrift/flattener"
require_relative "i18ndrift/loader"
require_relative "i18ndrift/checker"
require_relative "i18ndrift/render"

module I18nDrift
  class << self
    # Compares already-flattened per-locale key hashes against a base locale.
    #
    # @param flat_locales [Hash{String => Hash{String => Object}}] locale code
    #   => flattened dotted-key => value hash (see Flattener/Loader)
    # @param base_locale [String] the locale all others are compared against
    # @return [Array<I18nDrift::Finding>]
    def check(flat_locales:, base_locale:)
      Checker.new(flat_locales: flat_locales, base_locale: base_locale).call
    end
  end
end
