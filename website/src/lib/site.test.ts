import { describe, expect, it } from "vitest";
import { siteName } from "./site";

describe("siteName", () => {
  it("is shop-pop", () => {
    expect(siteName).toBe("shop-pop");
  });
});
