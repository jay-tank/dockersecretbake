module I18nDrift
  # Flattens a nested Rails i18n locale hash into dotted-key => value pairs.
  #
  #   { "users" => { "show" => { "title" => "Profile" } } }
  #     => { "users.show.title" => "Profile" }
  #
  # Hashes recurse; anything else (String, Numeric, Array, true/false, nil)
  # is treated as a leaf value.
  module Flattener
    module_function

    def flatten(hash, prefix = nil)
      hash.each_with_object({}) do |(key, value), out|
        full_key = prefix ? "#{prefix}.#{key}" : key.to_s

        if value.is_a?(Hash)
          out.merge!(flatten(value, full_key))
        else
          out[full_key] = value
        end
      end
    end
  end
end
