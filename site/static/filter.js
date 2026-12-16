/* SPDX-FileCopyrightText: 2026 FredericCJ
   SPDX-License-Identifier: MPL-2.0 */
"use strict";

const resources = document.querySelector(".resources");
if (resources && matchMedia("(max-width:920px)").matches) resources.open = false;

const form = document.querySelector("#filters");
if (form) {
  form.hidden = false;
  const controls = [...form.querySelectorAll("input,select")];
  const items = [...document.querySelectorAll(".entry")].map(row => ({
    row, text: [row.textContent, row.dataset.find, row.dataset.profile].join(" ").toLowerCase()
  }));
  const params = new URLSearchParams(location.search);
  for (const field of controls) field.value = params.get(field.name) || "";
  function filter() {
    const [q, chapter, level, method, profile] = controls.map(f => f.value.trim());
    let count = 0;
    for (const {row, text} of items) {
      const d = row.dataset;
      row.hidden = !(d.id.startsWith(chapter) && (!level || level === d.level)
        && (!method || method === d.method) && (!profile || d.profile.split(" ").includes(profile))
        && text.includes(q.toLowerCase()));
      if (!row.hidden) count++;
    }
    document.getElementById("count").textContent = count + (count === 1 ? " directive" : " directives");
    const url = new URL(location.href);
    for (const {name, value} of controls) {
      if (value) url.searchParams.set(name, value);
      else url.searchParams.delete(name);
    }
    history.replaceState(null, "", url);
  }
  form.addEventListener("input", filter);
  form.addEventListener("reset", () => setTimeout(filter, 0));
  form.addEventListener("submit", event => event.preventDefault());
  filter();
}

for (const box of document.querySelectorAll(".listing")) {
  const button = box.querySelector("button");
  if (!navigator.clipboard) continue;
  button.hidden = false;
  button.setAttribute("aria-live", "polite");
  button.addEventListener("click", async () => {
    const text = [...box.querySelectorAll(".source")].map(s => s.textContent).join("\n");
    try {
      await navigator.clipboard.writeText(text);
      button.textContent = "Copied";
    } catch {
      button.textContent = "Select text to copy";
    }
    setTimeout(() => { button.textContent = "Copy"; }, 2500);
  });
}
