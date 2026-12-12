// benchmarks: bars grow in from the left when they scroll into view, speed numbers count up
(() => {
  const PB = window.PB; if (PB.RM.matches) return;
  // the tables are rendered after the results file arrives, so this runs on the page's ls:bench event
  document.addEventListener('ls:bench', () => {
  const bars = PB.$$('table td > div[style*="width:"]'); bars.forEach((b, i) => { b.style.setProperty('--i', i % 8); b.style.animationPlayState = 'paused'; b.classList.add('pb-bar'); });
  const nums = PB.$$('table td > strong').map((s) => ({ s, n: parseInt(s.textContent.replace(/,/g, ''), 10) })).filter((x) => x.n > 0);
  const io = new IntersectionObserver((es) => es.forEach((e) => {
    if (!e.isIntersecting) return; io.unobserve(e.target);
    PB.$$('.pb-bar', e.target).forEach((b) => (b.style.animationPlayState = 'running'));
    nums.filter((x) => e.target.contains(x.s)).forEach(({ s, n }) => { const t0 = performance.now(); (function f(t) { const k = Math.min(1, (t - t0) / 900); s.textContent = Math.round(n * (1 - Math.pow(1 - k, 3))).toLocaleString('en-US'); if (k < 1) requestAnimationFrame(f); })(t0); });
  }), { threshold: .2 });
  PB.$$('.card:has(table)').forEach((c) => io.observe(c));
  });
})();
