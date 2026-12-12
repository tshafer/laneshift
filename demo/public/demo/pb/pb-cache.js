// response cache page: HIT/MISS flip card and the 60 s time-to-live bar
(() => {
  const { $, PB } = { $: (s) => document.querySelector(s), PB: window.PB };
  const card = $('#pb-flip'), bar = $('#pb-ttl'), lab = $('#pb-ttl-t'); let timer = null;
  const set = (s, big, small) => { PB.play(card, 'pb-flip'); setTimeout(() => { card.dataset.s = s; card.innerHTML = `<b>${big}</b><span>${small}</span>`; }, PB.RM.matches ? 0 : 270); };
  const ttl = (on) => { clearInterval(timer); bar.style.transition = 'none'; bar.style.width = on ? '100%' : '0%';
    if (!on) { lab.textContent = 'no saved copy'; return; }
    void bar.offsetWidth; bar.style.transition = 'width 60s linear'; bar.style.width = '0%'; let n = 60; lab.textContent = 'saved copy: 60 s left';
    timer = setInterval(() => { n--; lab.textContent = n > 0 ? `saved copy: ${n} s left` : 'saved copy expired'; if (n <= 0) clearInterval(timer); }, 1000); };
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
