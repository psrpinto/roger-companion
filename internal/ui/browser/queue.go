package browser

import (
	"context"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/lang"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"

	"github.com/psrpinto/roger-companion/internal/files"
)

// job is a copy waiting or under way.
type job struct {
	from *pane
	path string
	to   *pane
	dir  string
}

// name is the name of what the job copies.
func (j job) name() string {
	return j.from.fs.Base(j.path)
}

// queue copies one thing at a time, and shows how far it has got under the
// panes, with the copies waiting. It's only used on the UI goroutine.
type queue struct {
	view    *fyne.Container
	waiting []job
	// cancel stops the copy under way, or is nil.
	cancel context.CancelFunc

	running       *fyne.Container
	title, detail *widget.Label
	// sizes says how much the copy under way has copied.
	sizes   string
	bar     *widget.ProgressBar
	failed  *fyne.Container
	problem *widget.Label
}

func newQueue() *queue {
	q := &queue{
		title:   widget.NewLabel(""),
		detail:  widget.NewLabel(""),
		bar:     widget.NewProgressBar(),
		problem: widget.NewLabel(""),
	}
	q.title.Truncation = fyne.TextTruncateEllipsis
	q.problem.Wrapping = fyne.TextWrapWord
	q.problem.Importance = widget.DangerImportance
	cancel := widget.NewButton(lang.L("Cancel"), q.stop)
	q.running = container.NewBorder(nil, nil, nil, cancel, container.NewVBox(q.title, q.bar, q.detail))
	dismiss := widget.NewButtonWithIcon("", theme.CancelIcon(), func() { q.failed.Hide() })
	dismiss.Importance = widget.LowImportance
	q.failed = container.NewBorder(nil, nil, nil, dismiss, q.problem)
	q.running.Hide()
	q.failed.Hide()
	q.view = container.NewVBox(q.failed, q.running)
	return q
}

// add copies j once the copies before it are done.
func (q *queue) add(j job) {
	q.waiting = append(q.waiting, j)
	if q.cancel == nil {
		q.next()
	} else {
		q.showDetail()
	}
}

// next starts the next copy waiting, if there's one.
func (q *queue) next() {
	if len(q.waiting) == 0 {
		q.running.Hide()
		return
	}
	j := q.waiting[0]
	q.waiting = q.waiting[1:]
	ctx, cancel := context.WithCancel(context.Background())
	q.cancel = cancel
	q.title.SetText(lang.L("Copying {{.Name}} to {{.Place}}", map[string]any{"Name": j.name(), "Place": j.to.place}))
	q.bar.SetValue(0)
	q.sizes = ""
	q.showDetail()
	q.running.Show()
	go func() {
		err := files.Copy(ctx, j.from.fs, j.path, j.to.fs, j.dir, func(p files.Progress) {
			do(func() { q.progress(p) })
		})
		do(func() { q.done(j, err) })
	}()
}

// progress shows how far the copy under way has got.
func (q *queue) progress(p files.Progress) {
	switch {
	case p.Bytes > 0:
		q.bar.SetValue(float64(p.BytesDone) / float64(p.Bytes))
	case p.Files > 0:
		q.bar.SetValue(float64(p.FilesDone) / float64(p.Files))
	}
	sizes := lang.L("{{.Done}} of {{.Total}}", map[string]any{"Done": formatSize(p.BytesDone), "Total": formatSize(p.Bytes)})
	if p.Files > 1 {
		sizes = lang.L("{{.Done}} of {{.Total}} files, {{.Sizes}}", map[string]any{"Done": p.FilesDone, "Total": p.Files, "Sizes": sizes})
	}
	q.sizes = sizes
	q.showDetail()
}

// showDetail says how much the copy under way has copied, and how many
// copies are waiting.
func (q *queue) showDetail() {
	text := q.sizes
	if n := len(q.waiting); n > 0 {
		more := lang.L("{{.Count}} more waiting", map[string]any{"Count": n})
		if text == "" {
			text = more
		} else {
			text += " · " + more
		}
	}
	q.detail.SetText(text)
}

// done ends job j, which ended with err, and starts the next.
func (q *queue) done(j job, err error) {
	q.cancel()
	q.cancel = nil
	switch {
	case err == nil:
	case files.ProblemOf(err) == files.Cancelled:
	default:
		q.problem.SetText(describe(lang.L("Couldn't copy {{.Name}} to {{.Place}}.", map[string]any{"Name": j.name(), "Place": j.to.place}), err))
		q.failed.Show()
	}
	// Even a failed copy may have copied something.
	if j.to.dir == j.dir {
		j.to.load(j.dir, j.name())
	}
	q.next()
}

// stop cancels the copy under way and those waiting.
func (q *queue) stop() {
	q.waiting = nil
	if q.cancel != nil {
		q.cancel()
	}
}
