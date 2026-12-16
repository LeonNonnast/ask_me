/* Startseite: Geschichte beim Scrollen (GSAP + ScrollTrigger, selbst ausgeliefert).
   Ohne Skript, ohne GSAP oder bei reduzierter Bewegung bleibt alles still
   und vollständig sichtbar. Kein Netzzugriff, keine Speicherung. */
(function () {
  'use strict';
  var story = document.querySelector('.story');
  if (!story || !window.gsap || !window.ScrollTrigger) return;
  if (window.matchMedia && window.matchMedia('(prefers-reduced-motion: reduce)').matches) return;

  var gsap = window.gsap, ST = window.ScrollTrigger;
  gsap.registerPlugin(ST);

  function $(sel) { return story.querySelector(sel); }
  function $$(sel, root) { return Array.prototype.slice.call((root || story).querySelectorAll(sel)); }

  /* --- Start: leise hereinkommen --- */
  gsap.from('.hero > :not(.logo)', { y: 22, opacity: 0, duration: 1, ease: 'power3.out', stagger: 0.08 });
  $$('.intro p, .promise h2 span, .three > div, .who-list > li, .setup-grid > *, .final > *', document).forEach(function (el) {
    gsap.from(el, { y: 28, opacity: 0, duration: 0.9, ease: 'power3.out',
      scrollTrigger: { trigger: el, start: 'top 88%', once: true } });
  });

  /* --- Bühne --- */
  story.classList.add('live');
  var chapters = $$('.chapters li');
  var bars = $$('.progress b');
  var wiz = $('.wiz');
  var item = function (cls) { return $('.chat-body .' + cls); };
  var scr = function (n) { return $('.scr.s' + n); };
  var track = $('.track'), rng = $('.rng'), out = $('.rng output');
  var qpos = $('.qpos'), barFill = $('.wiz-bar i');
  var next = $('.wiz-foot .next'), help = $('.help'), tip = $('.tip'), ctx = $('.ctx'), term = $('.term');
  var close = $('.ctx-h span'), yes = $('.yn .y'), pdf = $('.opts .o1');

  // Mauszeiger mit Klick-Ring
  var cursor = $('.cursor');
  var hand = document.createElement('div');
  hand.style.cssText = 'position:absolute;left:0;top:0;pointer-events:none;z-index:4';
  cursor.parentNode.insertBefore(hand, cursor);
  hand.appendChild(cursor);
  cursor.style.position = 'static';
  var ring = document.createElement('i');
  ring.style.cssText = 'position:absolute;left:-8px;top:-8px;width:20px;height:20px;border-radius:50%;border:2px solid #1d1c1a;opacity:0';
  hand.appendChild(ring);

  // Position im Formular über offsetLeft/Top, damit laufende Verschiebungen nicht mitzählen
  function offs(el) {
    var x = 0, y = 0;
    while (el && el !== wiz) { x += el.offsetLeft; y += el.offsetTop; el = el.offsetParent; }
    return { x: x, y: y };
  }
  function at(el, fx, fy) {
    var o = offs(el);
    return { x: o.x + el.offsetWidth * (fx == null ? 0.5 : fx), y: o.y + el.offsetHeight * (fy == null ? 0.5 : fy) };
  }
  function onTrack(pct) { var o = offs(track); return { x: o.x + track.offsetWidth * pct, y: o.y }; }

  // Ausgangszustand
  var items = $$('.chat-body .item');
  gsap.set(items, { height: 0, opacity: 0 });
  gsap.set($$('.scr'), { autoAlpha: 0 });
  gsap.set(scr(0), { autoAlpha: 1 });
  gsap.set([tip, ctx], { autoAlpha: 0 });
  gsap.set(chapters.slice(1), { autoAlpha: 0 });
  gsap.set(hand, { x: function () { return wiz.clientWidth - 40; }, y: function () { return wiz.clientHeight + 30; }, autoAlpha: 0 });
  var range = { a: 0, b: 100 };
  function months(p) { return Math.round(1 + p * 0.35); }
  function drawRange() {
    rng.style.setProperty('--a', range.a + '%');
    rng.style.setProperty('--b', range.b + '%');
    out.textContent = months(range.a) + '–' + months(range.b) + ' Monate';
  }
  drawRange();

  var tl = gsap.timeline({ defaults: { ease: 'power2.out', duration: 0.6 } });
  var marks = []; // Zustände zwischen zwei Zeitpunkten (auch rückwärts richtig)
  function mark(from, el, cls, to) { marks.push({ from: from, to: to == null ? Infinity : to, el: el, cls: cls }); }

  function show(cls, t, dur) {
    var el = item(cls);
    tl.fromTo(el, { height: 0, opacity: 0 }, { height: function () { return el.firstElementChild.offsetHeight; }, opacity: 1, duration: dur || 0.7 }, t);
  }
  function chapter(i, t) {
    tl.to(chapters[i - 1], { autoAlpha: 0, y: -18, duration: 0.4, ease: 'power2.in' }, t);
    tl.fromTo(chapters[i], { autoAlpha: 0, y: 18 }, { autoAlpha: 1, y: 0, duration: 0.5 }, t + 0.35);
  }
  function click(t) {
    tl.fromTo(ring, { scale: 0.3, opacity: 0.9 }, { scale: 1.7, opacity: 0, duration: 0.45, ease: 'power1.out' }, t);
    tl.to(cursor, { scale: 0.82, duration: 0.12, yoyo: true, repeat: 1, ease: 'power1.inOut' }, t);
  }
  function moveTo(fn, t, dur) {
    tl.to(hand, { x: function () { return fn().x; }, y: function () { return fn().y; }, duration: dur || 0.7, ease: 'power2.inOut' }, t);
  }
  function swap(from, to, t, bar) {
    tl.to(scr(from), { autoAlpha: 0, x: -24, duration: 0.4, ease: 'power2.in' }, t);
    tl.fromTo(scr(to), { autoAlpha: 0, x: 24 }, { autoAlpha: 1, x: 0, duration: 0.5 }, t + 0.3);
    if (bar) tl.to(barFill, { width: bar, duration: 0.4 }, t + 0.1);
  }
  function pop(el, t, on) {
    if (on) tl.fromTo(el, { autoAlpha: 0, y: 12 }, { autoAlpha: 1, y: 0, duration: 0.45 }, t);
    else tl.to(el, { autoAlpha: 0, y: 8, duration: 0.35, ease: 'power2.in' }, t);
  }

  // 1 · Einmal einrichten
  show('i-me1', 0.2);
  show('i-ai1', 1.2);
  // 2 · Arbeiten wie immer
  chapter(1, 3);
  show('i-day', 3.3, 0.5);
  show('i-me2', 3.9);
  // 3 · Erst verstehen
  chapter(2, 5.2);
  show('i-ai2', 5.6);
  show('i-tool', 6.4, 0.5);
  mark(7.6, $('.tool'), 'done');
  // 4 · Erst der Überblick
  chapter(3, 8.2);
  show('i-wiz', 8.5, 1);
  mark(0, next, 'start', 10.6);
  tl.to(hand, { autoAlpha: 1, duration: 0.3 }, 9.6);
  moveTo(function () { return at(next, 0.5, 0.6); }, 9.7);
  click(10.4);
  swap(0, 1, 10.55, '33.3%');
  // 5 · Kontext auf Knopfdruck
  chapter(4, 11);
  moveTo(function () { return at(help); }, 11.4);
  click(12.1); mark(12.2, help, 'on', 14.1);
  pop(ctx, 12.2, true);
  moveTo(function () { return at(close); }, 13.3, 0.6);
  click(14); pop(ctx, 14.1, false);
  moveTo(function () { return at(term, 0.5, 0.7); }, 14.4);
  click(15.1); mark(15.2, term, 'on', 16.4);
  pop(tip, 15.2, true);
  pop(tip, 16.3, false);
  // 6 · Klicken statt tippen
  chapter(5, 16.7);
  moveTo(function () { return at(yes); }, 16.9);
  click(17.6); mark(17.7, yes, 'on');
  moveTo(function () { return at(next, 0.5, 0.6); }, 17.9, 0.6);
  click(18.5);
  swap(1, 2, 18.65, '66.6%');
  moveTo(function () { return at(pdf, 0.2, 0.4); }, 19.1);
  click(19.8); mark(19.9, pdf, 'on');
  moveTo(function () { return at(next, 0.5, 0.6); }, 20.1, 0.6);
  click(20.7);
  swap(2, 3, 20.85, '100%');
  moveTo(function () { return onTrack(0); }, 21.2, 0.6);
  tl.to(range, { a: 5.714, duration: 0.6, ease: 'power1.inOut', onUpdate: drawRange }, 21.9);
  moveTo(function () { return onTrack(0.05714); }, 21.9, 0.6);
  moveTo(function () { return onTrack(1); }, 22.6, 0.6);
  tl.to(range, { b: 65.714, duration: 0.9, ease: 'power1.inOut', onUpdate: drawRange }, 23.3);
  moveTo(function () { return onTrack(0.65714); }, 23.3, 0.9);
  moveTo(function () { return at(next, 0.5, 0.6); }, 24.3, 0.6);
  click(24.9);
  swap(3, 4, 25.05); mark(25.2, next, 'final');
  click(26);
  swap(4, 5, 26.15); mark(26.3, wiz, 'sent');
  tl.to(hand, { autoAlpha: 0, duration: 0.3 }, 26.4);
  // 7 · Und weiter geht's
  chapter(6, 26.9);
  show('i-ans', 27.2);
  show('i-ai3', 28.1);
  tl.to({}, { duration: 1.2 }, 28.8); // kurz stehen lassen

  // Fortschritt je Kapitel
  var bounds = [0, 3, 5.2, 8.2, 11, 16.7, 26.9, tl.duration()];
  bars.forEach(function (b, i) {
    tl.fromTo(b, { scaleX: 0 }, { scaleX: 1, ease: 'none', duration: bounds[i + 1] - bounds[i] }, bounds[i]);
  });

  function sync() {
    var t = tl.time();
    marks.forEach(function (m) { m.el.classList.toggle(m.cls, t >= m.from && t < m.to); });
    qpos.textContent = t < 10.7 ? 'Überblick' : 'Frage ' + (t >= 20.95 ? 3 : t >= 18.75 ? 2 : 1) + ' von 3';
  }
  tl.eventCallback('onUpdate', sync);
  sync();

  ST.create({
    trigger: story,
    start: 'top top',
    end: function () { return '+=' + Math.round(window.innerHeight * 9); },
    pin: true,
    scrub: 0.7,
    animation: tl,
    invalidateOnRefresh: true
  });

  if (document.fonts && document.fonts.ready) document.fonts.ready.then(function () { ST.refresh(); });
})();
