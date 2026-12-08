//----------------------------------------
//
// Copyright © yanghy. All Rights Reserved.
//
// Licensed under Apache License Version 2.0, January 2004
//
//----------------------------------------

package kit

// Builtin language packs mirror antd 6.5.1 components/locale/*.ts (72 locales,
// flattened dotted keys). Regeneration is offline:
//   entry imports scripts/browserbase/node_modules/antd/es/locale/*.js into one
//   module, bundle with esbuild (--bundle --platform=node --format=cjs), run it
//   to dump JSON, flatten nested objects to dotted keys, then keep kit-specific
//   keys overlaid in locale.go (RegisterLocale deep-merges on top).

import (
	_ "embed"
	"encoding/json"
)

//go:embed locale_data.json
var localeDataJSON []byte

func builtinLocaleData() map[string]LocaleTable {
	var raw map[string]LocaleTable
	if err := json.Unmarshal(localeDataJSON, &raw); err != nil {
		panic("kit: builtin locale data corrupt: " + err.Error())
	}
	return raw
}
