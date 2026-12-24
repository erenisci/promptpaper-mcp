// Promptpaper site: hero switcher, before/after slider, the best wallpapers and the examples.
(function () {
  'use strict';
  var byId = {};
  (window.EXAMPLES || []).forEach(function (e) { byId[e.id] = e; });
  var reduced = window.Clips.reduced;
  var PIXEL = { 'pixel-castle': true };
  var all = window.GALLERY || [];
  var entry = {};
  all.forEach(function (it) { entry[it.id] = it; });

  // "Alone, by Romain Guy (2014), CC0, ..." -> "Photo by Romain Guy";
  // "Albert Bierstadt, Among the Sierra Nevada, California, 1868. ..." -> "After Albert Bierstadt, 1868"
  function shortCredit(e) {
    if (!e.credit || /^Original/.test(e.credit)) return 'Drawn from scratch by Claude';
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
      var id = b.dataset.hero, e = byId[id] || {};
      document.querySelectorAll('[data-hero]').forEach(function (o) { o.setAttribute('aria-pressed', String(o === b)); });
      var it = entry[id];
      setVideo(hero, id);
      document.getElementById('hero-title').textContent = it.title;
      document.getElementById('hero-credit').textContent = shortCredit(e);
    });
  });

  // ---- before / after ----
  var slider = document.getElementById('slider');
  var cut = document.getElementById('cut');
  cut.addEventListener('input', function () { slider.style.setProperty('--cut', cut.value + '%'); });
  // The call as a user would write it: one line per effect and layer, the
  // important keys first (the generated data has its keys sorted).
  var FIRST = ['title', 'image', 'crop', 'focus', 'pixelated', 'background', 'seed', 'analysis', 'parts', 'effects', 'layers', 'kind', 'type'];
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
    credit.append(parts[1] ? parts[0].replace(/,? via Wikimedia Commons\.?$/, '').replace(/\.$/, '') + ', ' : parts[0]);
    if (parts[1]) {
      var a = document.createElement('a');
      a.href = parts[1];
      a.textContent = /wikimedia/.test(parts[1]) ? 'Wikimedia Commons' : 'Source';
      credit.append(a);
    }
    document.getElementById('pick-call').textContent = (e.analyze ? 'analyze_picture ' + compact(e.analyze) + '\n\n' : '') + 'animate_image ' + compact(e.call);
  }
  document.querySelectorAll('[data-pick]').forEach(function (b) {
    b.addEventListener('click', function () { pick(b.dataset.pick); });
  });
  pick('northern-lights');

  // ---- living things: close-ups; opening one shows the whole wallpaper ----
  var LIVING = [
    ['neon-rain', 'Blinks slowly while the rain falls'],
    ['tiger-at-dusk', 'Breathes, turns its ears, slowly closes its eyes'],
    ['headphones', 'Blinks and nods to the music'],
    ['crimson-moon-blade', 'Blinks, her hair and the flames move'],
    ['maple-blade', 'Blinks, her hair lifts in the wind'],
    ['elk-in-the-first-snow', 'Breath steams in the cold']
  ].filter(function (l) { return entry[l[0]]; });
  window.Clips.wall(document.getElementById('living-list'), LIVING.map(function (l) {
    var it = entry[l[0]];
    return { title: it.title, by: l[1], tags: it.tags, video: 'media/living/' + l[0] + '.mp4', poster: 'media/living/' + l[0] + '.jpg', full: it };
  }));

  // ---- made by Claude: the best ten not already shown above or among the examples ----
  var inHero = {};
  LIVING.forEach(function (l) { inHero[l[0]] = true; });
  document.querySelectorAll('[data-hero]').forEach(function (b) { inHero[b.dataset.hero] = true; });
  window.Clips.wall(document.getElementById('made-list'), all.filter(function (it) { return !it.example && !inHero[it.id]; }).slice(0, 10));
  window.Clips.wall(document.getElementById('gallery-list'), all.filter(function (it) { return it.example; }));
})();
