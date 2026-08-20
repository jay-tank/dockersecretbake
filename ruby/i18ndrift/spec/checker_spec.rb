require "spec_helper"

RSpec.describe I18nDrift::Checker do
  let(:base_keys) do
    {
      "greeting" => "Hello",
      "users.show.title" => "Profile",
      "users.show.edit_link" => "Edit profile"
    }
  end

  it "reports no findings when locales are in sync" do
    flat_locales = {
      "en" => base_keys,
      "fr" => {
        "greeting" => "Bonjour",
        "users.show.title" => "Profil",
        "users.show.edit_link" => "Modifier le profil"
      }
    }

    findings = described_class.new(flat_locales: flat_locales, base_locale: "en").call

    expect(findings).to be_empty
  end

  it "reports ID001 for a key present in the base locale but absent from another" do
    flat_locales = {
      "en" => base_keys,
      "fr" => { "greeting" => "Bonjour", "users.show.title" => "Profil" }
    }

    findings = described_class.new(flat_locales: flat_locales, base_locale: "en").call

    expect(findings.map(&:code)).to eq(["ID001"])
    expect(findings.first.locale).to eq("fr")
    expect(findings.first.key).to eq("users.show.edit_link")
  end

  it "reports ID002 for a key with a blank value" do
    flat_locales = {
      "en" => base_keys,
      "fr" => {
        "greeting" => "",
        "users.show.title" => "Profil",
        "users.show.edit_link" => "Modifier le profil"
      }
    }

    findings = described_class.new(flat_locales: flat_locales, base_locale: "en").call

    expect(findings.map(&:code)).to eq(["ID002"])
    expect(findings.first.key).to eq("greeting")
  end

  it "reports a nil value as blank" do
    flat_locales = {
      "en" => base_keys,
      "fr" => base_keys.merge("greeting" => nil)
    }

    findings = described_class.new(flat_locales: flat_locales, base_locale: "en").call

    expect(findings.map(&:code)).to eq(["ID002"])
  end

  it "does not flag a key that only exists outside the base locale" do
    flat_locales = {
      "en" => base_keys,
      "fr" => base_keys.merge("fr_only.extra" => "Supplémentaire")
    }

    findings = described_class.new(flat_locales: flat_locales, base_locale: "en").call

    expect(findings).to be_empty
  end

  it "checks every non-base locale independently" do
    flat_locales = {
      "en" => base_keys,
      "fr" => base_keys.reject { |k, _| k == "greeting" },
      "de" => base_keys.merge("greeting" => "  ")
    }

    findings = described_class.new(flat_locales: flat_locales, base_locale: "en").call

    expect(findings.map { |f| [f.locale, f.code] }).to contain_exactly(
      ["fr", "ID001"],
      ["de", "ID002"]
    )
  end
end
