package activity

import (
	"context"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/slobbe/appimage-manager/internal/app"
	"golang.org/x/sys/unix"
)

const refreshInterval = 100 * time.Millisecond

var spinnerFrames = []string{"⠋", "⠙", "⠹", "⠸", "⠼", "⠴", "⠦", "⠧", "⠇", "⠏"}

type Reporter struct {
	w            io.Writer
	colorEnabled bool
	done         chan struct{}
	wg           sync.WaitGroup

	mu      sync.Mutex // protects task state and terminal writes together
	stopped bool
	tasks   []*task
	lines   int
	frame   int
}

// NewReporter expects the caller to enable activity only for interactive stderr.
func NewReporter(w io.Writer, enabled, colorEnabled bool) *Reporter {
	r := &Reporter{w: w, colorEnabled: colorEnabled, stopped: !enabled}
	if enabled {
		r.done = make(chan struct{})
		r.wg.Go(r.run)
	}
	return r
}

func (r *Reporter) Start(_ context.Context, activity app.Activity) app.ActivityTask {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.stopped {
		return app.NoopActivityTask{}
	}
	t := &task{reporter: r, activity: activity, started: time.Now()}
	r.tasks = append(r.tasks, t)
	return t
}

// Wait stops rendering and clears the display before the caller prints results.
func (r *Reporter) Wait() {
	r.mu.Lock()
	if !r.stopped {
		r.stopped = true
		close(r.done)
		r.tasks = nil
		r.renderLocked()
	}
	r.mu.Unlock()
	r.wg.Wait()
}

func (r *Reporter) run() {
	ticker := time.NewTicker(refreshInterval)
	defer ticker.Stop()
	for {
		select {
		case <-r.done:
			return
		case <-ticker.C:
			r.mu.Lock()
			r.renderLocked()
			r.mu.Unlock()
		}
	}
}

func (r *Reporter) renderLocked() {
	var frame strings.Builder
	if r.lines > 0 {
		// The cursor stays on the last row, not on a blank line below it.
		frame.WriteByte('\r')
		if r.lines > 1 {
			fmt.Fprintf(&frame, "\x1b[%dA", r.lines-1)
		}
		frame.WriteString("\x1b[J")
	}
	if len(r.tasks) > 0 {
		width := terminalWidth(r.w)
		now := time.Now()
		spinner := spinnerFrames[r.frame%len(spinnerFrames)]
		if r.colorEnabled {
			spinner = "\x1b[36m" + spinner + "\x1b[0m"
		}
		for i, t := range r.tasks {
			if i > 0 {
				frame.WriteString("\r\n")
			}
			frame.WriteString(t.line(width, spinner, now))
		}
		r.frame++
	}
	r.lines = len(r.tasks)
	if frame.Len() > 0 {
		io.WriteString(r.w, frame.String())
	}
}

func terminalWidth(w io.Writer) int {
	if file, ok := w.(*os.File); ok {
		size, err := unix.IoctlGetWinsize(int(file.Fd()), unix.TIOCGWINSZ)
		if err == nil && size.Col > 0 {
			return max(1, int(size.Col)-1)
		}
	}
	return 80
}

func activityTitle(activity app.Activity) string {
	switch activity.Kind {
	case app.ActivityKindCheckingGitHub:
		return "Checking " + activity.Repo + " on GitHub"
	case app.ActivityKindIntegrating:
		return "Installing " + filepath.Base(activity.Path)
	case app.ActivityKindRemoving:
		return "Removing " + activity.AppID
	case app.ActivityKindCheckingUpdates:
		return "Checking for updates"
	case app.ActivityKindWaiting:
		return "Updating aim"
	case app.ActivityKindDownloading:
		if activity.AppID != "" {
			return "[" + activity.AppID + "] Downloading " + activity.AssetName
		}
		return "Downloading " + activity.AssetName
	default:
		return "Working"
	}
}

type task struct {
	reporter *Reporter
	activity app.Activity
	started  time.Time
	current  int64
	message  string
	finished bool
}

func (t *task) line(width int, spinner string, now time.Time) string {
	label := activityTitle(t.activity)
	if t.message != "" {
		label += " - " + t.message
	}
	label = strings.Map(func(r rune) rune {
		if unicode.IsControl(r) {
			return ' '
		}
		return r
	}, label)

	var prefix, suffix string
	if total := t.activity.Total; total > 0 {
		percent := int(100 * float64(t.current) / float64(total))
		suffix = fmt.Sprintf(" %3d%%", percent)
		if width <= len(suffix) {
			return fit(strings.TrimSpace(suffix), width)
		}
		width -= len(suffix)
	} else {
		if width <= 2 {
			return spinner
		}
		prefix = spinner + " "
		width -= 2 // ANSI color sequences do not occupy columns.
	}

	if t.activity.Unit == app.ActivityUnitBytes {
		amount := formatBytes(float64(t.current))
		if t.activity.Total > 0 {
			amount += "/" + formatBytes(float64(t.activity.Total))
		}
		var speed string
		if elapsed := now.Sub(t.started); elapsed > 0 && t.current > 0 {
			speed = "  " + formatBytes(float64(t.current)/elapsed.Seconds()) + "/s"
		}
		// Keep the task identifiable before adding optional transfer details.
		const minLabel = 12
		if width >= minLabel+len(speed) {
			suffix += speed
			width -= len(speed)
		}
		if width >= minLabel+2+len(amount) {
			suffix = "  " + amount + suffix
			width -= 2 + len(amount)
		}
	}
	return prefix + fit(label, width) + suffix
}

func fit(s string, width int) string {
	if utf8.RuneCountInString(s) <= width {
		return s
	}
	return string([]rune(s)[:width-1]) + "…"
}

func formatBytes(n float64) string {
	if n < 1024 {
		return fmt.Sprintf("%.0f B", n)
	}
	units := [...]string{"KiB", "MiB", "GiB", "TiB"}
	n /= 1024
	i := 0
	for n >= 1024 && i < len(units)-1 {
		n /= 1024
		i++
	}
	return fmt.Sprintf("%.1f %s", n, units[i])
}

func (t *task) Message(message string) {
	t.reporter.mu.Lock()
	defer t.reporter.mu.Unlock()
	if !t.finished {
		t.message = message
	}
}

func (t *task) Advance(delta int64) {
	t.reporter.mu.Lock()
	defer t.reporter.mu.Unlock()
	t.setLocked(t.current + delta)
}

func (t *task) Set(current int64) {
	t.reporter.mu.Lock()
	defer t.reporter.mu.Unlock()
	t.setLocked(current)
}

func (t *task) setLocked(current int64) {
	if t.finished {
		return
	}
	t.current = max(0, current)
	if t.activity.Total > 0 {
		t.current = min(t.current, t.activity.Total)
	}
}

func (t *task) Done(string) { t.finish() }
func (t *task) Fail(error)  { t.finish() }

func (t *task) finish() {
	r := t.reporter
	r.mu.Lock()
	defer r.mu.Unlock()
	if t.finished || r.stopped {
		return
	}
	t.finished = true
	i := slices.Index(r.tasks, t)
	r.tasks = slices.Delete(r.tasks, i, i+1)
	// A prompt may follow immediately, before the next refresh.
	if r.lines > 0 {
		r.renderLocked()
	}
}
