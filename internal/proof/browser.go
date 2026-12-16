// SPDX-FileCopyrightText: 2026 FredericCJ
// SPDX-License-Identifier: MPL-2.0

package proof

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"net"
	"net/http"
	"os"
	"slices"
	"strings"
	"time"

	"github.com/chromedp/cdproto/browser"
	"github.com/chromedp/cdproto/cdp"
	"github.com/chromedp/cdproto/emulation"
	"github.com/chromedp/cdproto/network"
	"github.com/chromedp/cdproto/runtime"
	"github.com/chromedp/chromedp"

	"github.com/FredericCJ/go-defensive-coding-standard/v4/internal/host"
)

// Restrict the browser to a loopback server exposing the generated public tree.
// Serve the older comparison page separately without exposing build inputs.
func (data *model) browser(ctx context.Context) (err error) {
	public, err := os.OpenRoot("public")
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, public.Close()) }()
	older, err := host.Read("build/previous-home.html")
	if err != nil {
		return err
	}
	var listen net.ListenConfig
	listener, err := listen.Listen(ctx, "tcp", "127.0.0.1:0")
	if err != nil {
		return err
	}
	origin := "http://" + listener.Addr().String()
	mux := http.NewServeMux()
	mux.Handle("GET "+base, http.StripPrefix(strings.TrimSuffix(base, "/"), http.FileServerFS(public.FS())))
	mux.HandleFunc("GET "+base+"previous-home.html", func(w http.ResponseWriter, r *http.Request) {
		http.ServeContent(w, r, "previous-home.html", time.Time{}, bytes.NewReader(older))
	})
	mux.HandleFunc("GET /favicon.ico", func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusNoContent) })
	server := http.Server{
		Handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Security-Policy", "default-src 'self'; style-src 'self' 'unsafe-inline'; connect-src 'none'; object-src 'none'")
			mux.ServeHTTP(w, r)
		}),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      10 * time.Second,
		IdleTimeout:       15 * time.Second,
	}
	stopped := make(chan error, 1)
	go func() { stopped <- server.Serve(listener) }()
	defer func() {
		err = errors.Join(err, server.Close())
		if serveErr := <-stopped; !errors.Is(serveErr, http.ErrServerClosed) {
			err = errors.Join(err, serveErr)
		}
	}()
	return data.inspect(ctx, origin)
}

func (data *model) inspect(ctx context.Context, origin string) error {
	options := slices.Clone(chromedp.DefaultExecAllocatorOptions[:])
	options = append(options, chromedp.Flag("host-resolver-rules", "MAP * ~NOTFOUND, EXCLUDE 127.0.0.1"))
	if path := os.Getenv("GDCS_CHROME"); path != "" {
		options = append(options, chromedp.ExecPath(path))
	}
	allocator, stop := chromedp.NewExecAllocator(ctx, options...)
	defer stop()
	tab, closeTab := chromedp.NewContext(allocator)
	defer closeTab()
	run, cancel := context.WithTimeout(tab, 3*time.Minute)
	defer cancel()
	failures := make(chan error, 1)
	if err := chromedp.Listen(run, func(event any) {
		var problem error
		switch item := event.(type) {
		case *network.EventResponseReceived:
			if item.Response != nil && item.Response.Status >= 400 {
				problem = fmt.Errorf("%d %s", item.Response.Status, item.Response.URL)
			}
		case *network.EventLoadingFailed:
			if !item.Canceled {
				problem = fmt.Errorf("loading failure: %s", item.ErrorText)
			}
		case *runtime.EventExceptionThrown:
			problem = fmt.Errorf("browser error: %+v", item.ExceptionDetails)
		}
		if problem != nil {
			select {
			case failures <- problem:
			default:
			}
		}
	}); err != nil {
		return err
	}
	if err := data.visit(run, origin); err != nil {
		return err
	}
	select {
	case err := <-failures:
		return err
	default:
		return nil
	}
}

func viewport(ctx context.Context, width int64, theme string) error {
	return chromedp.Do(ctx, chromedp.EmulateViewport(width, 900), chromedp.Func(func(call context.Context, target *chromedp.Target) error {
		_, err := cdp.Call(call, target, emulation.SetEmulatedMedia, emulation.SetEmulatedMediaParams{Features: []*emulation.MediaFeature{{Name: "prefers-color-scheme", Value: theme}}})
		return err
	}))
}

func openPage(ctx context.Context, url string) error {
	run, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()
	if err := chromedp.Do(run, chromedp.Navigate(url)); err != nil {
		return fmt.Errorf("open %s: %w", url, err)
	}
	return verify(run, `document.fonts.ready.then(() => document.querySelectorAll("h1").length === 1)`)
}

func verify(ctx context.Context, expression string) error {
	ok, err := chromedp.Run(ctx, chromedp.Evaluate[bool](expression, chromedp.EvalAwaitPromise))
	if err != nil {
		return err
	}
	if !ok {
		return fmt.Errorf("browser assertion failed: %s", expression)
	}
	return nil
}

func screenshot(ctx context.Context, name string, full bool) error {
	action := chromedp.CaptureScreenshot()
	if full {
		action = chromedp.FullScreenshot(100)
	}
	raw, err := chromedp.Run(ctx, action)
	if err != nil {
		return err
	}
	return host.Write(gallery+name+".png", raw)
}

func (data *model) visit(ctx context.Context, origin string) error {
	if err := chromedp.Do(ctx, chromedp.Func(func(call context.Context, target *chromedp.Target) error {
		version, err := cdp.Call(call, target, browser.GetVersion, cdp.Empty{})
		if err != nil {
			return err
		}
		data.chrome = version.Product
		return nil
	})); err != nil {
		return err
	}
	home := origin + base
	edition := home + data.Path + "/"
	if err := viewport(ctx, 1280, "light"); err != nil {
		return err
	}
	for _, name := range []string{"home", "directives", "err-06"} {
		path := "v3.0.0/" + name + "/"
		if name == "home" {
			path = "previous-home.html"
		}
		if err := openPage(ctx, home+path); err != nil {
			return err
		}
		if err := screenshot(ctx, "before-"+name, name != "directives"); err != nil {
			return err
		}
	}
	for _, width := range []int64{1280, 768, 390, 320} {
		for _, theme := range []string{"light", "dark"} {
			if err := data.review(ctx, home, edition, width, theme); err != nil {
				return fmt.Errorf("%dpx %s: %w", width, theme, err)
			}
		}
	}
	if err := clipboard(ctx, origin); err != nil {
		return err
	}
	for _, width := range []int64{320, 1280} {
		if err := viewport(ctx, width, "light"); err != nil {
			return err
		}
		if err := data.interactions(ctx, home, edition); err != nil {
			return fmt.Errorf("%dpx interactions: %w", width, err)
		}
	}
	return data.reader(ctx, edition)
}

func clipboard(ctx context.Context, origin string) error {
	return chromedp.Do(ctx, chromedp.Func(func(call context.Context, target *chromedp.Target) error {
		for _, name := range []string{"clipboard-read", "clipboard-write"} {
			_, err := cdp.Call(call, target, browser.SetPermission, browser.SetPermissionParams{
				Permission: &browser.PermissionDescriptor{Name: name, AllowWithoutSanitization: true}, Origin: origin, Setting: browser.PermissionSettingGranted,
			})
			if err != nil {
				return err
			}
		}
		return nil
	}))
}
