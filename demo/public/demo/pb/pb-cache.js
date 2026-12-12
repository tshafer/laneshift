// response cache page: HIT/MISS flip card and the 60 s time-to-live bar
(() => {
  const { $, PB } = { $: (s) => document.querySelector(s), PB: window.PB };
  const card = $('#pb-flip'), bar = $('#pb-ttl'), lab = $('#pb-ttl-t'); let timer = null;
  const set = (s, big, small) => { PB.play(card, 'pb-flip'); setTimeout(() => { card.dataset.s = s; card.innerHTML = `<b>${big}</b><span>${small}</span>`; }, PB.RM.matches ? 0 : 270); };
  const ttl = (on) => { clearInterval(timer); bar.style.transition = 'none'; bar.style.width = on ? '100%' : '0%';
    if (!on) { lab.textContent = 'no saved copy'; return; }
    void bar.offsetWidth; bar.style.transition = 'width 60s linear'; bar.style.width = '0%'; let n = 60; lab.textContent = 'saved copy: 60 s left';
    timer = setInterval(() => { n--; lab.textContent = n > 0 ? `saved copy: ${n} s left` : 'saved copy expired'; if (n <= 0) clearInterval(timer); }, 1000); };
  PB.explain(/rcache\/catalog/, (d) => d.cache === 'BYPASS' ? 'BYPASS. The proxy looked at the answer and decided it must not be saved (for example the lane said Cache-Control: private, or it set a cookie). PHP answered every time.' : d.cache === 'HIT' ? 'HIT. The proxy had a saved copy and answered by itself: PHP was never asked. That is why it is so fast.' : d.cache ? 'MISS. The proxy had nothing saved, so PHP built the catalog. The proxy now keeps a copy for 60 seconds.' : 'No cache header came back, so the proxy cache is not active on this route.');
  PB.explain(/rcache\/product/, () => 'PHP changed a price, then told the proxy to forget every copy tagged "products". The next catalog request will be a MISS.');
  document.addEventListener('ls:call', (e) => {
    const d = e.detail;
    if (d.path === '/demo/rcache/catalog') {
      if (d.cache === 'HIT') set('hit', 'HIT', 'served by the proxy, PHP not asked');
      else if (d.cache === 'BYPASS') set('bypass', 'BYPASS', 'proxy chose not to cache this answer (see the headers on the right)');
      else if (d.cache) { set('miss', 'MISS', 'PHP built it, proxy saved a copy'); ttl(true); }
      else set('none', 'NO CACHE', 'proxy cache is off for this route');
    } else if (d.path === '/demo/rcache/product' && d.ok) { ttl(false); lab.textContent = 'tag "products" forgotten'; }
  });
})();
