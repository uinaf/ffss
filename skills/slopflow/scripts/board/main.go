// Command board draws a slopflow board: one self-contained HTML page with a
// flow line, the nodes that need the user, and the issue graph below, grouped
// by epic. decide draws the open questions as one page to answer in a reply.
//
//	go run <skill dir>/scripts/board/main.go github [-cap N] [-stall 2h] <owner/repo> <root issue> <out.html | out.json>
//	go run <skill dir>/scripts/board/main.go render <board.json | -> <out.html>
//	go run <skill dir>/scripts/board/main.go decide <board.json | -> <out.html>
//
// github reads the root issue's sub-issues in any repository through `gh`. A
// sub-issue with sub-issues of its own is an epic; the other sub-issues group
// under the root. Each issue brings its "blocked by" dependencies, the
// needs-user label with when it was added (an epic with that label is a node
// of its own epic), the last question in its comments with the list items
// after it as options ("(recommended)" marks one), and the pull requests
// linked to it. A pull request whose review is requested from the signed-in
// user needs them too. An epic's checklist line `#12 proven: <evidence>` sets
// that issue's delivery, since the edit that wrote the stage. An epic is
// active at its latest issue, pull request, or stage change. Write out.json
// to get the board in the render contract.
//
// render takes the same board from any tracker:
//
//	{
//	  "title": "Lanes", "cap": 3, "stall": "2h",
//	  "epics": [{"id": "search", "title": "Search", "url": "https://…",
//	             "active": "2026-11-20T11:00:00Z"}],
//	  "nodes": [{
//	    "id": "app#12", "epic": "search", "kind": "issue", "state": "needs-you",
//	    "title": "Index attachments", "ref": "#12", "repo": "acme/app",
//	    "url": "https://…", "merged": ["#20"],
//	    "need": {"kind": "decision", "since": "2026-11-20T09:30:00Z",
//	             "question": "On device or on the server?",
//	             "options": ["On device", "On the server"], "recommend": "On device"}
//	  }, {
//	    "id": "app#11", "epic": "search", "kind": "issue", "state": "running",
//	    "title": "Search ranking", "ref": "#11", "url": "https://…",
//	    "delivery": {"stage": "landed", "since": "2026-11-20T10:00:00Z", "evidence": "#19 merged"}
//	  }, {
//	    "id": "app#30", "epic": "search", "kind": "pr", "state": "review",
//	    "title": "Index on device", "ref": "#30", "url": "https://…", "issue": "app#12"
//	  }],
//	  "edges": [{"kind": "blocked-by", "from": "app#11", "to": "app#12"}]
//	}
//
// kind is issue or pr. state is running, needs-you, blocked, review, queued,
// or done; queued is open work nobody has picked up yet.
// A needs-you node carries need, and only it: need.kind is blocked (work is
// stopped on it), approval (a merge, deploy, or destructive step waits on a
// yes), or decision (a design or scope question); need.since is an RFC 3339
// time. The needs-you strip ranks by that kind, then oldest first. options
// answer the question, and recommend is one of them. delivery.stage is
// landed, deployed, proven, or waived; an issue with a delivery is done
// exactly when it is proven or waived. An epic with a node neither done nor
// queued is in flight; one in flight and inactive for stall (default 2h) is stalled. cap,
// stall, an epic's url and active, a node's repo, need.question and its
// options, an issue's merged refs and delivery, and a pull request's issue
// are optional. A blocked-by edge points from the blocker to the node it
// blocks; a stacked edge from a base pull request to the one stacked on it.
// Edges must not form a cycle.
package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"html/template"
	"io"
	"net/url"
	"os"
	"os/exec"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"
)

type Board struct {
	Title string `json:"title"`
	Cap   int    `json:"cap,omitempty"`
	Stall string `json:"stall,omitempty"`
	Epics []Epic `json:"epics"`
	Nodes []Node `json:"nodes"`
	Edges []Edge `json:"edges"`
}

type Epic struct {
	ID     string `json:"id"`
	Title  string `json:"title"`
	URL    string `json:"url,omitempty"`
	Active string `json:"active,omitempty"`
}

type Node struct {
	ID       string    `json:"id"`
	Epic     string    `json:"epic"`
	Kind     string    `json:"kind"`
	State    string    `json:"state"`
	Title    string    `json:"title"`
	Ref      string    `json:"ref"`
	Repo     string    `json:"repo,omitempty"`
	URL      string    `json:"url"`
	Need     *Need     `json:"need,omitempty"`
	Merged   []string  `json:"merged,omitempty"`
	Issue    string    `json:"issue,omitempty"`
	Delivery *Delivery `json:"delivery,omitempty"`
}

type Need struct {
	Kind      string   `json:"kind"`
	Since     string   `json:"since"`
	Question  string   `json:"question,omitempty"`
	Options   []string `json:"options,omitempty"`
	Recommend string   `json:"recommend,omitempty"`
}

type Delivery struct {
	Stage    string `json:"stage"`
	Since    string `json:"since"`
	Evidence string `json:"evidence,omitempty"`
}

type Edge struct {
	Kind string `json:"kind"`
	From string `json:"from"`
	To   string `json:"to"`
}

var (
	states = []string{"needs-you", "blocked", "running", "review", "queued", "done"}
	kinds  = []string{"issue", "pr"}
	links  = []string{"blocked-by", "stacked"}
	needs  = []string{"blocked", "approval", "decision"}
	stages = []string{"landed", "deployed", "proven", "waived"}
	now    = time.Now
)

const defaultStall = 2 * time.Hour

const usage = `usage:
  board github [-cap N] [-stall 2h] <owner/repo> <root issue> <out.html | out.json>
  board render <board.json | -> <out.html>
  board decide <board.json | -> <out.html>`

func main() {
	if err := run(os.Args[1:], os.Stdin, os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(2)
	}
}

func run(args []string, stdin io.Reader, stdout io.Writer) error {
	if len(args) == 0 {
		return errors.New(usage)
	}
	cmd, rest := args[0], args[1:]
	var board Board
	var out string
	var err error
	switch {
	case cmd == "github":
		flags := flag.NewFlagSet("github", flag.ContinueOnError)
		flags.SetOutput(io.Discard)
		limit := flags.Int("cap", 0, "")
		stall := flags.Duration("stall", defaultStall, "")
		if flags.Parse(rest) != nil || flags.NArg() != 3 {
			return errors.New(usage)
		}
		out = flags.Arg(2)
		board, err = fromGitHub(flags.Arg(0), flags.Arg(1))
		if err == nil {
			board.Cap = *limit
			if *stall != defaultStall {
				board.Stall = stall.String()
			}
			err = validate(board)
		}
	case (cmd == "render" || cmd == "decide") && len(rest) == 2:
		out = rest[1]
		var data []byte
		if rest[0] == "-" {
			data, err = io.ReadAll(stdin)
		} else {
			data, err = os.ReadFile(rest[0])
		}
		if err != nil {
			return err
		}
		board, err = parseBoard(data)
	default:
		return errors.New(usage)
	}
	if err != nil {
		return err
	}
	var page []byte
	switch {
	case cmd == "decide":
		page, err = renderDecisions(board)
	case strings.HasSuffix(out, ".json"):
		page, err = json.MarshalIndent(board, "", "  ")
	default:
		page, err = renderBoard(board)
	}
	if err != nil {
		return err
	}
	if err := os.WriteFile(out, page, 0o644); err != nil {
		return err
	}
	if cmd == "decide" {
		fmt.Fprintf(stdout, "decisions: %s\n", out)
		return nil
	}
	fmt.Fprintln(stdout, flowLine(board))
	for _, n := range sortedByState(board.Nodes) {
		fmt.Fprintf(stdout, "%-9s %-4s %s %s  %s\n", n.State, n.Kind, n.Repo, n.Ref, n.Title)
	}
	fmt.Fprintf(stdout, "board: %s\n", out)
	return nil
}

func parseBoard(data []byte) (Board, error) {
	var board Board
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&board); err != nil {
		return Board{}, fmt.Errorf("board JSON: %w", err)
	}
	if dec.More() {
		return Board{}, errors.New("board JSON: trailing data after the board")
	}
	if err := validate(board); err != nil {
		return Board{}, fmt.Errorf("board JSON: %w", err)
	}
	return board, nil
}

func validate(b Board) error {
	if b.Title == "" {
		return errors.New("title is required")
	}
	if len(b.Epics) == 0 {
		return errors.New("epics needs at least one epic")
	}
	if b.Cap < 0 {
		return errors.New("cap must not be negative")
	}
	if b.Stall != "" {
		if d, err := time.ParseDuration(b.Stall); err != nil || d <= 0 {
			return fmt.Errorf("stall %q is not a positive duration such as 2h", b.Stall)
		}
	}
	epics := map[string]bool{}
	for i, e := range b.Epics {
		switch {
		case e.ID == "" || e.Title == "":
			return fmt.Errorf("epics[%d] needs id and title", i)
		case epics[e.ID]:
			return fmt.Errorf("epics[%d]: duplicate id %q", i, e.ID)
		case e.URL != "" && !isWebURL(e.URL):
			return fmt.Errorf("epics[%d] (%s): url must be an absolute http(s) URL", i, e.ID)
		case e.Active != "" && !isTime(e.Active):
			return fmt.Errorf("epics[%d] (%s): active %q is not an RFC 3339 time", i, e.ID, e.Active)
		}
		epics[e.ID] = true
	}
	nodes := map[string]Node{}
	for i, n := range b.Nodes {
		where := fmt.Sprintf("nodes[%d] (%s)", i, n.ID)
		switch {
		case n.ID == "" || n.Title == "" || n.Ref == "":
			return fmt.Errorf("%s needs id, title, and ref", where)
		case nodes[n.ID].ID != "":
			return fmt.Errorf("%s: duplicate id", where)
		case !epics[n.Epic]:
			return fmt.Errorf("%s: epic %q is not in epics", where, n.Epic)
		case !slices.Contains(kinds, n.Kind):
			return fmt.Errorf("%s: kind %q is not one of %s", where, n.Kind, strings.Join(kinds, ", "))
		case !slices.Contains(states, n.State):
			return fmt.Errorf("%s: state %q is not one of %s", where, n.State, strings.Join(states, ", "))
		case !isWebURL(n.URL):
			return fmt.Errorf("%s: url must be an absolute http(s) URL", where)
		case n.Kind == "pr" && len(n.Merged) > 0:
			return fmt.Errorf("%s: merged is for issues; a merged pull request is a ref on its issue", where)
		case n.Kind == "issue" && n.Issue != "":
			return fmt.Errorf("%s: issue is for pull requests", where)
		case n.State == "needs-you" && n.Need == nil:
			return fmt.Errorf("%s: a needs-you node needs need", where)
		case n.State != "needs-you" && n.Need != nil:
			return fmt.Errorf("%s: need is for needs-you nodes", where)
		}
		if n.Need != nil {
			switch {
			case !slices.Contains(needs, n.Need.Kind):
				return fmt.Errorf("%s: need.kind %q is not one of %s", where, n.Need.Kind, strings.Join(needs, ", "))
			case !isTime(n.Need.Since):
				return fmt.Errorf("%s: need.since %q is not an RFC 3339 time", where, n.Need.Since)
			case len(n.Need.Options) > 0 && n.Need.Question == "":
				return fmt.Errorf("%s: need.options answer need.question, which is missing", where)
			case n.Need.Recommend != "" && !slices.Contains(n.Need.Options, n.Need.Recommend):
				return fmt.Errorf("%s: need.recommend %q is not one of need.options", where, n.Need.Recommend)
			}
		}
		if d := n.Delivery; d != nil {
			finished := d.Stage == "proven" || d.Stage == "waived"
			switch {
			case n.Kind != "issue":
				return fmt.Errorf("%s: delivery is for issues", where)
			case !slices.Contains(stages, d.Stage):
				return fmt.Errorf("%s: delivery.stage %q is not one of %s", where, d.Stage, strings.Join(stages, ", "))
			case !isTime(d.Since):
				return fmt.Errorf("%s: delivery.since %q is not an RFC 3339 time", where, d.Since)
			case finished != (n.State == "done"):
				return fmt.Errorf("%s: an issue is done exactly when its delivery is proven or waived", where)
			}
		}
		nodes[n.ID] = n
	}
	for i, n := range b.Nodes {
		if n.Issue == "" {
			continue
		}
		if parent, ok := nodes[n.Issue]; !ok || parent.Kind != "issue" || parent.Epic != n.Epic {
			return fmt.Errorf("nodes[%d] (%s): issue %q must be an issue node in the same epic", i, n.ID, n.Issue)
		}
	}
	seen := map[Edge]bool{}
	for i, e := range b.Edges {
		where := fmt.Sprintf("edges[%d] (%s → %s)", i, e.From, e.To)
		from, okFrom := nodes[e.From]
		to, okTo := nodes[e.To]
		switch {
		case !slices.Contains(links, e.Kind):
			return fmt.Errorf("%s: kind %q is not one of %s", where, e.Kind, strings.Join(links, ", "))
		case !okFrom || !okTo:
			return fmt.Errorf("%s: from and to must be node ids", where)
		case e.From == e.To:
			return fmt.Errorf("%s: a node cannot point at itself", where)
		case e.Kind == "stacked" && (from.Kind != "pr" || to.Kind != "pr"):
			return fmt.Errorf("%s: stacked edges join two pr nodes", where)
		case seen[e]:
			return fmt.Errorf("%s: duplicate edge", where)
		}
		seen[e] = true
	}
	if cycle := findCycle(b); cycle != nil {
		return fmt.Errorf("edges form a cycle: %s", strings.Join(cycle, " → "))
	}
	return nil
}

func isTime(raw string) bool {
	_, err := time.Parse(time.RFC3339, raw)
	return err == nil
}

func isWebURL(raw string) bool {
	u, err := url.Parse(raw)
	return err == nil && (u.Scheme == "https" || u.Scheme == "http") && u.Host != ""
}

func successors(b Board) map[string][]string {
	next := map[string][]string{}
	for _, e := range b.Edges {
		next[e.From] = append(next[e.From], e.To)
	}
	for _, n := range b.Nodes {
		if n.Issue != "" {
			next[n.Issue] = append(next[n.Issue], n.ID)
		}
	}
	return next
}

func findCycle(b Board) []string {
	next := successors(b)
	const (
		visiting = 1
		finished = 2
	)
	mark := map[string]int{}
	var path []string
	var visit func(string) []string
	visit = func(id string) []string {
		mark[id] = visiting
		path = append(path, id)
		for _, to := range next[id] {
			switch mark[to] {
			case visiting:
				start := slices.Index(path, to)
				return append(slices.Clone(path[start:]), to)
			case 0:
				if c := visit(to); c != nil {
					return c
				}
			}
		}
		path = path[:len(path)-1]
		mark[id] = finished
		return nil
	}
	for _, n := range b.Nodes {
		if mark[n.ID] == 0 {
			if c := visit(n.ID); c != nil {
				return c
			}
		}
	}
	return nil
}

func sortedByState(nodes []Node) []Node {
	out := slices.Clone(nodes)
	slices.SortStableFunc(out, func(a, b Node) int {
		return slices.Index(states, a.State) - slices.Index(states, b.State)
	})
	return out
}

const (
	cardW  = 200
	cardH  = 80
	colGap = 56
	rowGap = 16
)

type card struct {
	Node
	X, Y  int
	Label string
	Word  string
	Dot   string
	Class string
	Meta  string
}

type section struct {
	Epic          Epic
	Count         int
	Stalled       string
	Width, Height int
	Cards         []card
	Loose         []card
	Edges         template.HTML
}

type needsRow struct {
	Kind, Text, Age, Ref, URL string
	node                      Node
	since                     time.Time
}

var dots = map[string]string{
	"running":   "live",
	"review":    "live",
	"needs-you": "warn",
	"blocked":   "error",
	"done":      "ok",
}

func layout(b Board, epic Epic, idx int) section {
	var members []Node
	for _, n := range b.Nodes {
		if n.Epic == epic.ID {
			members = append(members, n)
		}
	}
	in := map[string]bool{}
	for _, n := range members {
		in[n.ID] = true
	}
	next := successors(b)
	prev := map[string][]string{}
	for _, n := range members {
		for _, to := range next[n.ID] {
			if in[to] {
				prev[to] = append(prev[to], n.ID)
			}
		}
	}
	linked := map[string]bool{}
	for to, from := range prev {
		linked[to] = true
		for _, f := range from {
			linked[f] = true
		}
	}
	byID := map[string]Node{}
	for _, n := range b.Nodes {
		byID[n.ID] = n
	}
	label := cardLabels(members)
	s := section{Epic: epic, Count: len(members)}
	var graph []Node
	for _, n := range members {
		if linked[n.ID] {
			graph = append(graph, n)
		} else {
			s.Loose = append(s.Loose, newCard(b, n, label[n.ID], byID, in, 0, 0))
		}
	}
	members = graph
	depth := map[string]int{}
	var depthOf func(string) int
	depthOf = func(id string) int {
		if d, ok := depth[id]; ok {
			return d
		}
		d := 0
		for _, p := range prev[id] {
			d = max(d, depthOf(p)+1)
		}
		depth[id] = d
		return d
	}
	cols := 0
	for _, n := range members {
		cols = max(cols, depthOf(n.ID)+1)
	}
	row := map[string]float64{}
	columns := make([][]Node, cols)
	for c := range cols {
		for _, n := range members {
			if depth[n.ID] == c {
				columns[c] = append(columns[c], n)
			}
		}
		weight := func(n Node) float64 {
			if len(prev[n.ID]) == 0 {
				return float64(slices.IndexFunc(members, func(m Node) bool { return m.ID == n.ID }))
			}
			sum := 0.0
			for _, p := range prev[n.ID] {
				sum += row[p]
			}
			return sum / float64(len(prev[n.ID]))
		}
		slices.SortStableFunc(columns[c], func(a, b Node) int {
			wa, wb := weight(a), weight(b)
			switch {
			case wa < wb:
				return -1
			case wa > wb:
				return 1
			}
			return 0
		})
		for r, n := range columns[c] {
			row[n.ID] = float64(r)
		}
	}
	rows := 0
	for _, col := range columns {
		rows = max(rows, len(col))
	}
	if cols == 0 {
		return s
	}
	s.Width = cols*cardW + (cols-1)*colGap
	s.Height = rows*cardH + (rows-1)*rowGap
	pos := map[string][2]int{}
	for c, col := range columns {
		for r, n := range col {
			x, y := c*(cardW+colGap), r*(cardH+rowGap)
			pos[n.ID] = [2]int{x, y}
			s.Cards = append(s.Cards, newCard(b, n, label[n.ID], byID, in, x, y))
		}
	}
	var svg strings.Builder
	fmt.Fprintf(&svg, `<svg class="edges" width="%d" height="%d" aria-hidden="true"><defs>`, s.Width, s.Height)
	for _, kind := range links {
		fmt.Fprintf(&svg, `<marker id="%s-%d" viewBox="0 0 6 6" refX="6" refY="3" markerWidth="6" markerHeight="6" markerUnits="userSpaceOnUse" orient="auto"><path d="M0,0 L6,3 L0,6 z" class="head %s"/></marker>`, kind, idx, kind)
	}
	svg.WriteString(`</defs>`)
	for _, e := range b.Edges {
		from, okFrom := pos[e.From]
		to, okTo := pos[e.To]
		if !okFrom || !okTo {
			continue
		}
		x1, y1 := from[0]+cardW, from[1]+cardH/2
		x2, y2 := to[0], to[1]+cardH/2
		dx := (x2 - x1) / 2
		fmt.Fprintf(&svg, `<path class="e %s" d="M%d,%d C%d,%d %d,%d %d,%d" marker-end="url(#%s-%d)"/>`,
			e.Kind, x1, y1, x1+dx, y1, x2-dx, y2, x2-1, y2, e.Kind, idx)
	}
	svg.WriteString(`</svg>`)
	s.Edges = template.HTML(svg.String())
	return s
}

func newCard(b Board, n Node, label string, byID map[string]Node, inEpic map[string]bool, x, y int) card {
	meta := []string{nodeRef(n)}
	if label == shortRepo(n.Repo) {
		meta[0] = n.Ref
	}
	if len(n.Merged) > 0 {
		meta = append(meta, "merged "+strings.Join(n.Merged, ", "))
	}
	word := strings.ReplaceAll(n.State, "-", " ")
	if n.Delivery != nil {
		word = n.Delivery.Stage
		if n.Delivery.Evidence != "" {
			meta = append(meta, n.Delivery.Evidence)
		}
	}
	for _, e := range b.Edges {
		if e.To == n.ID && !inEpic[e.From] {
			from := byID[e.From]
			word := map[string]string{"blocked-by": "after ", "stacked": "on "}[e.Kind]
			meta = append(meta, word+nodeRef(from))
		}
	}
	return card{
		Node:  n,
		X:     x,
		Y:     y,
		Label: label,
		Word:  word,
		Dot:   dots[n.State],
		Class: n.Kind + " " + n.State,
		Meta:  strings.Join(meta, " · "),
	}
}

func cardLabels(nodes []Node) map[string]string {
	seen := map[string]int{}
	for _, n := range nodes {
		seen[n.Title]++
	}
	var unique []string
	for _, n := range nodes {
		if seen[n.Title] == 1 {
			unique = append(unique, n.Title)
		}
	}
	prefix := sharedLead(unique)
	labels := map[string]string{}
	for _, n := range nodes {
		switch {
		case seen[n.Title] > 1 && n.Repo != "":
			labels[n.ID] = shortRepo(n.Repo)
		case prefix != "":
			labels[n.ID] = strings.TrimSpace(strings.TrimPrefix(n.Title, prefix))
		default:
			labels[n.ID] = n.Title
		}
	}
	return labels
}

func sharedLead(titles []string) string {
	if len(titles) < 2 {
		return ""
	}
	lead := []rune(titles[0])
	for _, t := range titles[1:] {
		r := []rune(t)
		n := 0
		for n < len(lead) && n < len(r) && lead[n] == r[n] {
			n++
		}
		lead = lead[:n]
	}
	end := len(lead)
	for end > 0 && !strings.ContainsRune(":/·—-", lead[end-1]) {
		end--
	}
	if end == 0 {
		return ""
	}
	lead = lead[:end]
	for _, t := range titles {
		if strings.TrimSpace(strings.TrimPrefix(t, string(lead))) == "" {
			return ""
		}
	}
	return string(lead)
}

func nodeRef(n Node) string {
	return strings.TrimSpace(shortRepo(n.Repo) + " " + n.Ref)
}

func shortRepo(repo string) string {
	if i := strings.LastIndex(repo, "/"); i >= 0 {
		return repo[i+1:]
	}
	return repo
}

const baseCSS = `@font-face{font-family:"Berkeley Mono";font-style:normal;font-weight:100 900;font-display:swap;src:local("Berkeley Mono"),local("BerkeleyMono-Regular"),url("https://cdn.uinaf.dev/fonts/berkeley-mono/variable/web/berkeley-mono-variable.woff2") format("woff2-variations")}
:root{color-scheme:dark;--font-mono:"Berkeley Mono",ui-monospace,"SF Mono","JetBrains Mono",Menlo,Consolas,"DejaVu Sans Mono",monospace;--bg:rgb(10,10,10);--bg-raised:rgb(23,23,23);--fg:rgb(229,229,229);--fg-strong:rgb(245,245,245);--fg-muted:rgb(163,163,163);--fg-subtle:rgb(128,128,128);--fg-faint:rgb(82,82,82);--neutral-500:rgb(115,115,115);--neutral-700:rgb(64,64,64);--border:rgb(38,38,38);--border-soft:rgba(38,38,38,.9);--border-hover:rgb(115,115,115);--accent:#d4ff3f;--ok:#7fd996;--warn:#d9c878;--error:#e07a8b;--radius-md:6px;--tracking-caps:.08em;--duration-fast:160ms;--ease-snappy:cubic-bezier(.22,1,.36,1)}
html,body{margin:0;background:var(--bg)}
.uinaf,.uinaf *,.uinaf *::before,.uinaf *::after{box-sizing:border-box}
.uinaf{background:var(--bg);color:var(--fg);font-family:var(--font-mono);-webkit-font-smoothing:antialiased;-moz-osx-font-smoothing:grayscale}
.uinaf ::selection{background:var(--accent);color:var(--bg)}
.u-dot{display:inline-block;flex:none;width:6px;height:6px;border-radius:999px;background:var(--fg-subtle)}
.u-dot--ok{background:var(--ok)}
.u-dot--warn{background:var(--warn)}
.u-dot--error{background:var(--error)}
.u-dot--live{background:var(--accent);box-shadow:0 0 10px rgba(212,255,63,.45)}`

var page = template.Must(template.New("board").Parse(`<!doctype html>
<html lang="en"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width, initial-scale=1">
<title>{{.Title}}</title>
<style>` + baseCSS + `
.board{padding:20px;border-radius:var(--radius-md);font-size:13px;line-height:1.3}
.board a{color:inherit;text-decoration:none}
.lbl{display:flex;gap:8px;margin:0 0 12px;font-size:10px;letter-spacing:var(--tracking-caps);text-transform:uppercase;color:var(--fg-subtle)}
.lbl .n{color:var(--fg-faint)}
.lbl a:hover{color:var(--fg)}
.lbl .stall{color:var(--warn)}
.flow{margin:0 0 20px;font-size:11px;color:var(--fg-subtle)}
.needs a{display:flex;align-items:center;gap:10px;padding:8px 0;border-top:1px solid var(--border-soft)}
.needs a:first-of-type{border-top:0;padding-top:0}
.needs .k{min-width:9ch;font-size:11px;color:var(--fg-subtle)}
.needs .q{flex:1;min-width:0;overflow:hidden;text-overflow:ellipsis;white-space:nowrap}
.needs .r{font-size:11px;color:var(--fg-subtle);white-space:nowrap}
.needs a:hover .q{color:var(--fg-strong)}
.band{display:flex;flex-wrap:wrap;gap:0 32px;padding-top:20px;margin-top:24px;border-top:1px solid var(--border-soft)}
.band:first-child{margin-top:0}
.epic{max-width:100%;overflow-x:auto}
.canvas{position:relative}
.canvas .card{position:absolute}
.loose{display:flex;flex-wrap:wrap;gap:16px}
.canvas+.loose{margin-top:16px}
.edges{position:absolute;inset:0;overflow:visible;pointer-events:none}
.e{fill:none;stroke:var(--neutral-700);stroke-width:1}
.e.stacked{stroke:var(--neutral-500);stroke-width:1.5}
.head{fill:var(--neutral-700)}
.head.stacked{fill:var(--neutral-500)}
.card{flex:none;box-sizing:border-box;width:200px;height:80px;padding:10px 12px;display:flex;flex-direction:column;justify-content:space-between;background:var(--bg-raised);border:1px solid var(--border);border-radius:5px;transition:border-color var(--duration-fast) var(--ease-snappy)}
.card.pr{border-style:dashed}
.card.needs-you{border-color:color-mix(in srgb,var(--warn) 35%,var(--border))}
.card.done{opacity:.42}
.card.queued .t{color:var(--fg-muted)}
.card:hover{border-color:var(--border-hover)}
.st{display:flex;align-items:center;gap:6px;font-size:10px;color:var(--fg-subtle)}
.t,.m{overflow:hidden;text-overflow:ellipsis;white-space:nowrap}
.t{color:var(--fg)}
.m{font-size:11px;color:var(--fg-subtle)}
</style></head>
<body><div class="uinaf board">
<div class="flow">{{.Flow}}</div>
{{- if .Needs}}
<div class="needs"><div class="lbl">needs you <span class="n">{{len .Needs}}</span></div>
{{- range .Needs}}
<a href="{{.URL}}"><span class="u-dot u-dot--warn"></span><span class="k">{{.Kind}}</span><span class="q">{{.Text}}</span><span class="r">{{.Age}} · {{.Ref}}</span></a>
{{- end}}
</div>
{{- end}}
{{- range .Bands}}
<div class="band">
{{- range .}}
<section class="epic">
<div class="lbl">{{if .Epic.URL}}<a href="{{.Epic.URL}}">{{.Epic.Title}}</a>{{else}}{{.Epic.Title}}{{end}} <span class="n">{{.Count}}</span>{{if .Stalled}} <span class="stall">stalled {{.Stalled}}</span>{{end}}</div>
{{- if .Cards}}
<div class="canvas" style="width:{{.Width}}px;height:{{.Height}}px">{{.Edges}}
{{- range .Cards}}
<a class="card {{.Class}}" href="{{.URL}}" title="{{.Title}}" style="left:{{.X}}px;top:{{.Y}}px">{{template "card" .}}</a>
{{- end}}
</div>
{{- end}}
{{- if .Loose}}
<div class="loose">
{{- range .Loose}}
<a class="card {{.Class}}" href="{{.URL}}" title="{{.Title}}">{{template "card" .}}</a>
{{- end}}
</div>
{{- end}}
</section>
{{- end}}
</div>
{{- end}}
</div></body></html>
{{- define "card"}}<span class="st"><span class="u-dot u-dot--{{.Dot}}"></span>{{.Word}}</span><span class="t">{{.Label}}</span><span class="m">{{.Meta}}</span>{{end}}
`))

func age(d time.Duration) string {
	switch {
	case d < time.Hour:
		return fmt.Sprintf("%dm", max(int(d.Minutes()), 0))
	case d < 48*time.Hour:
		return fmt.Sprintf("%dh", int(d.Hours()))
	case d < 14*24*time.Hour:
		return fmt.Sprintf("%dd", int(d.Hours()/24))
	}
	return fmt.Sprintf("%dw", int(d.Hours()/24/7))
}

func stamp(raw string) time.Time {
	t, _ := time.Parse(time.RFC3339, raw)
	return t
}

func inFlight(b Board) map[string]bool {
	open := map[string]bool{}
	for _, n := range b.Nodes {
		if n.State != "done" && n.State != "queued" {
			open[n.Epic] = true
		}
	}
	return open
}

func stalled(b Board) map[string]time.Duration {
	after := defaultStall
	if b.Stall != "" {
		after, _ = time.ParseDuration(b.Stall)
	}
	open, idle := inFlight(b), map[string]time.Duration{}
	for _, e := range b.Epics {
		if d := now().Sub(stamp(e.Active)); open[e.ID] && e.Active != "" && d >= after {
			idle[e.ID] = d
		}
	}
	return idle
}

func flowLine(b Board) string {
	wip := fmt.Sprintf("WIP %d", len(inFlight(b)))
	if b.Cap > 0 {
		wip += fmt.Sprintf("/%d", b.Cap)
	}
	parts := []string{wip}
	var landed []string
	var oldest time.Duration
	var proven time.Time
	for _, n := range b.Nodes {
		if n.Delivery == nil {
			continue
		}
		since := stamp(n.Delivery.Since)
		switch n.Delivery.Stage {
		case "landed":
			landed = append(landed, nodeRef(n)+" "+age(now().Sub(since)))
			oldest = max(oldest, now().Sub(since))
		case "deployed":
			oldest = max(oldest, now().Sub(since))
		case "proven":
			if since.After(proven) {
				proven = since
			}
		}
	}
	if len(landed) > 0 {
		parts = append(parts, "landed, not live: "+strings.Join(landed, ", "))
	}
	if oldest > 0 {
		parts = append(parts, "oldest in flight "+age(oldest))
	}
	if !proven.IsZero() {
		parts = append(parts, "last proven "+age(now().Sub(proven))+" ago")
	}
	idle := stalled(b)
	var quiet []string
	for _, e := range b.Epics {
		if d, ok := idle[e.ID]; ok {
			quiet = append(quiet, e.Title+" "+age(d))
		}
	}
	if len(quiet) > 0 {
		parts = append(parts, "stalled: "+strings.Join(quiet, ", "))
	}
	return strings.Join(parts, " · ")
}

func needRows(b Board) []needsRow {
	var rows []needsRow
	for _, n := range b.Nodes {
		if n.State != "needs-you" {
			continue
		}
		text := n.Need.Question
		if text == "" {
			text = n.Title
		}
		since := stamp(n.Need.Since)
		rows = append(rows, needsRow{
			Kind:  n.Need.Kind,
			Text:  text,
			Age:   age(now().Sub(since)),
			Ref:   nodeRef(n),
			URL:   n.URL,
			node:  n,
			since: since,
		})
	}
	slices.SortStableFunc(rows, func(a, b needsRow) int {
		if d := slices.Index(needs, a.Kind) - slices.Index(needs, b.Kind); d != 0 {
			return d
		}
		return a.since.Compare(b.since)
	})
	return rows
}

func renderBoard(b Board) ([]byte, error) {
	data := struct {
		Title string
		Flow  string
		Needs []needsRow
		Bands [][]section
	}{Title: b.Title, Flow: flowLine(b), Needs: needRows(b)}
	idle := stalled(b)
	single := false
	for i, e := range b.Epics {
		s := layout(b, e, i)
		if s.Count == 0 {
			continue
		}
		if d, ok := idle[e.ID]; ok {
			s.Stalled = age(d)
		}
		if s.Count == 1 && single {
			last := len(data.Bands) - 1
			data.Bands[last] = append(data.Bands[last], s)
			continue
		}
		data.Bands = append(data.Bands, []section{s})
		single = s.Count == 1
	}
	var buf bytes.Buffer
	if err := page.Execute(&buf, data); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

type option struct {
	Text        string
	Recommended bool
}

type decision struct {
	needsRow
	Options   []option
	Recommend string
}

var decisionPage = template.Must(template.New("decide").Parse(`<!doctype html>
<html lang="en"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width, initial-scale=1">
<title>{{.Title}}: decisions</title>
<style>` + baseCSS + `
.board{box-sizing:border-box;min-height:100vh;padding:20px;font-size:13px;line-height:1.4}
.board>*{max-width:680px}
.board a{color:inherit;text-decoration:none}
.lbl{display:flex;gap:8px;margin:0 0 12px;font-size:10px;letter-spacing:var(--tracking-caps);text-transform:uppercase;color:var(--fg-subtle)}
.lbl .n{color:var(--fg-faint)}
.card{box-sizing:border-box;margin:0 0 12px;padding:12px 14px;background:var(--bg-raised);border:1px solid color-mix(in srgb,var(--warn) 35%,var(--border));border-radius:5px}
.card .h{display:flex;align-items:center;gap:8px;font-size:11px;color:var(--fg-subtle)}
.card .h:hover{color:var(--fg)}
.card .r{margin-left:auto}
.q{margin:8px 0;color:var(--fg)}
ol{margin:0;padding-left:20px;color:var(--fg-subtle)}
li.rec{color:var(--fg)}
.tag{font-size:10px;color:var(--warn)}
pre{margin:0;padding:12px 14px;background:var(--bg-raised);border:1px solid var(--border);border-radius:5px;font-size:12px;white-space:pre-wrap;user-select:all}
.band{margin-top:24px}
</style></head>
<body><div class="uinaf board">
<div class="lbl">decisions <span class="n">{{len .Decisions}}</span></div>
{{- range .Decisions}}
<section class="card"><a class="h" href="{{.URL}}"><span class="u-dot u-dot--warn"></span>{{.Ref}}<span class="r">{{.Kind}} · {{.Age}}</span></a>
<p class="q">{{.Text}}</p>
{{- if .Options}}
<ol>{{range .Options}}<li{{if .Recommended}} class="rec"{{end}}>{{.Text}}{{if .Recommended}} <span class="tag">recommended</span>{{end}}</li>{{end}}</ol>
{{- end}}
</section>
{{- end}}
<div class="band"><div class="lbl">answer in one reply</div>
<pre>{{range .Decisions}}{{.Ref}}: {{.Recommend}}
{{end}}</pre></div>
</div></body></html>
`))

func renderDecisions(b Board) ([]byte, error) {
	data := struct {
		Title     string
		Decisions []decision
	}{Title: b.Title}
	for _, row := range needRows(b) {
		need := row.node.Need
		if need.Question == "" {
			continue
		}
		d := decision{needsRow: row, Recommend: need.Recommend}
		for _, o := range need.Options {
			d.Options = append(d.Options, option{Text: o, Recommended: o == need.Recommend})
		}
		data.Decisions = append(data.Decisions, d)
	}
	if len(data.Decisions) == 0 {
		return nil, errors.New("no needs-you node asks a question")
	}
	var buf bytes.Buffer
	if err := decisionPage.Execute(&buf, data); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

type ghIssue struct {
	ID         string `json:"id"`
	Number     int    `json:"number"`
	Title      string `json:"title"`
	URL        string `json:"url"`
	State      string `json:"state"`
	Repository struct {
		NameWithOwner string `json:"nameWithOwner"`
	} `json:"repository"`
	Labels struct {
		Nodes []ghLabel `json:"nodes"`
	} `json:"labels"`
	SubIssues struct {
		TotalCount int `json:"totalCount"`
	} `json:"subIssues"`
	BlockedBy struct {
		TotalCount int `json:"totalCount"`
		Nodes      []struct {
			Number     int    `json:"number"`
			State      string `json:"state"`
			Repository struct {
				NameWithOwner string `json:"nameWithOwner"`
			} `json:"repository"`
		} `json:"nodes"`
	} `json:"blockedBy"`
	PullRequests struct {
		TotalCount int    `json:"totalCount"`
		Nodes      []ghPR `json:"nodes"`
	} `json:"closedByPullRequestsReferences"`
	Comments struct {
		Nodes []struct {
			Body string `json:"body"`
		} `json:"nodes"`
	} `json:"comments"`
	Assignees struct {
		TotalCount int `json:"totalCount"`
	} `json:"assignees"`
	LinkedBranches struct {
		TotalCount int `json:"totalCount"`
	} `json:"linkedBranches"`
	UpdatedAt string `json:"updatedAt"`
	Timeline  struct {
		Nodes []struct {
			CreatedAt string  `json:"createdAt"`
			Label     ghLabel `json:"label"`
		} `json:"nodes"`
	} `json:"timelineItems"`
}

type ghPR struct {
	Number      int    `json:"number"`
	Title       string `json:"title"`
	URL         string `json:"url"`
	State       string `json:"state"`
	IsDraft     bool   `json:"isDraft"`
	BaseRefName string `json:"baseRefName"`
	HeadRefName string `json:"headRefName"`
	HeadRepo    *struct {
		NameWithOwner string `json:"nameWithOwner"`
	} `json:"headRepository"`
	Repository struct {
		NameWithOwner string `json:"nameWithOwner"`
	} `json:"repository"`
	ReviewRequests struct {
		Nodes []ghReviewRequest `json:"nodes"`
	} `json:"reviewRequests"`
	UpdatedAt string `json:"updatedAt"`
	Timeline  struct {
		Nodes []struct {
			CreatedAt string `json:"createdAt"`
			ghReviewRequest
		} `json:"nodes"`
	} `json:"timelineItems"`
}

type ghReviewRequest struct {
	RequestedReviewer struct {
		Login string `json:"login"`
	} `json:"requestedReviewer"`
}

type ghLabel struct {
	Name string `json:"name"`
}

type ghChildren struct {
	PageInfo struct {
		HasNextPage bool `json:"hasNextPage"`
	} `json:"pageInfo"`
	Nodes []ghIssue `json:"nodes"`
}

const issueFields = `
fragment fields on Issue {
  id number title url state updatedAt
  repository { nameWithOwner }
  labels(first: 20) { nodes { name } }
  subIssues(first: 1) { totalCount }
  assignees(first: 1) { totalCount }
  linkedBranches(first: 1) { totalCount }
  blockedBy(first: 20) { totalCount nodes { number state repository { nameWithOwner } } }
  closedByPullRequestsReferences(first: 20, includeClosedPrs: true) {
    totalCount
    nodes {
      number title url state isDraft baseRefName headRefName headRepository { nameWithOwner } repository { nameWithOwner }
      updatedAt
      reviewRequests(first: 20) { nodes { requestedReviewer { ... on User { login } } } }
      timelineItems(itemTypes: [REVIEW_REQUESTED_EVENT], last: 20) {
        nodes { ... on ReviewRequestedEvent { createdAt requestedReviewer { ... on User { login } } } }
      }
    }
  }
  comments(last: 10) { nodes { body } }
  timelineItems(itemTypes: [LABELED_EVENT], last: 20) { nodes { ... on LabeledEvent { createdAt label { name } } } }
}`

const ledgerFields = `body createdAt updatedAt repository { nameWithOwner } userContentEdits(last: 30) { nodes { editedAt diff } }`

const rootQuery = `query($owner: String!, $name: String!, $number: Int!) {
  viewer { login }
  repository(owner: $owner, name: $name) {
    issue(number: $number) { title url ` + ledgerFields + ` subIssues(first: 100) { pageInfo { hasNextPage } nodes { ...fields } } }
  }
}` + issueFields

const epicQuery = `query($id: ID!) {
  node(id: $id) { ... on Issue { ` + ledgerFields + ` subIssues(first: 100) { pageInfo { hasNextPage } nodes { ...fields } } } }
}` + issueFields

type ghLedger struct {
	Body       string `json:"body"`
	CreatedAt  string `json:"createdAt"`
	UpdatedAt  string `json:"updatedAt"`
	Repository struct {
		NameWithOwner string `json:"nameWithOwner"`
	} `json:"repository"`
	Edits struct {
		Nodes []struct {
			EditedAt string `json:"editedAt"`
			Diff     string `json:"diff"`
		} `json:"nodes"`
	} `json:"userContentEdits"`
}

var ledgerLine = regexp.MustCompile(`(?m)^\s*[-*] \[[ xX]\] #(\d+) (landed|deployed|proven|waived)\b:?[ \t]*(.*)$`)

func ledgerStages(body string) map[int]Delivery {
	out := map[int]Delivery{}
	for _, m := range ledgerLine.FindAllStringSubmatch(body, -1) {
		n, _ := strconv.Atoi(m[1])
		out[n] = Delivery{Stage: m[2], Evidence: strings.TrimSpace(m[3])}
	}
	return out
}

func (l ghLedger) deliveries(into map[string]Delivery) {
	type revision struct{ at, body string }
	revisions := []revision{{l.CreatedAt, l.Body}}
	if len(l.Edits.Nodes) > 0 {
		revisions = nil
		for _, e := range l.Edits.Nodes {
			revisions = append(revisions, revision{e.EditedAt, e.Diff})
		}
	}
	for n, d := range ledgerStages(l.Body) {
		ref := issueRef(l.Repository.NameWithOwner, n)
		if _, seen := into[ref]; seen {
			continue
		}
		d.Since = revisions[0].at
		for _, r := range revisions {
			if ledgerStages(r.body)[n].Stage != d.Stage {
				break
			}
			d.Since = r.at
		}
		into[ref] = d
	}
}

var graphql = ghGraphQL

func ghGraphQL(query string, vars map[string]string, into any) error {
	args := []string{"api", "graphql", "-f", "query=" + query}
	for k, v := range vars {
		flag := "-f"
		if k == "number" {
			flag = "-F"
		}
		args = append(args, flag, k+"="+v)
	}
	var stderr bytes.Buffer
	cmd := exec.Command("gh", args...)
	cmd.Stderr = &stderr
	data, err := cmd.Output()
	if err != nil {
		return fmt.Errorf("gh api graphql: %w: %s", err, strings.TrimSpace(stderr.String()))
	}
	var envelope struct {
		Data   json.RawMessage `json:"data"`
		Errors []struct {
			Message string `json:"message"`
		} `json:"errors"`
	}
	if err := json.Unmarshal(data, &envelope); err != nil {
		return fmt.Errorf("gh api graphql: %w", err)
	}
	if len(envelope.Errors) > 0 {
		return fmt.Errorf("gh api graphql: %s", envelope.Errors[0].Message)
	}
	if err := json.Unmarshal(envelope.Data, into); err != nil {
		return fmt.Errorf("gh api graphql: %w", err)
	}
	return nil
}

func fromGitHub(repo, number string) (Board, error) {
	owner, name, ok := strings.Cut(repo, "/")
	if !ok || owner == "" || name == "" || strings.Contains(name, "/") {
		return Board{}, fmt.Errorf("repository %q is not owner/repo", repo)
	}
	if n, err := strconv.Atoi(number); err != nil || n <= 0 {
		return Board{}, fmt.Errorf("root issue %q is not an issue number", number)
	}
	var root struct {
		Viewer struct {
			Login string `json:"login"`
		} `json:"viewer"`
		Repository struct {
			Issue *struct {
				ghLedger
				Title     string     `json:"title"`
				URL       string     `json:"url"`
				SubIssues ghChildren `json:"subIssues"`
			} `json:"issue"`
		} `json:"repository"`
	}
	if err := graphql(rootQuery, map[string]string{"owner": owner, "name": name, "number": number}, &root); err != nil {
		return Board{}, err
	}
	top := root.Repository.Issue
	if top == nil {
		return Board{}, fmt.Errorf("%s#%s is not an issue", repo, number)
	}
	if top.SubIssues.PageInfo.HasNextPage {
		return Board{}, fmt.Errorf("%s#%s has more than 100 sub-issues", repo, number)
	}
	b := Board{Title: top.Title, Edges: []Edge{}}
	rootEpic := Epic{ID: fmt.Sprintf("%s#%s", repo, number), Title: top.Title, URL: top.URL}
	var leaves []ghIssue
	type group struct {
		epic   Epic
		issues []ghIssue
		stages map[string]Delivery
		active []string
	}
	var groups []group
	for _, sub := range top.SubIssues.Nodes {
		if sub.SubIssues.TotalCount == 0 {
			leaves = append(leaves, sub)
			continue
		}
		g := group{stages: map[string]Delivery{}, active: []string{sub.UpdatedAt}}
		issues, err := descendants(sub, g.stages)
		if err != nil {
			return Board{}, err
		}
		if slices.Contains(sub.Labels.Nodes, ghLabel{Name: "needs-user"}) {
			issues = append([]ghIssue{sub}, issues...)
		}
		g.epic, g.issues = Epic{ID: issueRef(sub.Repository.NameWithOwner, sub.Number), Title: sub.Title, URL: sub.URL}, issues
		groups = append(groups, g)
	}
	if len(leaves) > 0 || len(groups) == 0 {
		g := group{epic: rootEpic, issues: leaves, stages: map[string]Delivery{}, active: []string{top.UpdatedAt}}
		top.deliveries(g.stages)
		groups = append([]group{g}, groups...)
	}
	shipped := map[string]bool{}
	for _, g := range groups {
		for ref, d := range g.stages {
			shipped[ref] = d.Stage == "proven" || d.Stage == "waived"
		}
	}
	var blockers [][2]string
	var prs []Node
	prRefs := map[string]ghPR{}
	for _, g := range groups {
		for _, is := range g.issues {
			id := issueRef(is.Repository.NameWithOwner, is.Number)
			if is.BlockedBy.TotalCount > len(is.BlockedBy.Nodes) || is.PullRequests.TotalCount > len(is.PullRequests.Nodes) {
				return Board{}, fmt.Errorf("%s has more blockers or pull requests than one page holds", id)
			}
			node := Node{ID: id, Epic: g.epic.ID, Kind: "issue", Title: is.Title, Ref: fmt.Sprintf("#%d", is.Number), Repo: is.Repository.NameWithOwner, URL: is.URL}
			openBlocker := false
			for _, bl := range is.BlockedBy.Nodes {
				ref := issueRef(bl.Repository.NameWithOwner, bl.Number)
				blockers = append(blockers, [2]string{ref, id})
				openBlocker = openBlocker || bl.State == "OPEN" && !shipped[ref]
			}
			needsUser := slices.Contains(is.Labels.Nodes, ghLabel{Name: "needs-user"})
			switch {
			case is.State != "OPEN":
				node.State = "done"
			case needsUser:
				node.State = "needs-you"
				node.Need = &Need{Kind: "decision", Since: is.UpdatedAt}
				if openBlocker {
					node.Need.Kind = "blocked"
				}
				for _, ev := range is.Timeline.Nodes {
					if ev.Label.Name == "needs-user" {
						node.Need.Since = ev.CreatedAt
					}
				}
				for i := len(is.Comments.Nodes) - 1; i >= 0 && node.Need.Question == ""; i-- {
					node.Need.Question, node.Need.Options, node.Need.Recommend = askedIn(is.Comments.Nodes[i].Body)
				}
			case openBlocker:
				node.State = "blocked"
			case is.PullRequests.TotalCount == 0 && is.Assignees.TotalCount == 0 && is.LinkedBranches.TotalCount == 0:
				node.State = "queued"
			default:
				node.State = "running"
			}
			g.active = append(g.active, is.UpdatedAt)
			if d, ok := g.stages[id]; ok {
				node.Delivery = &d
				g.active = append(g.active, d.Since)
				switch {
				case d.Stage == "proven" || d.Stage == "waived":
					node.State, node.Need = "done", nil
				case node.State == "done" || node.State == "queued":
					node.State = "running"
				}
			}
			for _, pr := range is.PullRequests.Nodes {
				ref := fmt.Sprintf("#%d", pr.Number)
				if pr.Repository.NameWithOwner != node.Repo {
					ref = shortRepo(pr.Repository.NameWithOwner) + ref
				}
				g.active = append(g.active, pr.UpdatedAt)
				switch pr.State {
				case "MERGED":
					node.Merged = append(node.Merged, ref)
				case "OPEN":
					prID := issueRef(pr.Repository.NameWithOwner, pr.Number)
					if _, dup := prRefs[prID]; dup {
						continue
					}
					prRefs[prID] = pr
					prNode := Node{ID: prID, Epic: g.epic.ID, Kind: "pr", State: "review", Title: pr.Title, Ref: fmt.Sprintf("#%d", pr.Number), Repo: pr.Repository.NameWithOwner, URL: pr.URL, Issue: id}
					switch {
					case pr.IsDraft:
						prNode.State = "running"
					case reviewRequested(pr, root.Viewer.Login):
						prNode.State = "needs-you"
						prNode.Need = &Need{Kind: "approval", Since: pr.UpdatedAt}
						for _, ev := range pr.Timeline.Nodes {
							if ev.RequestedReviewer.Login == root.Viewer.Login {
								prNode.Need.Since = ev.CreatedAt
							}
						}
					}
					prs = append(prs, prNode)
				}
			}
			b.Nodes = append(b.Nodes, node)
		}
		for _, at := range g.active {
			if at > g.epic.Active && isTime(at) {
				g.epic.Active = at
			}
		}
		b.Epics = append(b.Epics, g.epic)
	}
	b.Nodes = append(b.Nodes, prs...)
	onBoard := map[string]bool{}
	for _, n := range b.Nodes {
		onBoard[n.ID] = true
	}
	for _, bl := range blockers {
		edge := Edge{Kind: "blocked-by", From: bl[0], To: bl[1]}
		if onBoard[bl[0]] && !slices.Contains(b.Edges, edge) {
			b.Edges = append(b.Edges, edge)
		}
	}
	for baseID, base := range prRefs {
		for nextID, next := range prRefs {
			if baseID != nextID && base.HeadRepo != nil && base.HeadRepo.NameWithOwner == next.Repository.NameWithOwner && next.BaseRefName == base.HeadRefName {
				b.Edges = append(b.Edges, Edge{Kind: "stacked", From: baseID, To: nextID})
			}
		}
	}
	open := map[string]bool{}
	for _, n := range b.Nodes {
		open[n.ID] = n.State != "done"
	}
	for i, n := range b.Nodes {
		if n.Need == nil || n.Need.Kind != "decision" {
			continue
		}
		if slices.ContainsFunc(b.Edges, func(e Edge) bool { return e.Kind == "blocked-by" && e.From == n.ID && open[e.To] }) {
			b.Nodes[i].Need.Kind = "blocked"
		}
	}
	slices.SortStableFunc(b.Edges, func(x, y Edge) int { return strings.Compare(x.Kind+x.From+x.To, y.Kind+y.From+y.To) })
	if err := validate(b); err != nil {
		return Board{}, fmt.Errorf("board from %s#%s: %w", repo, number, err)
	}
	return b, nil
}

func descendants(parent ghIssue, stages map[string]Delivery) ([]ghIssue, error) {
	var children struct {
		Node struct {
			ghLedger
			SubIssues ghChildren `json:"subIssues"`
		} `json:"node"`
	}
	if err := graphql(epicQuery, map[string]string{"id": parent.ID}, &children); err != nil {
		return nil, err
	}
	if children.Node.SubIssues.PageInfo.HasNextPage {
		return nil, fmt.Errorf("%s has more than 100 sub-issues", issueRef(parent.Repository.NameWithOwner, parent.Number))
	}
	children.Node.deliveries(stages)
	var out []ghIssue
	for _, child := range children.Node.SubIssues.Nodes {
		out = append(out, child)
		if child.SubIssues.TotalCount == 0 {
			continue
		}
		deeper, err := descendants(child, stages)
		if err != nil {
			return nil, err
		}
		out = append(out, deeper...)
	}
	return out, nil
}

func reviewRequested(pr ghPR, login string) bool {
	return login != "" && slices.ContainsFunc(pr.ReviewRequests.Nodes, func(r ghReviewRequest) bool {
		return r.RequestedReviewer.Login == login
	})
}

func issueRef(repo string, number int) string {
	return fmt.Sprintf("%s#%d", repo, number)
}

var listItem = regexp.MustCompile(`^\s*(?:[-*+]|\d+[.)])\s+(.+)$`)

func askedIn(body string) (question string, options []string, recommend string) {
	lines := strings.Split(body, "\n")
	for i := len(lines) - 1; i >= 0; i-- {
		line := strings.TrimSpace(strings.TrimLeft(strings.TrimSpace(lines[i]), "#>-* "))
		line = strings.Trim(line, "*_")
		if !strings.HasSuffix(line, "?") {
			continue
		}
		for _, next := range lines[i+1:] {
			m := listItem.FindStringSubmatch(next)
			if m == nil {
				if strings.TrimSpace(next) == "" {
					continue
				}
				break
			}
			text := strings.TrimSpace(m[1])
			if plain, ok := strings.CutSuffix(text, "(recommended)"); ok {
				text = strings.TrimSpace(plain)
				recommend = text
			}
			options = append(options, text)
		}
		return line, options, recommend
	}
	return "", nil, ""
}
