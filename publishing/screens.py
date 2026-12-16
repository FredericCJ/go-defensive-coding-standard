# SPDX-FileCopyrightText: 2026 FredericCJ
# SPDX-License-Identifier: MPL-2.0

"""Check the built site offline in Chromium and capture a PR review gallery."""
import json
import re
from pathlib import Path
from urllib.parse import parse_qs, unquote, urlsplit

from playwright.sync_api import expect, sync_playwright

ORIGIN = "https://handbook.test"
BASE = "/go-defensive-coding-standard/"
PUBLIC = Path("public").resolve()
GALLERY = Path("build/review/screens")
RULES = json.loads(Path("build/hugo/data/rules.json").read_text())
EDITION = RULES["path"] + "/"
REFERENCE = "v3.0.0/"
PAGES = ("", "standard", "directives", "err-06", "src-06", "gov-04", "mem-10",
         "experiments", "conformity", "security", "memory", "lineage")


def serve(route):
    """Keep the Pages base path and a secure clipboard context without a live server."""
    url = urlsplit(route.request.url)
    if url.netloc != "handbook.test" or not url.path.startswith(BASE):
        route.abort()
        return
    name = unquote(url.path.removeprefix(BASE))
    path = (PUBLIC / name).resolve()
    if not path.is_relative_to(PUBLIC):
        route.abort()
        return
    if path.is_dir():
        path /= "index.html"
    if name == "previous-home.html":
        path = Path("build/previous-home.html")
    if path.is_file():
        route.fulfill(path=path)
    else:
        route.fulfill(status=404, body=name)


def open_page(page, path):
    response = page.goto(ORIGIN + BASE + path)
    if not response.ok:
        raise ValueError(response.url)
    page.evaluate("document.fonts.ready")
    expect(page.locator("h1")).to_have_count(1)


def luminance(rgb):
    channels = [int(n) / 255 for n in re.findall(r"\d+", rgb)]
    if len(channels) != 3:
        raise ValueError(f"Expected opaque sRGB color, found {rgb}")
    linear = [x / 12.92 if x <= 0.04045 else ((x + 0.055) / 1.055) ** 2.4 for x in channels]
    return sum(x * weight for x, weight in zip(linear, (0.2126, 0.7152, 0.0722)))


def contrast(page):
    """Check the rendered, solid text/background pairs, including marked tokens."""
    pairs = page.evaluate("""() => {
        const colors = new Set();
        const style = node => getComputedStyle(node);
        for (const el of document.querySelectorAll("body *")) {
            if (!el.checkVisibility()) continue;
            const text = [...el.childNodes].some(n => n.nodeType === 3 && n.data.trim());
            if (!text && !el.matches("select,input")) continue;
            let parent = el;
            while (style(parent).backgroundColor === "rgba(0, 0, 0, 0)") parent = parent.parentElement;
            const bg = style(parent).backgroundColor;
            colors.add(style(el).color + "|" + bg);
            if (el.matches("input[placeholder]"))
                colors.add(getComputedStyle(el, "::placeholder").color + "|" + bg);
        }
        return [...colors];
    }""")
    for pair in pairs:
        dark, light = sorted(map(luminance, pair.split("|")))
        ratio = (light + 0.05) / (dark + 0.05)
        if ratio < 4.5:
            raise ValueError(f"{page.url} contrast {ratio:.3f} on {pair}")


def review(page, width, theme):
    page.set_viewport_size({"width": width, "height": 900})
    page.emulate_media(color_scheme=theme)
    for name in PAGES:
        path = EDITION + name + "/" if name else ""
        open_page(page, path)
        contrast(page)
        extent = page.evaluate("document.documentElement.scrollWidth")
        if extent > width:
            raise ValueError(f"{path} at {width}px ({theme}) overflows to {extent}px")
        clipping = page.locator(".listing .source").evaluate_all("""rows => rows
            .filter(r => r.scrollWidth > r.clientWidth + 1).map(r => r.textContent)""")
        if clipping:
            raise ValueError(f"{path} at {width}px clips code {clipping}")
        if name == "directives":
            # Reserve the select arrow and native inset as well as CSS padding.
            clipped = page.locator("#filters select").evaluate_all("""controls => {
                const ctx = document.createElement("canvas").getContext("2d");
                return controls.filter(field => {
                    const css = getComputedStyle(field);
                    ctx.font = css.font;
                    const room = field.clientWidth - parseFloat(css.paddingLeft)
                        - parseFloat(css.paddingRight) - 24;
                    return [...field.options].some(o => ctx.measureText(o.text).width > room);
                }).map(field => field.name);
            }""")
            if clipped:
                raise ValueError(f"Clipped catalogue options at {width}px in {clipped}")
        if name == "err-06":
            verify_article(page)
        if not name:
            paper = page.evaluate("getComputedStyle(document.body).backgroundColor")
            if (luminance(paper) < 0.5) != (theme == "dark"):
                raise ValueError(f"Expected {theme} mode, found {paper}")
            expect(page.locator(".grid a")).to_have_count(len(RULES["chapters"]))
            if not page.locator(".hero img").evaluate("img => img.naturalWidth > 0 && !!img.alt"):
                raise ValueError("Missing mascot or alternative text")
        if width == 1280 and theme == "light" and name in ("", "directives", "err-06"):
            capture(page, "after-" + (name or "home"), full=name != "directives")
        if (width, theme, name) in ((390, "light", "err-06"), (1280, "dark", "err-06"),
                                     (390, "dark", ""), (768, "light", "directives")):
            capture(page, f"{name or 'home'}-{width}-{theme}", full=name != "directives")
    print(f"Checked layout and text contrast on {len(PAGES)} views at {width}px in {theme} mode")


def capture(page, name, full=True):
    page.screenshot(path=GALLERY / (name + ".png"), full_page=full, animations="disabled")


def verify_article(page):
    expect(page.locator(".listing figcaption strong")).to_have_text(["Noncompliant", "Compliant"])
    expect(page.locator(".facts th[scope=row]")).to_have_count(5)
    fonts = page.evaluate("""() => Array.from(document.fonts)
        .filter(f => f.status === 'loaded').map(f => f.family.replace(/[^a-z0-9]/gi, ''))""")
    for family in ("SourceSans3", "SourceCodePro"):
        if family not in fonts:
            raise ValueError(f"{family} was not loaded. Browser reported {fonts}")
    # Marking must cover the complete row, even when the text wraps.
    lines = page.locator(".listing .marked").evaluate_all("""rows => rows.map(row => ({
        width: row.getBoundingClientRect().width,
        available: row.closest("pre").clientWidth,
        color: getComputedStyle(row).backgroundColor,
        tabs: getComputedStyle(row.querySelector(".source")).tabSize
    }))""")
    if len(lines) != 4 or any(row["width"] < row["available"] - 1 or
                              row["color"] == "rgba(0, 0, 0, 0)" or row["tabs"] != "8"
                              for row in lines):
        raise ValueError(f"Incorrect line emphasis or tab width at {page.viewport_size}: {lines}")


def interactions(page):
    open_page(page, "")
    page.keyboard.press("Tab")
    expect(page.get_by_role("link", name="Skip to content")).to_be_focused()
    page.keyboard.press("Enter")
    expect(page).to_have_url(ORIGIN + BASE + "#main")
    page.locator('.grid a[href$="?chapter=ERR"]').click()
    catalogue = page.locator(".entry:visible")
    expect(catalogue).to_have_count(len(RULES["chapters"]["ERR"]["ids"]))
    filters = {"Level": "Required", "Verification": "Partial", "Profile": "baseline"}
    for label, value in filters.items():
        page.get_by_role("combobox", name=label, exact=True).select_option(value)
    page.get_by_role("searchbox", name="Search").fill("typed nil")
    expect(page.locator("#count")).to_have_text("1 directive")
    expect(catalogue).to_have_attribute("data-id", "ERR-06")
    query = parse_qs(urlsplit(page.url).query)
    if query != {"chapter": ["ERR"], "q": ["typed nil"], "level": ["Required"],
                 "method": ["Partial"], "profile": ["baseline"]}:
        raise ValueError(query)
    page.evaluate("document.fonts.ready")
    page.reload()
    expect(catalogue).to_have_count(1)
    page.get_by_role("combobox", name="Level", exact=True).select_option("Mandatory")
    expect(page.locator("#count")).to_have_text("0 directives")
    page.get_by_role("button", name="Reset").click()
    expect(catalogue).to_have_count(len(RULES["directives"]))
    page.evaluate("document.fonts.ready")
    page.get_by_role("link", name="ERR-06", exact=True).click()
    expect(page.locator("h1")).to_contain_text("Typed nil")
    cases = json.loads(Path("standard/illustrations/ERR.json").read_text())["ERR-06"]
    for side in ("bad", "good"):
        button = page.locator(f".listing.{side} button")
        button.press("Enter")
        expect(button).to_have_text("Copied")
        if page.evaluate("navigator.clipboard.readText()") != cases[side]["code"]:
            raise ValueError(f"Clipboard altered the {side} example")
    page.locator('.paging a[href="../err-05/"]').click()
    expect(page.locator("h1")).to_contain_text("ERR-05")
    page.evaluate("document.fonts.ready")


def main():
    GALLERY.mkdir(parents=True, exist_ok=True)
    errors = []
    with sync_playwright() as driver:
        browser = driver.chromium.launch()
        page = browser.new_page(viewport={"width": 1280, "height": 900}, color_scheme="light")
        page.context.grant_permissions(["clipboard-read", "clipboard-write"], origin=ORIGIN)
        page.route("**/*", serve)
        page.on("pageerror", lambda e: errors.append(str(e)))
        page.on("requestfailed", lambda req: errors.append((req.url, req.failure)))
        page.on("response", lambda res: errors.append(res.url) if res.status >= 400 else None)
        for name in ("home", "directives", "err-06"):
            open_page(page, "previous-home.html" if name == "home" else REFERENCE + name + "/")
            capture(page, "before-" + name, full=name != "directives")
        for width in (1280, 768, 390, 320):
            for theme in ("light", "dark"):
                review(page, width, theme)
        interactions(page)
        page.set_viewport_size({"width": 1280, "height": 900})
        interactions(page)
        # A twofold text size must preserve access to the long requirement and listings.
        open_page(page, EDITION + "mem-10/")
        page.add_style_tag(content="html { font-size: 200% }")
        if page.evaluate("document.documentElement.scrollWidth > innerWidth"):
            raise ValueError("Horizontal overflow at 200% text size")
        expect(page.locator(".listing")).to_have_count(2)
        # Core reading and navigation must survive disabled scripting.
        reader = browser.new_page(java_script_enabled=False)
        reader.route("**/*", serve)
        open_page(reader, EDITION + "directives/")
        expect(reader.locator("#filters")).to_be_hidden()
        expect(reader.locator(".entry:visible")).to_have_count(len(RULES["directives"]))
        reader.get_by_role("link", name="ERR-06", exact=True).click()
        expect(reader.locator(".listing")).to_have_count(2)
        expect(reader.locator(".listing button").first).to_be_hidden()
        browser.close()
    if errors:
        raise ValueError(errors)
    print("Verified keyboard navigation, filters, deep links, copying and static fallback")


if __name__ == "__main__":
    main()
