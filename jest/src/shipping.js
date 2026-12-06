function shipping(weight, express) {
  if (weight <= 0) {
    throw new Error("weight must be positive");
  }
  let cost = 5 + weight * 2;
  if (express) {
    cost *= 2;
  }
  return cost;
}
module.exports = { shipping };
