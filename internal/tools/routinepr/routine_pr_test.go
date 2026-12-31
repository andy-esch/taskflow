// Package routinepr drives scripts/routine-pr.py as a black box against a
// disposable Git remote and a fake gh. The script stays standalone; these tests
// pin the contract routines/OPEN-PR.md relies on: a later run finds and extends
// the open PR, and never rewrites its branch.
package routinepr

import (
	"encoding/json"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

const routine = "weekly-task-sweep"

// fakeGH implements the few REST calls the script makes, over one JSON file.
const fakeGH = `#!/usr/bin/env python3
import json, os, re, sys
db = os.environ["FAKE_GH_DB"]
prs = json.load(open(db)) if os.path.exists(db) else []
method, path = sys.argv[3], sys.argv[4]
body = json.load(sys.stdin) if "--input" in sys.argv else {}
find = lambda n: next(p for p in prs if p["number"] == int(n))
out = {}
if m := re.match(r"repos/o/r/pulls\?state=(\w+).*page=(\d+)$", path):
    out = [p for p in prs if m[1] in ("all", p["state"])] if m[2] == "1" else []
elif path == "repos/o/r/pulls" and method == "POST":
    out = {"number": len(prs) + 1, "state": "open", "title": body["title"], "body": body["body"],
           "labels": [], "created_at": "2026-12-20T00:00:00Z", "html_url": "https://example.test/%d" % (len(prs) + 1),
           "head": {"ref": body["head"], "repo": {"full_name": "o/r"}}, "base": {"ref": body["base"]}}
    prs.append(out)
elif m := re.match(r"repos/o/r/pulls/(\d+)$", path):
    out = find(m[1])
    out.update(body)
elif m := re.match(r"repos/o/r/issues/(\d+)/labels$", path):
    find(m[1])["labels"] += [{"name": n} for n in body["labels"]]
elif re.match(r"repos/o/r/(labels|issues/\d+/comments)", path):
    pass
else:
    sys.exit("unexpected gh call: " + " ".join(sys.argv))
json.dump(prs, open(db, "w"))
print(json.dumps(out))
`

type pull struct {
	Number int    `json:"number"`
	State  string `json:"state"`
	Title  string `json:"title"`
	Body   string `json:"body"`
	Head   struct {
		Ref string `json:"ref"`
	} `json:"head"`
	Labels []struct {
		Name string `json:"name"`
	} `json:"labels"`
}

type receipt struct {
	Mode, Action, Branch string
	PR                   int
	Runs, Conflicts      []string
	BodyFile             string `json:"body_file"`
	Superseded           int
}

type fixture struct {
	t                        *testing.T
	root, remote, db, script string
	env                      []string
}

func newFixture(t *testing.T) *fixture {
	t.Helper()
	if _, err := exec.LookPath("python3"); err != nil {
		t.Skip("python3 is required")
	}
	script, err := filepath.Abs("../../../scripts/routine-pr.py")
	if err != nil {
		t.Fatal(err)
	}
	root := t.TempDir()
	f := &fixture{t: t, root: root, remote: filepath.Join(root, "remote.git"), db: filepath.Join(root, "prs.json"), script: script}
	bin := filepath.Join(root, "bin")
	config := filepath.Join(root, "gitconfig")
	f.write(filepath.Join(bin, "gh"), fakeGH, 0o755)
	f.write(config, "[user]\n\tname = Routine Fixture\n\temail = routine@example.test\n", 0o644)
	for _, entry := range os.Environ() {
		if !strings.HasPrefix(entry, "GIT_") && !strings.HasPrefix(entry, "PATH=") {
			f.env = append(f.env, entry)
		}
	}
	f.env = append(f.env, "PATH="+bin+string(os.PathListSeparator)+os.Getenv("PATH"), "FAKE_GH_DB="+f.db,
		"GIT_CONFIG_GLOBAL="+config, "GIT_CONFIG_NOSYSTEM=1", "GIT_TERMINAL_PROMPT=0")
	f.git(root, "init", "-q", "--bare", "-b", "main", f.remote)
	seed := filepath.Join(root, "seed")
	f.git(root, "init", "-q", "-b", "main", seed)
	f.git(seed, "remote", "add", "origin", f.remote)
	f.commit(seed, "task.md", "base\n")
	f.git(seed, "push", "-q", "origin", "main")
	return f
}

func (f *fixture) write(path, contents string, mode os.FileMode) {
	f.t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		f.t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(contents), mode); err != nil {
		f.t.Fatal(err)
	}
}

func (f *fixture) git(dir string, args ...string) string {
	f.t.Helper()
	cmd := exec.Command("git", args...)
	cmd.Dir, cmd.Env = dir, f.env
	out, err := cmd.CombinedOutput()
	if err != nil {
		f.t.Fatalf("git %v: %v\n%s", args, err, out)
	}
	return strings.TrimSpace(string(out))
}

func (f *fixture) commit(dir, file, contents string) string {
	f.t.Helper()
	f.write(filepath.Join(dir, file), contents, 0o644)
	f.git(dir, "add", file)
	f.git(dir, "commit", "-q", "-m", "change "+file)
	return f.git(dir, "rev-parse", "HEAD")
}

// session is one scheduled run: a new clone of main on its own branch.
func (f *fixture) session(branch string) string {
	f.t.Helper()
	dir := filepath.Join(f.root, branch)
	f.git(f.root, "clone", "-q", f.remote, dir)
	f.git(dir, "checkout", "-q", "-b", branch)
	return dir
}

func (f *fixture) run(dir string, wantExit int, args ...string) receipt {
	f.t.Helper()
	cmd := exec.Command("python3", append([]string{f.script, "--repo", dir, "--github-repo", "o/r"}, args...)...)
	cmd.Env = f.env
	var stderr strings.Builder
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	exit := 0
	if err != nil {
		var exitErr *exec.ExitError
		if !errors.As(err, &exitErr) {
			f.t.Fatal(err)
		}
		exit = exitErr.ExitCode()
	}
	if exit != wantExit {
		f.t.Fatalf("%v exited %d, want %d\n%s%s", args, exit, wantExit, out, stderr.String())
	}
	var r receipt
	if len(out) > 0 {
		if err := json.Unmarshal(out, &r); err != nil {
			f.t.Fatalf("%v printed %q: %v", args, out, err)
		}
	}
	return r
}

func (f *fixture) adopt(dir string, wantExit int) receipt {
	f.t.Helper()
	return f.run(dir, wantExit, "adopt", "--routine", routine)
}

func (f *fixture) publish(dir, branch, date string, wantExit int) receipt {
	f.t.Helper()
	body := filepath.Join(f.root, "body.md")
	f.write(body, "body "+date+"\n", 0o644)
	return f.run(dir, wantExit, "publish", "--routine", routine, "--branch", branch,
		"--title", "sweep "+date, "--body-file", body, "--run-date", date)
}

func (f *fixture) pulls() []pull {
	f.t.Helper()
	raw, err := os.ReadFile(f.db)
	if err != nil {
		f.t.Fatal(err)
	}
	var prs []pull
	if err := json.Unmarshal(raw, &prs); err != nil {
		f.t.Fatal(err)
	}
	return prs
}

func (f *fixture) savePulls(edit func([]map[string]any)) {
	f.t.Helper()
	raw, err := os.ReadFile(f.db)
	if err != nil {
		f.t.Fatal(err)
	}
	var prs []map[string]any
	if err := json.Unmarshal(raw, &prs); err != nil {
		f.t.Fatal(err)
	}
	edit(prs)
	if raw, err = json.Marshal(prs); err != nil {
		f.t.Fatal(err)
	}
	f.write(f.db, string(raw), 0o644)
}

// firstRun publishes run one and returns the head it left on the remote.
func (f *fixture) firstRun() string {
	f.t.Helper()
	dir := f.session("run-1")
	if got := f.adopt(dir, 0); got.Mode != "fresh" {
		f.t.Fatalf("first adopt mode = %q, want fresh", got.Mode)
	}
	f.commit(dir, "one.md", "one\n")
	if got := f.publish(dir, "run-1", "2026-12-20", 0); got.Action != "created" || got.PR != 1 {
		f.t.Fatalf("first publish = %+v", got)
	}
	return f.git(f.remote, "rev-parse", "run-1")
}

func (f *fixture) requireAncestor(ancestor, branch string) {
	f.t.Helper()
	f.git(f.remote, "merge-base", "--is-ancestor", ancestor, branch)
}

func TestLaterRunUpdatesTheOpenPR(t *testing.T) {
	f := newFixture(t)
	first := f.firstRun()
	// main moves, and the owner pushes to the PR branch by hand, between runs.
	seed := filepath.Join(f.root, "seed")
	f.commit(seed, "main.md", "main\n")
	f.git(seed, "push", "-q", "origin", "main")
	byHand := f.commit(filepath.Join(f.root, "run-1"), "owner.md", "owner\n")
	f.git(filepath.Join(f.root, "run-1"), "push", "-q", "origin", "run-1")

	dir := f.session("run-2")
	got := f.adopt(dir, 0)
	if got.Mode != "stack" || got.PR != 1 || got.Branch != "run-1" {
		t.Fatalf("adopt = %+v, want stack on PR 1", got)
	}
	for _, file := range []string{"one.md", "main.md", "owner.md"} {
		if _, err := os.Stat(filepath.Join(dir, file)); err != nil {
			t.Errorf("adopted tree lacks %s: %v", file, err)
		}
	}
	if body, err := os.ReadFile(got.BodyFile); err != nil || strings.TrimSpace(string(body)) != "body 2026-12-20" {
		t.Errorf("body_file = %q, %v; want the first run's body without its marker", body, err)
	}
	f.commit(dir, "two.md", "two\n")
	if got := f.publish(dir, "run-2", "2026-12-27", 0); got.Action != "updated" || got.PR != 1 || len(got.Runs) != 2 {
		t.Fatalf("publish = %+v, want PR 1 updated with two runs", got)
	}
	prs := f.pulls()
	if len(prs) != 1 || prs[0].Title != "sweep 2026-12-27" || !strings.Contains(prs[0].Body, `"runs": ["2026-12-20", "2026-12-27"]`) {
		t.Fatalf("pull requests = %+v, want one covering both runs", prs)
	}
	f.requireAncestor(first, "run-1")
	f.requireAncestor(byHand, "run-1")
}

func TestOnlyThisRoutinesOpenPRIsAdopted(t *testing.T) {
	for name, edit := range map[string]func(map[string]any){
		"other routine": func(pr map[string]any) { pr["labels"] = []map[string]string{{"name": "routine:code-quality-audit"}} },
		"unlabelled":    func(pr map[string]any) { pr["labels"] = []any{} },
		"closed":        func(pr map[string]any) { pr["state"] = "closed" },
		"fork":          func(pr map[string]any) { pr["head"].(map[string]any)["repo"] = map[string]string{"full_name": "x/r"} },
	} {
		t.Run(name, func(t *testing.T) {
			f := newFixture(t)
			f.firstRun()
			f.savePulls(func(prs []map[string]any) { edit(prs[0]) })
			if got := f.adopt(f.session("run-2"), 0); got.Mode != "fresh" {
				t.Fatalf("adopt mode = %q, want fresh", got.Mode)
			}
		})
	}
}

func TestPRClosedDuringTheRunIsLeftAlone(t *testing.T) {
	f := newFixture(t)
	first := f.firstRun()
	dir := f.session("run-2")
	f.adopt(dir, 0)
	f.commit(dir, "two.md", "two\n")
	f.savePulls(func(prs []map[string]any) { prs[0]["state"] = "closed" })
	f.publish(dir, "run-2", "2026-12-27", 4)
	if head := f.git(f.remote, "rev-parse", "run-1"); head != first {
		t.Fatalf("closed PR's branch moved to %s", head)
	}
	if prs := f.pulls(); len(prs) != 1 {
		t.Fatalf("got %d pull requests, want 1", len(prs))
	}
}

func TestConflictWithMainIsReportedAndNotPublished(t *testing.T) {
	f := newFixture(t)
	dir := f.session("run-1")
	f.adopt(dir, 0)
	f.commit(dir, "task.md", "from the PR\n")
	f.publish(dir, "run-1", "2026-12-20", 0)
	seed := filepath.Join(f.root, "seed")
	f.commit(seed, "task.md", "from main\n")
	f.git(seed, "push", "-q", "origin", "main")

	dir = f.session("run-2")
	if got := f.adopt(dir, 3); len(got.Conflicts) != 1 || got.Conflicts[0] != "task.md" {
		t.Fatalf("conflicts = %v, want [task.md]", got.Conflicts)
	}
	f.publish(dir, "run-2", "2026-12-27", 2)
}

func TestRefusedPushMovesEveryCommitToANewPR(t *testing.T) {
	f := newFixture(t)
	first := f.firstRun()
	f.write(filepath.Join(f.remote, "hooks", "update"), "#!/bin/sh\n[ \"$1\" != refs/heads/run-1 ]\n", 0o755)
	dir := f.session("run-2")
	f.adopt(dir, 0)
	f.commit(dir, "two.md", "two\n")
	if got := f.publish(dir, "run-2", "2026-12-27", 0); got.Action != "superseded" || got.Superseded != 1 || got.PR != 2 {
		t.Fatalf("publish = %+v, want PR 1 superseded by PR 2", got)
	}
	f.requireAncestor(first, "run-2")
	prs := f.pulls()
	if prs[0].State != "closed" || prs[1].State != "open" || prs[1].Labels[0].Name != "routine:"+routine {
		t.Fatalf("pull requests = %+v", prs)
	}
}
