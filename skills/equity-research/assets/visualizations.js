/* equity-research report modules. Inline into report.html; no dependencies.
   Each binder looks for its own [data-module] root, so deleting a module's
   HTML never breaks the others. */
(() => {
  'use strict';
  const NS = 'http://www.w3.org/2000/svg';
  const trim = n => String(+n.toFixed(4)); // 1.25 → "1.25", 2 → "2"
  const fmt = (n, d = 2) => n.toLocaleString('zh-CN', { minimumFractionDigits: d, maximumFractionDigits: d });
  const pct = (n, d = 1) => (n > 0 ? '+' : n < 0 ? '−' : '') + fmt(Math.abs(n), d) + '%';
  const svg = (tag, attrs = {}, text) => {
    const el = document.createElementNS(NS, tag);
    for (const [k, v] of Object.entries(attrs)) el.setAttribute(k, v);
    if (text != null) el.textContent = text;
    return el;
  };

  /* Two-scenario math. Returns null for inputs outside the model's domain. */
  function scenario({ price: p, up, down, ratio: r, weight: w }) {
    const ok = [p, up, down, r, w].every(Number.isFinite) && p > 0 && down >= 0 && down < p && up > p && r > 0 && w >= 0 && w <= 100;
    if (!ok) return null;
    const rr = (up - p) / (p - down);
    const limit = (up + r * down) / (1 + r);
    return {
      upside: 100 * (up / p - 1),
      downside: 100 * (down / p - 1),
      rr,
      breakeven: 100 * (p - down) / (up - down),
      limit,
      gap: 100 * (limit / p - 1),
      stress: w * (down / p - 1),
      gain: w * (up / p - 1),
      meets: rr >= r - 1e-9, // tolerate float error exactly at the limit
    };
  }

  /* Names the first offending field and how to fix it. */
  function explain(v) {
    const empty = Object.keys(v).find(k => !Number.isFinite(v[k]));
    if (empty) return [empty, '每一项都需要填写数字。'];
    if (v.price <= 0) return ['price', '买入价必须大于 0。'];
    if (v.up <= v.price) return ['up', '上行情景价必须高于买入价，否则没有上行空间。'];
    if (v.down >= v.price) return ['down', '下行情景价必须低于买入价，否则没有下行风险。'];
    if (v.down < 0) return ['down', '下行价不能为负。'];
    if (v.ratio <= 0) return ['ratio', '要求盈亏比必须大于 0。'];
    return ['weight', '仓位需在 0–100% 之间。'];
  }

  function drawPayoff(host, v, r) {
    host.replaceChildren();
    const W = Math.max(300, Math.round(host.clientWidth || 640)), H = 150, L = 28, R = 28, axisY = 92;
    const lo = Math.min(v.down, r.limit) , hi = v.up;
    const pad = (hi - lo) * 0.08;
    const x = n => L + (W - L - R) * (n - (lo - pad)) / (hi - lo + 2 * pad);
    const root = svg('svg', { viewBox: `0 0 ${W} ${H}`, width: W, height: H, role: 'img',
      'aria-label': `价格轴：下行 ${fmt(v.down)}，买入上限 ${fmt(r.limit)}，买入价 ${fmt(v.price)}，上行 ${fmt(v.up)}` });
    root.append(
      svg('rect', { class: 'zone', x: x(v.down), y: axisY - 26, width: Math.max(0, x(r.limit) - x(v.down)), height: 26 }),
      svg('line', { class: 'axis', x1: L, x2: W - R, y1: axisY, y2: axisY }),
    );
    const zw = x(r.limit) - x(v.down);
    const inZone = v.price >= v.down && v.price <= r.limit; // the 现价 line would strike the label
    const zl = inZone ? '' : zw >= 150 ? '满足盈亏比的买入区间' : zw >= 64 ? '买入区间' : '';
    if (zl) root.append(svg('text', { class: 'zone-label', x: (x(v.down) + x(r.limit)) / 2, y: axisY - 9, 'text-anchor': 'middle' }, zl));
    const mark = (n, cls, label, side) => {
      const g = svg('g', { class: `mark ${cls}` });
      const cx = x(n);
      const y1 = side === 'top' ? axisY - 40 : axisY, y2 = side === 'top' ? axisY : axisY + 14;
      g.append(svg('line', { x1: cx, x2: cx, y1, y2 }));
      const ty = side === 'top' ? axisY - 46 : axisY + 32;
      g.append(svg('text', { x: cx + (cls === 'up' || cls === 'down' ? 6 : 0), y: ty, 'text-anchor': 'middle' }, label));
      if (cls === 'up') g.append(svg('path', { class: 'tri', d: `M${cx - 20} ${ty - 1} l5 -9 l5 9 z` }));
      if (cls === 'down') g.append(svg('path', { class: 'tri', d: `M${cx - 20} ${ty - 10} l10 0 l-5 9 z` }));
      g.append(svg('text', { class: 'num', x: cx, y: ty + (side === 'top' ? -16 : 18), 'text-anchor': 'middle' }, fmt(n)));
      return g;
    };
    const near = Math.abs(x(v.price) - x(r.limit)) < 64;
    root.append(
      mark(v.down, 'down', '下行', 'bottom'),
      mark(v.up, 'up', '上行', 'bottom'),
      mark(r.limit, 'limit', '买入上限', near && v.price < r.limit ? 'bottom' : 'top'),
      mark(v.price, 'now', '买入价', near && v.price >= r.limit ? 'bottom' : 'top'),
    );
    host.append(root);
  }

  function drawSensitivity(table, v) {
    const ups = [-0.2, -0.1, 0, 0.1, 0.2].map(k => v.up * (1 + k));
    const downs = [-0.15, -0.075, 0, 0.075, 0.15].map(k => v.down * (1 + k));
    const head = `<tr><th scope="col" aria-label="行：下行价；列：上行价">下行 \\ 上行</th>${ups.map(u => `<th scope="col">${fmt(u)}</th>`).join('')}</tr>`;
    const rows = downs.map(d => `<tr><th scope="row">${fmt(d)}</th>${ups.map(u => {
      const r = scenario({ ...v, up: u, down: d });
      if (!r) return '<td class="na">—</td>';
      const base = u === v.up && d === v.down;
      return `<td class="${r.meets ? 'pass' : 'fail'}${base ? ' base' : ''}">${fmt(r.rr)}</td>`;
    }).join('')}</tr>`).join('');
    table.innerHTML = `<thead>${head}</thead><tbody>${rows}</tbody>`;
  }

  function bindScenario(root) {
    const form = root.querySelector('form');
    const keys = ['price', 'up', 'down', 'ratio', 'weight'].filter(k => form.elements[k]);
    const out = k => root.querySelectorAll(`[data-out="${k}"]`);
    const write = (el, text) => { if (el && el.textContent !== text) el.textContent = text; };
    const set = (k, text) => out(k).forEach(el => write(el, text));
    const OUTS = ['upside', 'downside', 'rr', 'breakeven', 'limit', 'gap', 'stress', 'gain', 'book', 'verdict'];
    const decimals = el => { const st = parseFloat(el.step); return !(st > 0) || st >= 1 ? 0 : st >= 0.1 ? 1 : 2; };
    const showValues = () => root.querySelectorAll('output[data-show]').forEach(o => {
      const el = form.elements[o.dataset.show]; if (!el) return;
      const text = Number.isFinite(el.valueAsNumber) ? fmt(el.valueAsNumber, decimals(el)) + (o.dataset.unit ? ' ' + o.dataset.unit : '') : '—';
      write(o, text);
      if (el.type === 'range') el.setAttribute('aria-valuetext', text); // screen readers hear "10.00 元", not "10".
    });
    const err = root.querySelector('[data-error]');
    if (err) { err.id ||= 'scenario-error'; keys.forEach(k => form.elements[k].setAttribute('aria-describedby', err.id)); }
    const payoff = root.querySelector('[data-chart="payoff"]');
    const sens = root.querySelector('[data-chart="sensitivity"]');
    const update = () => {
      showValues();
      const v = { weight: 0, ...Object.fromEntries(keys.map(k => [k, form.elements[k].valueAsNumber])) }; // weight input is optional
      const r = scenario(v);
      const [bad, msg] = r ? [null, ''] : explain(v);
      root.toggleAttribute('data-invalid', !r);
      keys.forEach(k => form.elements[k].setAttribute('aria-invalid', String(k === bad)));
      write(err, msg);
      if (!r) { // never leave results from the previous valid input on screen
        OUTS.forEach(k => set(k, k === 'verdict' || k === 'book' ? '' : '—'));
        delete root.dataset.meets;
        payoff?.replaceChildren(); sens?.replaceChildren();
        return;
      }
      set('upside', pct(r.upside)); set('downside', pct(r.downside));
      set('rr', fmt(r.rr) + ' : 1'); set('breakeven', fmt(r.breakeven, 1) + '%');
      set('limit', fmt(r.limit)); set('gap', pct(r.gap));
      set('stress', pct(r.stress, 2)); set('gain', pct(r.gain, 2));
      set('book', v.weight > 0 ? `按 ${trim(v.weight)}% 仓位：下行情景组合损失 ${pct(r.stress, 2)}，上行情景组合收益 ${pct(r.gain, 2)}。` : '');
      set('verdict', r.meets
        ? `在 ${fmt(v.price)} 元买入，盈亏比 ${fmt(r.rr)} : 1，达到 ${trim(v.ratio)} : 1 的要求，可以建仓。`
        : `在 ${fmt(v.price)} 元买入，盈亏比只有 ${fmt(r.rr)} : 1，不到 ${trim(v.ratio)} : 1；价格回到 ${fmt(r.limit)} 元以下才划算。`);
      root.dataset.meets = r.meets;
      if (payoff) drawPayoff(payoff, v, r);
      if (sens) drawSensitivity(sens, v);
    };
    form.addEventListener('input', update);
    if (payoff && 'ResizeObserver' in window) {
      let w = 0;
      new ResizeObserver(([e]) => { const nw = Math.round(e.contentRect.width); if (nw !== w) { w = nw; update(); } }).observe(payoff);
    }
    form.addEventListener('reset', () => setTimeout(update)); // runs after the browser restores defaults
    form.addEventListener('submit', e => e.preventDefault());
    update();
  }

  function bindEvidence(root) {
    const buttons = root.querySelectorAll('[data-filter]');
    const rows = root.querySelectorAll('tbody tr[data-kind]');
    const count = root.querySelector('[data-count]');
    const apply = kind => {
      let n = 0;
      rows.forEach(tr => { const show = kind === 'all' || tr.dataset.kind === kind; tr.hidden = !show; n += show; });
      buttons.forEach(b => b.setAttribute('aria-pressed', String(b.dataset.filter === kind)));
      if (count) count.textContent = `${n} 条`;
    };
    buttons.forEach(b => b.addEventListener('click', () => apply(b.dataset.filter)));
    // An E-reference must land on a visible row, whatever filter is on.
    const reveal = () => {
      const row = location.hash && document.getElementById(location.hash.slice(1));
      if (row && row.hidden && root.contains(row)) { apply('all'); row.scrollIntoView({ block: 'center' }); }
    };
    window.addEventListener('hashchange', reveal);
    document.addEventListener('click', e => { const a = e.target.closest('a[href^="#"]'); if (a && a.hash === location.hash) setTimeout(reveal); });
    apply('all');
  }

  function bindContents(nav) {
    const strip = nav.querySelector('ol') || nav;
    const links = [...nav.querySelectorAll('a[href^="#"]')].filter(a => {
      if (document.getElementById(a.hash.slice(1))) return true;
      (a.closest('li') || a).remove(); // its module was deleted
      return false;
    });
    const targets = links.map(a => document.getElementById(a.hash.slice(1)));
    if (!('IntersectionObserver' in window) || !targets.length) return;
    const seen = new Map();
    const io = new IntersectionObserver(entries => {
      entries.forEach(e => seen.set(e.target.id, e.isIntersecting));
      const current = targets.find(t => seen.get(t.id));
      links.forEach(a => {
        const on = current && a.hash === '#' + current.id;
        if (on) {
          a.setAttribute('aria-current', 'location');
          // Scroll the strip sideways only; scrollIntoView would also move the page.
          const dx = a.getBoundingClientRect().left - strip.getBoundingClientRect().left - 16;
          if (a.getBoundingClientRect().right > strip.getBoundingClientRect().right || dx < 0) strip.scrollLeft += dx;
        }
        else a.removeAttribute('aria-current');
      });
    }, { rootMargin: '-20% 0px -70% 0px' });
    targets.forEach(t => io.observe(t));
  }

  /* Expectation gap: one row per tbody tr[data-implied][data-ours], values in %. */
  function bindGap(root) {
    const host = root.querySelector('[data-chart="gap"]');
    const rows = [...root.querySelectorAll('tr[data-implied][data-ours]')].map(tr => ({
      label: tr.cells[0].textContent.trim(), imp: parseFloat(tr.dataset.implied), our: parseFloat(tr.dataset.ours),
    })).filter(r => Number.isFinite(r.imp) && Number.isFinite(r.our));
    if (!host || !rows.length) return;
    const draw = () => {
      host.replaceChildren();
      const W = Math.max(260, Math.round(host.clientWidth || 340)), rowH = 50, top = 8, H = top + rows.length * rowH;
      const vals = rows.flatMap(r => [r.imp, r.our, 0]);
      const lo = Math.min(...vals), hi = Math.max(...vals), pad = (hi - lo) * 0.12 || 1;
      const L = 40, R = 40, x = n => L + (W - L - R) * (n - lo + pad) / (hi - lo + 2 * pad);
      const s = svg('svg', { viewBox: `0 0 ${W} ${H}`, width: W, height: H, role: 'img',
        'aria-label': rows.map(r => `${r.label}：市场隐含 ${r.imp}%，我们 ${r.our}%`).join('；') });
      rows.forEach((r, i) => {
        const y = top + i * rowH + 34, a = x(r.imp), b = x(r.our), gap = r.our - r.imp;
        s.append(svg('text', { class: 'lbl', x: 0, y: y - 16 }, `${r.label}  ${gap > 0 ? '+' : gap < 0 ? '−' : ''}${Math.abs(gap)} pct`));
        s.append(svg('line', { class: 'track', x1: L, x2: W - R, y1: y, y2: y }));
        s.append(svg('line', { class: 'zero', x1: x(0), x2: x(0), y1: y - 7, y2: y + 7 }));
        s.append(svg('line', { class: 'link', x1: a, x2: b, y1: y, y2: y }));
        s.append(svg('circle', { class: 'imp', cx: a, cy: y, r: 4.5 }));
        s.append(svg('circle', { class: 'our', cx: b, cy: y, r: 5 }));
        const left = b < a;
        s.append(svg('text', { class: 'v-our num', x: b + (left ? -9 : 9), y: y + 4, 'text-anchor': left ? 'end' : 'start' }, r.our + '%'));
        s.append(svg('text', { class: 'v-imp num', x: a + (left ? 9 : -9), y: y + 4, 'text-anchor': left ? 'start' : 'end' }, r.imp + '%'));
      });
      host.append(s);
    };
    draw();
    if ('ResizeObserver' in window) { let w = 0; new ResizeObserver(([e]) => { const n = Math.round(e.contentRect.width); if (n !== w) { w = n; draw(); } }).observe(host); }
  }

  /* Copy header text onto cells so phone CSS can stack rows as labelled blocks. */
  function labelTable(table) {
    const heads = [...table.querySelectorAll('thead th')].map(th => th.textContent.trim());
    table.querySelectorAll('tbody tr').forEach(tr => {
      let i = 0;
      [...tr.cells].forEach(td => {
        const span = td.colSpan || 1, label = heads.slice(i, i + span).filter(Boolean).join(' / ');
        if (label) td.dataset.label = label;
        i += span;
      });
    });
  }

  /* Print and PDF: folded sections open, then return to how the reader left them. */
  function bindPrint() {
    let opened = [];
    window.addEventListener('beforeprint', () => { opened = [...document.querySelectorAll('details:not([open])')]; opened.forEach(d => { d.open = true; }); });
    window.addEventListener('afterprint', () => { opened.forEach(d => { d.open = false; }); opened = []; });
  }

  const init = () => {
    const run = (sel, fn) => document.querySelectorAll(sel).forEach(el => {
      try { fn(el); } catch (e) { console.error('report module failed:', sel, e); } // one broken module must not stop the rest
    });
    run('table.stack', labelTable);
    run('[data-module="scenario"]', bindScenario);
    run('[data-module="gap"]', bindGap);
    run('[data-module="evidence"]', bindEvidence);
    run('[data-module="contents"]', bindContents);
    bindPrint();
  };
  if (document.readyState === 'loading') document.addEventListener('DOMContentLoaded', init);
  else init();
  window.EquityReport = { scenario };
})();
