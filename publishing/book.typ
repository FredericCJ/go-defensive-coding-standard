// SPDX-FileCopyrightText: 2026 FredericCJ
// SPDX-License-Identifier: MPL-2.0

#let navy = rgb("152f47")
#let teal = rgb("00695e")
#let muted = rgb("475c6b")
#let rule = rgb("cbd7df")
#let paper = rgb("f1f5f7")
#let blue = rgb("194f86")
#let mono = "Source Code Pro"
#let palette = (plain: navy, keyword: rgb("6c3593"), builtin: teal,
  string: rgb("075c50"), numeric: rgb("904012"), operator: rgb("904012"),
  function: blue, comment: muted)
#let running = state("running", "Contents")
#let eyebrow(body, ink: teal) = text(size: 9pt, weight: 700, tracking: .65pt, fill: ink, upper(body))
#set page(paper: "a4", margin: (x: 18mm, top: 20mm, bottom: 19mm),
  header: context {
    eyebrow("GDCS")
    h(1fr)
    let heads = query(<running-title>).filter(it => it.location().page() == here().page())
    text(size: 9pt, weight: 600, fill: muted, if heads.len() > 0 {heads.first().value} else {running.get()})
    line(length: 100%, stroke: .65pt + teal)
  },
  footer: context {
    line(length: 100%, stroke: .5pt + rule)
    text(size: 9pt, fill: muted)[#editionmark #h(1fr) © 2026 FredericCJ   ·   MPL-2.0 #h(1fr) *#counter(page).display()*]
  })
#set text(font: "Source Sans 3", size: 11pt, fill: navy, lang: "en", hyphenate: false)
#set par(leading: .63em, spacing: 1.02em)
#show link: set text(fill: teal)
#show raw: set text(font: mono, size: 9.5pt, fill: blue)
#show heading.where(level: 1): it => block(above: 0pt, below: 12pt, sticky: true, text(size: 25pt, weight: 700, it.body))
#show heading.where(level: 2): it => block(above: 17pt, below: 10pt, sticky: true, text(size: 16pt, weight: 700, it.body))
#show heading.where(level: 3): it => block(above: 14pt, below: 8pt, sticky: true, text(size: 13pt, weight: 600, fill: teal, it.body))
#let chapter(title) = {
  pagebreak(weak: true)
  running.update(title)
  [#metadata(title) <running-title>]
  heading(level: 1, title)
}
#let item(marker, body) = block(above: 7pt, below: 7pt,
  grid(columns: (19pt, 1fr), text(weight: 600, fill: teal, marker), body))
#let gridtable(cols, ..cells) = {
  set text(size: 10pt)
  set par(leading: .53em)
  let count = if type(cols) == array {cols.len()} else {cols}
  table(columns: cols, inset: (x: 5pt, y: 6pt), stroke: (rest: none, bottom: .45pt + rule),
    fill: (_, y) => if y == 0 {paper},
    table.header(..cells.pos().slice(0, count).map(c => strong(c))), ..cells.pos().slice(count))
}
#let lookup(id, title, target) = (
  link(label(id), text(font: mono, weight: 600, id)),
  link(label(id), title),
  ..target,
  context link(label(id), str(counter(page).at(label(id)).first())),
)
#let sample(ex, pad: 1) = {
  let (key, shade) = if ex.tone == "bad" {(rgb("952838"), rgb("ffe3e6"))}
    else if ex.tone == "good" {(rgb("096048"), rgb("d4f3e7"))}
    else {(blue, rgb("eef6ff"))}
  set text(size: 10pt)
  set par(leading: 4.8pt * pad)
  let rows = ()
  for row in ex.rows {
    let color = if row.marked {shade} else {white}
    let bar = if row.marked {2.5pt + key} else {0pt}
    let num = text(font: mono, size: 9pt, fill: if row.marked {key} else {muted}, str(row.n))
    let body = {
      set text(font: mono, size: 9.5pt, ligatures: false)
      for (style, val) in row.tokens {
        text(fill: palette.at(style), weight: if style == "keyword" {600} else {400}, val)
      }
    }
    rows.push(table.cell(fill: color, align: right, stroke: (left: bar, right: .4pt + rule), num))
    rows.push(table.cell(fill: color, body))
  }
  let caption = [#text(fill: key, weight: 700, ex.caption) #h(1fr) #text(fill: muted, ex.language)]
  let note = if ex.note != "" {
    (table.cell(colspan: 2, stroke: (top: .45pt + rule), inset: (x: 8pt, y: 6.7pt * pad), ex.note),)
  } else {()}
  block(stroke: .6pt + rule, width: 100%, above: 12pt * pad, below: 12pt * pad, breakable: false, {
    table(columns: (27pt, 1fr), stroke: none, inset: (x: 6pt, y: 3.05pt * pad),
      table.cell(colspan: 2, inset: (x: 8pt, y: 5.6pt * pad), fill: paper, caption), ..rows, ..note)
  })
}
#let labelbar(name, body, ink: blue, shade: rgb("eef6ff"), pad: 1) = block(
  width: 100%, breakable: false, stroke: (left: 2.6pt + ink), fill: shade,
  inset: (x: 9pt, y: 10pt * pad), above: 12pt * pad, below: 12pt * pad,
  [#text(weight: 700, fill: ink, name) #h(3pt) #body])
#let facts(d, pad) = {
  set text(size: 10pt)
  set par(leading: 5pt * pad)
  let term(value) = table.cell(fill: paper, strong(value))
  let method = if lower(d.verification) == d.analysis {d.verification}
    else {d.verification + " · " + d.analysis}
  table(columns: (64pt, 1fr, 68pt, 1fr), inset: (x: 5pt, y: 6pt * pad),
    stroke: (rest: none, bottom: .45pt + rule, top: .45pt + rule),
    term("Level"), [#d.level · #d.kind], term("Verification"), method,
    term("Scope"), [#d.scope · #d.profiles.join(", ")], term("Deviations"), d.deviation,
    term("Applies to"), table.cell(colspan: 3, d.applicability))
}
#let detail(d, pad) = {
  set par(leading: (.32em + .28em * pad), spacing: 9pt * pad)
  let sub(title) = block(above: 12pt * pad, below: 7pt * pad, sticky: true,
    text(size: 13pt, weight: 700, title))
  facts(d, pad)
  labelbar("Requirement", d.requirement, pad: pad)
  sub("Explanation")
  [#d.rationale #d.gloss]
  for ex in d.examples { sample(ex, pad: pad) }
  block(breakable: false, {
    sub("Verification")
    [#d.evidence]
    if d.extra_checks.len() > 0 {
      [ #h(4pt) *Checks* #h(2pt) #text(size: 9.5pt, font: mono, d.extra_checks.join(", "))]
    }
    labelbar("Limits", d.limitations, ink: rgb("754600"), shade: rgb("fff5dc"), pad: pad)
    set text(size: 10pt)
    [*Risk* #h(4pt) Severity #d.risk.severity  ·  Likelihood #d.risk.likelihood  ·  Repair cost #d.risk.remediation]
    parbreak()
    [*Experiments* #h(2pt) #d.tests.map(id => link(label(id), id)).join(", ")
      #h(8pt) *Sources* #h(2pt) #d.references.map(id => link(label("ref" + id), id)).join(", ")
      #if d.related.len() > 0 {
        [#h(8pt) *See also* #h(2pt) #d.related.map(id => link(label(id), id)).join(", ")]
      }]
  })
}
// Preserve type size. Adjust vertical padding for long requirements and examples.
#let entry(d) = {
  pagebreak(weak: true)
  let title = d.section + "    /    " + d.id
  running.update(title)
  [#metadata(title) <running-title>]
  [#heading(level: 2)[#text(font: mono, size: 15pt, fill: teal, d.id) #h(5pt) #d.title]#label(d.id)]
  context {
    let chosen = detail(d, .58)
    for pad in (1.1, 1, .85, .72) {
      let proof = detail(d, pad)
      if measure(proof, width: 174mm).height < 694pt {
        chosen = proof
        break
      }
    }
    chosen
  }
}
#let cover(name, subtitle, ver, date) = {
  page(margin: 22mm, fill: navy, header: none, footer: none)[
    #set text(fill: white)
    #eyebrow("GDCS    /    Engineering handbook", ink: white)
    #v(11mm)
    #line(length: 19mm, stroke: 4pt + rgb("77dcc7"))
    #v(5mm)
    #set par(leading: 6pt)
    #text(size: 43pt, weight: 700, tracking: -.5pt, name)
    #v(4mm)
    #text(size: 20pt, fill: rgb("77dcc7"), subtitle)
    #v(1fr)
    #align(center)[#image("../assets/gigagopher/gigagopher.svg", width: 105mm,
      alt: "GigaGopher flexes beside a shield with a checkmark.")]
    #v(1fr)
    #text(size: 13pt, weight: 600)[#ver #h(1fr) #date]
    #line(length: 100%, stroke: .6pt + white)
    © 2026 FredericCJ    ·    MPL-2.0
  ]
  outline(depth: 1, title: [Contents])
}

#let practice(intro) = {
  let units = json("lessons.json")
  for (i, unit) in units.enumerate() {
    chapter(unit.title)
    if i == 0 {block(below: 13pt, intro)}
    for ex in unit.exercises {
      block(width: 100%, breakable: false, above: 13pt, below: 12pt, {
        heading(level: 2)[#text(font: mono, size: 14pt, fill: teal, ex.id) #h(4pt) #ex.title]
        text(size: 10pt, weight: 600, fill: muted, ex.method + "   ·   " + ex.rule)
        for box in ex.pair { sample(box, pad: .77) }
        text(size: 10.5pt, ex.reason)
      })
    }
  }
}
