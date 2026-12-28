package activity

import (
	"bytes"
	"errors"
	"strings"
	"sync"
	"testing"
	"testing/synctest"
	"time"
	"unicode/utf8"

	"github.com/slobbe/appimage-manager/internal/app"
)

func tick() {
	synctest.Wait()
	time.Sleep(refreshInterval)
	synctest.Wait()
}

func TestDisabledAndShortTasksAreSilent(t *testing.T) {
	for _, enabled := range []bool{false, true} {
		synctest.Test(t, func(t *testing.T) {
			var out bytes.Buffer
			r := NewReporter(&out, enabled, true)
			task := r.Start(t.Context(), app.Activity{})
			if !enabled {
				tick()
			}
			task.Done("finished")
			tick()
			r.Wait()
			if out.Len() != 0 {
				t.Fatalf("enabled=%v: unexpected output %q", enabled, out.String())
			}
		})
	}
}

func TestSpinnerClearsBeforePromptAndResults(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		var out bytes.Buffer
		r := NewReporter(&out, true, true)
		check := r.Start(t.Context(), app.Activity{Kind: app.ActivityKindCheckingUpdates})
		tick()
		if got := out.String(); got != "\x1b[36m⠋\x1b[0m Checking for updates" {
			t.Fatalf("first frame = %q", got)
		}
		out.Reset()
		check.Done("done")
		out.WriteString("Continue?\n")
		tick()
		if got := out.String(); got != "\r\x1b[JContinue?\n" {
			t.Fatalf("prompt = %q", got)
		}

		active := r.Start(t.Context(), app.Activity{})
		tick()
		if !strings.Contains(out.String(), "Working") {
			t.Fatal("reporter did not resume after prompt")
		}
		out.Reset()
		before := time.Now()
		r.Wait()
		if time.Since(before) != 0 {
			t.Fatal("Wait delayed results")
		}
		out.WriteString("result\n")
		active.Done("")
		r.Start(t.Context(), app.Activity{}).Fail(nil)
		r.Wait()
		tick()
		if got := out.String(); got != "\r\x1b[Jresult\n" {
			t.Fatalf("results = %q", got)
		}
	})
}

func TestConcurrentDownloads(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		var out bytes.Buffer
		r := NewReporter(&out, true, false)
		defer r.Wait()
		var wg sync.WaitGroup
		var known, unknown app.ActivityTask
		wg.Go(func() {
			known = r.Start(t.Context(), app.Activity{Kind: app.ActivityKindDownloading, AppID: "one", AssetName: "a", Unit: app.ActivityUnitBytes, Total: 4096})
			known.Set(1024)
			known.Advance(1024)
		})
		wg.Go(func() {
			unknown = r.Start(t.Context(), app.Activity{Kind: app.ActivityKindDownloading, AppID: "two", AssetName: "b", Unit: app.ActivityUnitBytes})
			unknown.Advance(512)
		})
		wg.Wait()
		tick()
		got := out.String()
		if !strings.Contains(got, "[one] Downloading a  2.0 KiB/4.0 KiB  50%  20.0 KiB/s") ||
			!strings.Contains(got, "⠋ [two] Downloading b  512 B  5.0 KiB/s") || strings.Count(got, "\n") != 1 {
			t.Fatalf("downloads = %q", got)
		}
		out.Reset()
		known.Done("complete")
		known.Fail(nil)
		if got := out.String(); !strings.HasPrefix(got, "\r\x1b[1A\x1b[J") || strings.Contains(got, "[one]") || strings.Count(got, "[two]") != 1 {
			t.Fatalf("remaining download = %q", got)
		}
		out.Reset()
		unknown.Fail(errors.New("failed"))
		if got := out.String(); got != "\r\x1b[J" {
			t.Fatalf("failure cleanup = %q", got)
		}
	})
}

func TestNarrowDownloadKeepsPercentage(t *testing.T) {
	now := time.Now()
	task := &task{
		reporter: &Reporter{}, started: now.Add(-time.Second),
		activity: app.Activity{Kind: app.ActivityKindDownloading, AppID: "demo", AssetName: strings.Repeat("é", 80), Unit: app.ActivityUnitBytes, Total: 100},
	}
	task.Set(200)
	if got := task.line(20, "", now); !strings.HasSuffix(got, "… 100%") || utf8.RuneCountInString(got) > 20 {
		t.Fatalf("narrow line = %q", got)
	}
	task.Advance(-200)
	if got := task.line(20, "", now); !strings.HasSuffix(got, " 0%") {
		t.Fatalf("negative progress = %q", got)
	}
}
