const dot = document.getElementById("dot");
const statusEl = document.getElementById("status");
const downloadBtn = document.getElementById("download");

fetch("http://127.0.0.1:4949/health", { cache: "no-store" })
  .then((r) => (r.ok ? r.json() : Promise.reject()))
  .then((d) => {
    dot.className = "dot ok";
    statusEl.textContent = `Connected (v${d.version}) - active on claude.ai`;
  })
  .catch(() => {
    dot.className = "dot err";
    statusEl.textContent = "Daemon not running on 127.0.0.1:4949.";
    downloadBtn.style.display = "block";
  });
