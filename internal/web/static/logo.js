/* Startseite: Logo √(?)² im Stil der Karten von leon.nonnast.dev (GSAP).
   Die Wurzel zeichnet sich, das Fragezeichen kommt, das Quadrat springt
   dazu. Beim Zeigen wird die Frage beantwortet: „?“ hebt ab, ein Haken
   zeichnet sich. Ohne Skript, ohne GSAP oder bei reduzierter Bewegung
   steht das Logo still. Kein Netzzugriff, keine Speicherung. */
(function () {
  'use strict';
  var logo = document.querySelector('.hero .logo');
  if (!logo || !window.gsap) return;
  if (window.matchMedia && window.matchMedia('(prefers-reduced-motion: reduce)').matches) return;

  var gsap = window.gsap;
  var root = logo.querySelector('.mk-root');
  var q = logo.querySelector('.mk-q');
  var sq = logo.querySelector('.mk-sq');
  var check = logo.querySelector('.mk-check');
  var rootLen = root.getTotalLength();
  var checkLen = check.getTotalLength();

  // Auftritt: erst die Wurzel, dann die Frage darunter, dann das Quadrat
  gsap.set(root, { strokeDasharray: rootLen, strokeDashoffset: rootLen });
  gsap.set(q, { y: 10, opacity: 0 });
  gsap.set(sq, { scale: 0.2, opacity: 0, transformOrigin: '50% 50%' });
  var intro = gsap.timeline({ delay: 0.25 });
  intro
    .to(root, { strokeDashoffset: 0, duration: 0.8, ease: 'power2.inOut' })
    .to(q, { y: 0, opacity: 1, duration: 0.45, ease: 'power2.out' }, '-=0.25')
    .to(sq, { scale: 1, opacity: 1, duration: 0.5, ease: 'back.out(2.2)' }, '-=0.1');

  // Beantworten und zurück, wie die Karte auf leon.nonnast.dev
  var answered = false;
  function answer() {
    if (answered) return;
    answered = true;
    gsap.killTweensOf([q, check]);
    gsap.to(q, { y: -10, opacity: 0, duration: 0.35, ease: 'power2.in' });
    gsap.fromTo(check, { strokeDasharray: checkLen, strokeDashoffset: checkLen, opacity: 1 },
      { strokeDashoffset: 0, duration: 0.45, delay: 0.3, ease: 'power2.out' });
  }
  function ask() {
    if (!answered) return;
    answered = false;
    gsap.killTweensOf([q, check]);
    gsap.to(check, { opacity: 0, duration: 0.2 });
    gsap.to(q, { y: 0, opacity: 1, duration: 0.3, delay: 0.1, ease: 'power2.out' });
  }

  // Einmal von selbst, danach beim Zeigen
  intro.call(answer, null, '+=0.9').call(ask, null, '+=1.6');
  logo.addEventListener('mouseenter', function () { intro.progress(1, true); answer(); });
  logo.addEventListener('mouseleave', ask);
})();
