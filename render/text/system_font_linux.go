//----------------------------------------
//
// Copyright © yanghy. All Rights Reserved.
//
// Licensed under Apache License Version 2.0, January 2004
//
// https://www.apache.org/licenses/LICENSE-2.0
//
//----------------------------------------

//go:build linux

package text

import (
	"os"
	"path/filepath"
)

// platformSystemFontCandidates lists common distro font paths (probe order).
// No machine-specific home hardcoding; user fonts are expanded at runtime.
func platformSystemFontCandidates(b FontRole) []string {
	switch b {
	case FontRoleLatin:
		return withUserFontDirs([]string{
			"/usr/share/fonts/truetype/dejavu/DejaVuSans.ttf",
			"/usr/share/fonts/truetype/dejavu/DejaVuSans-Bold.ttf",
			"/usr/share/fonts/TTF/DejaVuSans.ttf",
			"/usr/share/fonts/TTF/DejaVuSans-Bold.ttf",
			"/usr/share/fonts/truetype/liberation/LiberationSans-Regular.ttf",
			"/usr/share/fonts/truetype/liberation/LiberationSans-Bold.ttf",
			"/usr/share/fonts/truetype/noto/NotoSans-Regular.ttf",
			"/usr/share/fonts/opentype/noto/NotoSans-Regular.ttf",
			"/usr/share/fonts/truetype/freefont/FreeSans.ttf",
			"/usr/share/fonts/truetype/ubuntu/Ubuntu-R.ttf",
		}, []string{
			"DejaVuSans.ttf",
			"DejaVuSans-Bold.ttf",
			"NotoSans-Regular.ttf",
			"NotoSans-Bold.ttf",
			"NotoSans-Medium.ttf",
			"LiberationSans-Regular.ttf",
			"LiberationSans-Bold.ttf",
		})
	case FontRoleCJK:
		return withUserFontDirs([]string{
			"/usr/share/fonts/opentype/noto/NotoSansCJK-Regular.ttc",
			"/usr/share/fonts/opentype/noto/NotoSansCJK-Medium.ttc",
			"/usr/share/fonts/opentype/noto/NotoSansCJK-Bold.ttc",
			"/usr/share/fonts/opentype/noto/NotoSansCJK-Black.ttc",
			"/usr/share/fonts/noto-cjk/NotoSansCJK-Regular.ttc",
			"/usr/share/fonts/noto-cjk/NotoSansCJK-Medium.ttc",
			"/usr/share/fonts/noto-cjk/NotoSansCJK-Bold.ttc",
			"/usr/share/fonts/noto-cjk/NotoSansCJK-Black.ttc",
			"/usr/share/fonts/truetype/noto/NotoSansCJK-Regular.ttc",
			"/usr/share/fonts/truetype/noto/NotoSansCJK-Medium.ttc",
			"/usr/share/fonts/truetype/noto/NotoSansCJK-Bold.ttc",
			"/usr/share/fonts/truetype/noto/NotoSansCJK-Black.ttc",
			"/usr/share/fonts/truetype/droid/DroidSansFallbackFull.ttf",
			"/usr/share/fonts/truetype/wqy/wqy-microhei.ttc",
			"/usr/share/fonts/truetype/wqy/wqy-zenhei.ttc",
			"/usr/share/fonts/truetype/arphic/uming.ttc",
			"/usr/share/fonts/opentype/source-han-sans/SourceHanSansSC-Regular.otf",
		}, []string{
			"NotoSansCJK-Regular.ttc",
			"NotoSansCJK-Medium.ttc",
			"NotoSansCJK-Bold.ttc",
			"NotoSansCJK-Black.ttc",
			"NotoSansCJKsc-Regular.otf",
			"NotoSansCJKsc-Medium.otf",
			"NotoSansCJKsc-Bold.otf",
			"NotoSansCJKsc-Regular.ttc",
			"NotoSansCJKsc-Medium.ttc",
			"NotoSansCJKsc-Bold.ttc",
			"SourceHanSansSC-Regular.otf",
			"SourceHanSansSC-Medium.otf",
			"SourceHanSansSC-Bold.otf",
		})
	case FontRoleThai:
		return withUserFontDirs([]string{
			"/usr/share/fonts/truetype/tlwg/Garuda.ttf",
			"/usr/share/fonts/truetype/tlwg/Garuda-Bold.ttf",
			"/usr/share/fonts/truetype/tlwg/Loma.ttf",
			"/usr/share/fonts/truetype/tlwg/Loma-Bold.ttf",
			"/usr/share/fonts/truetype/tlwg/TlwgTypo.ttf",
			"/usr/share/fonts/truetype/noto/NotoSansThai-Regular.ttf",
			"/usr/share/fonts/opentype/noto/NotoSansThai-Regular.ttf",
		}, []string{
			"Garuda.ttf",
			"Garuda-Bold.ttf",
			"NotoSansThai-Regular.ttf",
			"NotoSansThai-Bold.ttf",
		})
	case FontRoleDevanagari:
		return withUserFontDirs([]string{
			"/usr/share/fonts/truetype/lohit-devanagari/Lohit-Devanagari.ttf",
			"/usr/share/fonts/truetype/lohit-devanagari/Lohit-Devanagari-Bold.ttf",
			"/usr/share/fonts/truetype/Sahadeva/sahadeva.ttf",
			"/usr/share/fonts/truetype/noto/NotoSansDevanagari-Regular.ttf",
			"/usr/share/fonts/truetype/noto/NotoSansDevanagari-Bold.ttf",
			"/usr/share/fonts/opentype/noto/NotoSansDevanagari-Regular.ttf",
			"/usr/share/fonts/opentype/noto/NotoSansDevanagari-Bold.ttf",
		}, []string{
			"Lohit-Devanagari.ttf",
			"Lohit-Devanagari-Bold.ttf",
			"NotoSansDevanagari-Regular.ttf",
			"NotoSansDevanagari-Bold.ttf",
		})
	case FontRoleArabic:
		return withUserFontDirs([]string{
			"/usr/share/fonts/truetype/noto/NotoSansArabic-Regular.ttf",
			"/usr/share/fonts/truetype/noto/NotoSansArabic-Bold.ttf",
			"/usr/share/fonts/opentype/noto/NotoSansArabic-Regular.ttf",
			"/usr/share/fonts/opentype/noto/NotoSansArabic-Bold.ttf",
			"/usr/share/fonts/truetype/noto/NotoNaskhArabic-Regular.ttf",
			"/usr/share/fonts/truetype/dejavu/DejaVuSans.ttf",
			"/usr/share/fonts/TTF/DejaVuSans.ttf",
		}, []string{
			"NotoSansArabic-Regular.ttf",
			"NotoSansArabic-Bold.ttf",
			"NotoNaskhArabic-Regular.ttf",
		})
	default:
		return nil
	}
}

// withUserFontDirs appends $XDG_DATA_HOME/fonts and ~/.local/share/fonts
// (and nested one level) for the given basenames — portable user installs.
func withUserFontDirs(system []string, basenames []string) []string {
	out := append([]string{}, system...)
	dirs := userFontDirs()
	for _, dir := range dirs {
		for _, base := range basenames {
			out = append(out, filepath.Join(dir, base))
		}
		// one-level subdirs (e.g. ~/.local/share/fonts/noto/Foo.ttf)
		entries, err := os.ReadDir(dir)
		if err != nil {
			continue
		}
		for _, e := range entries {
			if !e.IsDir() {
				continue
			}
			sub := filepath.Join(dir, e.Name())
			for _, base := range basenames {
				out = append(out, filepath.Join(sub, base))
			}
		}
	}
	return out
}

func userFontDirs() []string {
	var dirs []string
	if xdg := os.Getenv("XDG_DATA_HOME"); xdg != "" {
		dirs = append(dirs, filepath.Join(xdg, "fonts"))
	}
	if home, err := os.UserHomeDir(); err == nil && home != "" {
		dirs = append(dirs,
			filepath.Join(home, ".local", "share", "fonts"),
			filepath.Join(home, ".fonts"),
		)
	}
	return dirs
}
