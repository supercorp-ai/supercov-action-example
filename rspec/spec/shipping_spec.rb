require_relative "spec_helper"
require_relative "../lib/shipping"

RSpec.describe Shipping do
  it "charges standard" do
    expect(Shipping.cost(2, false)).to eq(9)
  end

  it "doubles express" do
    expect(Shipping.cost(2, true)).to eq(18)
  end

  it "charges members standard" do
    expect(Shipping.cost(2, false, member: true)).to eq(9)
  end
end
