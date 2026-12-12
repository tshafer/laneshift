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
  PB.explain(/signed\/(make|link)/, () => 'A lane built a link and stamped it with a signature made from the secret APP_KEY. Change any part of the link and the stamp stops matching.');
  PB.explain(/signed\/verify/, (d) => d.ok ? 'The lane recomputed the stamp and compared it. The answer says whether it matched.' : '');
  PB.explain(/\/signed\//, (d) => d.status === 403 ? 'Rejected with 403: the signature did not match (or the link expired).' : d.ok ? 'The signature checked out, so the lane served the file.' : '');
  PB.explain(/crypt\/(encrypt|decrypt)|\/crypt$/, () => 'Text goes in, scrambled bytes (or the original text) come out. Both lanes use the same lock, so either can open what the other closed.');
  PB.explain(/crypt\/cookie/, () => 'The cookie is stored encrypted. A lane that knows the key reads it; a forged one fails the check.');
  PB.explain(/hash/, () => 'Hashing is a one-way scramble: you can check a password against it, but never turn it back.');
})();
