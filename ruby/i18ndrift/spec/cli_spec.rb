require "spec_helper"
require "stringio"

RSpec.describe I18nDrift::CLI do
  let(:fixtures) { File.expand_path("fixtures/locales", __dir__) }
  let(:out) { StringIO.new }
  let(:err) { StringIO.new }

  def run(argv)
    described_class.run(argv, out: out, err: err)
  end

  it "exits 0 and reports clean when locales are in sync" do
    status = run(["check", "--base", "en", "#{fixtures}/en.yml", "#{fixtures}/fr_clean.yml"])

    expect(status).to eq(0)
    expect(out.string).to include("no missing or blank translation keys found")
  end

  it "exits 1 and reports findings when locales have drifted" do
    status = run(["check", "--base", "en", "#{fixtures}/en.yml", "#{fixtures}/fr_drifted.yml"])

    expect(status).to eq(1)
    expect(out.string).to include("ID001")
    expect(out.string).to include("ID002")
  end

  it "supports --json output" do
    status = run(["check", "--base", "en", "--json", "#{fixtures}/en.yml", "#{fixtures}/fr_drifted.yml"])

    expect(status).to eq(1)
    parsed = JSON.parse(out.string)
    expect(parsed["findings"]).not_to be_empty
  end

  it "exits 2 with usage when no files are given" do
    status = run(["check", "--base", "en"])

    expect(status).to eq(2)
    expect(err.string).to include("usage:")
  end

  it "exits 2 when an unknown command is given" do
    status = run(["bogus"])

    expect(status).to eq(2)
    expect(err.string).to include("usage:")
  end

  it "exits 2 when the base locale isn't found in the given files" do
    status = run(["check", "--base", "de", "#{fixtures}/en.yml", "#{fixtures}/fr_clean.yml"])

    expect(status).to eq(2)
    expect(err.string).to include("base locale")
  end
end
