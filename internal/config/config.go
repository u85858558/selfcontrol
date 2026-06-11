// Package config loads user settings and blocklists. Only the client reads it
// (the daemon gets domains over IPC). Priority: user config → system template →
// built-in default; edits always save to the user path.
package config

import (
	"os"
	"path/filepath"
	"sort"
	"strings"

	"gopkg.in/yaml.v3"
)

const SystemPath = "/etc/selfcontrol/config.yaml"

type Config struct {
	Blocklists       map[string][]string `yaml:"blocklists"`
	DefaultBlocklist string              `yaml:"default_blocklist"`
	MinDuration      string              `yaml:"min_duration"`
}

// Resolved carries the config, where to save edits, and where it loaded from.
type Resolved struct {
	Config     *Config
	SavePath   string
	LoadedFrom string
}

func Default() *Config {
	return &Config{
		DefaultBlocklist: "focus",
		MinDuration:      "15m",
		Blocklists: map[string][]string{
			"focus": {
				"youtube.com", "www.youtube.com",
				"reddit.com", "www.reddit.com",
				"twitter.com", "x.com",
				"instagram.com", "tiktok.com",
			},
		},
	}
}

func UserPath() (string, error) {
	dir, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "selfcontrol", "config.yaml"), nil
}

// LoadResolved never fails: it falls back to the built-in Default().
func LoadResolved() *Resolved {
	userPath, err := UserPath()
	if err != nil {
		return &Resolved{Config: Default(), SavePath: "", LoadedFrom: "built-in default"}
	}

	if c, err := Load(userPath); err == nil {
		return &Resolved{Config: c, SavePath: userPath, LoadedFrom: userPath}
	}
	if c, err := Load(SystemPath); err == nil {
		return &Resolved{Config: c, SavePath: userPath, LoadedFrom: SystemPath}
	}
	return &Resolved{Config: Default(), SavePath: userPath, LoadedFrom: "built-in default"}
}

func Load(path string) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var c Config
	if err := yaml.Unmarshal(data, &c); err != nil {
		return nil, err
	}
	if c.Blocklists == nil {
		c.Blocklists = map[string][]string{}
	}
	return &c, nil
}

// Save atomically writes the config (source comments are lost, as expected for a
// file managed by the editor).
func Save(c *Config, path string) error {
	if path == "" {
		return os.ErrInvalid
	}
	data, err := yaml.Marshal(c)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, data, 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}

func (c *Config) ListNames() []string {
	names := make([]string, 0, len(c.Blocklists))
	for name := range c.Blocklists {
		names = append(names, name)
	}
	sort.Strings(names)
	return names
}

func (c *Config) AddDomain(list, domain string) bool {
	d := normalize(domain)
	if d == "" {
		return false
	}
	for _, ex := range c.Blocklists[list] {
		if ex == d {
			return false
		}
	}
	c.Blocklists[list] = append(c.Blocklists[list], d)
	sort.Strings(c.Blocklists[list])
	return true
}

func (c *Config) RemoveDomain(list, domain string) {
	cur := c.Blocklists[list]
	out := cur[:0]
	for _, d := range cur {
		if d != domain {
			out = append(out, d)
		}
	}
	c.Blocklists[list] = out
}

func (c *Config) CreateList(name string) bool {
	name = normalize(name)
	if name == "" {
		return false
	}
	if _, ok := c.Blocklists[name]; ok {
		return false
	}
	if c.Blocklists == nil {
		c.Blocklists = map[string][]string{}
	}
	c.Blocklists[name] = []string{}
	return true
}

func (c *Config) DeleteList(name string) {
	delete(c.Blocklists, name)
}

func normalize(s string) string {
	return strings.ToLower(strings.TrimSpace(s))
}
