module Shipping
  def self.cost(weight, express)
    raise ArgumentError, "weight must be positive" if weight <= 0

    cost = 5 + weight * 2
    cost *= 2 if express
    cost
  end
end
