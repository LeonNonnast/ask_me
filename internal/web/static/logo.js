/* Startseite: Logo √(?)² im Stil der Karten von leon.nonnast.dev (GSAP).
   Die Kachel kommt, die Wurzel zeichnet sich, das Fragezeichen springt
   hinein, das Quadrat dazu. Danach wird die Frage beantwortet: „?“ wird
   kleiner und verschwindet, ein Haken zeichnet sich; beim Zeigen wieder.
   Ohne Skript, ohne GSAP oder bei reduzierter Bewegung steht das Logo
   still. Kein Netzzugriff, keine Speicherung. */
(function () {
  'use strict';
  var logo = document.querySelector('.hero .logo');
  if (!logo || !window.gsap) return;
  if (window.matchMedia && window.matchMedia('(prefers-reduced-motion: reduce)').matches) return;

  var gsap = window.gsap;
  var tile = logo.querySelector('.mk-tile');
  var root = logo.querySelector('.mk-root');
  var q = logo.querySelector('.mk-q');
  var sq = logo.querySelector('.mk-sq');
  var check = logo.querySelector('.mk-check');
  var rootLen = root.getTotalLength();
  var checkLen = check.getTotalLength();

  // Ausgangszustand: alles verborgen, dann übernimmt die Zeitleiste
  logo.style.animation = 'none';
  gsap.set(logo, { opacity: 1 });
  gsap.set(tile, { scale: 0.85, opacity: 0, transformOrigin: '50% 50%' });
  gsap.set(root, { strokeDasharray: rootLen, strokeDashoffset: rootLen, opacity: 0 });
  gsap.set(q, { scale: 0.4, opacity: 0, transformOrigin: '50% 60%' });
  gsap.set(sq, { scale: 0.2, opacity: 0, transformOrigin: '50% 50%' });
  gsap.set(check, { strokeDasharray: checkLen, strokeDashoffset: checkLen, opacity: 0 });

  var intro = gsap.timeline({ delay: 0.15 });
  intro
    .to(tile, { scale: 1, opacity: 1, duration: 0.45, ease: 'power3.out' })
    .set(root, { opacity: 1 }, '-=0.1')
    .to(root, { strokeDashoffset: 0, duration: 0.6, ease: 'power2.inOut' }, '<')
    .to(q, { scale: 1, opacity: 1, duration: 0.45, ease: 'back.out(2)' }, '-=0.15')
    .to(sq, { scale: 1, opacity: 1, duration: 0.4, ease: 'back.out(2.4)' }, '-=0.2');

  // Beantworten und zurück, wie die Karte auf leon.nonnast.dev
  var answered = false;
  function answer() {
    if (answered) return;
    answered = true;
    gsap.killTweensOf([q, check]);
    gsap.to(q, { scale: 0.6, opacity: 0, duration: 0.25, ease: 'power2.in' });
    // Haken erst sichtbar, wenn er sich zeichnet (sonst steht der runde Anfang als Punkt da)
    gsap.timeline()
      .set(check, { strokeDashoffset: checkLen, opacity: 0 })
      .set(check, { opacity: 1 }, 0.24)
      .to(check, { strokeDashoffset: 0, duration: 0.4, ease: 'power2.out' }, 0.24);
  }
  function ask() {
    if (!answered) return;
    answered = false;
    gsap.killTweensOf([q, check]);
    gsap.to(check, { opacity: 0, duration: 0.2, ease: 'power1.out' });
    gsap.fromTo(q, { scale: 0.6 }, { scale: 1, opacity: 1, duration: 0.4, delay: 0.12, ease: 'back.out(2)' });
  }

  // Einmal von selbst, danach beim Zeigen
  intro.call(answer, null, '+=1.0').call(ask, null, '+=1.8');
  logo.addEventListener('mouseenter', function () { intro.progress(1, true); answer(); });
  logo.addEventListener('mouseleave', ask);
})();
