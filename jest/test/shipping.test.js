const { shipping } = require("../src/shipping");

test("standard", () => {
  expect(shipping(2, false)).toBe(9);
});

test("express doubles", () => {
  expect(shipping(2, true)).toBe(18);
});
