function shipping(weight, express, member = false) {
  if (weight <= 0) {
    throw new Error("weight must be positive");
  }
  if (weight >= 50) {
    return 40;
  }
  let cost = 5 + weight * 2;
  if (express) {
    cost *= 2;
  }
  if (member && express) {
    cost -= 3;
  }
  return cost;
}
module.exports = { shipping };
