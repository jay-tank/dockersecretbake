module I18nDrift
  # A single detected problem with a translation key in one locale.
  #
  # code:    "ID001" (key missing) or "ID002" (blank value)
  # locale:  the locale where the problem was found (e.g. "fr")
  # key:     the dotted translation key (e.g. "users.show.title")
  # message: a human-readable description
  Finding = Struct.new(:code, :locale, :key, :message, keyword_init: true) do
    def to_h
      { code: code, locale: locale, key: key, message: message }
    end
  end
end
