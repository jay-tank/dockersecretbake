require "yaml"

module I18nDrift
  # Loads Rails-convention locale YAML files (a single top-level key holding
  # the locale code, e.g. `en:` in config/locales/en.yml) and returns
  # locale => flattened-key-hash pairs, merging multiple files that declare
  # the same locale.
  module Loader
    module_function

    def load_files(paths)
      paths.each_with_object({}) do |path, out|
        raw = YAML.safe_load(File.read(path), permitted_classes: [Symbol], aliases: true)
        next unless raw.is_a?(Hash)

        raw.each do |locale, nested|
          next unless nested.is_a?(Hash)

          flat = Flattener.flatten(nested)
          out[locale.to_s] = (out[locale.to_s] || {}).merge(flat)
        end
      end
    end
  end
end
