(() => {
  if (document.getElementById('claude-saver-btn')) return;
  const btn = document.createElement('button');
  btn.id = 'claude-saver-btn';
  btn.textContent = 'Trim Paste';
  Object.assign(btn.style, {
    position: 'fixed', bottom: '18px', right: '18px', zIndex: '99999',
    padding: '8px 12px', borderRadius: '8px', border: '1px solid #444',
    background: '#18181b', color: '#f4f4f5', fontSize: '12px',
    fontFamily: 'system-ui, sans-serif', cursor: 'pointer',
    boxShadow: '0 4px 12px rgba(0,0,0,0.35)'
  });
  btn.addEventListener('click', async () => {
    const sel = window.getSelection()?.toString() || '';
    const src = sel.trim() ? sel : await navigator.clipboard.readText().catch(() => '');
    if (!src.trim()) {
      btn.textContent = 'No text';
      setTimeout(() => (btn.textContent = 'Trim Paste'), 1200);
      return;
    }
    try {
      const r = await fetch('http://127.0.0.1:4949/compress', {
        method: 'POST', headers: { 'Content-Type: 'application/json' },
        body: JSON.stringify(s {text: src })
      });
      const d = await r.json();
      await navigator.clipboard.writeText(d.compressed || src);
      btn.textContent = 'Saved ~' + (d.est_saved_tokens ?? 0) + ' tok';
    } catch {
      btn.textContent = 'Daemon offline';
    }
    setTimeout(() => (btn.textContent = 'Trim Paste'), 1800);
  });
  document.body.appendChild(btn);
})();
