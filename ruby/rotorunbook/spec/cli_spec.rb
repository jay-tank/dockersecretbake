require "spec_helper"
require "rotorunbook/cli"
require "tmpdir"
require "stringio"

RSpec.describe Rotorunbook::CLI do
  around do |example|
    Dir.mktmpdir { |dir| @dir = dir; example.run }
  end

  def write(name, content)
    path = File.join(@dir, name)
    File.write(path, content)
    path
  end

  it "exits 0 and prints 'No drift found.' when clean" do
    runbook = write("runbook.md", "Nothing suspicious here.")
    manifest = write("manifest.yml", "env_vars: []\n")

    out = StringIO.new
    status = described_class.run(["check", runbook, "--manifest", manifest], out: out, err: StringIO.new)

    expect(status).to eq(0)
    expect(out.string).to include("No drift found.")
  end

  it "exits 1 and reports findings as text" do
    runbook = write("runbook.md", "Export `$LEGACY_TOKEN` first.")
    manifest = write("manifest.yml", "env_vars:\n  - DB_HOST\n")

    out = StringIO.new
    status = described_class.run(["check", runbook, "--manifest", manifest], out: out, err: StringIO.new)

    expect(status).to eq(1)
    expect(out.string).to include("RR001")
    expect(out.string).to include("LEGACY_TOKEN")
  end

  it "emits JSON with --json" do
    runbook = write("runbook.md", "Export `$LEGACY_TOKEN` first.")
    manifest = write("manifest.yml", "env_vars:\n  - DB_HOST\n")

    out = StringIO.new
    status = described_class.run(["check", runbook, "--manifest", manifest, "--json"], out: out, err: StringIO.new)

    expect(status).to eq(1)
    parsed = JSON.parse(out.string)
    expect(parsed.first["code"]).to eq("RR001")
  end

  it "exits 2 with usage when the runbook is missing" do
    manifest = write("manifest.yml", "env_vars: []\n")

    err = StringIO.new
    status = described_class.run(["check", File.join(@dir, "nope.md"), "--manifest", manifest], out: StringIO.new, err: err)

    expect(status).to eq(2)
    expect(err.string).to include("no such runbook")
  end

  it "exits 2 with usage for an unknown command" do
    err = StringIO.new
    status = described_class.run(["bogus"], out: StringIO.new, err: err)

    expect(status).to eq(2)
    expect(err.string).to include("usage:")
  end
end
