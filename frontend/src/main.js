import { formatCourse } from "./format.js";

const list = document.getElementById("courses");

fetch("/api/courses")
  .then((r) => r.json())
  .then((courses) => {
    list.replaceChildren(
      ...courses.map((c) => {
        const li = document.createElement("li");
        li.textContent = formatCourse(c);
        return li;
      })
    );
  })
  .catch(() => (list.textContent = "Backend not reachable"));
