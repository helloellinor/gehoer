package main

import (
	"bytes"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

// build is one commit, built and on its way to the devices.
type build struct {
	number int    // its version is 1.0.<number>
	commit string // all 40 digits
	branch string // "" when none is checked out
	domain string // the site the apps ask for newer versions
}

// trial tells whether what is built is a trial: of any commit but main's.
// The app then never asks for a newer version, for those that are out may
// lack what is being tried, and what it has saved. A try from main asks
// again.
func (b build) trial() bool { return b.branch != "main" }

func (b build) name() string {
	return strings.TrimSpace(b.commit[:7] + " " + b.branch)
}

// output runs a program and gives what it wrote.
func output(name string, args ...string) (string, error) {
	out, err := exec.Command(name, args...).Output()
	if exit := new(exec.ExitError); errors.As(err, &exit) {
		err = fmt.Errorf("%s: %w\n%s", name, err, exit.Stderr)
	}
	return strings.TrimSpace(string(out)), err
}

func git(args ...string) (string, error) { return output("git", args...) }

// prepare finds the commit, and lays in this folder what a build needs that
// is not in git.
func prepare(o options) (b build, err error) {
	root, err := git("rev-parse", "--show-toplevel")
	if err != nil {
		return b, err
	}
	if err := os.Chdir(root); err != nil {
		return b, err
	}
	if b.commit, err = git("rev-parse", "HEAD"); err != nil {
		return b, err
	}
	if b.branch, err = git("branch", "--show-current"); err != nil {
		return b, err
	}
	if err := b.unchanged(); err != nil {
		return b, err
	}
	folders, err := checkouts()
	if err != nil {
		return b, err
	}
	if b.domain = domain(folders); b.domain == "" {
		return b, errors.New("no GEHOER_DOMAIN, here or in .env: " +
			"the app would never again ask for a newer version")
	}
	if err := submodules(); err != nil {
		return b, err
	}
	if err := fonts(folders); err != nil {
		return b, err
	}
	if err := bakedPictures(folders); err != nil {
		return b, err
	}
	installed := []int{macVersion(macApp)}
	if o.phone {
		// a phone that is not there is told of before the building,
		// not after
		p, err := findPhone()
		if err != nil && !o.dry {
			return b, err
		}
		if err == nil {
			installed = append(installed, p.version())
		}
	}
	b.number, err = newNumber(installed...)
	return b, err
}

// unchanged fails when the files here are not those of the commit.
func (b build) unchanged() error {
	head, err := git("rev-parse", "HEAD")
	if err != nil {
		return err
	}
	if head != b.commit {
		return errors.New("another commit was checked out meanwhile")
	}
	changed, err := git("status", "--porcelain")
	if err == nil && changed != "" {
		err = fmt.Errorf("commit first, for one commit is built. "+
			"Not committed:\n%s", changed)
	}
	return err
}

// checkouts are the folders this repository is checked out in, this one
// first and then the main one.
func checkouts() ([]string, error) {
	out, err := git("worktree", "list", "--porcelain")
	if err != nil {
		return nil, err
	}
	here, err := os.Getwd()
	folders := []string{here}
	for line := range strings.Lines(out) {
		dir, ok := strings.CutPrefix(line, "worktree ")
		dir = strings.TrimSpace(dir)
		if ok && !slices.Contains(folders, dir) {
			folders = append(folders, dir)
		}
	}
	return folders, err
}

var domainLine = regexp.MustCompile(
	`(?m)^(?:export )?GEHOER_DOMAIN=["']?([^"'\s]+)`)

// domain is GEHOER_DOMAIN, or its line in the first .env that has one, as
// the scripts read it.
func domain(folders []string) string {
	if d := os.Getenv("GEHOER_DOMAIN"); d != "" {
		return d
	}
	for _, dir := range folders {
		data, _ := os.ReadFile(filepath.Join(dir, ".env"))
		if all := domainLine.FindAllSubmatch(data, -1); all != nil {
			return string(all[len(all)-1][1])
		}
	}
	return ""
}

// submodules fetches the submodules that are not here: git worktree add
// leaves them out.
func submodules() error {
	out, err := git("submodule", "status")
	if err != nil || !regexp.MustCompile(`(?m)^-`).MatchString(out) {
		return err
	}
	_, err = git("submodule", "update", "--init")
	return err
}

const fontFolder = "assets/fonts/hus"

// fonts copies the licensed fonts from the first checkout that has them.
// Without one the package scripts fetch them, or stop
// (scripts/fetch-fonts.sh).
func fonts(folders []string) error {
	for _, name := range []string{"UnionGothic-Logo.ttf",
		"UnionGothic-Vid.ttf", "Ndot-57.otf"} {
		for _, dir := range folders {
			from := filepath.Join(dir, fontFolder, name)
			data, err := os.ReadFile(from)
			if err != nil {
				continue
			}
			to := filepath.Join(fontFolder, name)
			if dir == folders[0] {
				break // here already
			}
			if err := os.WriteFile(to, data, 0o644); err != nil {
				return err
			}
			break
		}
	}
	return nil
}

const (
	bakedFolder = "assets/baked"
	// bakedFrom lies among the pictures copied here, and tells what
	// release they are of: its number, and its commit when that is
	// known. The game passes over it. Pictures without it were baked
	// here, and are left alone.
	bakedFrom = ".release"
	// wholeSet is how many a whole set is at the least (baked.sh)
	wholeSet = 100
)

// bakedPictures sees to it that there are baked pictures here: this
// folder's own, or the last release's. It warns when the pictures may be
// others than this commit would draw.
func bakedPictures(folders []string) error {
	if _, err := os.Stat("build/.baking"); err == nil {
		return errors.New("the pictures here are being baked, or a " +
			"bake was cut off: run scripts/bake-assets.sh")
	}
	from, err := os.ReadFile(filepath.Join(bakedFolder, bakedFrom))
	if err != nil && countPictures(bakedFolder) >= wholeSet {
		return nil // baked here
	}
	kept, err := releasePictures(folders)
	if err != nil {
		return err
	}
	release, err := os.ReadFile(filepath.Join(kept, bakedFrom))
	if err != nil {
		return err
	}
	if !bytes.Equal(from, release) {
		if err := os.RemoveAll(bakedFolder); err != nil {
			return err
		}
		err := os.CopyFS(bakedFolder, os.DirFS(kept))
		if err != nil {
			return err
		}
	}
	_, commit, _ := strings.Cut(strings.TrimSpace(string(release)), " ")
	return warnOfPictures(commit)
}

func countPictures(dir string) int {
	all, _ := filepath.Glob(filepath.Join(dir, "*.png"))
	return len(all)
}

// releasePictures is a folder with the last release's baked pictures. They
// are taken from the app on this Mac when that is a release. When it is one
// this program put there, they were taken before.
func releasePictures(folders []string) (string, error) {
	kept, err := state("baked")
	if err != nil {
		return "", err
	}
	unlock, err := lock("baked")
	if err != nil {
		return "", err
	}
	defer unlock()
	have := 0
	data, err := os.ReadFile(filepath.Join(kept, bakedFrom))
	if err == nil {
		number, _, _ := strings.Cut(string(data), " ")
		have, _ = strconv.Atoi(number)
	}
	number := macVersion(macApp)
	from := filepath.Join(macApp, "Contents/Resources", bakedFolder)
	if number <= have || isTry(number) ||
		countPictures(from) < wholeSet {
		if have > 0 {
			return kept, nil
		}
		// no release here: the newest set in any folder
		if from = newestPictures(folders); from == "" {
			return "", errors.New("no baked pictures in any " +
				"folder: run scripts/bake-assets.sh")
		}
		fmt.Println("No release on this Mac: the baked pictures are "+
			"from", from)
		number = 0
	}
	if err := os.RemoveAll(kept); err != nil {
		return "", err
	}
	if err := os.CopyFS(kept, os.DirFS(from)); err != nil {
		return "", err
	}
	commit := ""
	if number > 0 {
		commit = commitOf(number)
	}
	// written last: without it the set is not whole, and made anew
	return kept, os.WriteFile(filepath.Join(kept, bakedFrom),
		fmt.Appendf(nil, "%d %s\n", number, commit), 0o644)
}

// newestPictures is the set baked last in any of the folders.
func newestPictures(folders []string) (newest string) {
	var at int64
	for _, dir := range folders {
		dir = filepath.Join(dir, bakedFolder)
		info, err := os.Stat(dir)
		if err != nil || countPictures(dir) < wholeSet ||
			info.ModTime().Unix() <= at {
			continue
		}
		newest, at = dir, info.ModTime().Unix()
	}
	return newest
}

var stamped = regexp.MustCompile(
	`(?:game\.Commit=|vcs\.revision=)([0-9a-f]{40})`)

// commitOf is the commit the app on this Mac was built from, "" when it
// does not tell, or tells one that is not in this repository. The app's
// version is number: release.sh marks the commit with a tag by it.
func commitOf(number int) string {
	tag := fmt.Sprintf("refs/tags/slept-1.0.%d^{commit}", number)
	if c, err := git("rev-parse", "-q", "--verify", tag); err == nil {
		return c
	}
	out, _ := output("go", "version", "-m", macProgram)
	for _, m := range stamped.FindAllStringSubmatch(out, -1) {
		if _, err := git("cat-file", "-e", m[1]+"^{commit}"); err == nil {
			return m[1]
		}
	}
	return ""
}

// drawers are the folders where everything has a say in what the baked
// pictures look like. The files that ask for one count too, but for those of
// internal/game: they only have the pictures made in time.
var drawers = []string{"internal/bake", "internal/look",
	"internal/material", "assets/fonts"}

// warnOfPictures says so when files that draw the baked pictures have
// changed since the release's commit: the game would show the old ones, or
// work new ones out while it is played.
func warnOfPictures(release string) error {
	if release == "" {
		fmt.Println("WARNING: it is not known what commit the baked " +
			"pictures are from, so they may be old.")
		return nil
	}
	users, err := git("grep", "-l", `"gehoer/internal/bake"`, "HEAD",
		"--", "internal", ":!internal/game")
	if err != nil {
		return err
	}
	look := slices.Clone(drawers)
	for line := range strings.Lines(users) {
		look = append(look, strings.TrimSpace(
			strings.TrimPrefix(line, "HEAD:")))
	}
	args := append([]string{"diff", "--name-only", release, "HEAD", "--"},
		look...)
	out, err := git(args...)
	if err != nil {
		return err
	}
	var changed []string
	for f := range strings.Lines(out) {
		if f = strings.TrimSpace(f); !strings.HasSuffix(f, "_test.go") {
			changed = append(changed, f)
		}
	}
	if len(changed) > 0 {
		fmt.Printf("WARNING: these have a say in the baked pictures, "+
			"and have changed since the release (%s):\n  %s\n"+
			"The pictures are the release's: some may look old, or "+
			"come late. scripts/bake-assets.sh makes new ones.\n",
			release[:7], strings.Join(changed, "\n  "))
	}
	return nil
}

// isTry tells whether the Mac app of this number is one this program put
// there, and no release.
func isTry(number int) bool {
	path, err := state("mac-tries")
	if err != nil {
		return false
	}
	data, err := os.ReadFile(path)
	return !errors.Is(err, fs.ErrNotExist) && slices.Contains(
		strings.Fields(string(data)), strconv.Itoa(number))
}

// noteTry has isTry know the number.
func noteTry(number int) error {
	path, err := state("mac-tries")
	if err != nil {
		return err
	}
	f, err := os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
	if err != nil {
		return err
	}
	_, err = fmt.Fprintln(f, number)
	return errors.Join(err, f.Close())
}
