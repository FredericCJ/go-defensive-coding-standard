// SPDX-FileCopyrightText: 2026 FredericCJ
// SPDX-License-Identifier: MPL-2.0

package proof

import (
	"context"
	"fmt"
	"math"
	"strconv"
	"strings"

	"github.com/chromedp/chromedp"
)

type view struct {
	Colors   []string `json:"colors"`
	Paper    string   `json:"paper"`
	Overflow bool     `json:"overflow"`
	Clipped  bool     `json:"clipped"`
	Options  []string `json:"options"`
	Chapters int      `json:"chapters"`
	Mascot   bool     `json:"mascot"`
}

const attributes = `(() => {
 const colors = new Set(), style = el => getComputedStyle(el);
 const visible = el => el.checkVisibility();
 for (const el of document.querySelectorAll("body *")) {
   if (!visible(el)) continue;
   const text = [...el.childNodes].some(n => n.nodeType === 3 && n.data.trim());
   if (!text && !el.matches("select,input")) continue;
   let parent = el;
   while (style(parent).backgroundColor === "rgba(0, 0, 0, 0)") parent = parent.parentElement;
   const bg = style(parent).backgroundColor;
   colors.add(style(el).color + "|" + bg);
   if (el.matches("input[placeholder]"))
     colors.add(getComputedStyle(el, "::placeholder").color + "|" + bg);
 }
 const ctx = document.createElement("canvas").getContext("2d");
 const options = [...document.querySelectorAll("#filters select")].filter(field => {
   const css = style(field);
   ctx.font = css.font;
   const room = field.clientWidth - parseFloat(css.paddingLeft) - parseFloat(css.paddingRight) - 24;
   return [...field.options].some(o => ctx.measureText(o.text).width > room);
 });
 const mascot = document.querySelector(".hero img");
 return {
   colors: [...colors], paper: style(document.body).backgroundColor,
   overflow: document.documentElement.scrollWidth > innerWidth,
   clipped: [...document.querySelectorAll(".listing .source")].some(line => line.scrollWidth > line.clientWidth + 1),
   options: options.map(o => o.name), chapters: document.querySelectorAll(".grid a").length,
   mascot: !!(mascot && mascot.naturalWidth > 0 && mascot.alt)
 };
})()`

const article = `(() => {
 const fonts = Array.from(document.fonts).filter(f => f.status === "loaded").map(f => f.family.replace(/[^a-z0-9]/gi,""));
 const lines = [...document.querySelectorAll(".listing .marked")];
 return [...document.querySelectorAll(".listing figcaption strong")].map(e => e.textContent).join() === "Noncompliant,Compliant" &&
 document.querySelectorAll(".facts th[scope=row]").length === 5 &&
 fonts.includes("SourceCodePro") && fonts.includes("SourceSans3") &&
 lines.length === 4 && lines.every(row =>
   row.getBoundingClientRect().width >= row.closest("pre").clientWidth - 1 &&
   getComputedStyle(row).backgroundColor !== "rgba(0, 0, 0, 0)" &&
   getComputedStyle(row.querySelector(".source")).tabSize === "8"
 );
})()`

func luminance(rgb string) (float64, error) {
	values := strings.Split(strings.TrimSuffix(strings.TrimPrefix(rgb, "rgb("), ")"), ", ")
	if len(values) != 3 {
		return 0, fmt.Errorf("expected opaque sRGB color %q", rgb)
	}
	var light float64
	for i, w := range [3]float64{0.2126, 0.7152, 0.0722} {
		n, err := strconv.ParseUint(values[i], 10, 8)
		if err != nil {
			return 0, err
		}
		c := float64(n) / 255
		if c <= 0.04045 {
			light += w * c / 12.92
		} else {
			light += w * math.Pow((c+0.055)/1.055, 2.4)
		}
	}
	return light, nil
}

func contrast(pair string) error {
	fg, bg, ok := strings.Cut(pair, "|")
	if !ok {
		return fmt.Errorf("missing color pair")
	}
	a, err := luminance(fg)
	if err != nil {
		return err
	}
	b, err := luminance(bg)
	if err != nil {
		return err
	}
	ratio := (max(a, b) + 0.05) / (min(a, b) + 0.05)
	if ratio < 4.5 {
		return fmt.Errorf("text contrast %.3f for %s", ratio, pair)
	}
	return nil
}

func (data *model) review(ctx context.Context, home, edition string, width int64, theme string) error {
	if err := viewport(ctx, width, theme); err != nil {
		return err
	}
	names := []string{"home", "standard", "directives", "err-06", "src-06", "gov-04", "mem-10", "experiments", "conformity", "security", "memory", "lineage"}
	for _, name := range names {
		url := edition + name + "/"
		if name == "home" {
			url = home
		}
		if err := openPage(ctx, url); err != nil {
			return err
		}
		pageView, err := chromedp.Run(ctx, chromedp.Evaluate[view](attributes))
		if err != nil {
			return err
		}
		if pageView.Overflow || pageView.Clipped || len(pageView.Options) > 0 {
			return fmt.Errorf("%s: layout overflow or clipped options %v", name, pageView.Options)
		}
		if len(pageView.Colors) == 0 {
			return fmt.Errorf("no visible text on %s", name)
		}
		for _, pair := range pageView.Colors {
			if err = contrast(pair); err != nil {
				return fmt.Errorf("%s: %w", name, err)
			}
		}
		if name == "home" {
			light, lightErr := luminance(pageView.Paper)
			if lightErr != nil {
				return lightErr
			}
			if (light < 0.5) != (theme == "dark") || !pageView.Mascot || pageView.Chapters != len(data.Chapters) {
				return fmt.Errorf("invalid homepage theme, chapter count or mascot")
			}
		}
		if name == "err-06" {
			if err = verify(ctx, article); err != nil {
				return err
			}
		}
		if width == 1280 && theme == "light" && (name == "home" || name == "directives" || name == "err-06") {
			if err = screenshot(ctx, "after-"+name, name != "directives"); err != nil {
				return err
			}
		}
		shot := fmt.Sprintf("%s-%d-%s", name, width, theme)
		switch shot {
		case "err-06-390-light", "err-06-1280-dark", "home-390-dark", "directives-768-light":
			if err = screenshot(ctx, shot, name != "directives"); err != nil {
				return err
			}
		}
	}
	return nil
}
