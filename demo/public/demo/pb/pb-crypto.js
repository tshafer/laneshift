// signed-link + crypt pages: tamper shake, accepted flash, ciphertext scramble/unscramble, matrix rows pop in
(() => {
  const PB = window.PB, $ = PB.$;
  const bad = (r) => r.status === 403 || (r.data && (r.data.valid === false || r.data.match === false || r.data.check === false)) || !r.ok;
  document.addEventListener('ls:shown', (e) => {
    const { el, r } = e.detail, pre = $('pre', el);
    if (!el.classList.contains('out')) return;
    if (/^(opened|vout|cg)$/.test(el.id)) { PB.play(el, bad(r) ? 'pb-shake' : 'pb-flash'); el.style.setProperty('--c', bad(r) ? 'var(--bad)' : 'var(--signal)'); }
    // ciphertext and hashes settle out of noise; plain values settle in the same way, so the direction of travel is visible
    if (pre && r.body && r.body.length < 1500 && /^(c1|c2|eout|dout|h1|h2|hout|cout|made|signed|cs)$/.test(el.id)) {
      const to = pre.textContent; pre.textContent = ''; PB.scramble(pre, to, Math.min(900, 300 + to.length * 2));
    }
  });
  const mt = $('#mtable');
  if (mt) new MutationObserver((ms) => ms.forEach((m) => m.addedNodes.forEach((n, i) => { if (n.nodeType === 1 && !PB.RM.matches) n.classList.add('pb-pop'); }))).observe(mt, { childList: true, subtree: true });
})();
