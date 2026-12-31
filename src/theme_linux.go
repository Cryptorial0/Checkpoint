//go:build linux

package main

import (
	"bufio"
	"fmt"
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
)

type SystemTheme struct {
	Accent       string `json:"accent"`
	AccentStrong string `json:"accent_strong"`
	AccentSoft   string `json:"accent_soft"`
	AccentGlow   string `json:"accent_glow"`
	OnAccent     string `json:"on_accent"`
	Scheme       string `json:"scheme"`
	Source       string `json:"source"`
}

const defaultCheckpointAccent = "#00d2aa"

var gnomeAccentHexMap = map[string]string{
	"blue":   "#3584e4",
	"teal":   "#2190a4",
	"green":  "#3a944a",
	"yellow": "#c88800",
	"orange": "#ed5b00",
	"red":    "#e62d42",
	"pink":   "#d56199",
	"purple": "#9141ac",
	"slate":  "#6f8396",
}

func DetectSystemTheme() SystemTheme {
	accent := defaultCheckpointAccent
	source := "default"
	scheme := detectLinuxColorScheme()

	if hex, ok := readDoorsAccent(); ok {
		accent = hex
		source = "doors"
	} else if hex, ok := readKdeAccent(); ok {
		accent = hex
		source = "kde"
	} else if hex, ok := readGnomeAccent(); ok {
		accent = hex
		source = "gnome"
	}

	return buildSystemTheme(accent, scheme, source)
}

func readDoorsAccent() (string, bool) {
	home, err := os.UserHomeDir()
	if err != nil || home == "" {
		return "", false
	}
	data, err := os.ReadFile(filepath.Join(home, ".local", "state", "doors", "accent"))
	if err != nil {
		return "", false
	}
	return normalizeHexColor(strings.TrimSpace(string(data)))
}

func readKdeAccent() (string, bool) {
	home, err := os.UserHomeDir()
	if err != nil || home == "" {
		return "", false
	}
	f, err := os.Open(filepath.Join(home, ".config", "kdeglobals"))
	if err != nil {
		return "", false
	}
	defer f.Close()

	inGeneral := false
	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if strings.HasPrefix(line, "[") && strings.HasSuffix(line, "]") {
			inGeneral = strings.EqualFold(line, "[General]")
			continue
		}
		if !inGeneral || !strings.HasPrefix(line, "AccentColor=") {
			continue
		}
		raw := strings.TrimPrefix(line, "AccentColor=")
		parts := strings.Split(raw, ",")
		if len(parts) < 3 {
			continue
		}
		r, err1 := strconv.Atoi(strings.TrimSpace(parts[0]))
		g, err2 := strconv.Atoi(strings.TrimSpace(parts[1]))
		b, err3 := strconv.Atoi(strings.TrimSpace(parts[2]))
		if err1 == nil && err2 == nil && err3 == nil &&
			r >= 0 && r <= 255 && g >= 0 && g <= 255 && b >= 0 && b <= 255 {
			return fmt.Sprintf("#%02x%02x%02x", r, g, b), true
		}
	}
	return "", false
}

func readGnomeAccent() (string, bool) {
	out, err := exec.Command("gsettings", "get", "org.gnome.desktop.interface", "accent-color").Output()
	if err != nil {
		return "", false
	}
	name := strings.ToLower(strings.Trim(strings.TrimSpace(string(out)), "'\""))
	hex, ok := gnomeAccentHexMap[name]
	return hex, ok
}

func detectLinuxColorScheme() string {
	// Prefer explicit Noctalia theme mode when present on Doors tiling desktops
	home, err := os.UserHomeDir()
	if err == nil && home != "" {
		if data, err := os.ReadFile(filepath.Join(home, ".local", "state", "noctalia", "settings.toml")); err == nil {
			inTheme := false
			for _, rawLine := range strings.Split(string(data), "\n") {
				line := strings.TrimSpace(rawLine)
				if strings.HasPrefix(line, "[") && strings.HasSuffix(line, "]") {
					inTheme = strings.EqualFold(line, "[theme]")
					continue
				}
				if inTheme && strings.HasPrefix(line, "mode") {
					parts := strings.SplitN(line, "=", 2)
					if len(parts) == 2 {
						val := strings.ToLower(strings.Trim(strings.TrimSpace(parts[1]), "'\""))
						if val == "light" {
							return "light"
						}
						if val == "dark" {
							return "dark"
						}
					}
				}
			}
		}
	}

	if out, err := exec.Command("gsettings", "get", "org.gnome.desktop.interface", "color-scheme").Output(); err == nil {
		val := strings.ToLower(strings.Trim(strings.TrimSpace(string(out)), "'\""))
		if val == "prefer-dark" {
			return "dark"
		}
		if val == "prefer-light" {
			return "light"
		}
	}

	if home != "" {
		if data, err := os.ReadFile(filepath.Join(home, ".config", "kdeglobals")); err == nil {
			lower := strings.ToLower(string(data))
			if strings.Contains(lower, "colorscheme=breezelight") || strings.Contains(lower, "colorscheme=breeze\n") {
				return "light"
			}
		}
	}

	return "dark"
}

func normalizeHexColor(raw string) (string, bool) {
	s := strings.TrimSpace(raw)
	if !strings.HasPrefix(s, "#") {
		if len(s) == 6 {
			s = "#" + s
		} else {
			return "", false
		}
	}
	if len(s) != 7 {
		return "", false
	}
	if _, err := strconv.ParseUint(s[1:], 16, 32); err != nil {
		return "", false
	}
	return strings.ToLower(s), true
}

func parseHexRGB(hex string) (int, int, int) {
	norm, ok := normalizeHexColor(hex)
	if !ok {
		norm = defaultCheckpointAccent
	}
	v, _ := strconv.ParseUint(norm[1:], 16, 32)
	return int((v >> 16) & 0xff), int((v >> 8) & 0xff), int(v & 0xff)
}

func buildSystemTheme(hex, scheme, source string) SystemTheme {
	norm, ok := normalizeHexColor(hex)
	if !ok {
		norm = defaultCheckpointAccent
		source = "default"
	}
	if scheme != "light" {
		scheme = "dark"
	}
	r, g, b := parseHexRGB(norm)

	// Relative luminance for readable text on solid accent buttons/badges
	lum := (0.2126*float64(r) + 0.7152*float64(g) + 0.0722*float64(b)) / 255.0
	onAccent := "#0d1117"
	if lum < 0.48 {
		onAccent = "#f0f6fc"
	}

	scale := 0.85
	if lum < 0.25 {
		scale = 1.2
	}
	sr := int(math.Min(255, math.Max(0, math.Round(float64(r)*scale))))
	sg := int(math.Min(255, math.Max(0, math.Round(float64(g)*scale))))
	sb := int(math.Min(255, math.Max(0, math.Round(float64(b)*scale))))

	return SystemTheme{
		Accent:       norm,
		AccentStrong: fmt.Sprintf("#%02x%02x%02x", sr, sg, sb),
		AccentSoft:   fmt.Sprintf("rgba(%d, %d, %d, 0.14)", r, g, b),
		AccentGlow:   fmt.Sprintf("rgba(%d, %d, %d, 0.40)", r, g, b),
		OnAccent:     onAccent,
		Scheme:       scheme,
		Source:       source,
	}
}
