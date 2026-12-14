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

  function $(sel, root) { return (root || story).querySelector(sel); }
  function $$(sel, root) { return Array.prototype.slice.call((root || story).querySelectorAll(sel)); }

  /* --- Start: leise hereinkommen --- */
  gsap.from('.hero > *', { y: 22, opacity: 0, duration: 1, ease: 'power3.out', stagger: 0.08 });
  $$('.intro p, .promise h2 span, .three > div, .who-list > li, .setup-grid > *, .final > *', document).forEach(function (el) {
    gsap.from(el, { y: 28, opacity: 0, duration: 0.9, ease: 'power3.out',
      scrollTrigger: { trigger: el, start: 'top 88%', once: true } });
  });

  /* --- Bühne --- */
  story.classList.add('live');
  var chapters = $$('.chapters li');
  var bars = $$('.progress b');
  var wiz = $('.wiz');
  var cursor = $('.cursor');
  var ring = document.createElement('i');
  ring.className = 'ring';
  var cursorWrap = document.createElement('div');
  cursorWrap.className = 'cursor-wrap';
  cursorWrap.style.cssText = 'position:absolute;left:0;top:0;pointer-events:none;z-index:3';
  cursor.parentNode.insertBefore(cursorWrap, cursor);
  cursorWrap.appendChild(cursor);
  cursorWrap.appendChild(ring);
  cursor.style.position = 'static';
  cursor.style.opacity = '1';
  ring.style.cssText = 'position:absolute;left:-8px;top:-8px;width:20px;height:20px;border-radius:50%;border:2px solid currentColor;opacity:0';
  cursorWrap.style.color = getComputedStyle(document.documentElement).getPropertyValue('--ink');

  var items = $$('.chat-body .item');
  var item = function (cls) { return $('.chat-body .' + cls); };
  var scr = function (n) { return $('.scr.s' + n); };
  var track = $('.track');
  var rng = $('.rng');
  var out = $('.rng output');
  var qn = $('.qn');
  var qpos = $('.qpos');
  var barFill = $('.wiz-bar i');

  // Position eines Elements (oder Punkts auf der Spur) im Formular; über
  // offsetLeft/Top, damit laufende Verschiebungen nicht mitzählen
  function offs(el) {
    var x = 0, y = 0;
    while (el && el !== wiz) { x += el.offsetLeft; y += el.offsetTop; el = el.offsetParent; }
    return { x: x, y: y };
  }
  function at(el, fx, fy) {
    var o = offs(el);
    return { x: o.x + el.offsetWidth * (fx == null ? 0.5 : fx), y: o.y + el.offsetHeight * (fy == null ? 0.5 : fy) };
  }
  function onTrack(pct) {
    var o = offs(track);
    return { x: o.x + track.offsetWidth * pct, y: o.y };
  }

  // Ausgangszustand
  gsap.set(items, { height: 0, opacity: 0 });
  gsap.set($$('.scr'), { autoAlpha: 0 });
  gsap.set(scr(1), { autoAlpha: 1 });
  gsap.set(cursorWrap, { x: function () { return wiz.clientWidth - 40; }, y: function () { return wiz.clientHeight + 30; }, autoAlpha: 0 });
  var range = { a: 0, b: 100 };
  function drawRange() {
    rng.style.setProperty('--a', range.a + '%');
    rng.style.setProperty('--b', range.b + '%');
    out.textContent = Math.round(range.a * 3 / 10) * 10 + '–' + Math.round(range.b * 3 / 10) * 10 + ' €';
  }
  drawRange();

  var tl = gsap.timeline({ defaults: { ease: 'power2.out', duration: 0.6 } });
  var marks = []; // Zustände, die an einem Zeitpunkt umschalten (auch rückwärts)
  function mark(t, el, cls) { marks.push({ t: t, el: el, cls: cls }); }

  function show(cls, at, dur) {
    var el = item(cls);
    tl.fromTo(el, { height: 0, opacity: 0 }, { height: function () { return el.firstElementChild.offsetHeight; }, opacity: 1, duration: dur || 0.7 }, at);
  }
  function chapter(i, t) {
    if (i > 0) {
      tl.to(chapters[i - 1], { autoAlpha: 0, y: -18, duration: 0.4, ease: 'power2.in' }, t);
      tl.fromTo(chapters[i], { autoAlpha: 0, y: 18 }, { autoAlpha: 1, y: 0, duration: 0.5 }, t + 0.35);
    }
  }
  function click(t) {
    tl.fromTo(ring, { scale: 0.3, opacity: 0.9 }, { scale: 1.7, opacity: 0, duration: 0.45, ease: 'power1.out' }, t);
    tl.to(cursor, { scale: 0.82, duration: 0.12, yoyo: true, repeat: 1, ease: 'power1.inOut' }, t);
  }
  function moveTo(fn, t, dur) {
    tl.to(cursorWrap, { x: function () { return fn().x; }, y: function () { return fn().y; }, duration: dur || 0.8, ease: 'power2.inOut' }, t);
  }
  function swap(from, to, t) {
    tl.to(scr(from), { autoAlpha: 0, x: -24, duration: 0.4, ease: 'power2.in' }, t);
    tl.fromTo(scr(to), { autoAlpha: 0, x: 24 }, { autoAlpha: 1, x: 0, duration: 0.5 }, t + 0.3);
  }
  gsap.set(chapters.slice(1), { autoAlpha: 0 });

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
  // 4 · Direkt im Chat
  chapter(3, 8.2);
  show('i-wiz', 8.5, 1);
  // 5 · Klicken statt tippen
  chapter(4, 10.2);
  tl.to(cursorWrap, { autoAlpha: 1, duration: 0.3 }, 10.4);
  var o1 = $('.opts .o1'), next = $('.wiz-foot .next'), no = $('.yn .n');
  moveTo(function () { return at(o1, 0.3, 0.55); }, 10.5);
  click(11.3); mark(11.4, o1, 'on');
  moveTo(function () { return at(next, 0.5, 0.6); }, 11.7, 0.6);
  click(12.3);
  swap(1, 2, 12.45); tl.to(barFill, { width: '66.6%', duration: 0.4 }, 12.5);
  moveTo(function () { return onTrack(0); }, 12.9, 0.6);
  tl.to(range, { a: 13.333, duration: 0.8, ease: 'power1.inOut', onUpdate: drawRange }, 13.6);
  moveTo(function () { return onTrack(0.13333); }, 13.6, 0.8);
  moveTo(function () { return onTrack(1); }, 14.5, 0.6);
  tl.to(range, { b: 43.333, duration: 0.9, ease: 'power1.inOut', onUpdate: drawRange }, 15.2);
  moveTo(function () { return onTrack(0.43333); }, 15.2, 0.9);
  moveTo(function () { return at(next, 0.5, 0.6); }, 16.2, 0.6);
  click(16.8);
  swap(2, 3, 16.95); tl.to(barFill, { width: '100%', duration: 0.4 }, 17);
  moveTo(function () { return at(no, 0.5, 0.55); }, 17.4, 0.6);
  click(18); mark(18.1, no, 'on');
  moveTo(function () { return at(next, 0.5, 0.6); }, 18.3, 0.5);
  click(18.8);
  swap(3, 4, 18.95); mark(19.1, next, 'final');
  click(19.9);
  swap(4, 5, 20.05); mark(20.2, wiz, 'sent');
  tl.to(cursorWrap, { autoAlpha: 0, duration: 0.3 }, 20.3);
  // 6 · Und weiter geht's
  chapter(5, 20.8);
  show('i-ans', 21.1);
  show('i-ai3', 22);
  tl.to({}, { duration: 1.2 }, 22.7); // kurz stehen lassen

  // Fortschritt je Kapitel
  var bounds = [0, 3, 5.2, 8.2, 10.2, 20.8, tl.duration()];
  bars.forEach(function (b, i) {
    tl.fromTo(b, { scaleX: 0 }, { scaleX: 1, ease: 'none', duration: bounds[i + 1] - bounds[i] }, bounds[i]);
  });

  function sync() {
    var t = tl.time();
    marks.forEach(function (m) { m.el.classList.toggle(m.cls, t >= m.t); });
    qn.textContent = t >= 17.2 ? '3' : t >= 12.7 ? '2' : '1';
    qpos.style.visibility = t >= 20.2 ? 'hidden' : '';
  }
  tl.eventCallback('onUpdate', sync);
  sync();

  ST.create({
    trigger: story,
    start: 'top top',
    end: function () { return '+=' + Math.round(window.innerHeight * 7); },
    pin: true,
    scrub: 0.7,
    animation: tl,
    invalidateOnRefresh: true
  });

  if (document.fonts && document.fonts.ready) document.fonts.ready.then(function () { ST.refresh(); });
})();
