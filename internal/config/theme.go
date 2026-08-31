package config

import (
	"fmt"
	"os"
	"reflect"
	"sync"

	"github.com/BurntSushi/toml"
)

var defaultTheme = ThemeStyles{
	Border:     "#a277ff",
	Accent:     "#61ffca",
	Muted:      "#6d6a7f",
	Text:       "#edecee",
	TextSel:    "#ffffff",
	Key:        "#a277ff",
	Match:      "#61ffca",
	Desc:       "#9692a8",
	DescSel:    "#edecee",
	SelBg:      "#3d375e",
	SelText:    "#110f18",
	ScrollInfo: "#a277ff",
	GhostText:  "#4B4A4C",
	History:    "#1a2d36",
	HistorySel: "#61ffca",
	Sys:        "#1e1d28",
	SysSel:     "#a277ff",
	Alias:      "#2a2342",
	AliasSel:   "#a277ff",
}

var (
	themeMu     sync.RWMutex
	themeStyles = defaultTheme
)

func Theme() ThemeStyles {
	themeMu.RLock()
	defer themeMu.RUnlock()
	return themeStyles
}

type ThemeStyles struct {
	Border     string `toml:"border"`
	Accent     string `toml:"accent"`
	Muted      string `toml:"muted"`
	Text       string `toml:"text"`
	TextSel    string `toml:"text_sel"`
	Key        string `toml:"key"`
	Match      string `toml:"match"`
	Desc       string `toml:"desc"`
	DescSel    string `toml:"desc_sel"`
	SelBg      string `toml:"sel_bg"`
	SelText    string `toml:"sel_text"`
	ScrollInfo string `toml:"scroll_info"`
	GhostText  string `toml:"ghost_text"`
	Sys        string `toml:"sys"`
	SysSel     string `toml:"sys_sel"`
	History    string `toml:"hist"`
	HistorySel string `toml:"hist_sel"`
	Alias      string `toml:"alias"`
	AliasSel   string `toml:"alias_sel"`
}

// LoadTheme reads theme.toml at filePath
// Missing file - use defaults silently
// Missing/empty fields - fall back to the default value for that field
func LoadTheme(filePath string) {
	themeMu.Lock()
	defer themeMu.Unlock()

	themeStyles = defaultTheme

	err := loadOmarchyTheme(filePath)
	if err != nil {
		return
	}

	data, err := os.ReadFile(filePath)
	if err != nil {
		// missing or unreadable file: use defaults
		return
	}

	var t ThemeStyles
	if _, err := toml.Decode(string(data), &t); err != nil {
		return
	}

	applyThemeWithFallback(&themeStyles, t, defaultTheme)
}

// LoadOmarchyTheme reads /.local/state/omarchy/current/theme/colors.toml and writes to theme.toml
func loadOmarchyTheme(filepath string) error {
	var colors struct {
		Accent            string `toml:"accent"`
		Selection         string `toml:"selection"`
		Muted             string `toml:"muted"`
		Background        string `toml:"background"`
		DarkBackground    string `toml:"dark_background"`
		DarkerBackground  string `toml:"darker_background"`
		LighterBackground string `toml:"lighter_background"`
		Foreground        string `toml:"foreground"`
		DarkForeground    string `toml:"dark_foreground"`
		LightForeground   string `toml:"light_foreground"`
		Red               string `toml:"red"`
		Yellow            string `toml:"yellow"`
		Orange            string `toml:"orange"`
		Green             string `toml:"green"`
		Cyan              string `toml:"cyan"`
		Blue              string `toml:"blue"`
		Magenta           string `toml:"magenta"`
		Brown             string `toml:"brown"`
		BrightRed         string `toml:"bright_red"`
		BrightYellow      string `toml:"bright_yellow"`
		BrightGreen       string `toml:"bright_green"`
		BrightCyan        string `toml:"bright_cyan"`
		BrightBlue        string `toml:"bright_blue"`
		BrightMagenta     string `toml:"bright_magenta"`
	}
	omarchyPath := OmarchyPath()
	if omarchyPath == "" {
		return fmt.Errorf("failed to read from %s", omarchyPath)
	}

	_, err := toml.DecodeFile(omarchyPath, &colors)
	if err != nil {
		return err
	}

	defaultContent := fmt.Sprintf(
		`# ~/.config/iris/theme.toml
# iris theme file

# overlay border color
border = "%s"

# accent color for selected marker and icon
accent = "%s"

# muted color for unselected icons
muted = "%s"

# default text color
text = "%s"

# text color when selected
text_sel = "%s"

# footer shortcut key color
key = "%s"

# matched text color
match = "%s"

# description text color
desc = "%s"

# description text color when selected
desc_sel = "%s"

# selected row background
sel_bg = "%s"

# selected tag pill text color
sel_text = "%s"

# scroll counter color
scroll_info = "%s"

# inline ghost text color
ghost_text = "%s"

# "system" tag background color
sys = "%s"

# "system" tag selected background color
sys_sel = "%s"

# "history" tag background color
hist = "%s"

# "history" tag selected background color
hist_sel = "%s"

# "alias" tag background color
alias = "%s"

# "alias" tag selected background color (and alias word color)
alias_sel = "%s"
`,
		colors.Accent,            // border
		colors.Green,             // accent
		colors.Muted,             // muted
		colors.LightForeground,   // text
		colors.Foreground,        // text_sel
		colors.Accent,            // key
		colors.BrightRed,         // match
		colors.DarkForeground,    // desc
		colors.LightForeground,   // desc_sel
		colors.Selection,         // sel_bg
		colors.DarkerBackground,  // sel_text
		colors.Accent,            // scroll_info
		colors.LighterBackground, // ghost_text
		colors.DarkBackground,    //sys
		colors.Accent,            // sys_sel
		colors.LighterBackground, // hist
		colors.Magenta,           // hist_sel
		colors.DarkerBackground,  // alias
		colors.Accent,            // alias_sel

	)

	err = os.WriteFile(filepath, []byte(defaultContent), 0o644)
	if err != nil {
		return err
	}

	return nil
}

// applyThemeWithFallback copies non-empty string fields from src into dst,
// using def for any field that is empty in src
func applyThemeWithFallback(dst *ThemeStyles, src, def ThemeStyles) {
	dv := reflect.ValueOf(dst).Elem()
	sv := reflect.ValueOf(src)
	dv2 := reflect.ValueOf(def)

	for i := range dv.NumField() {
		sf := sv.Field(i).String()
		if sf != "" {
			dv.Field(i).SetString(sf)
		} else {
			dv.Field(i).SetString(dv2.Field(i).String())
		}
	}
}
