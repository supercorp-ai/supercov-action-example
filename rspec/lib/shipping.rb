module Shipping
  def self.cost(weight, express, member: false)
    raise ArgumentError, "weight must be positive" if weight <= 0

    return 40 if weight >= 50

    cost = 5 + weight * 2
    cost *= 2 if express
    cost -= 3 if member && express
    cost
  end
end
