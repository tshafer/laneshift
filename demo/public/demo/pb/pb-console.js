// console page: terminal output types itself out line by line
document.addEventListener('ls:shown', (e) => {
  const { el } = e.detail, PB = window.PB, pre = el.id === 'top-out' && PB.$('pre', el); if (!pre || PB.RM.matches) return;
  const lines = pre.textContent.split('\n'); pre.textContent = ''; let i = 0;
  (function next() { if (i >= lines.length) return; pre.textContent += (i ? '\n' : '') + lines[i++]; setTimeout(next, 45); })();
});
