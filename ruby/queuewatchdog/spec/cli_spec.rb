require "spec_helper"
require "stringio"

RSpec.describe QueueWatchdog::CLI do
  let(:fixtures) { File.expand_path("fixtures", __dir__) }
  let(:out) { StringIO.new }
  let(:err) { StringIO.new }

  def run(*args)
    described_class.run(args, out: out, err: err)
  end

  it "exits 0 and reports no findings for a clean fixture" do
    status = run(
      "check",
      "--processes", "#{fixtures}/processes_clean.json",
      "--claimed", "#{fixtures}/claimed_clean.json"
    )

    expect(status).to eq(0)
    expect(out.string).to include("no stuck or orphaned jobs found")
  end

  it "exits 1 and reports both QW001 and QW002 for a stuck fixture" do
    status = run(
      "check",
      "--processes", "#{fixtures}/processes_stuck.json",
      "--claimed", "#{fixtures}/claimed_stuck.json"
    )

    expect(status).to eq(1)
    expect(out.string).to include("QW001")
    expect(out.string).to include("QW002")
  end

  it "emits valid JSON with --json, including both codes for the stuck fixture" do
    status = run(
      "check",
      "--processes", "#{fixtures}/processes_stuck.json",
      "--claimed", "#{fixtures}/claimed_stuck.json",
      "--json"
    )

    expect(status).to eq(1)
    payload = JSON.parse(out.string)
    codes = payload["findings"].map { |f| f["code"] }

    expect(codes).to contain_exactly("QW001", "QW002")
  end

  it "exits 0 with clean JSON output for the clean fixture" do
    status = run(
      "check",
      "--processes", "#{fixtures}/processes_clean.json",
      "--claimed", "#{fixtures}/claimed_clean.json",
      "--json"
    )

    expect(status).to eq(0)
    payload = JSON.parse(out.string)

    expect(payload["findings"]).to eq([])
  end

  it "exits 2 and prints usage when required options are missing" do
    status = run("check")

    expect(status).to eq(2)
    expect(err.string).to include("usage:")
  end

  it "exits 2 for an unknown command" do
    status = run("bogus")

    expect(status).to eq(2)
    expect(err.string).to include("usage:")
  end
end
