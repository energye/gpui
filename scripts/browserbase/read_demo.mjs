// Generic official DOM reader (DEV_MODE §10.1 browserbase, generalized
// 2026-11-21 tool round) — numbers only, no screenshot API anywhere.
// Reads computed styles / rects / pseudo elements / structure tree from the
// bundled official demo page (bundle_demo.mjs output).
//
// Usage:
//   node read_demo.mjs <page.html> [--profile generic|divider]
//        [--component name] [--theme label] [--width 1200]
//        [--selector .anticon] [--max-elements 3000] [--hover] [--click]
// stdout = JSON.
//
// Profiles:
//   divider — legacy divider collection contract (dividers/titles/
//             cards/body), consumed by examples/kit/divider/fp_restyle.go.
//   generic — per-card element scan: tag/class/rect/text + fixed computed
//             style property set + ::before/::after + structure tree.
import { chromium } from 'playwright';
import { resolve, join } from 'node:path';
import { readdirSync, existsSync } from 'node:fs';
import { homedir } from 'node:os';

function arg(name, fallback) {
  const i = process.argv.indexOf('--' + name);
  return i >= 0 && process.argv[i + 1] ? process.argv[i + 1] : fallback;
}

const htmlPath = process.argv[2];
if (!htmlPath || htmlPath.startsWith('--')) {
  console.error('usage: node read_demo.mjs <page.html> [--profile generic|divider] [--component name] [--theme label] [--width 1200] [--selector sel] [--max-elements 3000]');
  process.exit(2);
}
const profile = arg('profile', 'generic');
const component = arg('component', '');
const themeLabel = arg('theme', 'default');
const width = Number(arg('width', '1200'));
const selector = arg('selector', '');
const maxElements = Number(arg('max-elements', '3000'));
const hover = process.argv.includes('--hover');
const click = process.argv.includes('--click');
const portals = process.argv.includes('--portals');
let clickCards = null;
let clickBody = null;

const launchOpts = {};
if (process.env.GPUI_CHROMIUM_PATH) {
  launchOpts.executablePath = process.env.GPUI_CHROMIUM_PATH;
}
// Fallback: playwright version bumps can outrun the cached browser build;
// scan the ms-playwright cache for the newest chromium instead of failing.
function findCachedChromium() {
  const base = join(homedir(), '.cache', 'ms-playwright');
  if (!existsSync(base)) return null;
  const dirs = readdirSync(base)
    .filter((d) => /^chromium-\d+$/.test(d))
    .sort((a, b) => Number(b.split('-')[1]) - Number(a.split('-')[1]));
  for (const d of dirs) {
    for (const sub of ['chrome-linux64/chrome', 'chrome-linux/chrome']) {
      const p = join(base, d, sub);
      if (existsSync(p)) return p;
    }
  }
  return null;
}
let browser;
try {
  browser = await chromium.launch(launchOpts);
} catch (e) {
  const cached = findCachedChromium();
  if (!cached) throw e;
  browser = await chromium.launch({ ...launchOpts, executablePath: cached });
}
const page = await browser.newPage({ viewport: { width, height: 2000 }, deviceScaleFactor: 1 });
await page.goto('file://' + resolve(htmlPath));
const readySelector = profile === 'divider' ? '.ant-divider' : '[data-card]';
await page.waitForSelector(readySelector, { timeout: 15000 });
await page.waitForTimeout(300); // cssinjs 注入落定

// --hover opens hover-driven overlays (Tooltip 等) before reading: bump a
// bubbling mouseover + mouseenter through every card descendant so each
// trigger's onMouseEnter fires. Popups land inside their card because the
// bundle pins getPopupContainer to the owner [data-card].
if (hover) {
  await page.evaluate(() => {
    for (const el of document.querySelectorAll('[data-card] *')) {
      el.dispatchEvent(new MouseEvent('mouseover', { bubbles: true, cancelable: true, view: window }));
      el.dispatchEvent(new MouseEvent('mouseenter', { bubbles: false, cancelable: true, view: window }));
    }
  });
  await page.waitForTimeout(150);
  await page.waitForTimeout(350); // enterDelay 100ms + CSSMotion 落定
}

// --click opens click-driven overlays (Popconfirm/Dropdown 等)：向每张卡内、
// 浮层之外的元素派发一次完整 click 序列；点进浮层会误触按钮，故排除浮层子树。
if (click) {
  // 逐卡点击读取：后点会关前卡，故每卡点完立即快照，最后合并。
  clickCards = [];
  const cardHandles = await page.$$('[data-card]');
  for (const h of cardHandles) {
    const title = await h.getAttribute('data-card');
    await page.mouse.click(2, 2);
    await page.waitForTimeout(60);
    const btns = await h.$$('button, [role="button"]');
    for (const b of btns) {
      try { await b.click({ force: true, timeout: 1000 }); } catch {}
    }
    await page.waitForTimeout(300);
    const snap = await page.evaluate(collectGeneric, { selector, maxElements });
    const one = snap.cards.find((c) => c.card === title);
    if (one) clickCards.push(one);
    clickBody = snap.body;
  }
}

// collectGeneric is shared by the plain lane and the per-card --click lane.
function collectGeneric({ selector, maxElements }) {

    const cs = (el, pseudo) => getComputedStyle(el, pseudo);
    const rectOf = (el) => {
      const r = el.getBoundingClientRect();
      return { x: +r.x.toFixed(2), y: +r.y.toFixed(2), w: +r.width.toFixed(2), h: +r.height.toFixed(2) };
    };
    const clsOf = (el) =>
      typeof el.className === 'string' ? el.className : (el.getAttribute('class') || '');
    // Appearance + layout property set for computed-style ↔ Resolve diff.
    const PROPS = [
      'color', 'backgroundColor', 'backgroundSize', 'backgroundPosition', 'fontSize', 'fontWeight', 'fontFamily',
      'lineHeight', 'letterSpacing', 'textAlign', 'textDecorationLine',
      'width', 'height', 'minWidth', 'minHeight', 'maxWidth', 'maxHeight',
      'marginTop', 'marginRight', 'marginBottom', 'marginLeft',
      'paddingTop', 'paddingRight', 'paddingBottom', 'paddingLeft',
      'borderTopWidth', 'borderRightWidth', 'borderBottomWidth', 'borderLeftWidth',
      'borderTopStyle', 'borderRightStyle', 'borderBottomStyle', 'borderLeftStyle',
      'borderTopColor', 'borderRightColor', 'borderBottomColor', 'borderLeftColor',
      'borderTopLeftRadius', 'borderTopRightRadius', 'borderBottomLeftRadius', 'borderBottomRightRadius',
      'boxShadow', 'opacity', 'display', 'position', 'top', 'right', 'bottom', 'left',
      'transform', 'overflow', 'zIndex', 'gap', 'flexDirection', 'justifyContent', 'alignItems',
      'whiteSpace', 'wordBreak', 'textOverflow', 'verticalAlign', 'fill',
    ];
    const PSEUDO_PROPS = [
      'content', 'display', 'width', 'height', 'backgroundColor',
      'borderTopWidth', 'borderTopStyle', 'borderTopColor',
      'position', 'top', 'left', 'right', 'bottom', 'transform',
    ];
    const pick = (s, props) => {
      const o = {};
      for (const p of props) o[p] = s[p];
      return o;
    };
    const treeOf = (el) => ({
      tag: el.tagName.toLowerCase(),
      cls: clsOf(el),
      children: [...el.children].map(treeOf),
    });

    let total = 0;
    let truncated = false;
    const cards = [...document.querySelectorAll('[data-card]')].map((card) => {
      let els = [...card.querySelectorAll('*')];
      if (selector) els = els.filter((el) => el.matches(selector));
      const elements = [];
      for (const el of els) {
        if (total >= maxElements) { truncated = true; break; }
        total++;
        const s = cs(el);
        elements.push({
          tag: el.tagName.toLowerCase(),
          cls: clsOf(el),
          rect: rectOf(el),
          text: (el.textContent || '').trim().slice(0, 200),
          style: pick(s, PROPS),
          pseudo: {
            before: pick(cs(el, '::before'), PSEUDO_PROPS),
            after: pick(cs(el, '::after'), PSEUDO_PROPS),
          },
        });
      }
      return { card: card.dataset.card, rect: rectOf(card), tree: treeOf(card), elements };
    });
    const body = {
      bg: cs(document.body).backgroundColor,
      color: cs(document.body).color,
      fontSize: cs(document.body).fontSize,
    };
    return { cards, body, count: total, truncated };
}

let data;
if (profile === 'divider') {
  // Legacy divider collection contract (card-aware, consumed by fp_restyle.go).
  data = await page.evaluate(() => {
    const cs = (el) => getComputedStyle(el);
    const rectOf = (el) => {
      const r = el.getBoundingClientRect();
      return { x: +r.x.toFixed(2), y: +r.y.toFixed(2), w: +r.width.toFixed(2), h: +r.height.toFixed(2) };
    };
    const dividers = [...document.querySelectorAll('.ant-divider')].map((el) => ({
      cls: el.className,
      card: el.closest('[data-card]')?.dataset.card ?? '',
      text: el.querySelector('.ant-divider-inner-text')?.textContent ?? '',
      rect: rectOf(el),
      style: {
        borderTopWidth: cs(el).borderTopWidth,
        borderLeftWidth: cs(el).borderLeftWidth,
        borderStyle: cs(el).borderTopStyle,
        borderTopColor: cs(el).borderTopColor,
        backgroundColor: cs(el).backgroundColor,
        width: cs(el).width,
        marginBlock: cs(el).marginBlock,
        marginInline: cs(el).marginInline,
        orientation: el.className.includes('-vertical') ? 'vertical' : 'horizontal',
        dashed: el.className.includes('-dashed'),
        plain: el.className.includes('-plain'),
      },
      title: (t => t ? { text: t.textContent, rect: rectOf(t),
        fontSize: cs(t).fontSize, fontWeight: cs(t).fontWeight, color: cs(t).color } : null)
        (el.querySelector('.ant-divider-inner-text')),
      pseudo: {
        borderTopWidth: cs(el, '::before').borderTopWidth,
        borderStyle: cs(el, '::before').borderTopStyle,
        borderTopColor: cs(el, '::before').borderTopColor,
        background: cs(el, '::before').backgroundColor,
        height: cs(el, '::before').height,
      },
    }));
    const titles = [...document.querySelectorAll('.ant-divider-inner-text')].map((el) => ({
      text: el.textContent,
      rect: rectOf(el),
      style: { fontSize: cs(el).fontSize, fontWeight: cs(el).fontWeight, color: cs(el).color },
    }));
    const cards = [...document.querySelectorAll('[data-card]')].map((el) => ({
      card: el.dataset.card,
      rect: rectOf(el),
    }));
    const body = {
      bg: cs(document.body).backgroundColor,
      color: cs(document.body).color,
      fontSize: cs(document.body).fontSize,
    };
    return { dividers, titles, cards, body, count: dividers.length };
  });
  console.log(JSON.stringify({ page: 'divider', width, ...data }, null, 1));
} else {
  data = await page.evaluate(collectGeneric, { selector, maxElements });
  if (clickCards) {
    let n = 0;
    for (const c of clickCards) n += c.elements.length;
    data = { cards: clickCards, body: clickBody, count: n, truncated: false };
  }
  if (portals) {
    const portal = await page.evaluate(({ selector, maxElements }) => {
      const cs = (el, pseudo) => getComputedStyle(el, pseudo);
      const rectOf = (el) => {
        const r = el.getBoundingClientRect();
        return { x: +r.x.toFixed(2), y: +r.y.toFixed(2), w: +r.width.toFixed(2), h: +r.height.toFixed(2) };
      };
      const clsOf = (el) => (typeof el.className === 'string' ? el.className : (el.getAttribute('class') || ''));
      const PROPS = ['color','backgroundColor','backgroundSize','fontSize','fontWeight','lineHeight','width','height','minWidth','minHeight','maxWidth','marginTop','marginBottom','paddingTop','paddingRight','paddingBottom','paddingLeft','borderTopWidth','borderTopColor','borderTopLeftRadius','boxShadow','opacity','display','position','top','left'];
      const roots = [...document.querySelectorAll('.ant-modal-root, .ant-message, .ant-notification, .ant-drawer-root, .ant-drawer, .ant-tour')];
      const elements = [];
      let total = 0;
      for (const root of roots) {
        for (const el of [root, ...root.querySelectorAll('*')]) {
          if (selector && !el.matches(selector)) continue;
          if (total >= maxElements) break;
          total++;
          const st = cs(el);
          const style = {};
          for (const p of PROPS) style[p] = st[p];
          elements.push({ tag: el.tagName.toLowerCase(), cls: clsOf(el), rect: rectOf(el), text: (el.textContent || '').trim().slice(0, 200), style });
        }
      }
      return { card: 'portal', rect: roots.length ? rectOf(roots[0]) : { x: 0, y: 0, w: 0, h: 0 }, tree: { tag: 'div', cls: '', children: [] }, elements };
    }, { selector, maxElements });
    data.cards = [...data.cards, portal];
    data.count += portal.elements.length;
  }
  console.log(JSON.stringify({ component, theme: themeLabel, profile: 'generic', width, ...data }, null, 1));
}
await browser.close();