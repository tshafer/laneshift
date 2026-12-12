// files + broadcast pages: upload progress with presign steps, tamper shake, broadcast ripple
(() => {
  const PB = window.PB;
  const STEPS = ['pick file', 'check session + CSRF', 'sniff content', 'store under random name', 'done'];
  async function progress(btn) {
    const host = btn.closest('.row'); if (!host || PB.RM.matches) return;
    let p = PB.$('.pb-prog', host.parentNode); if (p) p.remove();
    p = document.createElement('div'); p.className = 'pb-prog'; p.setAttribute('aria-hidden', 'true');
    p.innerHTML = '<div class="pb-ttl"><i></i><span>uploading</span></div><ol>' + STEPS.map((s) => `<li>${s}</li>`).join('') + '</ol>';
    host.after(p); const bar = PB.$('i', p), li = PB.$$('li', p);
    for (let k = 0; k < STEPS.length; k++) { li[k].classList.add('on'); bar.style.width = ((k + 1) / STEPS.length * 100) + '%'; await PB.sleep(260); }
    setTimeout(() => p.remove(), 1800);
  }
  function ripple(host, x, y) {
    if (PB.RM.matches || !host) return;
    host.classList.add('pb-rip'); const i = document.createElement('i'); if (x != null) { i.style.setProperty('--x', x + 'px'); i.style.setProperty('--y', y + 'px'); }
    host.append(i); setTimeout(() => i.remove(), 1000);
  }
  addEventListener('click', (e) => {
    const b = e.target.closest('#up'); if (b && PB.$('#file') && PB.$('#file').files.length) progress(b);
    const s = e.target.closest('#send'); if (s) { const r = s.getBoundingClientRect(); ripple(s.parentNode, r.left - s.parentNode.getBoundingClientRect().left + r.width / 2, r.height / 2); }
  }, true);
  document.addEventListener('ls:call', (e) => {
    const d = e.detail;
    if (d.status === 403 || d.status === 401) PB.$$('#fetch-out,#signout,#auth-out').forEach((n) => PB.play(n, 'pb-shake'));
  });
  const frames = PB.$('#frames');
  // frames are DIVs; ripple appends an <i> here too, which must not re-trigger it (froze the tab)
  if (frames) new MutationObserver((m) => { if (m.some((x) => [...x.addedNodes].some((n) => n.tagName === 'DIV'))) ripple(frames, 24, 24); PB.$$('#frames > *:last-child', frames).forEach((n) => PB.play(n, 'pb-pop')); }).observe(frames, { childList: true });
})();
