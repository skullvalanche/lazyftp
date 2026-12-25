package config

import (
	"os"
	"regexp"
	"testing"

	"github.com/BurntSushi/toml"
)

// Settings in the example are commented as "#name = value", prose as "# text".
func TestExampleConfigSettingsAreRecognised(t *testing.T) {
	data, err := os.ReadFile("../../config.toml.example")
	if err != nil {
		t.Fatal(err)
	}
	all := regexp.MustCompile(`(?m)^#([^ \n])`).ReplaceAllString(string(data), "$1")

	var c Config
	meta, err := toml.Decode(all, &c)
	if err != nil {
		t.Fatal(err)
	}
	if u := meta.Undecoded(); len(u) > 0 {
		t.Errorf("settings stfu_ftp would ignore: %v", u)
	}
	if !c.TabCyclesAll || len(c.KeyBindings) == 0 || len(c.Connections) == 0 {
		t.Errorf("example is missing settings: %+v", c)
	}
}
