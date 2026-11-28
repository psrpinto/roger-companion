package update

import (
	"context"
	"errors"
	"net/http"
	"os"
	"sync"
	"time"
)

const (
	// Interval is how often automatic checks run.
	Interval = 24 * time.Hour
	// startDelay keeps the first automatic check from slowing down launch.
	startDelay = 10 * time.Second
	// poll is how often Run looks at the clock. Timers don't run while the
	// computer sleeps, so a single 24 h timer could fire days late.
	poll = time.Hour
)

// Result is the outcome of a check. Staged is the update ready to apply, or
// nil if there's none. Err wraps ErrNoInfo when there's no update information,
// and ErrVerification when an update was discarded.
type Result struct {
	Staged *Staged
	Err    error
}

// Updater checks for updates and stages them.
type Updater struct {
	Checker *Checker
	// Dir is where updates are staged.
	Dir string
	// AppName names the executable or app bundle in the packages.
	AppName string

	// mu keeps checks from running at the same time, since they share Dir.
	mu sync.Mutex
}

// CheckAndStage checks for a newer release and stages it. When there's none,
// it removes any update staged earlier, which can only be for an older or the
// running version.
func (u *Updater) CheckAndStage(ctx context.Context) Result {
	u.mu.Lock()
	defer u.mu.Unlock()
	m, err := u.Checker.Check(ctx)
	if err != nil {
		return Result{Err: err}
	}
	if m == nil {
		if err := os.RemoveAll(u.Dir); err != nil {
			return Result{Err: err}
		}
		return Result{}
	}
	s, err := Stage(ctx, u.Checker.HTTP, m, u.Dir, u.AppName)
	return Result{Staged: s, Err: err}
}

// Pending returns the update a check staged earlier, e.g. before the app was
// relaunched, or nil if there's none newer than the running version.
func (u *Updater) Pending() *Staged {
	u.mu.Lock()
	defer u.mu.Unlock()
	return findStaged(u.Dir, u.AppName, u.Checker.Current)
}

// Schedule runs automatic checks.
type Schedule struct {
	Now          func() time.Time
	LastCheck    func() time.Time
	SetLastCheck func(time.Time)
	// Enabled reports whether automatic checks are on; nil means they are.
	Enabled func() bool
	// OnResult receives the result of each check, from Run's goroutine.
	OnResult func(Result)
}

// Run checks shortly after it starts and then every Interval, counting from
// the last check, until ctx is done.
func (u *Updater) Run(ctx context.Context, s Schedule) {
	timer := time.NewTimer(startDelay)
	defer timer.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-timer.C:
		}
		if (s.Enabled == nil || s.Enabled()) && due(s.Now(), s.LastCheck()) {
			r := u.CheckNow(ctx, s)
			if ctx.Err() != nil {
				return
			}
			s.OnResult(r)
		}
		timer.Reset(poll)
	}
}

// CheckNow checks for a newer release and stages it, and records the time
// of a check that got an answer with s.SetLastCheck.
func (u *Updater) CheckNow(ctx context.Context, s Schedule) Result {
	now := s.Now()
	r := u.CheckAndStage(ctx)
	if ctx.Err() == nil && completed(r.Err) {
		s.SetLastCheck(now)
	}
	return r
}

// due reports whether an automatic check is due. A last check in the future
// means the clock was changed, so it's due too.
func due(now, last time.Time) bool {
	return last.IsZero() || now.Sub(last) >= Interval || now.Before(last)
}

// completed reports whether a check got an answer. Network and server errors
// are retried at the next poll instead of waiting a whole interval.
func completed(err error) bool {
	var se *statusError
	switch {
	case err == nil, errors.Is(err, ErrNoInfo), errors.Is(err, ErrVerification):
		return true
	case errors.As(err, &se) && se.code < http.StatusInternalServerError:
		return true
	default:
		return false
	}
}
