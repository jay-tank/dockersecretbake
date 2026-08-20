require "spec_helper"

RSpec.describe QueueWatchdog::Finding do
  it "exposes code, job_id, process_id, message" do
    finding = described_class.new(code: "QW001", job_id: 42, process_id: 1, message: "stale")

    expect(finding.code).to eq("QW001")
    expect(finding.job_id).to eq(42)
    expect(finding.process_id).to eq(1)
    expect(finding.message).to eq("stale")
  end

  it "converts to a plain hash" do
    finding = described_class.new(code: "QW002", job_id: 7, process_id: 2, message: "hung")

    expect(finding.to_h).to eq(
      code: "QW002",
      job_id: 7,
      process_id: 2,
      message: "hung"
    )
  end
end
