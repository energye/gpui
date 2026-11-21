// Official divider DOM reader (DEV_MODE §10.1 browserbase) — 全数字输出，
// 无截图 API。采集面：divider 元素 rects + computed style + 标题文本度量
// + DOM 结构树。stdout = JSON。
//
//	node read_divider.mjs <bundleHtml> [--width 1200]
import { chromium } from 'playwright';
import { readFileSync } from 'node:fs';
import { resolve } from 'node:path';

const htmlPath = process.argv[2];
const width = Number(process.argv[3] ?? 1200);
if (!htmlPath) {
  console.error('usage: node read_divider.mjs <bundle.html> [width]');
  process.exit(2);
}

const launchOpts = {};
if (process.env.GPUI_CHROMIUM_PATH) {
  launchOpts.executablePath = process.env.GPUI_CHROMIUM_PATH;
}
const browser = await chromium.launch(launchOpts);
const page = await browser.newPage({ viewport: { width, height: 2000 }, deviceScaleFactor: 1 });
await page.goto('file://' + resolve(htmlPath));
await page.waitForSelector('.ant-divider', { timeout: 15000 });
await page.waitForTimeout(300); // cssinjs 注入落定

const data = await page.evaluate(() => {
  const cs = (el) => getComputedStyle(el);
  const num = (v) => parseFloat(v) || 0;
  const rectOf = (el) => {
    const r = el.getBoundingClientRect();
    return { x: +r.x.toFixed(2), y: +r.y.toFixed(2), w: +r.width.toFixed(2), h: +r.height.toFixed(2) };
  };

  // ① divider 元素表：rect + 关键 computed style
  const dividers = [...document.querySelectorAll('.ant-divider')].map((el) => ({
    cls: el.className,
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
    // rail 伪元素（带文本 horizontal 的线=伪 border；vertical 的线=伪 background）
    pseudo: {
      borderTopWidth: cs(el, '::before').borderTopWidth,
      borderStyle: cs(el, '::before').borderTopStyle,
      borderTopColor: cs(el, '::before').borderTopColor,
      background: cs(el, '::before').backgroundColor,
      height: cs(el, '::before').height,
    },
  }));

  // ② 标题文本度量
  const titles = [...document.querySelectorAll('.ant-divider-inner-text')].map((el) => ({
    text: el.textContent,
    rect: rectOf(el),
    style: {
      fontSize: cs(el).fontSize,
      fontWeight: cs(el).fontWeight,
      color: cs(el).color,
    },
  }));

  // ③ 卡片矩形（分区对齐基准）
  const cards = [...document.querySelectorAll('[data-card]')].map((el) => ({
    card: el.dataset.card,
    rect: rectOf(el),
  }));

  // ④ 页面级基准
  const body = {
    bg: cs(document.body).backgroundColor,
    color: cs(document.body).color,
    fontSize: cs(document.body).fontSize,
  };

  return { dividers, titles, cards, body, count: dividers.length };
});

console.log(JSON.stringify({ page: 'divider', width, ...data }, null, 1));
await browser.close();
