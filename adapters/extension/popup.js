const dot = document.getElementById("dot");
const statusEl = document.getElementById("status");
const downloadBtn = document.getElementById("download");
const tierToggle = document.getElementById("tierToggle");
const modeBadge = document.getElementById("modeBadge");

function renderMode(isTier2) {
  tierToggle.checked = Boolean(isTier2);
  modeBadge.textContent = isTier2 ? "TIER 2" : "TIER 1";
}

chrome.storage.local.get({ tier2: true }, (data) => {
  renderMode(data.tier2);
});

tierToggle.addEventListener("change", () => {
  const isTier2 = tierToggle.checked;
  renderMode(isTier2);
  chrome.storage.local.set({ tier2: isTier2 });
});

fetch("http://127.0.0.1:4949/health", { cache: "no-store" })
  .then((r) => (r.ok ? r.json() : Promise.reject()))
  .then((d) => {
    dot.className = "dot ok";
    const ver = d && d.version ? `v${d.version}` : "online";
    statusEl.textContent = `Connected (${ver}) · ready on claude.ai`;
  })
  .catch(() => {
    dot.className = "dot err";
    statusEl.textContent = "Daemon offline. Install or start Claude Saver.";
    downloadBtn.style.display = "block";
  });
