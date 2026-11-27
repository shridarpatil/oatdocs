// oatdocs default theme: dark-mode toggle and client-side search.
(() => {
  const root = document.documentElement;

  document.querySelector('[data-theme-toggle]')?.addEventListener('click', () => {
    const t = root.dataset.theme === 'dark' ? 'light' : 'dark';
    root.dataset.theme = t;
    try { localStorage.setItem('oatdocs-theme', t); } catch (e) {}
  });

  // Mark the "On this page" entry for the last heading scrolled past.
  const tocLinks = [...document.querySelectorAll('.toc a[href^="#"]')];
  const heads = tocLinks.map((a) => document.getElementById(decodeURIComponent(a.hash.slice(1)))).filter(Boolean);
  const scroller = document.querySelector('[data-sidebar-layout] > main');
  if (heads.length && scroller) {
    const spy = () => {
      const top = scroller.getBoundingClientRect().top + 80;
      let cur = heads[0];
      for (const h of heads) if (h.getBoundingClientRect().top <= top) cur = h;
      tocLinks.forEach((a) => a.classList.toggle('active', a.hash === '#' + cur.id));
    };
    scroller.addEventListener('scroll', spy, { passive: true });
    spy();
  }

  const box = document.querySelector('[data-search]');
  if (!box) return;
  const input = box.querySelector('input');
  const list = box.querySelector('.results');
  let index = null, sel = -1;

  const load = async () => {
    if (!index) index = await (await fetch(box.dataset.search)).json();
  };
  const esc = (s) => s.replace(/[&<>"]/g, (c) => ({ '&': '&amp;', '<': '&lt;', '>': '&gt;', '"': '&quot;' }[c]));
  // Find matches on the raw text for all terms, merge overlaps, then escape
  // and wrap in one pass, so a <mark> or an entity is never matched again.
  const hl = (s, terms) => {
    const low = s.toLowerCase(), ranges = [];
    for (const t of terms) {
      for (let i = low.indexOf(t); i !== -1; i = low.indexOf(t, i + t.length)) ranges.push([i, i + t.length]);
    }
    ranges.sort((a, b) => a[0] - b[0]);
    let out = '', pos = 0;
    for (const [a, b] of ranges) {
      if (b <= pos) continue;
      const st = Math.max(a, pos);
      out += esc(s.slice(pos, st)) + '<mark>' + esc(s.slice(st, b)) + '</mark>';
      pos = b;
    }
    return out + esc(s.slice(pos));
  };

  // Every term must appear somewhere; title and heading hits rank higher.
  const search = (q) => {
    const terms = q.toLowerCase().split(/\s+/).filter(Boolean);
    if (!terms.length) return [];
    const out = [];
    for (const p of index) {
      const title = p.t.toLowerCase(), heads = (p.h || []).join(' ').toLowerCase(), text = p.x.toLowerCase();
      let score = 0, ok = true;
      for (const t of terms) {
        const s = (title.includes(t) ? 10 : 0) + (heads.includes(t) ? 4 : 0) + (text.includes(t) ? 1 : 0);
        if (!s) { ok = false; break; }
        score += s;
      }
      if (!ok) continue;
      const i = text.indexOf(terms[0]);
      const snip = i < 0 ? p.x.slice(0, 120) : (i > 40 ? '…' : '') + p.x.slice(Math.max(0, i - 40), i + 100) + '…';
      out.push({ p, score, snip });
    }
    return out.sort((a, b) => b.score - a.score).slice(0, 10).map((r) => ({ ...r, terms }));
  };

  const render = (rs) => {
    sel = -1;
    list.hidden = !input.value.trim();
    list.innerHTML = rs.length
      ? rs.map((r) => `<li><a href="${r.p.u}"><strong>${hl(r.p.t, r.terms)}</strong><small>${hl(r.snip, r.terms)}</small></a></li>`).join('')
      : '<li><small style="padding: .5rem .75rem">No results</small></li>';
  };

  input.addEventListener('focus', load);
  input.addEventListener('input', async () => { await load(); render(search(input.value)); });
  input.addEventListener('keydown', (e) => {
    const links = [...list.querySelectorAll('a')];
    if (e.key === 'ArrowDown' || e.key === 'ArrowUp') {
      e.preventDefault();
      sel = (sel + (e.key === 'ArrowDown' ? 1 : -1) + links.length) % links.length;
      links.forEach((a, i) => a.toggleAttribute('aria-selected', i === sel));
    } else if (e.key === 'Enter' && links[Math.max(sel, 0)]) {
      location.href = links[Math.max(sel, 0)].href;
    } else if (e.key === 'Escape') {
      input.value = ''; list.hidden = true; input.blur();
    }
  });
  document.addEventListener('keydown', (e) => {
    if (e.key === '/' && document.activeElement !== input) { e.preventDefault(); input.focus(); }
  });
  document.addEventListener('click', (e) => { if (!box.contains(e.target)) list.hidden = true; });
})();
