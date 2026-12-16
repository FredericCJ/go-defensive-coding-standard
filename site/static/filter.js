// SPDX-FileCopyrightText: 2026 FredericCJ
// SPDX-License-Identifier: MPL-2.0

const form = document.querySelector('#filters');
const [query, chapter, level, method] = form.elements;
const entries = [...document.querySelectorAll('.entry')];
chapter.value = new URLSearchParams(location.search).get('chapter') || '';
function filter() {
  let count = 0;
  for (const entry of entries) {
    const d = entry.dataset;
    entry.hidden = !(d.id.startsWith(chapter.value)
      && (!level.value || level.value === d.level)
      && (!method.value || method.value === d.method)
      && entry.textContent.toLowerCase().includes(query.value.trim().toLowerCase()));
    if (!entry.hidden) count++;
  }
  document.querySelector('#count').textContent = count + ' directives';
}
form.addEventListener('input', filter);
form.addEventListener('submit', event => event.preventDefault());
filter();
