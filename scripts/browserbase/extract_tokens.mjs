// Official antd 6.5.1 theme token extractor (DEV_MODE §6.8 token layer).
// Runs the real antd theme algorithms in node and dumps full runtime
// AliasToken values as JSON golden baselines for ui/theme golden tests.
// Numbers only — no browser, no screenshots.
//
// Usage: node extract_tokens.mjs <outdir>
// Output: tokens_default.json / tokens_dark.json / tokens_compact.json /
//         tokens_dark_compact.json / seed.json
import fs from 'node:fs';
import path from 'node:path';
import { theme } from 'antd';

const outdir = process.argv[2];
if (!outdir) {
  console.error('usage: node extract_tokens.mjs <outdir>');
  process.exit(1);
}
fs.mkdirSync(outdir, { recursive: true });

const { defaultAlgorithm, darkAlgorithm, compactAlgorithm, getDesignToken, defaultSeed } = theme;

const variants = {
  default: getDesignToken({ algorithm: defaultAlgorithm }),
  dark: getDesignToken({ algorithm: darkAlgorithm }),
  compact: getDesignToken({ algorithm: compactAlgorithm }),
  dark_compact: getDesignToken({ algorithm: [darkAlgorithm, compactAlgorithm] }),
};

for (const [name, tokens] of Object.entries(variants)) {
  const file = path.join(outdir, `tokens_${name}.json`);
  fs.writeFileSync(file, JSON.stringify(tokens, null, 2) + '\n');
  console.log(`${file}: ${Object.keys(tokens).length} tokens`);
}

fs.writeFileSync(path.join(outdir, 'seed.json'), JSON.stringify(defaultSeed, null, 2) + '\n');
console.log('seed.json written');