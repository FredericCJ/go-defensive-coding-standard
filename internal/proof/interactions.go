// SPDX-FileCopyrightText: 2026 FredericCJ
// SPDX-License-Identifier: MPL-2.0

package proof

import (
	"context"
	"fmt"
	"time"

	"github.com/chromedp/cdproto/cdp"
	"github.com/chromedp/cdproto/emulation"
	"github.com/chromedp/cdproto/page"
	"github.com/chromedp/chromedp"
	"github.com/chromedp/chromedp/kb"
)

func wait(ctx context.Context, condition string) error {
	ok, err := chromedp.Run(ctx, chromedp.Poll[bool](condition, chromedp.WithPollingTimeout(5*time.Second)))
	if err != nil {
		return fmt.Errorf("waiting for %s: %w", condition, err)
	}
	if !ok {
		return fmt.Errorf("unmet condition %s", condition)
	}
	return nil
}

func follow(ctx context.Context, selector string) error {
	run, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	_, err := chromedp.Run(run, chromedp.WaitEvent(page.LoadEventFired, nil, chromedp.Click(chromedp.CSS(selector))))
	if err != nil {
		return fmt.Errorf("navigation via %s: %w", selector, err)
	}
	return nil
}

func (data *model) interactions(ctx context.Context, home, edition string) error {
	if err := openPage(ctx, home); err != nil {
		return err
	}
	if err := chromedp.Do(ctx, chromedp.KeyEvent(kb.Tab)); err != nil {
		return err
	}
	if err := verify(ctx, `document.activeElement.classList.contains('skip')`); err != nil {
		return err
	}
	if err := chromedp.Do(ctx, chromedp.KeyEvent(kb.Enter)); err != nil {
		return err
	}
	if err := wait(ctx, `location.hash === '#main'`); err != nil {
		return err
	}
	if err := follow(ctx, `.grid a[href$="?chapter=ERR"]`); err != nil {
		return err
	}
	const count = `document.querySelectorAll('.entry:not([hidden])').length === `
	expected := fmt.Sprint(len(data.Chapters["ERR"].IDs))
	if err := verify(ctx, count+expected); err != nil {
		return err
	}
	// During a preview the landing page links to the stable edition. Exercise
	// the new catalogue directly in both cases.
	if err := openPage(ctx, edition+"directives/?chapter=ERR"); err != nil {
		return err
	}
	if err := verify(ctx, count+expected); err != nil {
		return err
	}
	if err := verify(ctx, `(() => {
  const wanted = {level:"Required", method:"Partial", profile:"baseline", q:"typed nil"};
  for (const [name,value] of Object.entries(wanted)) {
    const field = document.querySelector('[name="'+name+'"]');
    field.value = value;
    field.dispatchEvent(new Event("input", {bubbles:true}));
  }
  const query = new URLSearchParams(location.search);
  return query.size === 5 && query.get("chapter") === "ERR" &&
   Object.entries(wanted).every(([key,v])=>query.get(key)===v) &&
   document.getElementById("count").textContent === "1 directive" &&
   document.querySelector(".entry:not([hidden])").dataset.id === "ERR-06";
 })()`); err != nil {
		return err
	}
	if err := chromedp.Do(ctx, chromedp.Reload()); err != nil {
		return err
	}
	if err := verify(ctx, count+"1"); err != nil {
		return err
	}
	if err := verify(ctx, `(() => {
    const level = document.querySelector('[name="level"]');
    level.value = "Mandatory";
    level.dispatchEvent(new Event("input",{bubbles:true}));
    return document.getElementById("count").textContent === "0 directives";
 })()`); err != nil {
		return err
	}
	if err := chromedp.Do(ctx, chromedp.Click(chromedp.CSS("#filters button[type=reset]"))); err != nil {
		return err
	}
	if err := wait(ctx, count+fmt.Sprint(len(data.Directives))); err != nil {
		return err
	}
	if err := follow(ctx, ".entry[data-id=ERR-06] th a"); err != nil {
		return err
	}
	if err := verify(ctx, `document.querySelector('h1').textContent.includes("Typed nil")`); err != nil {
		return err
	}
	if err := data.copyExamples(ctx); err != nil {
		return err
	}
	if err := follow(ctx, `.paging a[href="../err-05/"]`); err != nil {
		return err
	}
	return verify(ctx, `document.querySelector("h1").textContent.includes("ERR-05")`)
}

func (data *model) copyExamples(ctx context.Context) error {
	for _, d := range data.Directives {
		if d.ID != "ERR-06" {
			continue
		}
		if len(d.Examples) != 2 {
			return fmt.Errorf("incomplete ERR-06 illustrations")
		}
		for _, ex := range d.Examples {
			if ex.Tone != "bad" && ex.Tone != "good" {
				return fmt.Errorf("invalid variant")
			}
			selector := ".listing." + ex.Tone + " button"
			if err := chromedp.Do(ctx, chromedp.Focus(chromedp.CSS(selector)), chromedp.KeyEvent(kb.Enter)); err != nil {
				return err
			}
			if err := wait(ctx, `document.querySelector("`+selector+`").textContent === "Copied"`); err != nil {
				return err
			}
			code, err := chromedp.Run(ctx, chromedp.Evaluate[string]("navigator.clipboard.readText()", chromedp.EvalAwaitPromise))
			if err != nil {
				return err
			}
			if code != ex.source(false) {
				return fmt.Errorf("clipboard changed the %s example", ex.Tone)
			}
		}
		return nil
	}
	return fmt.Errorf("missing ERR-06")
}

func (data *model) reader(ctx context.Context, edition string) error {
	if err := openPage(ctx, edition+"mem-10/"); err != nil {
		return err
	}
	if err := verify(ctx, `(() => {
  document.documentElement.style.fontSize = "200%";
  return document.documentElement.scrollWidth <= innerWidth && document.querySelectorAll(".listing").length === 2;
 })()`); err != nil {
		return err
	}
	if err := chromedp.Do(ctx, chromedp.Func(func(call context.Context, target *chromedp.Target) error {
		_, err := cdp.Call(call, target, emulation.SetScriptExecutionDisabled, emulation.SetScriptExecutionDisabledParams{Value: true})
		return err
	})); err != nil {
		return err
	}
	if err := chromedp.Do(ctx, chromedp.Navigate(edition+"directives/")); err != nil {
		return err
	}
	if err := verify(ctx, `document.querySelector('#filters').hidden && document.querySelectorAll('.entry:not([hidden])').length === `+fmt.Sprint(len(data.Directives))); err != nil {
		return err
	}
	if err := follow(ctx, ".entry[data-id=ERR-06] th a"); err != nil {
		return err
	}
	return verify(ctx, `document.querySelectorAll('.listing button[hidden]').length === 2`)
}
