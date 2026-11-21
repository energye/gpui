// Official divider demo page bundle entry (DEV_MODE §10.1 browserbase).
// 源 = ant-design 仓库官方 demo tsx 直接 import（真源零转抄）；渲染后由
// read_divider.mjs 做 DOM 读数（computed style / rects / 结构树，全数字）。
import React from 'react';
import { createRoot } from 'react-dom/client';
import { ConfigProvider } from 'antd';
import zhCN from 'antd/locale/zh_CN';

import Horizontal from '/home/yanghy/app/projects/ant-design/components/divider/demo/horizontal.tsx';
import WithText from '/home/yanghy/app/projects/ant-design/components/divider/demo/with-text.tsx';
import Size from '/home/yanghy/app/projects/ant-design/components/divider/demo/size.tsx';
import Plain from '/home/yanghy/app/projects/ant-design/components/divider/demo/plain.tsx';
import Vertical from '/home/yanghy/app/projects/ant-design/components/divider/demo/vertical.tsx';
import CustomizeStyle from '/home/yanghy/app/projects/ant-design/components/divider/demo/customize-style.tsx';
import Variant from '/home/yanghy/app/projects/ant-design/components/divider/demo/variant.tsx';
import StyleClass from '/home/yanghy/app/projects/ant-design/components/divider/demo/style-class.tsx';
import ComponentToken from '/home/yanghy/app/projects/ant-design/components/divider/demo/component-token.tsx';

const cards = [
  ['水平分割线', Horizontal],
  ['带文字的分割线', WithText],
  ['设置分割线的间距大小', Size],
  ['分割文字使用正文样式', Plain],
  ['垂直分割线', Vertical],
  ['样式自定义', CustomizeStyle],
  ['变体', Variant],
  ['自定义语义结构的样式和类', StyleClass],
  ['组件 Token', ComponentToken],
];

function Page() {
  return (
    <ConfigProvider locale={zhCN}>
      <div style={{ padding: 24, background: '#fff' }}>
        {cards.map(([title, Demo]) => (
          <section key={title} data-card={title} style={{ marginBottom: 24 }}>
            <h3 style={{ fontSize: 13, fontWeight: 600, color: 'rgba(0,0,0,0.88)' }}>{title}</h3>
            <Demo />
          </section>
        ))}
      </div>
    </ConfigProvider>
  );
}

createRoot(document.getElementById('root')).render(<Page />);
