package main

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"unicode"
)

type entry struct {
	name string
	dir  string
}

type block struct {
	entry
	start int
	end   int
}

type lines struct {
	v  []string
	nl bool
}

type state struct {
	nixPath string
	orig    lines
	cur     lines
	pending bool
}

func fatalMsg(format string, a ...any) {
	fmt.Fprintln(os.Stderr, "tmux-repo: "+fmt.Sprintf(format, a...))
}

func errf(format string, a ...any) {
	fmt.Fprintln(os.Stderr, fmt.Sprintf(format, a...))
}

func die(format string, a ...any) {
	fatalMsg(format, a...)
	os.Exit(1)
}

func readLines(path string) (lines, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return lines{}, err
	}
	s := string(b)
	nl := strings.HasSuffix(s, "\n")
	if nl {
		s = strings.TrimSuffix(s, "\n")
	}
	return lines{v: strings.Split(s, "\n"), nl: nl}, nil
}

func (l lines) clone() lines {
	return lines{v: append([]string(nil), l.v...), nl: l.nl}
}

func (l lines) bytes() []byte {
	s := strings.Join(l.v, "\n")
	if l.nl {
		s += "\n"
	}
	return []byte(s)
}

func (l lines) equal(o lines) bool {
	if l.nl != o.nl || len(l.v) != len(o.v) {
		return false
	}
	for i := range l.v {
		if l.v[i] != o.v[i] {
			return false
		}
	}
	return true
}

func writeFile(path string, data []byte) error {
	if len(data) == 0 {
		return fmt.Errorf("empty write, %s untouched", path)
	}
	info, err := os.Stat(path)
	if err != nil {
		return err
	}
	dir := filepath.Dir(path)
	f, err := os.CreateTemp(dir, ".tmux-repo-*")
	if err != nil {
		return err
	}
	tmp := f.Name()
	if _, err := f.Write(data); err != nil {
		f.Close()
		os.Remove(tmp)
		return err
	}
	if err := f.Chmod(info.Mode().Perm()); err != nil {
		f.Close()
		os.Remove(tmp)
		return err
	}
	if err := f.Close(); err != nil {
		os.Remove(tmp)
		return err
	}
	if err := os.Rename(tmp, path); err != nil {
		os.Remove(tmp)
		return err
	}
	return nil
}

func isCreateSession(line string) bool {
	t := strings.TrimLeftFunc(line, unicode.IsSpace)
	if !strings.HasPrefix(t, "create_session") {
		return false
	}
	rest := t[len("create_session"):]
	return rest != "" && unicode.IsSpace(rune(rest[0]))
}

func isClose(line string) bool {
	return strings.HasPrefix(strings.TrimLeftFunc(line, unicode.IsSpace), "'';")
}

func blockEnd(l lines, start int) int {
	i := start
	for i < len(l.v) && strings.HasSuffix(l.v[i], `\`) {
		i++
	}
	if i >= len(l.v) {
		return len(l.v) - 1
	}
	return i
}

func blocksOf(l lines) []block {
	var out []block
	for i := 0; i < len(l.v); {
		if !isCreateSession(l.v[i]) {
			i++
			continue
		}
		f := strings.FieldsFunc(l.v[i], unicode.IsSpace)
		end := blockEnd(l, i)
		if len(f) >= 3 {
			out = append(out, block{entry: entry{name: f[1], dir: f[2]}, start: i, end: end})
		}
		i = end + 1
	}
	return out
}

func hasName(bs []block, name string) bool {
	for _, b := range bs {
		if b.name == name {
			return true
		}
	}
	return false
}

func nameSet(bs []block) map[string]bool {
	m := make(map[string]bool, len(bs))
	for _, b := range bs {
		m[b.name] = true
	}
	return m
}

func splice(l *lines, pos int, ins []string) {
	newv := make([]string, 0, len(l.v)+len(ins))
	newv = append(newv, l.v[:pos]...)
	newv = append(newv, ins...)
	newv = append(newv, l.v[pos:]...)
	l.v = newv
}

func insertBlock(l *lines, name, dir, path string, at int) error {
	bs := blocksOf(*l)
	blockLines := []string{
		fmt.Sprintf("      create_session %s %s %s \\", name, dir, name),
		fmt.Sprintf("        commands %s \\", dir),
		fmt.Sprintf("        pi %s", dir),
	}
	if at < 0 {
		at = 0
	}
	if at < len(bs) {
		pos := bs[at].start
		var ins []string
		if pos > 0 && strings.TrimSpace(l.v[pos-1]) != "" {
			ins = append(ins, "")
		}
		ins = append(ins, blockLines...)
		ins = append(ins, "")
		splice(l, pos, ins)
		return nil
	}
	var pos int
	var prev string
	if len(bs) > 0 {
		end := bs[len(bs)-1].end
		pos = end + 1
		prev = l.v[end]
	} else {
		closeIdx := -1
		for i, line := range l.v {
			if isClose(line) {
				closeIdx = i
				break
			}
		}
		if closeIdx <= 0 {
			return fmt.Errorf("no place in %s to add a session", path)
		}
		pos = closeIdx
		prev = l.v[pos-1]
	}
	var ins []string
	if pos > 0 && prev != "" {
		ins = append(ins, "")
	}
	ins = append(ins, blockLines...)
	splice(l, pos, ins)
	return nil
}

func removeBlock(l *lines, name string) bool {
	bs := blocksOf(*l)
	idx := -1
	for i, b := range bs {
		if b.name == name {
			idx = i
			break
		}
	}
	if idx == -1 {
		return false
	}
	b := bs[idx]
	newv := make([]string, 0, len(l.v)-(b.end-b.start+1))
	newv = append(newv, l.v[:b.start]...)
	newv = append(newv, l.v[b.end+1:]...)
	gap := b.start
	if gap < len(newv) && strings.TrimSpace(newv[gap]) == "" {
		newv = append(newv[:gap], newv[gap+1:]...)
	} else if gap > 0 && strings.TrimSpace(newv[gap-1]) == "" {
		newv = append(newv[:gap-1], newv[gap:]...)
	}
	l.v = newv
	return true
}

func swapBlocks(l *lines, i, j int) {
	bs := blocksOf(*l)
	a, b := bs[i], bs[j]
	if a.start > b.start {
		a, b = b, a
	}
	newv := make([]string, 0, len(l.v))
	newv = append(newv, l.v[:a.start]...)
	newv = append(newv, l.v[b.start:b.end+1]...)
	newv = append(newv, l.v[a.end+1:b.start]...)
	newv = append(newv, l.v[a.start:a.end+1]...)
	newv = append(newv, l.v[b.end+1:]...)
	l.v = newv
}

func (s *state) current() (lines, error) {
	if s.pending {
		return s.cur, nil
	}
	return readLines(s.nixPath)
}

func (s *state) stage() error {
	if s.pending {
		return nil
	}
	l, err := readLines(s.nixPath)
	if err != nil {
		return err
	}
	s.orig = l.clone()
	s.cur = l.clone()
	s.pending = true
	return nil
}

func (s *state) unstage() {
	s.orig = lines{}
	s.cur = lines{}
	s.pending = false
}

func (s *state) countChanges() int {
	if !s.pending {
		return 0
	}
	cur := nameSet(blocksOf(s.cur))
	orig := nameSet(blocksOf(s.orig))
	n := 0
	for name := range cur {
		if !orig[name] {
			n++
		}
	}
	for name := range orig {
		if !cur[name] {
			n++
		}
	}
	if n == 0 && !s.cur.equal(s.orig) {
		n = 1
	}
	return n
}

func (s *state) add(dir string, at int) (string, bool) {
	if dir == "" {
		errf("no repo directory given")
		return "", false
	}
	info, err := os.Stat(dir)
	if err != nil || !info.IsDir() {
		errf("not a directory: %s", dir)
		return "", false
	}
	abs, err := filepath.Abs(dir)
	if err != nil {
		errf("not a directory: %s", dir)
		return "", false
	}
	abs, err = filepath.EvalSymlinks(abs)
	if err != nil {
		errf("not a directory: %s", dir)
		return "", false
	}
	name := filepath.Base(abs)
	if strings.IndexFunc(name+abs, unicode.IsSpace) >= 0 {
		errf("whitespace in repo path unsupported: %s", abs)
		return "", false
	}
	cur, err := s.current()
	if err != nil {
		fatalMsg("%s", err)
		return "", false
	}
	if hasName(blocksOf(cur), name) {
		errf("already registered: %s", name)
		return "", false
	}
	if err := s.stage(); err != nil {
		fatalMsg("%s", err)
		return "", false
	}
	if err := insertBlock(&s.cur, name, abs, s.nixPath, at); err != nil {
		fatalMsg("%s", err)
		return "", false
	}
	n := 0
	for _, b := range blocksOf(s.cur) {
		if b.name == name {
			n++
		}
	}
	if n != 1 {
		s.cur = s.orig.clone()
		s.unstage()
		fatalMsg("insert failed, staging reset")
		return "", false
	}
	fmt.Printf("staged add %s\n", name)
	return name, true
}

func (s *state) delete(name string) bool {
	cur, err := s.current()
	if err != nil {
		fatalMsg("%s", err)
		return false
	}
	if !hasName(blocksOf(cur), name) {
		errf("not registered: %s", name)
		return false
	}
	if err := s.stage(); err != nil {
		fatalMsg("%s", err)
		return false
	}
	if !removeBlock(&s.cur, name) || hasName(blocksOf(s.cur), name) {
		s.cur = s.orig.clone()
		s.unstage()
		fatalMsg("remove failed, staging reset")
		return false
	}
	fmt.Printf("staged remove %s\n", name)
	return true
}

func (s *state) move(name string, delta int) {
	cur, err := s.current()
	if err != nil {
		fatalMsg("%s", err)
		return
	}
	bs := blocksOf(cur)
	idx := -1
	for i, b := range bs {
		if b.name == name {
			idx = i
			break
		}
	}
	if idx == -1 {
		errf("not registered: %s", name)
		return
	}
	j := idx + delta
	if j < 0 {
		errf("already first")
		return
	}
	if j >= len(bs) {
		errf("already last")
		return
	}
	if err := s.stage(); err != nil {
		fatalMsg("%s", err)
		return
	}
	swapBlocks(&s.cur, idx, j)
}

func (s *state) flake() string {
	host, err := os.Hostname()
	if err != nil {
		host = ""
	}
	return filepath.Dir(filepath.Dir(s.nixPath)) + "#" + host
}

func runInherit(dir string, args ...string) error {
	cmd := exec.Command(args[0], args[1:]...)
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	if dir != "" {
		cmd.Dir = dir
	}
	return cmd.Run()
}

func (s *state) build() error {
	tmp, err := os.MkdirTemp("", "tmux-repo-*")
	if err != nil {
		return err
	}
	defer os.RemoveAll(tmp)
	return runInherit(tmp, "sudo", "nixos-rebuild", "build", "--flake", s.flake(), "--show-trace")
}

func (s *state) rebuild() error {
	return runInherit("", "sudo", "nixos-rebuild", "switch", "--flake", s.flake(), "--show-trace")
}

func start(name, dir string) error {
	if hasSession(name) {
		return nil
	}
	if err := runInherit("", "tmux", "new-session", "-d", "-s", name, "-c", dir, "-n", name); err != nil {
		return err
	}
	target := "=" + name + ":"
	if err := runInherit("", "tmux", "new-window", "-t", target, "-c", dir, "-n", "commands"); err != nil {
		return err
	}
	if err := runInherit("", "tmux", "new-window", "-t", target, "-c", dir, "-n", "pi"); err != nil {
		return err
	}
	return nil
}

func hasSession(name string) bool {
	return exec.Command("tmux", "has-session", "-t", "="+name).Run() == nil
}

func killSession(name string) {
	exec.Command("tmux", "kill-session", "-t", "="+name).Run()
}

func currentSession() string {
	if os.Getenv("TMUX") == "" {
		return ""
	}
	var out bytes.Buffer
	cmd := exec.Command("tmux", "display-message", "-p", "-t", os.Getenv("TMUX_PANE"), "#S")
	cmd.Stdout = &out
	if err := cmd.Run(); err != nil {
		return ""
	}
	return strings.TrimRight(out.String(), "\n")
}

func (s *state) enter(name string) bool {
	l, err := readLines(s.nixPath)
	if err != nil {
		fatalMsg("%s", err)
		return false
	}
	dir := ""
	for _, b := range blocksOf(l) {
		if b.name == name {
			dir = b.dir
			break
		}
	}
	if dir == "" {
		errf("staged only, apply first: %s", name)
		return false
	}
	if err := start(name, dir); err != nil {
		errf("warning: session %s not created", name)
		return false
	}
	if os.Getenv("TMUX") != "" {
		return runInherit("", "tmux", "switch-client", "-t", "="+name) == nil
	}
	return runInherit("", "tmux", "attach", "-d", "-t", "="+name) == nil
}

func (s *state) apply() {
	if !s.pending {
		l, err := readLines(s.nixPath)
		if err != nil {
			fatalMsg("%s", err)
			return
		}
		s.syncSessionOrder(l)
		fmt.Println("nothing staged")
		return
	}
	if s.cur.equal(s.orig) {
		s.syncSessionOrder(s.cur)
		s.unstage()
		fmt.Println("no net changes")
		return
	}
	origBs := blocksOf(s.orig)
	curBs := blocksOf(s.cur)
	origSet := nameSet(origBs)
	curSet := nameSet(curBs)
	var added []entry
	for _, b := range curBs {
		if !origSet[b.name] {
			added = append(added, b.entry)
		}
	}
	var removed []string
	seen := make(map[string]bool)
	for _, b := range origBs {
		if !curSet[b.name] && !seen[b.name] {
			seen[b.name] = true
			removed = append(removed, b.name)
		}
	}
	if err := writeFile(s.nixPath, s.cur.bytes()); err != nil {
		fatalMsg("%s", err)
		return
	}
	if err := s.build(); err != nil {
		if werr := writeFile(s.nixPath, s.orig.bytes()); werr != nil {
			fatalMsg("%s", werr)
		}
		s.unstage()
		fatalMsg("build failed, edit reverted")
		return
	}
	switched := s.rebuild() == nil
	for _, e := range added {
		if err := start(e.name, e.dir); err != nil {
			errf("warning: session %s not created", e.name)
		}
	}
	s.syncSessionOrder(s.cur)
	s.unstage()
	if switched {
		fmt.Println("applied")
	} else {
		fatalMsg("activation failed, file kept")
	}
	cur := currentSession()
	curRemoved := false
	for _, name := range removed {
		if name == cur {
			curRemoved = true
			continue
		}
		killSession(name)
	}
	if curRemoved {
		killSession(cur)
	}
}

type liveSession struct {
	id   int
	name string
}

type windowInfo struct {
	index  int
	id     string
	active bool
}

type migration struct {
	oldName   string
	tempName  string
	activeIdx int
	plIndex   int
	plID      string
}

func tmuxOut(args ...string) (string, error) {
	cmd := exec.Command("tmux", args...)
	out, err := cmd.Output()
	return string(out), err
}

func liveSessions() ([]liveSession, error) {
	out, err := tmuxOut("list-sessions", "-F", "#{session_id}\t#{session_name}")
	if err != nil {
		return nil, err
	}
	var res []liveSession
	for _, line := range strings.Split(strings.TrimRight(out, "\n"), "\n") {
		if line == "" {
			continue
		}
		p := strings.SplitN(line, "\t", 2)
		if len(p) < 2 {
			continue
		}
		id, err := strconv.Atoi(strings.TrimPrefix(p[0], "$"))
		if err != nil {
			continue
		}
		res = append(res, liveSession{id: id, name: p[1]})
	}
	return res, nil
}

func increasingPrefix(ds []liveSession) int {
	k := 0
	prev := -1
	for k < len(ds) && ds[k].id > prev {
		prev = ds[k].id
		k++
	}
	return k
}

func sessionWindows(name string) ([]windowInfo, error) {
	out, err := tmuxOut("list-windows", "-t", "="+name, "-F", "#{window_index}\t#{window_id}\t#{window_active}")
	if err != nil {
		return nil, err
	}
	var res []windowInfo
	for _, line := range strings.Split(strings.TrimRight(out, "\n"), "\n") {
		if line == "" {
			continue
		}
		p := strings.Split(line, "\t")
		if len(p) < 3 {
			continue
		}
		idx, err := strconv.Atoi(p[0])
		if err != nil {
			continue
		}
		res = append(res, windowInfo{index: idx, id: p[1], active: p[2] == "1"})
	}
	return res, nil
}

func migrateSessions(suffix []liveSession) error {
	var migs []migration
	cleanup := func() {
		for _, m := range migs {
			tmuxOut("kill-session", "-t", "="+m.tempName)
		}
	}
	for i, sess := range suffix {
		wins, err := sessionWindows(sess.name)
		if err != nil {
			cleanup()
			return err
		}
		if len(wins) == 0 {
			cleanup()
			return fmt.Errorf("session %s has no windows", sess.name)
		}
		activeIdx := wins[0].index
		for _, w := range wins {
			if w.active {
				activeIdx = w.index
				break
			}
		}
		temp := fmt.Sprintf("tmux-repo-tmp-%d-%d", os.Getpid(), i)
		if _, err := tmuxOut("new-session", "-d", "-s", temp, "-n", "placeholder", "sleep 300"); err != nil {
			cleanup()
			return err
		}
		pwins, err := sessionWindows(temp)
		if err != nil || len(pwins) == 0 {
			tmuxOut("kill-session", "-t", "="+temp)
			cleanup()
			if err == nil {
				err = fmt.Errorf("placeholder window missing")
			}
			return err
		}
		m := migration{oldName: sess.name, tempName: temp, activeIdx: activeIdx, plIndex: pwins[0].index, plID: pwins[0].id}
		migs = append(migs, m)
		for _, w := range wins {
			args := []string{"link-window"}
			if w.index == m.plIndex {
				args = append(args, "-k")
			}
			args = append(args, "-s", fmt.Sprintf("=%s:%d", sess.name, w.index), "-t", fmt.Sprintf("=%s:%d", temp, w.index))
			if _, err := tmuxOut(args...); err != nil {
				cleanup()
				return err
			}
		}
		cur, err := sessionWindows(temp)
		if err != nil {
			cleanup()
			return err
		}
		still := false
		for _, w := range cur {
			if w.id == m.plID {
				still = true
				break
			}
		}
		if still {
			if _, err := tmuxOut("kill-window", "-t", fmt.Sprintf("=%s:%d", temp, m.plIndex)); err != nil {
				cleanup()
				return err
			}
		}
		if _, err := tmuxOut("select-window", "-t", fmt.Sprintf("=%s:%d", temp, activeIdx)); err != nil {
			cleanup()
			return err
		}
	}
	oldToTemp := make(map[string]string, len(migs))
	for _, m := range migs {
		oldToTemp[m.oldName] = m.tempName
	}
	if out, err := tmuxOut("list-clients", "-F", "#{client_name}\t#{session_name}"); err == nil {
		for _, line := range strings.Split(strings.TrimRight(out, "\n"), "\n") {
			p := strings.SplitN(line, "\t", 2)
			if len(p) < 2 {
				continue
			}
			if temp, ok := oldToTemp[p[1]]; ok {
				tmuxOut("switch-client", "-c", p[0], "-t", "="+temp)
			}
		}
	}
	for _, m := range migs {
		if _, err := tmuxOut("kill-session", "-t", "="+m.oldName); err != nil {
			return err
		}
	}
	for _, m := range migs {
		if _, err := tmuxOut("rename-session", "-t", "="+m.tempName, m.oldName); err != nil {
			return err
		}
	}
	return nil
}

func (s *state) syncSessionOrder(l lines) {
	live, err := liveSessions()
	if err != nil {
		return
	}
	ids := make(map[string]int, len(live))
	for _, ls := range live {
		ids[ls.name] = ls.id
	}
	var desired []liveSession
	for _, b := range blocksOf(l) {
		if id, ok := ids[b.name]; ok {
			desired = append(desired, liveSession{id: id, name: b.name})
		}
	}
	k := increasingPrefix(desired)
	if k == len(desired) {
		return
	}
	if err := migrateSessions(desired[k:]); err != nil {
		errf("warning: session order not synced: %s", err)
	}
}

func runFzf(input string, args ...string) (string, int, error) {
	cmd := exec.Command("fzf", args...)
	cmd.Stdin = strings.NewReader(input)
	var out bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = os.Stderr
	err := cmd.Run()
	if err == nil {
		return out.String(), 0, nil
	}
	var ee *exec.ExitError
	if errors.As(err, &ee) {
		return out.String(), ee.ExitCode(), nil
	}
	return "", -1, err
}

func (s *state) pickRepo() (string, bool) {
	home, err := os.UserHomeDir()
	if err != nil {
		errf("%s", err)
		return "", false
	}
	var found []string
	check := func(dir string) {
		gi, err := os.Lstat(filepath.Join(dir, ".git"))
		if err == nil && gi.IsDir() {
			found = append(found, dir)
		}
	}
	check(home)
	if ents, err := os.ReadDir(home); err == nil {
		for _, e := range ents {
			if e.IsDir() {
				check(filepath.Join(home, e.Name()))
			}
		}
	}
	cur, err := s.current()
	if err != nil {
		fatalMsg("%s", err)
		return "", false
	}
	reg := make(map[string]bool)
	for _, b := range blocksOf(cur) {
		reg[b.name] = true
	}
	sort.Strings(found)
	var cands []string
	last := ""
	for _, p := range found {
		if p == last {
			continue
		}
		last = p
		if reg[filepath.Base(p)] {
			continue
		}
		cands = append(cands, p)
	}
	input := ""
	if len(cands) > 0 {
		input = strings.Join(cands, "\n") + "\n"
	}
	out, code, err := runFzf(input,
		"--print-query", "--reverse", "--height=60%",
		"--header=pick a repo, or type a path", "--prompt=add> ")
	if err != nil {
		errf("%s", err)
		return "", false
	}
	if code == 130 || (code != 0 && code != 1) {
		return "", false
	}
	raw := strings.TrimSuffix(out, "\n")
	parts := strings.Split(raw, "\n")
	query := ""
	if len(parts) > 0 {
		query = parts[0]
	}
	selection := ""
	if len(parts) > 1 {
		selection = parts[len(parts)-1]
	}
	if query != "" {
		if info, err := os.Stat(query); err == nil && info.IsDir() {
			return query, true
		}
	}
	if selection != "" {
		return selection, true
	}
	if query != "" {
		return query, true
	}
	return "", false
}

func (s *state) quit() {
	if s.pending && s.countChanges() != 0 {
		n := s.countChanges()
		header := fmt.Sprintf("%d staged, apply now?", n)
		out, code, err := runFzf("discard\napply\n",
			"--reverse", "--height=30%", "--header="+header, "--prompt=> ")
		if err == nil && code == 0 && strings.TrimSpace(out) == "apply" {
			s.apply()
		}
	}
}

func rowText(n int) string {
	plural := ""
	if n != 1 {
		plural = "s"
	}
	return fmt.Sprintf("apply (%d change%s)", n, plural)
}

func (s *state) menu() {
	focusName := ""
	focusPos := 1
	for {
		cur, err := s.current()
		if err != nil {
			die("%s", err)
		}
		n := s.countChanges()
		header := "enter attach | A add | D delete | K/J move | ctrl-s apply | esc quit"
		if n > 0 {
			header = fmt.Sprintf("enter attach | A add | D delete | K/J move | ctrl-s %s | esc quit", rowText(n))
		}
		items := []string{"+ add repo"}
		for _, b := range blocksOf(cur) {
			items = append(items, b.name)
		}
		pos := 1
		if focusName != "" {
			found := false
			for i, item := range items {
				if item == focusName {
					pos = i + 1
					found = true
					break
				}
			}
			if !found && focusPos > 0 {
				pos = focusPos
			}
		} else if focusPos > 0 {
			pos = focusPos
		}
		if pos > len(items) {
			pos = len(items)
		}
		if pos < 1 {
			pos = 1
		}
		args := []string{
			"--reverse", "--height=60%", "--expect=A,D,J,K,ctrl-s",
			"--header=" + header,
			"--prompt=repo> ",
		}
		if pos > 1 {
			args = append(args, fmt.Sprintf("--bind=load:pos(%d)", pos))
		}
		out, code, err := runFzf(strings.Join(items, "\n")+"\n", args...)
		if err != nil {
			die("%s", err)
		}
		if code != 0 {
			s.quit()
			return
		}
		raw := strings.TrimSuffix(out, "\n")
		parts := strings.Split(raw, "\n")
		key := ""
		if len(parts) > 0 {
			key = parts[0]
		}
		choice := ""
		if len(parts) > 1 {
			choice = parts[len(parts)-1]
		}
		choicePos := 1
		for i, item := range items {
			if item == choice {
				choicePos = i + 1
				break
			}
		}
		focusName = choice
		focusPos = choicePos
		insertAt := 0
		for i, b := range blocksOf(cur) {
			if b.name == choice {
				insertAt = i
				break
			}
		}
		addPick := func() {
			dir, ok := s.pickRepo()
			if !ok {
				return
			}
			if name, ok := s.add(dir, insertAt); ok {
				focusName = name
			}
		}
		switch key {
		case "A":
			addPick()
			continue
		case "D":
			if choice != "" && hasName(blocksOf(cur), choice) {
				idx := -1
				for i, b := range blocksOf(cur) {
					if b.name == choice {
						idx = i
						break
					}
				}
				if s.delete(choice) {
					newBs := blocksOf(s.cur)
					if idx >= 0 && idx < len(newBs) {
						focusName = newBs[idx].name
					} else if len(newBs) > 0 {
						focusName = newBs[len(newBs)-1].name
					} else {
						focusName = "+ add repo"
						focusPos = 1
					}
				}
			}
			continue
		case "J":
			if choice != "" && hasName(blocksOf(cur), choice) {
				s.move(choice, 1)
				focusName = choice
			}
			continue
		case "K":
			if choice != "" && hasName(blocksOf(cur), choice) {
				s.move(choice, -1)
				focusName = choice
			}
			continue
		case "ctrl-s":
			s.apply()
			continue
		}
		if choice == "" {
			s.quit()
			return
		}
		if choice == "+ add repo" {
			addPick()
			continue
		}
		if s.enter(choice) {
			return
		}
	}
}

func selfTest() error {
	fixture := `{ pkgs, ... }:
{
  home.file.".local/bin/tmux-init-sessions" = {
    executable = true;
    text = ''
      #!/usr/bin/env bash

      create_session alpha /home/s/alpha alpha \
        commands /home/s/alpha \
        pi /home/s/alpha \
        home /home/s \
` + " \n" + `
      create_session beta /home/s/beta beta \
        commands /home/s/beta \
        pi /home/s/beta

      create_session gamma /home/s/gamma gamma \
        commands /home/s/gamma \
        pi /home/s/gamma

      current=""
    '';
  };
}
`
	dir, err := os.MkdirTemp("", "tmux-repo-selftest-*")
	if err != nil {
		return fmt.Errorf("self-test: %w", err)
	}
	defer os.RemoveAll(dir)
	path := filepath.Join(dir, "tmux-init.nix")
	if err := os.WriteFile(path, []byte(fixture), 0o644); err != nil {
		return fmt.Errorf("self-test: %w", err)
	}
	orig, err := readLines(path)
	if err != nil {
		return fmt.Errorf("self-test: %w", err)
	}
	s := state{nixPath: path, pending: true, orig: orig.clone(), cur: orig.clone()}
	names := func() []string {
		var out []string
		for _, b := range blocksOf(s.cur) {
			out = append(out, b.name)
		}
		return out
	}
	if got := strings.Join(names(), " "); got != "alpha beta gamma" {
		return fmt.Errorf("self-test: initial entries = %q", got)
	}
	if err := insertBlock(&s.cur, "selftest-repo", "/tmp/selftest", path, len(blocksOf(s.cur))); err != nil {
		return fmt.Errorf("self-test: %w", err)
	}
	count := 0
	for _, b := range blocksOf(s.cur) {
		if b.name == "selftest-repo" {
			count++
		}
	}
	if count != 1 {
		return fmt.Errorf("self-test: insert not registered once")
	}
	if s.countChanges() != 1 {
		return fmt.Errorf("self-test: add not counted")
	}
	if !removeBlock(&s.cur, "selftest-repo") || !s.cur.equal(s.orig) {
		return fmt.Errorf("self-test: insert and remove did not round-trip")
	}
	if s.countChanges() != 0 {
		return fmt.Errorf("self-test: change count after revert = %d", s.countChanges())
	}
	if err := insertBlock(&s.cur, "middle", "/tmp/middle", path, 1); err != nil {
		return fmt.Errorf("self-test: %w", err)
	}
	if got := strings.Join(names(), " "); got != "alpha middle beta gamma" {
		return fmt.Errorf("self-test: middle insert gave %q", got)
	}
	if !removeBlock(&s.cur, "middle") || !s.cur.equal(s.orig) {
		return fmt.Errorf("self-test: middle insert round-trip failed")
	}
	swapBlocks(&s.cur, 1, 0)
	if got := strings.Join(names(), " "); got != "beta alpha gamma" {
		return fmt.Errorf("self-test: move up gave %q", got)
	}
	if s.countChanges() != 1 {
		return fmt.Errorf("self-test: reorder not counted")
	}
	swapBlocks(&s.cur, 0, 1)
	if !s.cur.equal(s.orig) {
		return fmt.Errorf("self-test: move did not round-trip")
	}
	if !removeBlock(&s.cur, "alpha") {
		return fmt.Errorf("self-test: remove alpha failed")
	}
	if strings.Contains(string(s.cur.bytes()), "home /home/s") {
		return fmt.Errorf("self-test: extra window left behind")
	}
	if got := strings.Join(names(), " "); got != "beta gamma" {
		return fmt.Errorf("self-test: after removing alpha = %q", got)
	}
	empty := lines{v: []string{"{", "  text = ''", "    '';", "}"}, nl: true}
	s.cur = empty.clone()
	s.orig = empty.clone()
	if err := insertBlock(&s.cur, "only", "/tmp/only", path, 0); err != nil {
		return fmt.Errorf("self-test: %w", err)
	}
	if got := strings.Join(names(), " "); got != "only" {
		return fmt.Errorf("self-test: insert into empty list = %q", got)
	}
	if !removeBlock(&s.cur, "only") || !s.cur.equal(s.orig) {
		return fmt.Errorf("self-test: empty list round-trip failed")
	}
	if got := increasingPrefix([]liveSession{{id: 0}, {id: 2}, {id: 5}, {id: 4}}); got != 3 {
		return fmt.Errorf("self-test: increasing prefix = %d", got)
	}
	if got := increasingPrefix([]liveSession{{id: 3}, {id: 2}}); got != 1 {
		return fmt.Errorf("self-test: decreasing prefix = %d", got)
	}
	return nil
}

func defaultNixPath() string {
	if p := os.Getenv("TMUX_REPO_NIX"); p != "" {
		return p
	}
	home, err := os.UserHomeDir()
	if err != nil {
		die("HOME not set")
	}
	return filepath.Join(home, "nixos-config", "modules", "tmux-init.nix")
}

func main() {
	if len(os.Args) > 1 && os.Args[1] == "--self-test" {
		if err := selfTest(); err != nil {
			die("%s", err)
		}
		fmt.Println("self-test ok")
		return
	}
	s := state{nixPath: defaultNixPath()}
	s.menu()
}
