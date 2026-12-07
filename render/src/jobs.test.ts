import { describe, expect, it } from "vitest";
import { Jobs, withTimeout } from "./jobs.ts";

describe("Jobs", () => {
  it("never runs more than the limit at once", async () => {
    const jobs = new Jobs(2);
    let active = 0;
    let peak = 0;
    const work = async () => {
      active += 1;
      peak = Math.max(peak, active);
      await new Promise((resolve) => setTimeout(resolve, 10));
      active -= 1;
    };
    await Promise.all(Array.from({ length: 6 }, () => jobs.run(work)));
    expect(peak).toBe(2);
  });

  it("times out", async () => {
    await expect(withTimeout(new Promise(() => undefined), 10)).rejects.toThrow("too long");
  });
});
