// Command pr-watch waits on a GitHub pull request or GitLab merge request until
// slopcourier has something to act on, then prints what it saw and exits. Run it
// where `gh` or `glab` is signed in:
//
//	go run <skill dir>/scripts/pr-watch/main.go [flags] <number | url>
//
// An open change request is watched until its checks fail, one of the
// repository's own people or an installed bot posts a review or comment, its
// head moves, it merges or closes, or its checks settle and it is ready or
// blocked. Reviews and comments from anyone else are listed unread. A merged one has the runs or pipelines
// its merge commit started watched until they finish; when they pass, it
// prints a cleanup: line for each leftover of the merge in this checkout and
// deletes nothing. With -commit, so do the runs a pushed or dispatched commit
// started, without a change request:
//
//	go run <skill dir>/scripts/pr-watch/main.go [flags] -commit <full sha>
//
// Optional defaults, self-hosted forge host mappings, and review bot rules live
// in $XDG_CONFIG_HOME/ffss/pr-watch.yaml (else ~/.config/ffss/pr-watch.yaml):
//
//	bot-wait: 5m
//	settle: 1m
//	timeout: 30m
//	forges:
//	  git.example.com: gitlab
//	bots:
//	  review-bot:
//	    pending: 'Review in progress'
//	    ignore: 'No issues found'
//
// Supported top-level duration keys are timeout, interval, settle, appear, and
// bot-wait. Command-line flags override config values. Entries under bots match
// configured non-outsider logins on GitHub or GitLab (including service
// accounts); pending suppresses activity wakeups while keeping pr-watch waiting
// up to bot-wait, and ignore suppresses activity wakeups without waiting.
//
// Exit codes: 0 ready, merged, or runs passed; 1 needs attention; 2 usage or
// forge CLI failure; 3 deadline reached.
package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"net/url"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"
)

const (
	exitDone      = 0
	exitAttention = 1
	exitError     = 2
	exitTimeout   = 3
)

type options struct {
	kind, host, repo          string
	number                    int
	commit                    string
	timeout, interval, settle time.Duration
	appear, botWait           time.Duration
	since                     time.Time
	maxErrors                 int
	bots                      map[string]*botRule
}

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	os.Exit(run(ctx, os.Args[1:], deps{forge: newForge, origin: originURL, config: loadConfig, clock: realClock{}}, os.Stdout, os.Stderr))
}

type deps struct {
	forge  func(kind, host string) forge
	origin func(ctx context.Context) (string, error)
	config func() (watchConfig, string, error)
	clock  clock
}

func newForge(kind, host string) forge {
	if kind == "gitlab" {
		return &glabForge{host: host}
	}
	switch strings.ToLower(host) {
	case "ssh.github.com", "www.github.com":
		host = "github.com"
	}
	return ghForge{host: host}
}

func originURL(ctx context.Context) (string, error) {
	out, err := cli(ctx, "git", "remote", "get-url", "origin")
	return strings.TrimSpace(string(out)), err
}

func run(ctx context.Context, args []string, d deps, stdout, stderr io.Writer) int {
	clock := d.clock
	flags := flag.NewFlagSet("pr-watch", flag.ContinueOnError)
	flags.SetOutput(stderr)
	var opts options
	var since string
	flags.StringVar(&opts.repo, "R", "", "owner/repo or GitLab group/project (default: the URL's, or the origin remote's)")
	flags.StringVar(&opts.kind, "forge", "", "github or gitlab (default: from the URL or the origin remote's host)")
	flags.DurationVar(&opts.timeout, "timeout", 30*time.Minute, "give up and report what is still pending after this long")
	flags.DurationVar(&opts.interval, "interval", 30*time.Second, "time between polls")
	flags.DurationVar(&opts.settle, "settle", time.Minute, "how long finished checks or runs must stay unchanged before they count as settled, so late ones are caught")
	flags.DurationVar(&opts.appear, "appear", 2*time.Minute, "how long to wait for the first check or run to appear")
	flags.DurationVar(&opts.botWait, "bot-wait", 5*time.Minute, "how long to wait for a review bot that is visibly working")
	flags.StringVar(&since, "since", "", "RFC 3339 time; reviews and comments after it count as new (default: now). Pass the previous run's since line")
	flags.StringVar(&opts.commit, "commit", "", "full SHA of a pushed or dispatched commit whose runs to watch, instead of a change request")
	flags.Usage = func() {
		fmt.Fprintln(stderr, "usage: pr-watch [flags] <number | url>\n       pr-watch [flags] -commit <full sha>")
		flags.PrintDefaults()
	}
	if err := flags.Parse(args); err != nil {
		return exitError
	}
	setFlags := map[string]bool{}
	flags.Visit(func(f *flag.Flag) {
		setFlags[f.Name] = true
	})
	var cfg watchConfig
	var configPath string
	if d.config != nil {
		var err error
		if cfg, configPath, err = d.config(); err != nil {
			fmt.Fprintln(stderr, "pr-watch:", err)
			return exitError
		}
		cfg.apply(&opts, setFlags)
	}
	targets := 1
	if opts.commit != "" {
		targets = 0
	}
	if flags.NArg() != targets || opts.interval <= 0 {
		flags.Usage()
		return exitError
	}
	if opts.commit != "" && !fullSHA.MatchString(opts.commit) {
		fmt.Fprintln(stderr, "pr-watch: -commit needs a full SHA, such as from git rev-parse HEAD; forges list nothing for a short one")
		return exitError
	}
	opts.maxErrors = 3
	if opts.kind != "" && opts.kind != "github" && opts.kind != "gitlab" {
		fmt.Fprintln(stderr, "pr-watch: -forge must be github or gitlab")
		return exitError
	}
	if opts.commit == "" {
		if err := parseTarget(flags.Arg(0), &opts); err != nil {
			fmt.Fprintln(stderr, "pr-watch:", err)
			return exitError
		}
	}
	kindOf := func(host string) string {
		if kind, ok := cfg.forges[strings.ToLower(host)]; ok {
			return kind
		}
		return forgeOf(host)
	}
	opts.since = clock.Now().Truncate(time.Second)
	if since != "" {
		t, err := time.Parse(time.RFC3339, since)
		if err != nil {
			fmt.Fprintln(stderr, "pr-watch: -since:", err)
			return exitError
		}
		opts.since = t
	}
	if opts.repo == "" || opts.host == "" {
		remote, err := d.origin(ctx)
		host, repo, ok := parseRemote(remote)
		switch {
		case ok:
			if opts.repo == "" {
				opts.repo = repo
			}
			if opts.host == "" && !(opts.kind == "github" && kindOf(host) == "gitlab") {
				opts.host = host
			}
		case opts.repo == "":
			fmt.Fprintln(stderr, "pr-watch: pass -R or a URL; no origin remote to read:", err)
			return exitError
		}
	}
	if opts.kind == "" {
		opts.kind = kindOf(opts.host)
		if opts.kind == "" {
			fmt.Fprintf(stderr, "pr-watch: can't tell which forge %s is; pass -forge", opts.host)
			if configPath != "" {
				fmt.Fprintf(stderr, " or map it under forges: in %s", configPath)
			}
			fmt.Fprintln(stderr)
			return exitError
		}
	}
	w := &watcher{f: d.forge(opts.kind, opts.host), clock: clock, opts: opts, out: stdout, log: stderr}
	return w.watch(ctx)
}

var (
	fullSHA   = regexp.MustCompile(`^[0-9a-f]{40}([0-9a-f]{24})?$`)
	githubURL = regexp.MustCompile(`^https?://([^/]+)/([^/]+/[^/]+)/pull/(\d+)`)
	gitlabURL = regexp.MustCompile(`^https?://([^/]+)/(.+?)/-/merge_requests/(\d+)`)
	remoteURL = regexp.MustCompile(`^(?:[a-z+]+://)?(?:[^@/]+@)?([^/:]+)(?::\d+)?[:/](.+?)(?:\.git)?/?$`)
)

func parseTarget(arg string, opts *options) error {
	for kind, re := range map[string]*regexp.Regexp{"github": githubURL, "gitlab": gitlabURL} {
		if m := re.FindStringSubmatch(arg); m != nil {
			if opts.kind != "" && opts.kind != kind {
				return fmt.Errorf("-forge %s contradicts the %s URL", opts.kind, kind)
			}
			opts.kind = kind
			if opts.repo == "" {
				opts.repo = m[2]
			}
			opts.host, arg = m[1], m[3]
		}
	}
	n, err := strconv.Atoi(strings.TrimLeft(arg, "#!"))
	if err != nil || n <= 0 {
		return fmt.Errorf("want a change request number or URL, got %q", arg)
	}
	opts.number = n
	return nil
}

func parseRemote(remote string) (host, repo string, ok bool) {
	m := remoteURL.FindStringSubmatch(strings.TrimSpace(remote))
	if m == nil {
		return "", "", false
	}
	return m[1], m[2], true
}

func forgeOf(host string) string {
	switch {
	case host == "" || strings.Contains(host, "github"):
		return "github"
	case strings.Contains(host, "gitlab"):
		return "gitlab"
	}
	return ""
}

type botRule struct {
	pending *regexp.Regexp
	ignore  *regexp.Regexp
}

type watchConfig struct {
	forges   map[string]string
	bots     map[string]*botRule
	timeout  *time.Duration
	interval *time.Duration
	settle   *time.Duration
	appear   *time.Duration
	botWait  *time.Duration
}

func (c watchConfig) apply(opts *options, setFlags map[string]bool) {
	if c.timeout != nil && !setFlags["timeout"] {
		opts.timeout = *c.timeout
	}
	if c.interval != nil && !setFlags["interval"] {
		opts.interval = *c.interval
	}
	if c.settle != nil && !setFlags["settle"] {
		opts.settle = *c.settle
	}
	if c.appear != nil && !setFlags["appear"] {
		opts.appear = *c.appear
	}
	if c.botWait != nil && !setFlags["bot-wait"] {
		opts.botWait = *c.botWait
	}
	if len(c.bots) > 0 {
		opts.bots = c.bots
	}
}

func loadConfig() (watchConfig, string, error) {
	dir := os.Getenv("XDG_CONFIG_HOME")
	if dir == "" || !filepath.IsAbs(dir) {
		home, err := os.UserHomeDir()
		if err != nil {
			return watchConfig{}, "", nil
		}
		dir = filepath.Join(home, ".config")
	}
	path := filepath.Join(dir, "ffss", "pr-watch.yaml")
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return watchConfig{}, path, nil
	}
	if err != nil {
		return watchConfig{}, path, err
	}
	cfg, err := parseConfig(string(data))
	if err != nil {
		return watchConfig{}, path, fmt.Errorf("%s: %w", path, err)
	}
	return cfg, path, nil
}

func stripComment(line string) string {
	var quote byte
	for i := 0; i < len(line); i++ {
		ch := line[i]
		if quote != 0 {
			if quote == '"' && ch == '\\' && i+1 < len(line) {
				i++
				continue
			}
			if quote == '\'' && ch == '\'' && i+1 < len(line) && line[i+1] == '\'' {
				i++
				continue
			}
			if ch == quote {
				quote = 0
			}
			continue
		}
		if ch == '\'' || ch == '"' {
			quote = ch
			continue
		}
		if ch == '#' && (i == 0 || line[i-1] == ' ' || line[i-1] == '\t') {
			return line[:i]
		}
	}
	return line
}

func parseConfig(text string) (watchConfig, error) {
	cfg := watchConfig{
		forges: map[string]string{},
		bots:   map[string]*botRule{},
	}
	section := ""
	botIndent := 0
	currentBot := ""
	for i, raw := range strings.Split(text, "\n") {
		line := strings.TrimRight(stripComment(raw), " \t\r")
		if strings.TrimSpace(line) == "" {
			continue
		}
		trimmed := strings.TrimLeft(line, " \t")
		indent := len(line) - len(trimmed)
		rawKey, rawValue, ok := strings.Cut(trimmed, ":")
		if !ok {
			return watchConfig{}, fmt.Errorf("line %d: want key: value", i+1)
		}
		key, err := unquoteScalar(strings.TrimSpace(rawKey))
		if err != nil {
			return watchConfig{}, fmt.Errorf("line %d: %w", i+1, err)
		}
		value, err := unquoteScalar(strings.TrimSpace(rawValue))
		if err != nil {
			return watchConfig{}, fmt.Errorf("line %d: %w", i+1, err)
		}
		if indent == 0 {
			section, botIndent, currentBot = "", 0, ""
			switch {
			case key == "forges" && value == "":
				section = "forges"
			case key == "bots" && value == "":
				section = "bots"
			default:
				if err := setConfigDuration(&cfg, key, value); err != nil {
					return watchConfig{}, fmt.Errorf("line %d: %w", i+1, err)
				}
			}
			continue
		}
		switch section {
		case "forges":
			if value != "github" && value != "gitlab" {
				return watchConfig{}, fmt.Errorf("line %d: %s must map to github or gitlab, got %q", i+1, key, value)
			}
			cfg.forges[strings.ToLower(key)] = value
		case "bots":
			if botIndent == 0 {
				botIndent = indent
			}
			switch {
			case indent < botIndent:
				return watchConfig{}, fmt.Errorf("line %d: inconsistent indentation under bots:", i+1)
			case indent == botIndent:
				if value != "" && value != "{}" {
					return watchConfig{}, fmt.Errorf("line %d: bot %s must open a mapping or be {}", i+1, key)
				}
				currentBot = strings.ToLower(key)
				if cfg.bots[currentBot] == nil {
					cfg.bots[currentBot] = &botRule{}
				}
			default:
				if currentBot == "" {
					return watchConfig{}, fmt.Errorf("line %d: indented bot rule before bot name", i+1)
				}
				re, err := regexp.Compile(value)
				if err != nil {
					return watchConfig{}, fmt.Errorf("line %d: %s.%s: %w", i+1, currentBot, key, err)
				}
				switch key {
				case "pending":
					cfg.bots[currentBot].pending = re
				case "ignore":
					cfg.bots[currentBot].ignore = re
				default:
					return watchConfig{}, fmt.Errorf("line %d: unknown bot key %q; supported keys are pending and ignore", i+1, key)
				}
			}
		default:
			return watchConfig{}, fmt.Errorf("line %d: indented entry outside forges: or bots:", i+1)
		}
	}
	return cfg, nil
}

func setConfigDuration(cfg *watchConfig, key, value string) error {
	var target **time.Duration
	switch key {
	case "timeout":
		target = &cfg.timeout
	case "interval":
		target = &cfg.interval
	case "settle":
		target = &cfg.settle
	case "appear":
		target = &cfg.appear
	case "bot-wait":
		target = &cfg.botWait
	default:
		return fmt.Errorf("unknown key %q; supported keys are forges, bots, timeout, interval, settle, appear, and bot-wait", key)
	}
	d, err := time.ParseDuration(value)
	if err != nil {
		return fmt.Errorf("%s: %w", key, err)
	}
	if d < 0 || (key == "interval" && d <= 0) {
		return fmt.Errorf("%s must be positive, got %q", key, value)
	}
	*target = &d
	return nil
}

func unquoteScalar(s string) (string, error) {
	if s == "" {
		return "", nil
	}
	switch s[0] {
	case '\'':
		if len(s) < 2 || s[len(s)-1] != '\'' {
			return "", fmt.Errorf("unterminated single-quoted scalar %q", s)
		}
		inner := s[1 : len(s)-1]
		var out strings.Builder
		for i := 0; i < len(inner); i++ {
			if inner[i] == '\'' {
				if i+1 < len(inner) && inner[i+1] == '\'' {
					out.WriteByte('\'')
					i++
					continue
				}
				return "", fmt.Errorf("unescaped single quote in %q", s)
			}
			out.WriteByte(inner[i])
		}
		return out.String(), nil
	case '"':
		if len(s) < 2 || s[len(s)-1] != '"' {
			return "", fmt.Errorf("unterminated double-quoted scalar %q", s)
		}
		inner := s[1 : len(s)-1]
		var out strings.Builder
		for i := 0; i < len(inner); i++ {
			if inner[i] != '\\' {
				out.WriteByte(inner[i])
				continue
			}
			if i+1 >= len(inner) {
				return "", fmt.Errorf("trailing backslash in %q", s)
			}
			i++
			switch inner[i] {
			case '\\', '"', '/', ' ':
				out.WriteByte(inner[i])
			case '0':
				out.WriteByte(0)
			case 'a':
				out.WriteByte('\a')
			case 'b':
				out.WriteByte('\b')
			case 't':
				out.WriteByte('\t')
			case 'n':
				out.WriteByte('\n')
			case 'v':
				out.WriteByte('\v')
			case 'f':
				out.WriteByte('\f')
			case 'r':
				out.WriteByte('\r')
			case 'e':
				out.WriteByte(0x1b)
			case 'x', 'u', 'U':
				width := map[byte]int{'x': 2, 'u': 4, 'U': 8}[inner[i]]
				if i+width >= len(inner) {
					return "", fmt.Errorf("short \\%c escape in %q", inner[i], s)
				}
				n, err := strconv.ParseUint(inner[i+1:i+1+width], 16, 32)
				if err != nil {
					return "", fmt.Errorf("invalid \\%c escape in %q: %w", inner[i], s, err)
				}
				out.WriteRune(rune(n))
				i += width
			default:
				return "", fmt.Errorf("unknown escape \\%c in %q", inner[i], s)
			}
		}
		return out.String(), nil
	default:
		return s, nil
	}
}

type pr struct {
	Viewer, URL, State, MergeState string
	MergeDetail                    string
	Base, HeadBranch               string
	Draft                          bool
	Head, MergeCommit              string
	HeadCommitted                  time.Time
	Checks                         []check
	ReviewRequests                 []actor
	Reviews                        []review
	Verdicts                       []review
	Comments                       []comment
	ThreadComments                 []comment
	Threads                        []thread
}

type actor struct {
	Login    string
	Bot      bool
	Outsider bool
}

type check struct {
	Name, Status, Conclusion, URL string
	Required                      bool
}

type review struct {
	Author    actor
	State     string
	Submitted time.Time
	Commit    string
	URL, Body string
}

type comment struct {
	Author  actor
	Created time.Time
	URL     string
	Body    string
}

type thread struct {
	Path     string
	Line     int
	Outdated bool
	Last     comment
}

type workflowRun struct {
	ID                                   int64
	Name, Event, Status, Conclusion, URL string
	Workflow                             string
}

type job struct {
	Name, Conclusion, URL string
}

type forge interface {
	PullRequest(ctx context.Context, repo string, number int) (pr, error)
	BotEyes(ctx context.Context, repo string, number int, since time.Time) ([]string, error)
	Runs(ctx context.Context, repo, sha, branch string) ([]workflowRun, error)
	FailedJobs(ctx context.Context, repo string, runID int64) ([]job, error)
	RateLimitReset(ctx context.Context) (time.Time, error)
}

type clock interface {
	Now() time.Time
	Sleep(ctx context.Context, d time.Duration) error
}

type realClock struct{}

func (realClock) Now() time.Time { return time.Now() }

func (realClock) Sleep(ctx context.Context, d time.Duration) error {
	t := time.NewTimer(d)
	defer t.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-t.C:
		return nil
	}
}

type watcher struct {
	f     forge
	clock clock
	opts  options
	out   io.Writer
	log   io.Writer

	start, deadline time.Time
	head            string
	signature       string
	stableSince     time.Time
	progress        string
}

type verdict struct {
	state   string
	code    int
	reasons []string
}

func (w *watcher) watch(ctx context.Context) int {
	if w.opts.commit != "" {
		return w.watchRuns(ctx, pr{Head: w.opts.commit})
	}
	w.start = w.clock.Now()
	w.deadline = w.start.Add(w.opts.timeout)
	errorsInRow := 0
	var last pr
	var lastPolled time.Time
	for {
		polled := w.clock.Now()
		p, err := w.f.PullRequest(ctx, w.opts.repo, w.opts.number)
		var v *verdict
		if err == nil {
			last, lastPolled = p, polled
			if p.State == "MERGED" {
				return w.watchRuns(ctx, p)
			}
			v, err = w.judge(ctx, p, polled)
			if err == nil {
				errorsInRow = 0
				if v != nil {
					w.report(p, *v, polled)
					return v.code
				}
			}
		}
		if err != nil {
			if code, stop := w.failed(ctx, err, &errorsInRow); stop {
				return code
			}
		}
		if code, stop := w.wait(ctx); stop {
			if code == exitTimeout {
				w.report(last, verdict{state: "timeout", code: exitTimeout, reasons: pendingReasons(last, w.opts)}, lastPolled)
			}
			return code
		}
	}
}

func (w *watcher) failed(ctx context.Context, err error, inRow *int) (int, bool) {
	if isRateLimit(err) && !errors.Is(err, context.Canceled) {
		return w.rateLimited(ctx, err)
	}
	*inRow++
	fmt.Fprintf(w.log, "pr-watch: poll %d/%d failed: %v\n", *inRow, w.opts.maxErrors, err)
	if errors.Is(err, context.Canceled) || *inRow >= w.opts.maxErrors {
		fmt.Fprintln(w.out, "error:", err)
		return exitError, true
	}
	return 0, false
}

const rateLimitWait = time.Minute

func (w *watcher) rateLimited(ctx context.Context, err error) (int, bool) {
	reset, rerr := w.f.RateLimitReset(ctx)
	now := w.clock.Now()
	until := now.Add(rateLimitWait)
	if rerr != nil {
		fmt.Fprintf(w.log, "pr-watch: rate limit reset unknown: %v\n", rerr)
	} else if reset.After(now) {
		until = reset.Add(time.Second)
	}
	if until.After(w.deadline) {
		fmt.Fprintf(w.out, "error: %v; resets at %s, after the deadline\n", err, until.Format(time.RFC3339))
		return exitError, true
	}
	fmt.Fprintf(w.log, "pr-watch: rate limited until %s: %v\n", until.Format("15:04:05"), err)
	if err := w.clock.Sleep(ctx, until.Sub(now)); err != nil {
		fmt.Fprintln(w.out, "error:", err)
		return exitError, true
	}
	return 0, false
}

func (w *watcher) wait(ctx context.Context) (int, bool) {
	left := w.deadline.Sub(w.clock.Now())
	if left <= 0 {
		return exitTimeout, true
	}
	if err := w.clock.Sleep(ctx, min(w.opts.interval, left)); err != nil {
		fmt.Fprintln(w.out, "error:", err)
		return exitError, true
	}
	return 0, false
}

func (w *watcher) note(format string, args ...any) {
	line := fmt.Sprintf(format, args...)
	if line != w.progress {
		w.progress = line
		fmt.Fprintf(w.log, "%s %s\n", w.clock.Now().Format("15:04:05"), line)
	}
}

func (w *watcher) stable(sig string, now time.Time) bool {
	if sig != w.signature || w.stableSince.IsZero() {
		w.signature, w.stableSince = sig, now
	}
	return now.Sub(w.stableSince) >= w.opts.settle
}

var failing = map[string]bool{
	"FAILURE": true, "ERROR": true, "TIMED_OUT": true, "CANCELLED": true,
	"ACTION_REQUIRED": true, "STARTUP_FAILURE": true, "STALE": true,
}

func gating(checks []check) []check {
	var required []check
	for _, c := range checks {
		if c.Required {
			required = append(required, c)
		}
	}
	if len(required) > 0 {
		return required
	}
	return checks
}

func pending(c check) bool {
	return c.Status != "COMPLETED" && c.Status != ""
}

func (w *watcher) judge(ctx context.Context, p pr, now time.Time) (*verdict, error) {
	if w.head == "" {
		w.head = p.Head
	}
	switch {
	case p.State == "CLOSED":
		return &verdict{state: "closed", code: exitAttention, reasons: []string{"closed without merging"}}, nil
	case p.Head != w.head:
		return &verdict{state: "pushed", code: exitAttention, reasons: []string{fmt.Sprintf("head moved %s -> %s", short(w.head), short(p.Head))}}, nil
	}
	if news := newActivity(p, w.opts.since, w.opts.bots); len(news) > 0 {
		return &verdict{state: "activity", code: exitAttention, reasons: news}, nil
	}
	gate := gating(p.Checks)
	var failed, waiting []string
	for _, c := range gate {
		switch {
		case pending(c):
			waiting = append(waiting, c.Name)
		case failing[c.Conclusion]:
			failed = append(failed, c.Name)
		}
	}
	if len(failed) > 0 {
		return &verdict{state: "checks-failed", code: exitAttention, reasons: []string{"failed: " + strings.Join(failed, ", ")}}, nil
	}
	if len(waiting) > 0 {
		w.stable("running", now)
		w.note("waiting on %d/%d checks: %s", len(waiting), len(gate), strings.Join(waiting, ", "))
		return nil, nil
	}
	if p.MergeState == "UNKNOWN" {
		w.note("waiting for the forge to compute the merge state")
		return nil, nil
	}
	var notes []string
	if len(gate) == 0 {
		if now.Sub(w.start) < w.opts.appear {
			w.note("no checks yet")
			return nil, nil
		}
		notes = append(notes, fmt.Sprintf("no checks appeared within %s", w.opts.appear))
	}
	if !w.stable(checkSignature(p.Checks), now) {
		w.note("checks finished; settling for %s", w.opts.settle)
		return nil, nil
	}
	bots, err := w.workingBots(ctx, p)
	if err != nil {
		return nil, err
	}
	if len(bots) > 0 {
		if now.Sub(w.stableSince) < w.opts.botWait {
			w.note("checks settled; waiting on %s", strings.Join(bots, ", "))
			return nil, nil
		}
		notes = append(notes, fmt.Sprintf("still working after %s: %s", w.opts.botWait, strings.Join(bots, ", ")))
	}
	if blockers := blockers(p, w.opts.bots); len(blockers) > 0 {
		return &verdict{state: "blocked", code: exitAttention, reasons: append(blockers, notes...)}, nil
	}
	return &verdict{state: "ready", code: exitDone, reasons: notes}, nil
}

func checkSignature(checks []check) string {
	parts := make([]string, 0, len(checks))
	for _, c := range checks {
		parts = append(parts, c.Name+"="+c.Status+"/"+c.Conclusion)
	}
	sort.Strings(parts)
	return strings.Join(parts, ";")
}

func isNew(at, since time.Time) bool { return !at.Before(since) }

func fromOthers(a actor, viewer string) bool { return a.Login != viewer }

func isBotActor(a actor, bots map[string]*botRule) bool {
	return a.Bot || bots[strings.ToLower(a.Login)] != nil
}

func botCommentPending(c comment, bots map[string]*botRule) bool {
	if c.Author.Outsider {
		return false
	}
	rule := bots[strings.ToLower(c.Author.Login)]
	return rule != nil && rule.pending != nil && rule.pending.MatchString(c.Body)
}

func botCommentPassive(c comment, bots map[string]*botRule) bool {
	if c.Author.Outsider {
		return false
	}
	rule := bots[strings.ToLower(c.Author.Login)]
	if rule == nil {
		return false
	}
	if rule.pending != nil && rule.pending.MatchString(c.Body) {
		return true
	}
	return rule.ignore != nil && rule.ignore.MatchString(c.Body)
}

func newActivity(p pr, since time.Time, bots map[string]*botRule) []string {
	var news []string
	for _, r := range p.Reviews {
		if fromOthers(r.Author, p.Viewer) && !r.Author.Outsider && isNew(r.Submitted, since) {
			news = append(news, fmt.Sprintf("%s reviewed: %s", r.Author.Login, r.State))
		}
	}
	for _, c := range p.Comments {
		if fromOthers(c.Author, p.Viewer) && !c.Author.Outsider && !botCommentPassive(c, bots) && isNew(c.Created, since) {
			news = append(news, c.Author.Login+" commented")
		}
	}
	for _, c := range p.ThreadComments {
		if fromOthers(c.Author, p.Viewer) && !c.Author.Outsider && isNew(c.Created, since) {
			news = append(news, c.Author.Login+" commented in a thread")
		}
	}
	return dedupe(news)
}

func pendingBotsFromComments(p pr, bots map[string]*botRule) []string {
	latest := map[string]comment{}
	for _, c := range p.Comments {
		if c.Author.Outsider {
			continue
		}
		key := strings.ToLower(c.Author.Login)
		if bots[key] == nil {
			continue
		}
		if prev, ok := latest[key]; !ok || !c.Created.Before(prev.Created) {
			latest[key] = c
		}
	}
	var out []string
	for key, c := range latest {
		if c.Created.Before(p.HeadCommitted) || !botCommentPending(c, bots) {
			continue
		}
		superseded := false
		for _, r := range p.Reviews {
			if !r.Author.Outsider && strings.ToLower(r.Author.Login) == key && !r.Submitted.Before(c.Created) && (r.Commit == "" || r.Commit == p.Head) {
				superseded = true
				break
			}
		}
		if !superseded {
			for _, tc := range p.ThreadComments {
				if !tc.Author.Outsider && strings.ToLower(tc.Author.Login) == key && tc.Created.After(c.Created) {
					superseded = true
					break
				}
			}
		}
		if !superseded {
			out = append(out, c.Author.Login)
		}
	}
	sort.Strings(out)
	return out
}

func (w *watcher) workingBots(ctx context.Context, p pr) ([]string, error) {
	var bots []string
	for _, r := range p.ReviewRequests {
		if isBotActor(r, w.opts.bots) {
			bots = append(bots, r.Login)
		}
	}
	bots = append(bots, pendingBotsFromComments(p, w.opts.bots)...)
	eyes, err := w.f.BotEyes(ctx, w.opts.repo, w.opts.number, p.HeadCommitted)
	if err != nil {
		return nil, err
	}
	bots = append(bots, eyes...)
	return dedupe(bots), nil
}

func blockers(p pr, bots map[string]*botRule) []string {
	var out []string
	if p.Draft {
		out = append(out, "draft")
	}
	if n := len(p.Threads); n > 0 {
		out = append(out, fmt.Sprintf("%d unresolved thread(s)", n))
	}
	for _, r := range p.Verdicts {
		if r.State == "CHANGES_REQUESTED" && !r.Author.Outsider {
			out = append(out, r.Author.Login+" requested changes")
		}
	}
	for _, r := range p.ReviewRequests {
		if !isBotActor(r, bots) {
			out = append(out, "review requested from "+r.Login)
		}
	}
	switch p.MergeState {
	case "DIRTY":
		out = append(out, "merge conflicts")
	case "BEHIND":
		out = append(out, "branch is behind its base")
	case "BLOCKED":
		if p.MergeDetail != "" {
			out = append(out, "merge blocked: "+p.MergeDetail)
		} else {
			out = append(out, "merge blocked by repository rules (a required review or check)")
		}
	}
	return out
}

func pendingReasons(p pr, opts options) []string {
	var waiting []string
	for _, c := range gating(p.Checks) {
		if pending(c) {
			waiting = append(waiting, c.Name)
		}
	}
	reasons := []string{"deadline " + opts.timeout.String() + " reached"}
	if len(waiting) > 0 {
		reasons = append(reasons, "still running: "+strings.Join(waiting, ", "))
	}
	if p.MergeState == "UNKNOWN" {
		reasons = append(reasons, "merge state still unknown")
	}
	return append(reasons, blockers(p, opts.bots)...)
}

func (w *watcher) startedRuns(all []workflowRun) []workflowRun {
	var runs []workflowRun
	seen := map[string]bool{}
	for _, r := range all {
		switch {
		case r.Event == "schedule":
		case w.opts.commit == "" && r.Event == "workflow_dispatch":
		case w.opts.commit != "" && seen[r.Workflow]:
		default:
			seen[r.Workflow] = true
			runs = append(runs, r)
		}
	}
	return runs
}

func (w *watcher) startedBy(sha string) string {
	if w.opts.commit != "" {
		return "commit " + short(sha)
	}
	return "merged as " + short(sha)
}

var passing = map[string]bool{"success": true, "skipped": true, "neutral": true}

func (w *watcher) watchRuns(ctx context.Context, p pr) int {
	sha := p.MergeCommit
	if sha == "" {
		sha = p.Head
	}
	w.start = w.clock.Now()
	w.deadline = w.start.Add(w.opts.timeout)
	w.signature, w.stableSince = "", time.Time{}
	errorsInRow := 0
	var runs []workflowRun
	for {
		now := w.clock.Now()
		all, err := w.f.Runs(ctx, w.opts.repo, sha, p.Base)
		if err != nil {
			if code, stop := w.failed(ctx, err, &errorsInRow); stop {
				return code
			}
		} else {
			runs = w.startedRuns(all)
			code, done, err := w.judgeRuns(ctx, p, sha, runs, now)
			if err != nil {
				if code, stop := w.failed(ctx, err, &errorsInRow); stop {
					return code
				}
			} else if errorsInRow = 0; done {
				return code
			}
		}
		if code, stop := w.wait(ctx); stop {
			if code == exitTimeout {
				w.reportRuns(p, sha, "timeout", runs, nil)
			}
			return code
		}
	}
}

func (w *watcher) judgeRuns(ctx context.Context, p pr, sha string, runs []workflowRun, now time.Time) (int, bool, error) {
	if len(runs) == 0 {
		if now.Sub(w.start) < w.opts.appear {
			w.note("%s; no runs yet", w.startedBy(sha))
			return 0, false, nil
		}
		w.reportRuns(p, sha, "no-runs", nil, nil)
		w.cleanup(ctx, p)
		return exitDone, true, nil
	}
	var running, failed []string
	parts := make([]string, 0, len(runs))
	for _, r := range runs {
		parts = append(parts, fmt.Sprintf("%d=%s/%s", r.ID, r.Status, r.Conclusion))
		if r.Status != "completed" {
			running = append(running, r.Name)
		} else if !passing[r.Conclusion] {
			failed = append(failed, r.Name)
		}
	}
	sort.Strings(parts)
	if len(running) > 0 {
		w.stable("running", now)
		w.note("%s; running: %s", w.startedBy(sha), strings.Join(running, ", "))
		return 0, false, nil
	}
	if !w.stable(strings.Join(parts, ";"), now) {
		w.note("runs finished; settling for %s in case they trigger more", w.opts.settle)
		return 0, false, nil
	}
	if len(failed) == 0 {
		w.reportRuns(p, sha, "runs-passed", runs, nil)
		w.cleanup(ctx, p)
		return exitDone, true, nil
	}
	jobs := map[int64][]job{}
	for _, r := range runs {
		if r.Status == "completed" && !passing[r.Conclusion] {
			js, err := w.f.FailedJobs(ctx, w.opts.repo, r.ID)
			if err != nil {
				return 0, false, err
			}
			jobs[r.ID] = js
		}
	}
	w.reportRuns(p, sha, "runs-failed", runs, jobs)
	return exitAttention, true, nil
}

func (w *watcher) header(state string, p pr, at string) {
	if w.opts.commit != "" {
		fmt.Fprintf(w.out, "%s: %s@%s (%s)\n", state, w.opts.repo, w.opts.commit, w.clock.Now().Sub(w.start).Round(time.Second))
		return
	}
	sep := "#"
	if w.opts.kind == "gitlab" {
		sep = "!"
	}
	fmt.Fprintf(w.out, "%s: %s%s%d %s (%s)\n", state, w.opts.repo, sep, w.opts.number, at, w.clock.Now().Sub(w.start).Round(time.Second))
	fmt.Fprintln(w.out, p.URL)
}

func (w *watcher) report(p pr, v verdict, polled time.Time) {
	w.header(v.state, p, "head "+short(p.Head))
	for _, r := range v.reasons {
		fmt.Fprintln(w.out, "  -", r)
	}
	var failedChecks, waitingChecks []string
	for _, c := range p.Checks {
		label := c.Name
		if c.Required {
			label += " (required)"
		}
		switch {
		case pending(c):
			waitingChecks = append(waitingChecks, label)
		case failing[c.Conclusion]:
			failedChecks = append(failedChecks, fmt.Sprintf("%s %s %s", label, strings.ToLower(c.Conclusion), c.URL))
		}
	}
	section(w.out, "failed checks", failedChecks)
	section(w.out, "running checks", waitingChecks)
	var requests []string
	for _, r := range p.ReviewRequests {
		requests = append(requests, r.Login)
	}
	section(w.out, "review requests", requests)
	var reviews []string
	for _, r := range p.Verdicts {
		reviews = append(reviews, fmt.Sprintf("%s %s on %s %s", r.Author.Login, r.State, short(r.Commit), r.URL))
	}
	section(w.out, "reviews", reviews)
	var threads []string
	for _, t := range p.Threads {
		where := t.Path
		if t.Line > 0 {
			where += ":" + strconv.Itoa(t.Line)
		}
		if t.Outdated {
			where += " (outdated)"
		}
		last := firstLine(t.Last.Body)
		if t.Last.Author.Outsider {
			last = "(not read)"
		}
		threads = append(threads, fmt.Sprintf("%s %s: %s %s", where, t.Last.Author.Login, last, t.Last.URL))
	}
	section(w.out, "unresolved threads", threads)
	var news, unread []string
	for _, r := range p.Reviews {
		switch {
		case !fromOthers(r.Author, p.Viewer) || !isNew(r.Submitted, w.opts.since):
		case r.Author.Outsider:
			unread = append(unread, strings.TrimSpace(r.Author.Login+" review "+r.URL))
		case strings.TrimSpace(r.Body) != "":
			news = append(news, fmt.Sprintf("%s review: %s %s", r.Author.Login, firstLine(r.Body), r.URL))
		}
	}
	for _, c := range p.Comments {
		switch {
		case !fromOthers(c.Author, p.Viewer) || !isNew(c.Created, w.opts.since) || botCommentPassive(c, w.opts.bots):
		case c.Author.Outsider:
			unread = append(unread, strings.TrimSpace(c.Author.Login+" "+c.URL))
		default:
			news = append(news, fmt.Sprintf("%s: %s %s", c.Author.Login, firstLine(c.Body), c.URL))
		}
	}
	for _, c := range p.ThreadComments {
		switch {
		case !fromOthers(c.Author, p.Viewer) || !isNew(c.Created, w.opts.since):
		case c.Author.Outsider:
			unread = append(unread, strings.TrimSpace(c.Author.Login+" "+c.URL))
		default:
			news = append(news, fmt.Sprintf("%s: %s %s", c.Author.Login, firstLine(c.Body), c.URL))
		}
	}
	section(w.out, "new since "+w.opts.since.UTC().Format(time.RFC3339), news)
	section(w.out, "not read (no write access)", dedupe(unread))
	fmt.Fprintln(w.out, "since:", polled.UTC().Format(time.RFC3339))
}

func (w *watcher) reportRuns(p pr, sha, state string, runs []workflowRun, jobs map[int64][]job) {
	w.header(state, p, "merged as "+sha)
	var lines []string
	for _, r := range runs {
		status := r.Conclusion
		if r.Status != "completed" {
			status = r.Status
		}
		lines = append(lines, fmt.Sprintf("%s (%s) %s %s", r.Name, r.Event, status, r.URL))
		for _, j := range jobs[r.ID] {
			lines = append(lines, fmt.Sprintf("  job %s %s %s", j.Name, j.Conclusion, j.URL))
		}
	}
	section(w.out, "runs", lines)
	if state == "no-runs" {
		fmt.Fprintf(w.out, "  - no runs started for %s within %s\n", short(sha), w.opts.appear)
	}
}

func (w *watcher) cleanup(ctx context.Context, p pr) {
	if w.opts.commit != "" || p.HeadBranch == "" || p.HeadBranch == p.Base || p.Head == "" {
		return
	}
	for _, line := range leftovers(ctx, w.opts.repo, p.HeadBranch, p.Head) {
		fmt.Fprintln(w.out, "cleanup:", line)
	}
}

func leftovers(ctx context.Context, repo, branch, head string) []string {
	git := func(args ...string) string {
		out, err := cli(ctx, "git", args...)
		if err != nil {
			return ""
		}
		return strings.TrimSpace(string(out))
	}
	remote := ""
	for _, line := range strings.Split(git("remote", "-v"), "\n") {
		if name, rest, ok := strings.Cut(line, "\t"); ok {
			if _, r, ok := parseRemote(strings.TrimSuffix(strings.TrimSuffix(rest, " (fetch)"), " (push)")); ok && strings.EqualFold(r, repo) {
				remote = name
				break
			}
		}
	}
	if remote == "" {
		return nil
	}
	var lines []string
	if git("rev-parse", "--verify", "--quiet", "refs/heads/"+branch) == head {
		lines = append(lines, "local branch "+branch)
	}
	var path, at string
	for _, line := range strings.Split(git("worktree", "list", "--porcelain"), "\n") {
		if v, ok := strings.CutPrefix(line, "worktree "); ok {
			path = v
		} else if v, ok := strings.CutPrefix(line, "HEAD "); ok {
			at = v
		} else if line == "branch refs/heads/"+branch && at == head {
			lines = append(lines, fmt.Sprintf("worktree %s on %s", path, branch))
			if body := filepath.Join(path, "body.md"); fileExists(body) {
				lines = append(lines, "stale "+body)
			}
		}
	}
	if tracked := git("config", "branch."+branch+".remote"); tracked != "" && tracked != "." {
		remote = tracked
	}
	if sha, _, _ := strings.Cut(git("ls-remote", "--heads", remote, "refs/heads/"+branch), "\t"); sha == head {
		lines = append(lines, fmt.Sprintf("remote branch %s/%s", remote, branch))
	}
	return lines
}

func fileExists(path string) bool {
	info, err := os.Stat(path)
	return err == nil && info.Mode().IsRegular()
}

func section(out io.Writer, title string, lines []string) {
	if len(lines) == 0 {
		return
	}
	fmt.Fprintf(out, "%s:\n", title)
	for _, l := range lines {
		fmt.Fprintln(out, "  "+l)
	}
}

func firstLine(body string) string {
	for _, l := range strings.Split(body, "\n") {
		if l = strings.TrimSpace(l); l != "" {
			if r := []rune(l); len(r) > 120 {
				return string(r[:119]) + "…"
			}
			return l
		}
	}
	return ""
}

func short(sha string) string {
	if len(sha) > 7 {
		return sha[:7]
	}
	return sha
}

func dedupe(items []string) []string {
	seen := map[string]bool{}
	out := items[:0]
	for _, item := range items {
		if !seen[item] {
			seen[item] = true
			out = append(out, item)
		}
	}
	return out
}

type cliError struct {
	name   string
	args   []string
	stderr string
	err    error
}

func (e *cliError) Error() string {
	msg := strings.TrimSpace(e.stderr)
	if msg == "" {
		msg = e.err.Error()
	}
	return fmt.Sprintf("%s %s: %s", e.name, strings.Join(e.args[:min(2, len(e.args))], " "), msg)
}

func (e *cliError) Unwrap() error { return e.err }

var rateLimitMessage = regexp.MustCompile(`(?i)rate limit|HTTP 429|429 Too Many|too many requests`)

func isRateLimit(err error) bool {
	if err == nil {
		return false
	}
	var ce *cliError
	if errors.As(err, &ce) {
		return rateLimitMessage.MatchString(ce.stderr)
	}
	return rateLimitMessage.MatchString(err.Error())
}

const cliTimeout = 2 * time.Minute

func cli(ctx context.Context, name string, args ...string) ([]byte, error) {
	ctx, cancel := context.WithTimeout(ctx, cliTimeout)
	defer cancel()
	cmd := exec.CommandContext(ctx, name, args...)
	var stdout, stderr bytes.Buffer
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	if err := cmd.Run(); err != nil {
		if ctx.Err() != nil {
			err = ctx.Err()
		}
		return nil, &cliError{name: name, args: args, stderr: stderr.String(), err: err}
	}
	return stdout.Bytes(), nil
}

type ghForge struct{ host string }

func (g ghForge) call(ctx context.Context, args ...string) ([]byte, error) {
	if g.host != "" {
		args = append(args, "--hostname", g.host)
	}
	return cli(ctx, "gh", args...)
}

const prQuery = `query($owner: String!, $repo: String!, $number: Int!, $checks: String, $threads: String) {
  viewer { login }
  repository(owner: $owner, name: $repo) {
    pullRequest(number: $number) {
      url state isDraft mergeStateStatus headRefOid headRefName baseRefName
      mergeCommit { oid }
      commits(last: 1) { nodes { commit { committedDate statusCheckRollup {
        contexts(first: 100, after: $checks) {
          pageInfo { hasNextPage endCursor }
          nodes {
            __typename
            ... on CheckRun { name status conclusion detailsUrl isRequired(pullRequestNumber: $number) }
            ... on StatusContext { context state targetUrl isRequired(pullRequestNumber: $number) }
          }
        }
      } } } }
      reviewRequests(first: 50) { nodes { requestedReviewer {
        __typename ... on User { login } ... on Bot { login } ... on Team { slug } ... on Mannequin { login }
      } } }
      reviews(last: 100) { nodes { author { __typename login } authorAssociation state submittedAt url body commit { oid } } }
      latestOpinionatedReviews(first: 100) { nodes { author { __typename login } authorAssociation state submittedAt url body commit { oid } } }
      comments(last: 100) { nodes { author { __typename login } authorAssociation createdAt url body } }
      reviewThreads(first: 100, after: $threads) {
        pageInfo { hasNextPage endCursor }
        nodes { isResolved isOutdated path line originalLine
          comments(last: 50) { nodes { author { __typename login } authorAssociation createdAt url body } } }
      }
    }
  }
}`

type gqlAuthor struct {
	Typename string `json:"__typename"`
	Login    string `json:"login"`
}

var insiders = map[string]bool{"OWNER": true, "MEMBER": true, "COLLABORATOR": true}

func (a *gqlAuthor) actor(association string) actor {
	if a == nil {
		return actor{Login: "ghost", Outsider: !insiders[association]}
	}
	bot := a.Typename == "Bot"
	return actor{Login: a.Login, Bot: bot, Outsider: !bot && !insiders[association]}
}

type gqlComment struct {
	Author      *gqlAuthor `json:"author"`
	Association string     `json:"authorAssociation"`
	CreatedAt   time.Time  `json:"createdAt"`
	URL         string     `json:"url"`
	Body        string     `json:"body"`
}

func (c gqlComment) comment() comment {
	return comment{Author: c.Author.actor(c.Association), Created: c.CreatedAt, URL: c.URL, Body: c.Body}
}

type gqlReview struct {
	Author      *gqlAuthor            `json:"author"`
	Association string                `json:"authorAssociation"`
	State       string                `json:"state"`
	SubmittedAt time.Time             `json:"submittedAt"`
	URL         string                `json:"url"`
	Body        string                `json:"body"`
	Commit      *struct{ Oid string } `json:"commit"`
}

func (r gqlReview) review() review {
	rv := review{Author: r.Author.actor(r.Association), State: r.State, Submitted: r.SubmittedAt, URL: r.URL, Body: r.Body}
	if r.Commit != nil {
		rv.Commit = r.Commit.Oid
	}
	return rv
}

type pageInfo struct {
	HasNextPage bool   `json:"hasNextPage"`
	EndCursor   string `json:"endCursor"`
}

type prResponse struct {
	Data struct {
		Viewer     struct{ Login string } `json:"viewer"`
		Repository struct {
			PullRequest *struct {
				URL              string                `json:"url"`
				State            string                `json:"state"`
				IsDraft          bool                  `json:"isDraft"`
				MergeStateStatus string                `json:"mergeStateStatus"`
				HeadRefOid       string                `json:"headRefOid"`
				HeadRefName      string                `json:"headRefName"`
				BaseRefName      string                `json:"baseRefName"`
				MergeCommit      *struct{ Oid string } `json:"mergeCommit"`
				Commits          struct {
					Nodes []struct {
						Commit struct {
							CommittedDate     time.Time `json:"committedDate"`
							StatusCheckRollup *struct {
								Contexts struct {
									PageInfo pageInfo `json:"pageInfo"`
									Nodes    []struct {
										Typename   string `json:"__typename"`
										Name       string `json:"name"`
										Status     string `json:"status"`
										Conclusion string `json:"conclusion"`
										DetailsURL string `json:"detailsUrl"`
										Context    string `json:"context"`
										State      string `json:"state"`
										TargetURL  string `json:"targetUrl"`
										IsRequired bool   `json:"isRequired"`
									} `json:"nodes"`
								} `json:"contexts"`
							} `json:"statusCheckRollup"`
						} `json:"commit"`
					} `json:"nodes"`
				} `json:"commits"`
				ReviewRequests struct {
					Nodes []struct {
						RequestedReviewer *struct {
							Typename string `json:"__typename"`
							Login    string `json:"login"`
							Slug     string `json:"slug"`
						} `json:"requestedReviewer"`
					} `json:"nodes"`
				} `json:"reviewRequests"`
				Reviews struct {
					Nodes []gqlReview `json:"nodes"`
				} `json:"reviews"`
				LatestOpinionatedReviews struct {
					Nodes []gqlReview `json:"nodes"`
				} `json:"latestOpinionatedReviews"`
				Comments struct {
					Nodes []gqlComment `json:"nodes"`
				} `json:"comments"`
				ReviewThreads struct {
					PageInfo pageInfo `json:"pageInfo"`
					Nodes    []struct {
						IsResolved   bool   `json:"isResolved"`
						IsOutdated   bool   `json:"isOutdated"`
						Path         string `json:"path"`
						Line         int    `json:"line"`
						OriginalLine int    `json:"originalLine"`
						Comments     struct {
							Nodes []gqlComment `json:"nodes"`
						} `json:"comments"`
					} `json:"nodes"`
				} `json:"reviewThreads"`
			} `json:"pullRequest"`
		} `json:"repository"`
	} `json:"data"`
	Errors []struct{ Message string } `json:"errors"`
}

func (g ghForge) PullRequest(ctx context.Context, repo string, number int) (pr, error) {
	owner, name, _ := strings.Cut(repo, "/")
	var p pr
	var checksAfter, threadsAfter string
	first := true
	for {
		args := []string{"api", "graphql", "-f", "query=" + prQuery, "-F", "owner=" + owner, "-F", "repo=" + name, "-F", "number=" + strconv.Itoa(number)}
		if checksAfter != "" {
			args = append(args, "-f", "checks="+checksAfter)
		}
		if threadsAfter != "" {
			args = append(args, "-f", "threads="+threadsAfter)
		}
		out, err := g.call(ctx, args...)
		if err != nil {
			return pr{}, err
		}
		var resp prResponse
		if err := json.Unmarshal(out, &resp); err != nil {
			return pr{}, fmt.Errorf("decode pull request: %w", err)
		}
		if len(resp.Errors) > 0 {
			return pr{}, fmt.Errorf("graphql: %s", resp.Errors[0].Message)
		}
		raw := resp.Data.Repository.PullRequest
		if raw == nil {
			return pr{}, fmt.Errorf("%s#%d not found", repo, number)
		}
		if first {
			p = pr{Viewer: resp.Data.Viewer.Login, URL: raw.URL, State: raw.State, Draft: raw.IsDraft,
				MergeState: raw.MergeStateStatus, Head: raw.HeadRefOid, HeadBranch: raw.HeadRefName, Base: raw.BaseRefName}
			if raw.MergeCommit != nil {
				p.MergeCommit = raw.MergeCommit.Oid
			}
			for _, n := range raw.ReviewRequests.Nodes {
				if r := n.RequestedReviewer; r != nil {
					login := r.Login
					if login == "" {
						login = r.Slug
					}
					p.ReviewRequests = append(p.ReviewRequests, actor{Login: login, Bot: r.Typename == "Bot"})
				}
			}
			for _, r := range raw.Reviews.Nodes {
				p.Reviews = append(p.Reviews, r.review())
			}
			for _, r := range raw.LatestOpinionatedReviews.Nodes {
				if r.State == "CHANGES_REQUESTED" || r.State == "APPROVED" {
					p.Verdicts = append(p.Verdicts, r.review())
				}
			}
			for _, c := range raw.Comments.Nodes {
				p.Comments = append(p.Comments, c.comment())
			}
		}
		checksNext, threadsNext := false, false
		if (first || checksAfter != "") && len(raw.Commits.Nodes) > 0 {
			commit := raw.Commits.Nodes[0].Commit
			p.HeadCommitted = commit.CommittedDate
			if rollup := commit.StatusCheckRollup; rollup != nil {
				for _, n := range rollup.Contexts.Nodes {
					if n.Typename == "StatusContext" {
						status := "COMPLETED"
						if n.State == "PENDING" || n.State == "EXPECTED" {
							status = "PENDING"
						}
						p.Checks = append(p.Checks, check{Name: n.Context, Status: status, Conclusion: n.State, URL: n.TargetURL, Required: n.IsRequired})
					} else {
						p.Checks = append(p.Checks, check{Name: n.Name, Status: n.Status, Conclusion: n.Conclusion, URL: n.DetailsURL, Required: n.IsRequired})
					}
				}
				checksNext = rollup.Contexts.PageInfo.HasNextPage
				checksAfter = rollup.Contexts.PageInfo.EndCursor
			}
		}
		if first || threadsAfter != "" {
			for _, t := range raw.ReviewThreads.Nodes {
				for _, c := range t.Comments.Nodes {
					p.ThreadComments = append(p.ThreadComments, c.comment())
				}
				if t.IsResolved || len(t.Comments.Nodes) == 0 {
					continue
				}
				line := t.Line
				if line == 0 {
					line = t.OriginalLine
				}
				p.Threads = append(p.Threads, thread{Path: t.Path, Line: line, Outdated: t.IsOutdated, Last: t.Comments.Nodes[len(t.Comments.Nodes)-1].comment()})
			}
			threadsNext = raw.ReviewThreads.PageInfo.HasNextPage
			threadsAfter = raw.ReviewThreads.PageInfo.EndCursor
		}
		if !checksNext {
			checksAfter = ""
		}
		if !threadsNext {
			threadsAfter = ""
		}
		if checksAfter == "" && threadsAfter == "" {
			return p, nil
		}
		first = false
	}
}

func (g ghForge) BotEyes(ctx context.Context, repo string, number int, since time.Time) ([]string, error) {
	out, err := g.call(ctx, "api", "--paginate", fmt.Sprintf("repos/%s/issues/%d/reactions?content=eyes&per_page=100", repo, number),
		"--jq", fmt.Sprintf(`.[] | select(.created_at >= %q) | .user.login + " " + .user.type`, since.UTC().Format(time.RFC3339)))
	if err != nil {
		return nil, err
	}
	return eyesBots(string(out)), nil
}

func eyesBots(out string) []string {
	var bots []string
	for _, line := range strings.Split(out, "\n") {
		login, kind, _ := strings.Cut(strings.TrimSpace(line), " ")
		if login != "" && (kind == "Bot" || botName.MatchString(login)) {
			bots = append(bots, login)
		}
	}
	return bots
}

func (g ghForge) Runs(ctx context.Context, repo, sha, _ string) ([]workflowRun, error) {
	out, err := g.call(ctx, "api", "--paginate", fmt.Sprintf("repos/%s/actions/runs?head_sha=%s&per_page=100", repo, sha),
		"--jq", `.workflow_runs[] | {id, name, event, status, conclusion: (.conclusion // ""), url: .html_url, workflow: (.workflow_id | tostring)}`)
	if err != nil {
		return nil, err
	}
	var runs []workflowRun
	dec := json.NewDecoder(bytes.NewReader(out))
	for dec.More() {
		var r struct {
			ID                                   int64
			Name, Event, Status, Conclusion, URL string
			Workflow                             string
		}
		if err := dec.Decode(&r); err != nil {
			return nil, fmt.Errorf("decode runs: %w", err)
		}
		runs = append(runs, workflowRun(r))
	}
	return runs, nil
}

func (g ghForge) FailedJobs(ctx context.Context, repo string, runID int64) ([]job, error) {
	out, err := g.call(ctx, "api", "--paginate", fmt.Sprintf("repos/%s/actions/runs/%d/jobs?filter=latest&per_page=100", repo, runID),
		"--jq", `.jobs[] | select(.conclusion != "success" and .conclusion != "skipped" and .conclusion != null) | {name, conclusion, url: .html_url}`)
	if err != nil {
		return nil, err
	}
	var jobs []job
	dec := json.NewDecoder(bytes.NewReader(out))
	for dec.More() {
		var j job
		if err := dec.Decode(&j); err != nil {
			return nil, fmt.Errorf("decode jobs: %w", err)
		}
		jobs = append(jobs, j)
	}
	return jobs, nil
}

func (g ghForge) RateLimitReset(ctx context.Context) (time.Time, error) {
	out, err := g.call(ctx, "api", "rate_limit", "--jq", `[.resources.core, .resources.graphql] | map(select(.remaining == 0) | .reset) | min // 0`)
	if err != nil {
		return time.Time{}, err
	}
	sec, err := strconv.ParseInt(strings.TrimSpace(string(out)), 10, 64)
	if err != nil || sec == 0 {
		return time.Time{}, err
	}
	return time.Unix(sec, 0), nil
}

func (g *glabForge) RateLimitReset(context.Context) (time.Time, error) {
	return time.Time{}, nil
}

type glabForge struct {
	host     string
	viewer   string
	insiders map[string]bool
}

const glDeveloper = 30

func (g *glabForge) author(u glUser) actor {
	a := u.actor()
	a.Outsider = !g.insiders[u.Username]
	return a
}

func (g *glabForge) get(ctx context.Context, path string, out any) error {
	args := []string{"api", path}
	if g.host != "" {
		args = append(args, "--hostname", g.host)
	}
	data, err := cli(ctx, "glab", args...)
	if err != nil {
		return err
	}
	if err := json.Unmarshal(data, out); err != nil {
		return fmt.Errorf("decode %s: %w", path, err)
	}
	return nil
}

func list[T any](ctx context.Context, g *glabForge, path string) ([]T, error) {
	args := []string{"api", "--paginate", path}
	if g.host != "" {
		args = append(args, "--hostname", g.host)
	}
	data, err := cli(ctx, "glab", args...)
	if err != nil {
		return nil, err
	}
	var all []T
	dec := json.NewDecoder(bytes.NewReader(data))
	for dec.More() {
		var page []T
		if err := dec.Decode(&page); err != nil {
			return nil, fmt.Errorf("decode %s: %w", path, err)
		}
		all = append(all, page...)
	}
	return all, nil
}

func project(repo string) string { return "projects/" + url.PathEscape(repo) }

type glUser struct {
	Username string `json:"username"`
	Bot      bool   `json:"bot"`
}

var botName = regexp.MustCompile(`(?i)(^|[-_\[])bot($|[-_\]\d])|^gitlabduo$`)

func (u glUser) actor() actor {
	return actor{Login: u.Username, Bot: u.Bot || botName.MatchString(u.Username)}
}

type glNote struct {
	ID         int64     `json:"id"`
	Body       string    `json:"body"`
	Author     glUser    `json:"author"`
	CreatedAt  time.Time `json:"created_at"`
	System     bool      `json:"system"`
	Resolvable bool      `json:"resolvable"`
	Resolved   bool      `json:"resolved"`
	Position   *struct {
		NewPath string `json:"new_path"`
		NewLine int    `json:"new_line"`
		OldPath string `json:"old_path"`
		OldLine int    `json:"old_line"`
	} `json:"position"`
}

func glStatus(status string, optional bool) (state, conclusion string) {
	switch status {
	case "success":
		return "COMPLETED", "SUCCESS"
	case "failed":
		return "COMPLETED", "FAILURE"
	case "canceled", "canceling":
		return "COMPLETED", "CANCELLED"
	case "skipped":
		return "COMPLETED", "SKIPPED"
	case "manual":
		if optional {
			return "COMPLETED", "NEUTRAL"
		}
		return "COMPLETED", "ACTION_REQUIRED"
	}
	return "IN_PROGRESS", ""
}

var glReviewNote = regexp.MustCompile(`(?i)^(approved|unapproved|requested changes)\b`)

var glReviewStates = map[string]string{"approved": "APPROVED", "unapproved": "DISMISSED", "requested changes": "CHANGES_REQUESTED"}

var glMergeStates = map[string]string{
	"unchecked": "UNKNOWN", "checking": "UNKNOWN", "preparing": "UNKNOWN", "approvals_syncing": "UNKNOWN",
	"ci_still_running": "UNKNOWN",
	"mergeable":        "CLEAN", "draft_status": "CLEAN",
	"discussions_not_resolved": "CLEAN", "requested_changes": "CLEAN",
	"conflict": "DIRTY", "broken_status": "DIRTY", "need_rebase": "BEHIND",
}

func (g *glabForge) PullRequest(ctx context.Context, repo string, number int) (pr, error) {
	base := fmt.Sprintf("%s/merge_requests/%d", project(repo), number)
	if g.viewer == "" {
		var me glUser
		if err := g.get(ctx, "user", &me); err != nil {
			return pr{}, err
		}
		g.viewer = me.Username
	}
	var mr struct {
		State               string `json:"state"`
		Draft               bool   `json:"draft"`
		WebURL              string `json:"web_url"`
		SHA                 string `json:"sha"`
		MergeCommitSHA      string `json:"merge_commit_sha"`
		SquashCommitSHA     string `json:"squash_commit_sha"`
		SourceBranch        string `json:"source_branch"`
		TargetBranch        string `json:"target_branch"`
		DetailedMergeStatus string `json:"detailed_merge_status"`
		HeadPipeline        *struct {
			ID        int64  `json:"id"`
			ProjectID int64  `json:"project_id"`
			Status    string `json:"status"`
			WebURL    string `json:"web_url"`
		} `json:"head_pipeline"`
	}
	if err := g.get(ctx, base, &mr); err != nil {
		return pr{}, err
	}
	p := pr{Viewer: g.viewer, URL: mr.WebURL, Draft: mr.Draft, Head: mr.SHA, HeadBranch: mr.SourceBranch, Base: mr.TargetBranch}
	p.State = map[string]string{"opened": "OPEN", "merged": "MERGED"}[mr.State]
	if p.State == "" {
		p.State = "CLOSED"
	}
	p.MergeCommit = mr.MergeCommitSHA
	if p.MergeCommit == "" {
		p.MergeCommit = mr.SquashCommitSHA
	}
	if p.MergeState = glMergeStates[mr.DetailedMergeStatus]; p.MergeState == "" {
		p.MergeState, p.MergeDetail = "BLOCKED", mr.DetailedMergeStatus
	}
	if p.State != "OPEN" {
		return p, nil
	}

	var versions []struct {
		Head    string    `json:"head_commit_sha"`
		Created time.Time `json:"created_at"`
	}
	if err := g.get(ctx, base+"/versions?per_page=1", &versions); err != nil {
		return pr{}, err
	}
	if len(versions) > 0 && versions[0].Head == p.Head {
		p.HeadCommitted = versions[0].Created
	}

	if g.insiders == nil {
		members, err := list[struct {
			Username    string `json:"username"`
			AccessLevel int    `json:"access_level"`
		}](ctx, g, project(repo)+"/members/all?per_page=100")
		if err != nil {
			return pr{}, err
		}
		g.insiders = map[string]bool{}
		for _, m := range members {
			if m.AccessLevel >= glDeveloper {
				g.insiders[m.Username] = true
			}
		}
	}

	if hp := mr.HeadPipeline; hp != nil {
		jobs, err := list[struct {
			Name         string `json:"name"`
			Status       string `json:"status"`
			AllowFailure bool   `json:"allow_failure"`
			WebURL       string `json:"web_url"`
		}](ctx, g, fmt.Sprintf("projects/%d/pipelines/%d/jobs?per_page=100", hp.ProjectID, hp.ID))
		if err != nil {
			return pr{}, err
		}
		for _, j := range jobs {
			state, conclusion := glStatus(j.Status, j.AllowFailure)
			p.Checks = append(p.Checks, check{Name: j.Name, Status: state, Conclusion: conclusion, URL: j.WebURL, Required: !j.AllowFailure})
		}
		state, conclusion := glStatus(hp.Status, false)
		p.Checks = append(p.Checks, check{Name: fmt.Sprintf("pipeline %d", hp.ID), Status: state, Conclusion: conclusion, URL: hp.WebURL, Required: true})
	}

	reviewers, err := list[struct {
		User  glUser `json:"user"`
		State string `json:"state"`
	}](ctx, g, base+"/reviewers")
	if err != nil {
		return pr{}, err
	}
	for _, r := range reviewers {
		switch r.State {
		case "requested_changes":
			p.Verdicts = append(p.Verdicts, review{Author: g.author(r.User), State: "CHANGES_REQUESTED"})
		case "approved":
			p.Verdicts = append(p.Verdicts, review{Author: g.author(r.User), State: "APPROVED"})
		case "unreviewed", "review_started":
			p.ReviewRequests = append(p.ReviewRequests, r.User.actor())
		}
	}

	discussions, err := list[struct {
		IndividualNote bool     `json:"individual_note"`
		Notes          []glNote `json:"notes"`
	}](ctx, g, base+"/discussions?per_page=100")
	if err != nil {
		return pr{}, err
	}
	for _, d := range discussions {
		var notes []glNote
		open := false
		for _, n := range d.Notes {
			if !n.System {
				notes = append(notes, n)
			} else if m := glReviewNote.FindStringSubmatch(n.Body); m != nil {
				p.Reviews = append(p.Reviews, review{Author: g.author(n.Author), State: glReviewStates[strings.ToLower(m[1])], Submitted: n.CreatedAt})
			}
			open = open || (n.Resolvable && !n.Resolved)
		}
		if len(notes) == 0 {
			continue
		}
		toComment := func(n glNote) comment {
			return comment{Author: g.author(n.Author), Created: n.CreatedAt, URL: fmt.Sprintf("%s#note_%d", mr.WebURL, n.ID), Body: n.Body}
		}
		if d.IndividualNote {
			for _, n := range notes {
				p.Comments = append(p.Comments, toComment(n))
			}
			continue
		}
		for _, n := range notes {
			p.ThreadComments = append(p.ThreadComments, toComment(n))
		}
		if !open {
			continue
		}
		t := thread{Last: toComment(notes[len(notes)-1])}
		if pos := notes[0].Position; pos != nil {
			t.Path, t.Line = pos.NewPath, pos.NewLine
			if t.Path == "" {
				t.Path, t.Line = pos.OldPath, pos.OldLine
			}
		}
		p.Threads = append(p.Threads, t)
	}
	return p, nil
}

func (g *glabForge) BotEyes(ctx context.Context, repo string, number int, since time.Time) ([]string, error) {
	awards, err := list[struct {
		Created time.Time `json:"created_at"`
		Name    string    `json:"name"`
		User    glUser    `json:"user"`
	}](ctx, g, fmt.Sprintf("%s/merge_requests/%d/award_emoji?per_page=100", project(repo), number))
	if err != nil {
		return nil, err
	}
	var bots []string
	for _, a := range awards {
		if a.Name == "eyes" && a.User.actor().Bot && !a.Created.Before(since) {
			bots = append(bots, a.User.Username)
		}
	}
	return bots, nil
}

func (g *glabForge) Runs(ctx context.Context, repo, sha, branch string) ([]workflowRun, error) {
	type pipeline struct {
		ID     int64  `json:"id"`
		Status string `json:"status"`
		Source string `json:"source"`
		Ref    string `json:"ref"`
		WebURL string `json:"web_url"`
	}
	ref := ""
	if branch != "" {
		ref = "&ref=" + url.QueryEscape(branch)
	}
	query := fmt.Sprintf("%s/pipelines?sha=%s%s&per_page=100", project(repo), sha, ref)
	pipelines, err := list[pipeline](ctx, g, query)
	if err != nil {
		return nil, err
	}
	children, err := list[pipeline](ctx, g, query+"&source=parent_pipeline")
	if err != nil {
		return nil, err
	}
	pipelines = append(pipelines, children...)
	var runs []workflowRun
	for _, pl := range pipelines {
		event := pl.Source
		if event == "web" {
			event = "workflow_dispatch"
		}
		workflow := "ref " + pl.Ref
		if pl.Source == "parent_pipeline" {
			workflow = fmt.Sprintf("pipeline %d", pl.ID)
		}
		r := workflowRun{ID: pl.ID, Name: fmt.Sprintf("pipeline %d", pl.ID), Event: event, URL: pl.WebURL, Status: "in_progress", Workflow: workflow}
		if state, conclusion := glStatus(pl.Status, false); state == "COMPLETED" {
			r.Status, r.Conclusion = "completed", strings.ToLower(conclusion)
		}
		runs = append(runs, r)
	}
	return runs, nil
}

func (g *glabForge) FailedJobs(ctx context.Context, repo string, runID int64) ([]job, error) {
	jobs, err := list[struct {
		Name         string `json:"name"`
		Status       string `json:"status"`
		AllowFailure bool   `json:"allow_failure"`
		WebURL       string `json:"web_url"`
	}](ctx, g, fmt.Sprintf("%s/pipelines/%d/jobs?scope[]=failed&per_page=100", project(repo), runID))
	if err != nil {
		return nil, err
	}
	var out []job
	for _, j := range jobs {
		if !j.AllowFailure {
			out = append(out, job{Name: j.Name, Conclusion: j.Status, URL: j.WebURL})
		}
	}
	return out, nil
}
