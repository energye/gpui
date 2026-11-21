//----------------------------------------
//
// Copyright © yanghy. All Rights Reserved.
//
// Licensed under Apache License Version 2.0, January 2004
//
// https://www.apache.org/licenses/LICENSE-2.0
//
//----------------------------------------

package kit

import (
	"sync"

	"github.com/energye/gpui/ui/theme"
)

// iconSource holds one offline iconfont source (name -> painter key).
type iconSource struct {
	id    string
	icons map[string]string
}

var iconRegistryMu sync.Mutex
var iconSources []iconSource

// iconGlobalTwoTone is empty until SetTwoToneColorGlobal is called: the
// component default follows Theme colorPrimary (icon.md §6.2.2), never a
// hardcoded brand color. Secondary stays empty so the painter derives
// generate(primary)[0], matching setTwoToneColor(primary).
var iconGlobalTwoTone = ""
var iconGlobalTwoToneSet = false
var iconGlobalTwoToneSecondary = ""

// RegisterIconSource adds an offline source; later sources override
// same names (matches antd multi scriptUrl order). Same-source
// registers merge (later keys win, earlier keys survive).
func RegisterIconSource(sourceID string, icons map[string]string) {
	iconRegistryMu.Lock()
	defer iconRegistryMu.Unlock()
	for i, s := range iconSources {
		if s.id == sourceID {
			merged := make(map[string]string, len(s.icons)+len(icons))
			for k, v := range s.icons {
				merged[k] = v
			}
			for k, v := range icons {
				merged[k] = v
			}
			iconSources[i] = iconSource{id: sourceID, icons: merged}
			return
		}
	}
	cp := make(map[string]string, len(icons))
	for k, v := range icons {
		cp[k] = v
	}
	iconSources = append(iconSources, iconSource{id: sourceID, icons: cp})
}

// lookupIconSource resolves typeName across sources (last wins).
func lookupIconSource(typeName string) (string, bool) {
	iconRegistryMu.Lock()
	defer iconRegistryMu.Unlock()
	for i := len(iconSources) - 1; i >= 0; i-- {
		if v, ok := iconSources[i].icons[typeName]; ok {
			return v, true
		}
	}
	return "", false
}

// lookupIconSourceScoped resolves typeName within the family's declared
// sources only (scriptUrl[] order semantics: later source overrides same
// type). Sources is the offline equivalent of the official scriptUrl list.
func lookupIconSourceScoped(typeName string, sources []string) (string, bool) {
	iconRegistryMu.Lock()
	defer iconRegistryMu.Unlock()
	var found string
	ok := false
	for _, sid := range sources {
		for _, s := range iconSources {
			if s.id != sid {
				continue
			}
			if v, has := s.icons[typeName]; has {
				found, ok = v, true
			}
		}
	}
	return found, ok
}

// resetIconSources clears offline sources (tests only).
func resetIconSources() {
	iconRegistryMu.Lock()
	defer iconRegistryMu.Unlock()
	iconSources = nil
}

// IconfontOptions carries offline source ids (maps scriptUrl[] order).
type IconfontOptions struct {
	Sources []string
}

// IconfontFamily is the offline family handle.
type IconfontFamily struct {
	options IconfontOptions
}

// CreateFromIconfont builds the offline family (never fetches network).
func CreateFromIconfont(opts IconfontOptions) *IconfontFamily {
	return &IconfontFamily{options: opts}
}

// Register binds typeName to a painter key in the named source.
func (f *IconfontFamily) Register(sourceID, typeName, painterKey string) {
	RegisterIconSource(sourceID, map[string]string{typeName: painterKey})
}

// NewIcon builds props resolving typeName via the family's declared
// sources (scoped, last-wins); empty Sources falls back to all sources.
func (f *IconfontFamily) NewIcon(typeName string) IconProps {
	var key string
	var ok bool
	if len(f.options.Sources) > 0 {
		key, ok = lookupIconSourceScoped(typeName, f.options.Sources)
	} else {
		key, ok = lookupIconSource(typeName)
	}
	if ok {
		return IconProps{Name: typeName, CustomPainter: key, CustomPainterID: key, Decorative: true}
	}
	return IconProps{Name: typeName, Decorative: true}
}

// SetTwoToneColorGlobal sets the global double-color default (official
// setTwoToneColor semantics: direct assignment; "" clears back to theme
// default). Single primary form derives secondary via the official palette
// generate(primary)[0]; use SetTwoToneColorsGlobal for an explicit pair.
func SetTwoToneColorGlobal(c string) {
	iconRegistryMu.Lock()
	defer iconRegistryMu.Unlock()
	iconGlobalTwoTone = c
	iconGlobalTwoToneSet = c != ""
	iconGlobalTwoToneSecondary = ""
}

// SetTwoToneColorsGlobal sets an explicit global primary+secondary pair
// (official setTwoToneColor([primary, secondary]) form; "" primary clears).
func SetTwoToneColorsGlobal(primary, secondary string) {
	iconRegistryMu.Lock()
	defer iconRegistryMu.Unlock()
	iconGlobalTwoTone = primary
	iconGlobalTwoToneSet = primary != ""
	iconGlobalTwoToneSecondary = secondary
}

// GetTwoToneColorGlobal returns the global double-color default.
func GetTwoToneColorGlobal() string {
	iconRegistryMu.Lock()
	defer iconRegistryMu.Unlock()
	return iconGlobalTwoTone
}

// getTwoToneGlobals returns primary, secondary, explicit-set flag.
func getTwoToneGlobals() (string, string, bool) {
	iconRegistryMu.Lock()
	defer iconRegistryMu.Unlock()
	return iconGlobalTwoTone, iconGlobalTwoToneSecondary, iconGlobalTwoToneSet
}

// parseIconColor parses #rgb/#rrggbb; invalid yields zero color.
func parseIconColor(s string) theme.Color {
	if s == "" {
		return theme.Color{}
	}
	return theme.Hex(s)
}

// resetIconTwoToneGlobals restores the unset defaults (tests only).
func resetIconTwoToneGlobals() {
	iconRegistryMu.Lock()
	defer iconRegistryMu.Unlock()
	iconGlobalTwoTone = ""
	iconGlobalTwoToneSet = false
	iconGlobalTwoToneSecondary = ""
}
