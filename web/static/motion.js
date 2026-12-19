// Lapisan gerak TenureSearch: smooth scroll (Lenis), reveal kartu, parallax, tilt, transisi halaman (GSAP).
// Aturan: gerak hanya muncul sekali per momen (masuk layar, hover, pindah halaman), tidak ada loop baru.
(function () {
  const html = document.documentElement;
  const reduce = matchMedia('(prefers-reduced-motion: reduce)').matches;
  if (reduce || !window.gsap || !window.ScrollTrigger) { html.classList.remove('js', 'arriving'); return; }

  gsap.registerPlugin(ScrollTrigger);
  const fine = matchMedia('(hover:hover) and (pointer:fine)').matches;

  // ---------- 1. Smooth scroll ----------
  let lenis = null;
  if (window.Lenis) {
    lenis = new Lenis({ lerp: 0.1, wheelMultiplier: 0.9, anchors: true });
    lenis.on('scroll', ScrollTrigger.update);
    gsap.ticker.add(t => lenis.raf(t * 1000));
    gsap.ticker.lagSmoothing(0);
  }

  // ---------- 2. Transisi halaman: panel biru menyapu naik, lalu turun ----------
  const wipe = document.getElementById('wipe');
  const arrived = sessionStorage.getItem('ts-nav') === '1';
  sessionStorage.removeItem('ts-nav');
  let leaving = false;

  function intro() {
    if (arrived && wipe) {
      gsap.set(wipe, { yPercent: 0, display: 'block' });
      gsap.to(wipe, { yPercent: -100, duration: 0.7, ease: 'expo.inOut', delay: 0.05, onComplete: () => gsap.set(wipe, { display: 'none' }) });
      gsap.delayedCall(0.4, initReveal);
    } else initReveal();
  }
  document.addEventListener('click', e => {
    const a = e.target.closest('a[href]');
    if (!a || leaving || e.defaultPrevented || e.metaKey || e.ctrlKey || e.shiftKey || e.button !== 0) return;
    const u = new URL(a.href, location.href);
    if (u.origin !== location.origin || a.target || a.hasAttribute('download') || u.pathname.startsWith('/api/')) return;
    if (u.pathname === location.pathname && u.search === location.search) { if (!u.hash) e.preventDefault(); return; }
    e.preventDefault(); leaving = true;
    if (lenis) lenis.stop();
    gsap.set(wipe, { display: 'block', yPercent: 100 });
    gsap.to(wipe, { yPercent: 0, duration: 0.55, ease: 'expo.inOut', onComplete: () => { sessionStorage.setItem('ts-nav', '1'); location.href = u.href; } });
  });
  addEventListener('pageshow', e => { if (e.persisted) { leaving = false; gsap.set(wipe, { display: 'none' }); if (lenis) lenis.start(); } });

  // ---------- 3. Reveal tiap kartu saat masuk layar ----------
  const REVEAL = '.card, .stat, a.klik, .reveal, h1, .hero p';
  function initReveal() {
    html.classList.add('ready');
    const els = gsap.utils.toArray(REVEAL).filter(el => !el.closest('.no-reveal'));
    gsap.set(els, { opacity: 0, y: 36 });
    html.classList.remove('js');          // CSS penyembunyi diganti state GSAP
    ScrollTrigger.batch(els, {
      start: 'top 92%', once: true,
      onEnter: batch => gsap.to(batch, { opacity: 1, y: 0, duration: 0.8, ease: 'power3.out', stagger: 0.09, clearProps: 'transform,opacity' })
    });
    initParallax();
    if (fine) initTilt();
    addEventListener('load', () => ScrollTrigger.refresh());
  }

  // ---------- 4. Parallax: elemen dengan data-parallax bergeser berbeda dari scroll ----------
  function initParallax() {
    gsap.utils.toArray('[data-parallax]').forEach(el => {
      const d = parseFloat(el.dataset.parallax) || 0;
      gsap.fromTo(el, { y: -d }, { y: d, ease: 'none', scrollTrigger: { trigger: el.parentElement, start: 'top bottom', end: 'bottom top', scrub: 0.6 } });
    });
  }

  // ---------- 5. Tilt 3D pada kartu yang bisa diklik ----------
  function initTilt() {
    gsap.utils.toArray('a.klik').forEach(card => {
      const rx = gsap.quickTo(card, 'rotationX', { duration: 0.4, ease: 'power2.out' });
      const ry = gsap.quickTo(card, 'rotationY', { duration: 0.4, ease: 'power2.out' });
      const yy = gsap.quickTo(card, 'y', { duration: 0.4, ease: 'power2.out' });
      card.addEventListener('pointerenter', () => gsap.set(card, { transformPerspective: 800 }));
      card.addEventListener('pointermove', e => {
        const r = card.getBoundingClientRect();
        ry(((e.clientX - r.left) / r.width - 0.5) * 8);
        rx(-((e.clientY - r.top) / r.height - 0.5) * 8);
        yy(-4);
      });
      card.addEventListener('pointerleave', () => { rx(0); ry(0); yy(0); });
    });
  }

  // ---------- 6. Helper untuk konten yang datang dari fetch ----------
  window.TS = {
    // elemen baru (baris tabel, batang histogram) masuk berurutan
    enter(els, o = {}) {
      els = gsap.utils.toArray(els); if (!els.length) return;
      gsap.fromTo(els, { opacity: 0, y: o.y ?? 14, scaleY: o.scaleY ?? 1 }, { opacity: 1, y: 0, scaleY: 1, duration: 0.5, ease: 'power2.out', stagger: Math.min(0.04, 0.5 / els.length), transformOrigin: o.origin || '50% 100%', clearProps: 'transform,opacity', overwrite: true });
    },
    // angka naik dari 0 ke nilai akhir
    count(el, to, f = v => Math.round(v), dur = 0.9) {
      const o = { v: 0 };
      gsap.to(o, { v: to, duration: dur, ease: 'power2.out', overwrite: 'auto', onUpdate: () => { el.textContent = f(o.v); }, onComplete: () => { el.textContent = f(to); } });
    },
    refresh: () => ScrollTrigger.refresh()
  };

  intro();
})();
