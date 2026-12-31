//go:build !linux

package main

type SystemTheme struct {
	Accent       string `json:"accent"`
	AccentStrong string `json:"accent_strong"`
	AccentSoft   string `json:"accent_soft"`
	AccentGlow   string `json:"accent_glow"`
	OnAccent     string `json:"on_accent"`
	Scheme       string `json:"scheme"`
	Source       string `json:"source"`
}

func DetectSystemTheme() SystemTheme {
	return SystemTheme{
		Accent:       "#00d2aa",
		AccentStrong: "#00b390",
		AccentSoft:   "rgba(0, 210, 170, 0.14)",
		AccentGlow:   "rgba(0, 210, 170, 0.40)",
		OnAccent:     "#0d1117",
		Scheme:       "dark",
		Source:       "default",
	}
}
