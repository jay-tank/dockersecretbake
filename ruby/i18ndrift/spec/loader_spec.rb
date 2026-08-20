require "spec_helper"
require "tmpdir"

RSpec.describe I18nDrift::Loader do
  let(:fixtures) { File.expand_path("fixtures/locales", __dir__) }

  it "loads a single locale file into a flattened hash" do
    flat_locales = described_class.load_files(["#{fixtures}/en.yml"])

    expect(flat_locales.keys).to eq(["en"])
    expect(flat_locales["en"]["users.show.title"]).to eq("Profile")
    expect(flat_locales["en"]["nav.home"]).to eq("Home")
  end

  it "loads multiple files keyed by their top-level locale" do
    flat_locales = described_class.load_files(["#{fixtures}/en.yml", "#{fixtures}/fr_clean.yml"])

    expect(flat_locales.keys).to contain_exactly("en", "fr")
    expect(flat_locales["fr"]["greeting"]).to eq("Bonjour")
  end

  it "merges multiple files that declare the same locale" do
    Dir.mktmpdir do |dir|
      File.write("#{dir}/a.yml", "en:\n  one: \"1\"\n")
      File.write("#{dir}/b.yml", "en:\n  two: \"2\"\n")

      flat_locales = described_class.load_files(["#{dir}/a.yml", "#{dir}/b.yml"])

      expect(flat_locales["en"]).to eq("one" => "1", "two" => "2")
    end
  end
end
