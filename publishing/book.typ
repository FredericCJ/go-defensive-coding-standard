// SPDX-FileCopyrightText: 2026 FredericCJ
// SPDX-License-Identifier: MPL-2.0

#let navy = rgb("112c46")
#let teal = rgb("006960")
#let shade = rgb("edf5f4")
#let muted = rgb("536878")
#set page(paper: "a4", margin: (x: 21mm, top: 23mm, bottom: 22mm),
  header: context if counter(page).get().first() > 1 {
    text(size: 8pt, fill: teal, weight: "bold", tracking: 0.8pt)[GDCS   /   GO DEFENSIVE CODING STANDARD]
    line(length: 100%, stroke: 0.5pt + teal)
  },
  footer: context if counter(page).get().first() > 1 {
    text(size: 8.5pt, fill: muted)[© 2026 FredericCJ   ·   MPL-2.0 #h(1fr) #counter(page).display()]
  })
#set text(font: "Libertinus Serif", size: 10.8pt, fill: navy, lang: "en")
#set par(leading: 0.55em, spacing: 0.75em)
#show link: set text(fill: teal)
#show raw: set text(size: 0.9em, fill: teal)
#show heading.where(level: 1): it => {
  pagebreak(weak: true)
  block(above: 0pt, below: 13pt, sticky: true, text(size: 22pt, weight: "bold", it.body))
}
#show heading.where(level: 2): it => block(above: 14pt, below: 6pt, sticky: true,
  text(size: 14pt, fill: teal, weight: "bold", it.body))
#let sample(body) = block(fill: shade, width: 100%, inset: 10pt, radius: 3pt,
  text(font: "DejaVu Sans Mono", size: 8.2pt, body))
#let item(marker, body) = block(above: 0.42em, below: 0.42em, grid(columns: (12pt, 1fr), marker, body))
#let gridtable(cols, ..cells) = {
  set text(size: 9.4pt)
  table(columns: cols, inset: 5pt, stroke: none,
    fill: (_, row) => if row == 0 { rgb("cfe6e2") } else if calc.even(row) { shade },
    table.header(..cells.pos().slice(0, cols)), ..cells.pos().slice(cols))
}
#let cover(name, subtitle, ver) = {
  page(margin: 23mm, fill: navy, header: none, footer: none)[
    #set text(fill: white)
    #text(12pt, weight: "bold", tracking: 1pt)[GDCS    /    ENGINEERING HANDBOOK]
    #v(15mm)
    #line(length: 19mm, stroke: 4pt + rgb("77dcc7"))
    #v(6mm)
    #for part in name.split("\n") { text(39pt, weight: "bold", part); linebreak() }
    #v(8mm)
    #text(19pt, fill: rgb("77dcc7"), subtitle)
    #v(1fr)
    #align(center)[
      #image("../assets/gigagopher/gigagopher.svg", width: 109mm,
        alt: "GigaGopher, the GDCS mascot, flexes beside a shield with a checkmark.")
    ]
    #v(1fr)
    #text(13pt)[Edition #ver   ·   December 2026]
    #line(length: 100%, stroke: 0.5pt + white)
    © 2026 FredericCJ    ·    MPL-2.0
  ]
  outline(depth: 1, title: [Contents])
}
