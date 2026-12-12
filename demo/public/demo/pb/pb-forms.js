// forms pages: 422 errors pop in as chips (and mark their inputs); pagination pages flip
(() => {
  const PB = window.PB, esc = (s) => String(s).replace(/[&<>"]/g, (c) => ({ '&': '&amp;', '<': '&lt;', '>': '&gt;', '"': '&quot;' }[c]));
  const form = PB.$('#f');
  document.addEventListener('ls:shown', (e) => {
    const { el, r } = e.detail; if (!el.classList.contains('out') && !el.closest('.out')) return;
    // validation chips
    const errs = r.data && r.data.errors && typeof r.data.errors === 'object' ? r.data.errors : null;
    if (form && (errs || (r.data && r.data.validated))) {
      PB.$$('.pb-chips', el).forEach((c) => c.remove());
      const box = document.createElement('div'); box.className = 'pb-chips'; box.setAttribute('aria-label', 'validation result');
      if (errs) Object.entries(errs).forEach(([k, m], i) => { const c = document.createElement('span'); c.className = 'pb-chip pb-pop'; c.style.setProperty('--i', i); c.innerHTML = `<b>${esc(k)}</b> ${esc([].concat(m)[0])}`; box.append(c); });
      else box.innerHTML = '<span class="pb-chip ok pb-pop">all fields valid</span>';
      const who = PB.$('.who', el); who ? who.after(box) : el.prepend(box);
      if (el.id === 'vg' || el.id === 'rust') {
        PB.$$('input.pb-bad', form).forEach((i) => i.classList.remove('pb-bad'));
        if (errs) Object.keys(errs).forEach((k) => { const i = form.elements[k.split('.')[0]]; if (i && i.classList) { i.classList.add('pb-bad'); PB.play(i, 'pb-shake'); } });
      }
    }
    // pagination flip
    if (/^(out|rows|rust|php)$/.test(el.id) && r.data && r.data.meta) { el.classList.remove('pb-pg-out'); PB.play(el, 'pb-pg-in'); const rows = PB.$('#rows'); if (rows) { rows.classList.remove('pb-pg-out'); PB.play(rows, 'pb-pg-in'); } }
  });
  addEventListener('click', (e) => {
    if (!e.target.closest('#next,#prev') || PB.RM.matches) return;
    PB.$$('#out,#rows,#rust,#php').forEach((n) => n.classList.add('pb-pg-out'));
  }, true);
})();
