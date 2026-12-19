package conformance

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

type Case struct {
	folder string
	Dir    string            `json:"-"`
	Files  map[string]string `json:"-"`

	Behaviour string     `json:"behaviour"`
	Norm      []Citation `json:"norm"`
	Pending   string     `json:"pending,omitempty"`
	Player    bool       `json:"player,omitempty"`
	Steps     []Step     `json:"steps"`
}

type Citation struct {
	Clause    string `json:"clause"`
	Page      string `json:"page"`
	Assertion string `json:"assertion"`
}

type Step struct {
	At      *float64                   `json:"at,omitempty"`
	Input   Input                      `json:"input"`
	State   map[string]json.RawMessage `json:"state,omitempty"`
	Focus   json.RawMessage            `json:"focus,omitempty"`
	Outputs map[string]json.RawMessage `json:"outputs,omitempty"`

	Diagnostics []json.RawMessage `json:"diagnostics,omitempty"`
	EditResults []json.RawMessage `json:"editResults,omitempty"`
}

type Input struct {
	Run       bool         `json:"run,omitempty"`
	Start     string       `json:"start,omitempty"`
	Stop      string       `json:"stop,omitempty"`
	Pause     string       `json:"pause,omitempty"`
	Resume    string       `json:"resume,omitempty"`
	Abort     string       `json:"abort,omitempty"`
	Set       string       `json:"set,omitempty"`
	Report    string       `json:"report,omitempty"`
	Key       string       `json:"key,omitempty"`
	Recognize *Recognition `json:"recognize,omitempty"`
	Shown     string       `json:"shown,omitempty"`
	Display   string       `json:"display,omitempty"`
	Leave     string       `json:"leave,omitempty"`

	Edit    json.RawMessage `json:"edit,omitempty"`
	Devices *Devices        `json:"devices,omitempty"`
	Users   []string        `json:"users,omitempty"`

	Interface  string `json:"interface,omitempty"`
	Value      string `json:"value,omitempty"`
	Event      string `json:"event,omitempty"`
	State      string `json:"state,omitempty"`
	Transition string `json:"transition,omitempty"`
	Type       string `json:"type,omitempty"`
	Width      int    `json:"width,omitempty"`
	Height     int    `json:"height,omitempty"`
}

// Recognition is one event the multimodal interaction module sends (A.3.18 pp.148–149).
type Recognition struct {
	Modality string `json:"modality"`
	Key      string `json:"key"`
}

// Devices is one device class's available devices, in availability order; Types and ScreenSizes give, by device, the media types
// it presents, any when absent, and its screenSize (A.3.20.4 p.160, A.3.5 Table A.19).
type Devices struct {
	Class       string              `json:"class"`
	Devices     []string            `json:"devices"`
	Types       map[string][]string `json:"types,omitempty"`
	ScreenSizes map[string]string   `json:"screenSizes,omitempty"`
}

type Event struct {
	Type, Interface, Key string
}

var eventSpec = regexp.MustCompile(`^(presentation|selection|attribution|preparation)(?::([^\[\]]+))?(?:\[([^\]]+)\])?$`)

func ParseEvent(spec string) (Event, error) {
	m := eventSpec.FindStringSubmatch(spec)
	if m == nil {
		return Event{}, fmt.Errorf("event %q is not type[:interface][[key]]", spec)
	}
	return Event{Type: m[1], Interface: m[2], Key: m[3]}, nil
}

var pendingIssue = regexp.MustCompile(`^https://github\.com/motadv/NCL4/issues/\d+$`)

var clause = regexp.MustCompile(`^[AD](\.\d+)+$`)

func (c Case) check() error {
	if c.Behaviour == "" {
		return fmt.Errorf("%s: names no behaviour", c.Dir)
	}
	if len(c.Norm) == 0 {
		return fmt.Errorf("%s: cites no norm clause", c.Dir)
	}
	for _, n := range c.Norm {
		if !clause.MatchString(n.Clause) || n.Page == "" || n.Assertion == "" {
			return fmt.Errorf("%s: citation %+v needs a clause like A.3.13, a page and an assertion", c.Dir, n)
		}
	}
	if c.Pending != "" && !pendingIssue.MatchString(c.Pending) {
		return fmt.Errorf("%s: pending %q names no issue of motadv/NCL4", c.Dir, c.Pending)
	}
	if len(c.Steps) == 0 {
		return fmt.Errorf("%s: has no steps", c.Dir)
	}
	return nil
}

func Load(root string) ([]Case, error) {
	var dirs []string
	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err == nil && !d.IsDir() && d.Name() == "case.json" {
			dirs = append(dirs, filepath.Dir(path))
		}
		return err
	})
	if err != nil {
		return nil, err
	}
	slices.SortFunc(dirs, compareNatural)
	cases := make([]Case, 0, len(dirs))
	for _, dir := range dirs {
		c, err := loadCase(root, dir)
		if err != nil {
			return nil, err
		}
		cases = append(cases, c)
	}
	return cases, nil
}

func loadCase(root, dir string) (Case, error) {
	rel, _ := filepath.Rel(root, dir)
	c := Case{Dir: filepath.ToSlash(rel), folder: dir}
	data, err := os.ReadFile(filepath.Join(dir, "case.json"))
	if err != nil {
		return c, err
	}
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&c); err != nil {
		return c, fmt.Errorf("%s/case.json: %w", c.Dir, err)
	}
	return c, c.check()
}

var number = regexp.MustCompile(`\d+|\D+`)

func compareNatural(a, b string) int {
	as, bs := number.FindAllString(a, -1), number.FindAllString(b, -1)
	for i := 0; i < len(as) && i < len(bs); i++ {
		x, errX := strconv.Atoi(as[i])
		y, errY := strconv.Atoi(bs[i])
		if errX == nil && errY == nil {
			if x != y {
				return x - y
			}
			continue
		}
		if c := strings.Compare(as[i], bs[i]); c != 0 {
			return c
		}
	}
	return len(as) - len(bs)
}
