// esbuild bundle: official demo tsx → single html (dev_mode §10.1)
import { build } from 'esbuild';
import { writeFileSync } from 'node:fs';

await build({
  entryPoints: ['entry_divider.jsx'],
  bundle: true,
  format: 'iife',
  outfile: 'divider_bundle.js',
  loader: { '.tsx': 'tsx', '.ts': 'ts', '.jsx': 'jsx' },
  jsx: 'automatic',
  define: { 'process.env.NODE_ENV': '"development"' },
  tsconfig: 'tsconfig.json',
  nodePaths: [new URL('node_modules', import.meta.url).pathname],
  logLevel: 'silent',
});
writeFileSync('divider_page.html', `<!doctype html><html><head><meta charset="utf-8"></head><body><div id="root"></div><script src="./divider_bundle.js"></script></body></html>`);
console.log('bundle ok');
