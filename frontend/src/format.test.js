import { expect, test } from "vitest";
import { formatCourse } from "./format.js";

test("formats a course", () => {
  expect(formatCourse({ name: "DevOps", weeks: 16 })).toBe("DevOps (16 weeks)");
});
