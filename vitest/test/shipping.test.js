import { expect, test } from "vitest";
import { shipping } from "../src/shipping.js";

test("standard", () => {
  expect(shipping(2, false)).toBe(9);
});

test("express doubles", () => {
  expect(shipping(2, true)).toBe(18);
});

test("members pay standard", () => {
  expect(shipping(2, false, true)).toBe(9);
});
