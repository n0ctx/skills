/* equity-research report modules. Inline into report.html; no dependencies.
   Each binder looks for its own [data-module] root, so deleting a module's
   HTML never breaks the others. */
(() => {
  'use strict';
  const NS = 'http://www.w3.org/2000/svg';
  const trim = n => String(+n.toFixed(4)); // 1.25 → "1.25", 2 → "2"
  const fmt = (n, d = 2) => n.toLocaleString('en-US', { minimumFractionDigits: d, maximumFractionDigits: d });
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
    if (empty) return [empty, 'Enter a number in every field.'];
    if (v.price <= 0) return ['price', 'Purchase price must be greater than 0.'];
    if (v.up <= v.price) return ['up', 'Upside price must exceed the purchase price.'];
    if (v.down >= v.price) return ['down', 'Downside price must be below the purchase price.'];
    if (v.down < 0) return ['down', 'Downside price cannot be negative.'];
    if (v.ratio <= 0) return ['ratio', 'Required reward-to-risk ratio must be greater than 0.'];
    return ['weight', 'Position size must be between 0% and 100%.'];
  }

  function drawPayoff(host, v, r) {
    host.replaceChildren();
    const W = Math.max(300, Math.round(host.clientWidth || 640)), H = 150, L = 28, R = 28, axisY = 92;
    const lo = Math.min(v.down, r.limit) , hi = v.up;
    const pad = (hi - lo) * 0.08;
    const x = n => L + (W - L - R) * (n - (lo - pad)) / (hi - lo + 2 * pad);
    const root = svg('svg', { viewBox: `0 0 ${W} ${H}`, width: W, height: H, role: 'img',
      'aria-label': `Price axis: downside ${fmt(v.down)}, purchase limit ${fmt(r.limit)}, purchase price ${fmt(v.price)}, upside ${fmt(v.up)}` });
    root.append(
      svg('rect', { class: 'zone', x: x(v.down), y: axisY - 26, width: Math.max(0, x(r.limit) - x(v.down)), height: 26 }),
      svg('line', { class: 'axis', x1: L, x2: W - R, y1: axisY, y2: axisY }),
    );
    const zw = x(r.limit) - x(v.down);
    const inZone = v.price >= v.down && v.price <= r.limit; // the current-price line would strike the label
    const zl = inZone ? '' : zw >= 150 ? 'Required buy range' : zw >= 64 ? 'Buy range' : '';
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
      mark(v.down, 'down', 'Downside', 'bottom'),
      mark(v.up, 'up', 'Upside', 'bottom'),
      mark(r.limit, 'limit', 'Buy limit', near && v.price < r.limit ? 'bottom' : 'top'),
      mark(v.price, 'now', 'Buy price', near && v.price >= r.limit ? 'bottom' : 'top'),
    );
    host.append(root);
  }

  function drawSensitivity(table, v) {
    const ups = [-0.2, -0.1, 0, 0.1, 0.2].map(k => v.up * (1 + k));
    const downs = [-0.15, -0.075, 0, 0.075, 0.15].map(k => v.down * (1 + k));
    const head = `<tr><th scope="col" aria-label="Rows: downside price; columns: upside price">Downside \\ Upside</th>${ups.map(u => `<th scope="col">${fmt(u)}</th>`).join('')}</tr>`;
    const rows = downs.map(d => `<tr><th scope="row">${fmt(d)}</th>${ups.map(u => {
      const r = scenario({ ...v, up: u, down: d });
      if (!r) return '<td class="na">—</td>';
      const base = u === v.up && d === v.down;
      return `<td class="${r.meets ? 'pass' : 'fail'}${base ? ' base' : ''}">${fmt(r.rr)}</td>`;
    }).join('')}</tr>`).join('');
    table.innerHTML = `<thead>${head}</thead><tbody>${rows}</tbody>`;
  }

  const formatUnitValue = (v, d, unit) => {
    const text = fmt(v, d);
    if (!unit) return text;
    if (unit === 'RMB') return 'RMB ' + text;
    if (unit === 'RMB 100m') return 'RMB ' + fmt(v * 100, 0) + 'm';
    if (unit === '%' || unit === '×') return text + unit;
    if (unit === 'years') return Number(v) === 1 ? '1 year' : text + ' years';
    return text + ' ' + unit;
  };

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
      const text = Number.isFinite(el.valueAsNumber) ? formatUnitValue(el.valueAsNumber, decimals(el), o.dataset.unit) : '—';
      write(o, text);
      if (el.type === 'range') el.setAttribute('aria-valuetext', text); // screen readers hear "RMB 10.00", not "10".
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
      set('book', v.weight > 0 ? `At a ${trim(v.weight)}% position: downside portfolio loss ${pct(r.stress, 2)}; upside portfolio gain ${pct(r.gain, 2)}.` : '');
      set('verdict', r.meets
        ? `At RMB ${fmt(v.price)}, the reward-to-risk ratio is ${fmt(r.rr)} : 1, meeting the ${trim(v.ratio)} : 1 requirement; a position can be initiated.`
        : `At RMB ${fmt(v.price)}, the reward-to-risk ratio is only ${fmt(r.rr)} : 1, below the ${trim(v.ratio)} : 1 requirement; buy only at or below RMB ${fmt(r.limit)}.`);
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
      if (count) count.textContent = `${n} items`;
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
        'aria-label': rows.map(r => `${r.label}: market-implied ${r.imp}%, ours ${r.our}%`).join('; ') });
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

  /* Redraw a chart whenever its host changes width. */
  function onResize(host, draw) {
    draw();
    if ('ResizeObserver' in window) {
      let w = Math.round(host.clientWidth);
      new ResizeObserver(([e]) => { const n = Math.round(e.contentRect.width); if (n !== w) { w = n; draw(); } }).observe(host);
    }
  }
  const num = (el, name) => parseFloat(el.dataset[name]);
  const label = tr => tr.cells[0].textContent.trim();
  const unitOf = root => root.querySelector('[data-unit]')?.dataset.unit || '';
  const signed = (n, d = 2) => (n > 0 ? '+' : n < 0 ? '−' : '') + fmt(Math.abs(n), d);
  // Rough rendered width: CJK and full-width glyphs ≈ 1em, others ≈ 0.58em.
  const textW = (t, px = 12.5) => [...String(t)].reduce((w, ch) => w + (/[\u2E80-\uFFEF]/.test(ch) ? px : px * 0.58), 0);
  // Shorten a label to fit max px; the full text stays in a <title> for hover and screen readers.
  function fitText(el, text, max, px = 12.5) {
    let t = text;
    if (textW(t, px) > max) { while (t.length > 1 && textW(t + '…', px) > max) t = t.slice(0, -1); t += '…'; }
    el.textContent = t;
    if (t !== text) el.append(svg('title', {}, text));
    return el;
  }

  /* Waterfall: value bridge from a starting total through signed steps to an end total.
     Rows: tr[data-value]; data-role="total" marks an absolute bar (start, subtotal, end).
     A total that differs from the running sum is flagged under the chart. */
  function bindWaterfall(root) {
    const host = root.querySelector('[data-chart="waterfall"]');
    const rows = [...root.querySelectorAll('tbody tr[data-value]')].map(tr => ({
      label: label(tr), v: num(tr, 'value'), total: tr.dataset.role === 'total' })).filter(r => Number.isFinite(r.v));
    if (!host || rows.length < 2) return;
    const unit = unitOf(root);
    let run = 0, mismatch = null;
    const bars = rows.map((r, i) => {
      if (r.total && i > 0 && Math.abs(r.v - run) > 0.005 * Math.max(Math.abs(r.v), Math.abs(run), 1e-9)) mismatch = { label: r.label, gap: r.v - run };
      const a = r.total ? 0 : run, b = r.total ? r.v : run + r.v; run = b; return { ...r, a, b };
    });
    onResize(host, () => {
      host.replaceChildren();
      const W = Math.max(300, Math.round(host.clientWidth || 640)), rowH = 34, top = 6;
      const labW = Math.min(Math.max(...bars.map(b => textW(b.label))) + 10, W * 0.42);
      const valTxt = b => b.total ? signed(b.v).replace(/^\+/, '') : signed(b.v);
      const R = Math.max(...bars.map(b => textW(valTxt(b)))) + 12;
      const H = top + bars.length * rowH + 4;
      const vals = bars.flatMap(b => [b.a, b.b, 0]), lo = Math.min(...vals), hi = Math.max(...vals);
      const x = n => labW + (W - labW - R) * (n - lo) / ((hi - lo) || 1);
      const s = svg('svg', { class: 'wf', viewBox: `0 0 ${W} ${H}`, width: W, height: H, role: 'img',
        'aria-label': bars.map(b => `${b.label} ${valTxt(b)}${unit ? ` (${unit})` : ''}`).join('; ') });
      s.append(svg('line', { class: 'zero', x1: x(0), x2: x(0), y1: 0, y2: H }));
      bars.forEach((b, i) => {
        const y = top + i * rowH, x1 = x(Math.min(b.a, b.b)), x2 = x(Math.max(b.a, b.b));
        const cls = b.total ? 'total' : b.v >= 0 ? 'pos' : 'neg';
        s.append(fitText(svg('text', { class: 'lbl', x: 0, y: y + 21 }), b.label, labW - 10));
        s.append(svg('rect', { class: cls, x: x1, y: y + 7, width: Math.max(1.5, x2 - x1), height: rowH - 14 }));
        if (i < bars.length - 1) s.append(svg('line', { class: 'link', x1: x(b.b), x2: x(b.b), y1: y + rowH - 7, y2: y + rowH + 7 }));
        s.append(svg('text', { class: `val num ${cls}`, x: x2 + 6, y: y + 21 }, valTxt(b)));
      });
      host.append(s);
      if (mismatch) {
        const p = document.createElement('p');
        p.className = 'error';
        p.textContent = `Data do not reconcile: "${mismatch.label}" differs from the preceding sum by ${signed(mismatch.gap)}${unit ? ` (${unit})` : ''}. Check the table.`;
        host.append(p);
      }
    });
  }

  /* Scenario ranges on one price axis, with the current price as a reference line.
     Host: [data-chart="ranges"][data-now]; rows: tr[data-low][data-high], optional data-tone="down|base|up". */
  function bindRanges(root) {
    const host = root.querySelector('[data-chart="ranges"]');
    const now = host ? num(host, 'now') : NaN;
    const rows = [...root.querySelectorAll('tbody tr[data-low][data-high]')].map(tr => {
      const a = num(tr, 'low'), b = num(tr, 'high');
      return { label: label(tr), lo: Math.min(a, b), hi: Math.max(a, b), tone: tr.dataset.tone || 'base' };
    }).filter(r => Number.isFinite(r.lo) && Number.isFinite(r.hi));
    if (!host || !rows.length || !Number.isFinite(now)) return;
    onResize(host, () => {
      host.replaceChildren();
      const W = Math.max(300, Math.round(host.clientWidth || 640)), rowH = 50, top = 30, L = 8, R = 8, H = top + rows.length * rowH + 8;
      const vals = rows.flatMap(r => [r.lo, r.hi]).concat(now), lo = Math.min(...vals), hi = Math.max(...vals), pad = (hi - lo) * 0.06 || 1;
      const x = n => L + (W - L - R) * (n - lo + pad) / (hi - lo + 2 * pad);
      const s = svg('svg', { class: 'ranges', viewBox: `0 0 ${W} ${H}`, width: W, height: H, role: 'img',
        'aria-label': `Current price ${fmt(now)}; ` + rows.map(r => `${r.label} ${fmt(r.lo)}–${fmt(r.hi)}`).join('; ') });
      s.append(svg('line', { class: 'now', x1: x(now), x2: x(now), y1: 16, y2: H }));
      s.append(svg('text', { class: 'now-t', x: x(now), y: 12, 'text-anchor': 'middle' }, `Now ${fmt(now)}`));
      rows.forEach((r, i) => {
        const y = top + i * rowH, a = x(r.lo), b = x(r.hi), ret = 100 * ((r.lo + r.hi) / 2 / now - 1);
        const text = `${r.label} ${fmt(r.lo)}–${fmt(r.hi)} (${pct(ret, 0)})`, tw = textW(text);
        s.append(svg('rect', { class: `band ${r.tone}`, x: a, y: y + 24, width: Math.max(3, b - a), height: 12, rx: 2 }));
        // Beside the band when it fits, otherwise on its own line above, kept inside the chart.
        const t = b + 8 + tw <= W - R ? { x: b + 8, y: y + 34, a: 'start' }
          : a - 8 - tw >= L ? { x: a - 8, y: y + 34, a: 'end' }
          : { x: Math.min(Math.max(L, a), W - R - tw), y: y + 17, a: 'start' };
        s.append(fitText(svg('text', { class: 'lbl', x: t.x, y: t.y, 'text-anchor': t.a }), text, W - L - R));
      });
      host.append(s);
    });
  }

  /* Participant pressure: diverging bars, selling pressure left of zero, buying right.
     Rows: tr[data-pressure] signed; scores are the researcher's judgment on a fixed −3..+3 scale,
     shown side by side and deliberately not summed. */
  function bindPlayers(root) {
    const host = root.querySelector('[data-chart="players"]');
    const rows = [...root.querySelectorAll('tbody tr[data-pressure]')].map(tr => ({ label: label(tr), v: num(tr, 'pressure') })).filter(r => Number.isFinite(r.v));
    if (!host || !rows.length) return;
    const unit = unitOf(root);
    onResize(host, () => {
      host.replaceChildren();
      const W = Math.max(300, Math.round(host.clientWidth || 640)), rowH = 32, top = 24, H = top + rows.length * rowH + 4;
      const labW = Math.min(Math.max(...rows.map(r => textW(r.label))) + 10, W * 0.36);
      const m = Math.max(3, ...rows.map(r => Math.abs(r.v))), c = labW + (W - labW) / 2, half = (W - labW) / 2 - 40;
      const x = n => c + half * n / m;
      const s = svg('svg', { class: 'players', viewBox: `0 0 ${W} ${H}`, width: W, height: H, role: 'img',
        'aria-label': rows.map(r => `${r.label} ${r.v > 0 ? 'buying' : r.v < 0 ? 'selling' : 'neutral'} ${trim(Math.abs(r.v))}`).join('; ') });
      s.append(svg('text', { class: 'side', x: c - 8, y: 14, 'text-anchor': 'end' }, '← Selling'));
      s.append(svg('text', { class: 'side', x: c + 8, y: 14 }, 'Buying →'));
      s.append(svg('line', { class: 'zero', x1: c, x2: c, y1: 20, y2: H }));
      rows.forEach((r, i) => {
        const y = top + i * rowH, a = x(Math.min(0, r.v)), b = x(Math.max(0, r.v));
        s.append(fitText(svg('text', { class: 'lbl', x: 0, y: y + 20 }), r.label, labW - 10));
        s.append(svg('rect', { class: r.v >= 0 ? 'buy' : 'sell', x: a, y: y + 8, width: Math.max(1.5, b - a), height: rowH - 16 }));
        s.append(svg('text', { class: 'val num', x: r.v >= 0 ? b + 6 : a - 6, y: y + 20, 'text-anchor': r.v >= 0 ? 'start' : 'end' }, signed(r.v, 0) + unit));
      });
      host.append(s);
    });
  }

  /* Tape: closing prices, turnover bars and the volume-weighted average price since a marked day.
     Rows: tr[data-date][data-close][data-volume][data-amount] (volume in 100 million shares, amount in RMB 100 million);
     data-from on the first row of the range (whole table if absent); optional data-float (100 million shares) on the table. */
  function bindTape(root) {
    const host = root.querySelector('[data-chart="tape"]');
    const table = root.querySelector('table');
    const rows = [...root.querySelectorAll('tbody tr[data-close]')].map(tr => ({
      d: tr.dataset.date || label(tr), c: num(tr, 'close'), vol: num(tr, 'volume'), amt: num(tr, 'amount'), from: tr.hasAttribute('data-from') }))
      .filter(r => Number.isFinite(r.c));
    if (!host || rows.length < 2) return;
    const start = Math.max(0, rows.findIndex(r => r.from));
    const seg = rows.slice(start).filter(r => r.vol > 0 && r.amt > 0);
    const volSum = seg.reduce((t, r) => t + r.vol, 0);
    const vwap = volSum > 0 ? seg.reduce((t, r) => t + r.amt, 0) / volSum : NaN;
    const float = table ? parseFloat(table.dataset.float) : NaN;
    const turn = float > 0 && volSum > 0 ? 100 * volSum / float : NaN;
    const last = rows[rows.length - 1].c;
    const out = (k, t) => root.querySelectorAll(`[data-out="${k}"]`).forEach(el => { el.textContent = t; });
    out('vwap', Number.isFinite(vwap) ? 'RMB ' + fmt(vwap) : '—');
    out('vwap-gap', Number.isFinite(vwap) ? pct(100 * (last / vwap - 1)) : '—');
    out('turnover', Number.isFinite(turn) ? fmt(turn, 0) + '%' : '—');
    onResize(host, () => {
      host.replaceChildren();
      const W = Math.max(300, Math.round(host.clientWidth || 640)), H = 230, L = 40, R = 12, pTop = 14, pH = 130, vTop = 166, vH = 44;
      const ps = rows.map(r => r.c).concat(Number.isFinite(vwap) ? [vwap] : []), lo = Math.min(...ps), hi = Math.max(...ps), pad = (hi - lo) * 0.1 || 1;
      const step = (W - L - R) / rows.length, x = i => L + step * (i + 0.5);
      const y = p => pTop + pH * (1 - (p - lo + pad) / (hi - lo + 2 * pad));
      const vm = Math.max(...rows.map(r => (r.amt > 0 ? r.amt : 0))) || 1;
      const s = svg('svg', { class: 'tape', viewBox: `0 0 ${W} ${H}`, width: W, height: H, role: 'img',
        'aria-label': `Closing price from ${fmt(rows[0].c)} to ${fmt(last)}` + (Number.isFinite(vwap) ? `; period VWAP ${fmt(vwap)}` : '') });
      [lo, (lo + hi) / 2, hi].forEach(p => {
        s.append(svg('line', { class: 'grid', x1: L, x2: W - R, y1: y(p), y2: y(p) }));
        s.append(svg('text', { class: 'tick', x: L - 6, y: y(p) + 4, 'text-anchor': 'end' }, fmt(p)));
      });
      if (start > 0) s.append(svg('rect', { class: 'span', x: L + step * start, y: pTop, width: step * (rows.length - start), height: pH }));
      rows.forEach((r, i) => {
        if (!(r.amt > 0)) return;
        const h = vH * r.amt / vm, dir = i === 0 ? 'flat' : r.c >= rows[i - 1].c ? 'up' : 'down';
        s.append(svg('rect', { class: `vol ${dir}`, x: x(i) - step * 0.35, y: vTop + vH - h, width: step * 0.7, height: h }));
      });
      s.append(svg('path', { class: 'px', d: rows.map((r, i) => `${i ? 'L' : 'M'}${x(i)} ${y(r.c)}`).join(' ') }));
      if (Number.isFinite(vwap)) {
        s.append(svg('line', { class: 'vwap', x1: L + step * start, x2: W - R, y1: y(vwap), y2: y(vwap) }));
        s.append(svg('text', { class: 'vwap-t', x: L + step * start + 6, y: y(vwap) + (y(vwap) > pTop + pH - 24 ? -6 : 16) }, `Period VWAP ${fmt(vwap)}`));
      }
      s.append(svg('circle', { class: 'last', cx: x(rows.length - 1), cy: y(last), r: 3.5 }));
      const minGap = Math.ceil(56 / step); // keep date ticks from overlapping
      const ticks = [0, rows.length - 1];
      if (start - 0 >= minGap && rows.length - 1 - start >= minGap) ticks.splice(1, 0, start);
      ticks.forEach(i => s.append(svg('text', { class: 'tick', x: x(i), y: H - 4,
        'text-anchor': i === 0 ? 'start' : i === rows.length - 1 ? 'end' : 'middle' }, rows[i].d)));
      s.append(svg('text', { class: 'tick', x: L - 6, y: vTop + 10, 'text-anchor': 'end' }, 'Value'));
      host.append(s);
    });
  }

  /* Valuation check: normalized profit × target P/E, discounted back by years to realize.
     Root carries data-price (RMB) and data-shares (100 million shares); sliders: profit (RMB 100 million), pe, years, rate (%). */
  function bindValuation(root) {
    const form = root.querySelector('form');
    const price = num(root, 'price'), shares = num(root, 'shares');
    if (!form) return;
    const set = (k, t) => root.querySelectorAll(`[data-out="${k}"]`).forEach(el => { if (el.textContent !== t) el.textContent = t; });
    const decimals = el => { const st = parseFloat(el.step); return !(st > 0) || st >= 1 ? 0 : st >= 0.1 ? 1 : 2; };
    const update = () => {
      root.querySelectorAll('output[data-show]').forEach(o => {
        const el = form.elements[o.dataset.show]; if (!el) return;
        const t = formatUnitValue(el.valueAsNumber, decimals(el), o.dataset.unit);
        o.textContent = t; el.setAttribute('aria-valuetext', t);
      });
      const g = k => form.elements[k]?.valueAsNumber;
      const profit = g('profit'), pe = g('pe'), years = g('years') ?? 0, rate = (g('rate') ?? 0) / 100;
      const ok = price > 0 && shares > 0 && [profit, pe, years, rate].every(Number.isFinite) && pe > 0 && rate > -1;
      root.toggleAttribute('data-invalid', !ok);
      if (!ok) { // never leave numbers from a previous valid state on screen
        ['value', 'upside', 'need'].forEach(k => set(k, '—'));
        set('verdict', price > 0 && shares > 0 ? 'Invalid parameters; adjust the sliders.' : 'Cannot calculate: module is missing data-price or data-shares.');
        return;
      }
      const disc = Math.pow(1 + rate, years);
      const value = profit * pe / shares / disc, gap = 100 * (value / price - 1);
      const need = price * shares * disc / pe; // profit the current price requires at this P/E
      set('value', 'RMB ' + fmt(value)); set('upside', pct(gap)); set('need', 'RMB ' + fmt(need * 100) + 'm');
      root.querySelectorAll('[data-out="upside"]').forEach(el => { el.className = gap >= 0 ? 'up' : 'down'; });
      set('verdict', gap >= 0
        ? `Under these assumptions, each share is worth RMB ${fmt(value)}, ${fmt(gap, 1)}% above the current price.`
        : `Under these assumptions, each share is worth only RMB ${fmt(value)}, ${fmt(-gap, 1)}% below the current price; the current price requires normalized profit of RMB ${fmt(need * 100)}m.`);
    };
    form.addEventListener('input', update);
    form.addEventListener('reset', () => setTimeout(update));
    form.addEventListener('submit', e => e.preventDefault());
    update();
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
    run('[data-module="waterfall"]', bindWaterfall);
    run('[data-module="ranges"]', bindRanges);
    run('[data-module="players"]', bindPlayers);
    run('[data-module="tape"]', bindTape);
    run('[data-module="valuation"]', bindValuation);
    run('[data-module="evidence"]', bindEvidence);
    run('[data-module="contents"]', bindContents);
    bindPrint();
  };
  if (document.readyState === 'loading') document.addEventListener('DOMContentLoaded', init);
  else init();
  window.EquityReport = { scenario };
})();
