// Helper kecil dipakai semua halaman
const $ = (s, el = document) => el.querySelector(s);
const $$ = (s, el = document) => [...el.querySelectorAll(s)];
const fmt = (v, d = 0) => Number(v).toLocaleString('id-ID', { minimumFractionDigits: d, maximumFractionDigits: d });
async function api(url) {
  const r = await fetch(url);
  if (!r.ok) throw new Error((await r.text()) || r.statusText);
  return r.json();
}
function toast(msg) {
  const t = $('#toast'); t.textContent = msg; t.classList.add('show');
  clearTimeout(toast.h); toast.h = setTimeout(() => t.classList.remove('show'), 2600);
}
function esc(s) { return String(s).replace(/[&<>"']/g, c => ({ '&': '&amp;', '<': '&lt;', '>': '&gt;', '"': '&quot;', "'": '&#39;' }[c])); }
document.addEventListener('DOMContentLoaded', () => $$('[data-fmt]').forEach(e => e.textContent = fmt(e.dataset.fmt)));

// Stub: dipakai kalau animasi mati (reduced motion / GSAP gagal). motion.js menimpa ini.
window.TS = { enter() {}, count(el, to, f = v => Math.round(v)) { el.textContent = f(to); }, refresh() {} };
