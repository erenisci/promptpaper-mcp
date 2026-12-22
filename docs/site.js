// Promptpaper site: hero switcher, before/after slider, gallery.
(function () {
  'use strict';
  var byId = {};
  (window.EXAMPLES || []).forEach(function (e) { byId[e.id] = e; });
  var reduced = window.matchMedia('(prefers-reduced-motion: reduce)').matches;
  var PIXEL = { 'pixel-castle': true };

  // "Alone, by Romain Guy (2014), CC0, ..." -> "Photo by Romain Guy";
  // "Albert Bierstadt, Among the Sierra Nevada, California, 1868. ..." -> "After Albert Bierstadt, 1868"
  function shortCredit(e) {
    if (!e.credit || /^Original/.test(e.credit)) return 'Original, made for Promptpaper';
    var by = e.credit.match(/, by ([^,(]+)/);
    if (by) return 'Photo by ' + by[1].trim();
    var artist = e.credit.split(',')[0];
    var year = (e.credit.match(/\b1[0-9]{3}(-[0-9]{2,4})?\b/) || [''])[0];
    return 'After ' + artist + (year ? ', ' + year : '');
  }
  function setVideo(v, id) {
    v.poster = 'media/' + id + '-after.jpg';
    v.src = 'media/' + id + '.mp4';
    v.classList.toggle('pixel', !!PIXEL[id]);
    if (reduced) v.pause(); else v.play().catch(function () {});
  }

  // ---- hero ----
  var hero = document.getElementById('hero-video');
  if (reduced) { hero.removeAttribute('autoplay'); hero.pause(); }
  document.querySelectorAll('[data-hero]').forEach(function (b) {
    b.addEventListener('click', function () {
      var id = b.dataset.hero, e = byId[id];
      document.querySelectorAll('[data-hero]').forEach(function (o) { o.setAttribute('aria-pressed', String(o === b)); });
      setVideo(hero, id);
      document.getElementById('hero-title').textContent = e.title;
      document.getElementById('hero-credit').textContent = shortCredit(e);
    });
  });

  // ---- before / after ----
  var slider = document.getElementById('slider');
  var cut = document.getElementById('cut');
  cut.addEventListener('input', function () { slider.style.setProperty('--cut', cut.value + '%'); });
  // The call as a user would write it: one line per effect and layer, the
  // important keys first (the generated data has its keys sorted).
  var FIRST = ['title', 'image', 'crop', 'focus', 'pixelated', 'background', 'seed', 'effects', 'layers', 'type'];
  function ordered(o) {
    return Object.keys(o).sort(function (a, b) {
      var i = FIRST.indexOf(a), j = FIRST.indexOf(b);
      return (i < 0 ? 99 : i) - (j < 0 ? 99 : j) || (a < b ? -1 : 1);
    });
  }
  function inline(o) {
    return '{' + ordered(o).map(function (k) { return JSON.stringify(k) + ': ' + JSON.stringify(o[k]).replace(/,/g, ', '); }).join(', ') + '}';
  }
  function compact(call) {
    var keys = ordered(call);
    var lines = ['{'];
    keys.forEach(function (k, i) {
      var end = i < keys.length - 1 ? ',' : '', v = call[k];
      if (Array.isArray(v) && v.length && typeof v[0] === 'object') {
        lines.push('  "' + k + '": [');
        v.forEach(function (o, j) { lines.push('    ' + inline(o) + (j < v.length - 1 ? ',' : '')); });
        lines.push('  ]' + end);
      } else {
        lines.push('  "' + k + '": ' + JSON.stringify(v).replace(/,/g, ', ') + end);
      }
    });
    lines.push('}');
    return lines.join('\n');
  }
  function pick(id) {
    var e = byId[id];
    document.querySelectorAll('[data-pick]').forEach(function (o) { o.setAttribute('aria-selected', String(o.dataset.pick === id)); });
    document.getElementById('before').src = 'media/' + id + '-before.jpg';
    setVideo(document.getElementById('after'), id);
    slider.classList.toggle('pixel', !!PIXEL[id]);
    document.getElementById('pick-desc').textContent = e.description;
    var credit = document.getElementById('pick-credit');
    credit.textContent = '';
    var parts = (e.credit || '').split(/\s(https:\/\/\S+)$/);
    credit.append(parts[0] + ' ');
    if (parts[1]) {
      var a = document.createElement('a');
      a.href = parts[1];
      a.textContent = /wikimedia/.test(parts[1]) ? 'Wikimedia Commons' : 'Source';
      credit.append(a);
    }
    document.getElementById('pick-call').textContent = 'animate_image ' + compact(e.call);
  }
  document.querySelectorAll('[data-pick]').forEach(function (b) {
    b.addEventListener('click', function () { pick(b.dataset.pick); });
  });
  pick('rainy-night');

  // ---- gallery: videos play only while on screen ----
  var list = document.getElementById('gallery-list');
  var watch = 'IntersectionObserver' in window && !reduced ? new IntersectionObserver(function (entries) {
    entries.forEach(function (en) {
      if (en.isIntersecting) en.target.play().catch(function () {}); else en.target.pause();
    });
  }, { threshold: 0.3 }) : null;
  (window.EXAMPLES || []).forEach(function (e) {
    var li = document.createElement('li');
    if (PIXEL[e.id]) li.className = 'pixel';
    var v = document.createElement('video');
    v.muted = true; v.loop = true; v.playsInline = true; v.preload = 'none';
    v.poster = 'media/' + e.id + '-after.jpg';
    v.src = 'media/' + e.id + '.mp4';
    v.setAttribute('aria-label', e.title);
    var h = document.createElement('h3');
    var a = document.createElement('a');
    a.href = 'https://github.com/erenisci/promptpaper-mcp/tree/main/examples/' + e.id;
    a.textContent = e.title;
    h.appendChild(a);
    var p = document.createElement('p');
    p.textContent = e.description;
    li.append(v, h, p);
    list.appendChild(li);
    if (watch) watch.observe(v);
  });
})();
