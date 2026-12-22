// Promptpaper gallery page: category filter, clips that play only while on screen, a larger view.
(function () {
  'use strict';
  var TAGS = ['Abstract', 'Animal', 'Anime', 'Cartoon', 'CGI', 'Cyberpunk', 'Fantasy', 'Game', 'Girls', 'Guys',
    'Landscape', 'Medieval', 'Memes', 'MMD', 'Music', 'Nature', 'Pixel art', 'Relaxing', 'Retro',
    'Sci-Fi', 'Sports', 'Technology', 'Television', 'Vehicle'];
  var items = window.GALLERY || [];
  var reduced = window.matchMedia('(prefers-reduced-motion: reduce)').matches;
  var wall = document.getElementById('wall');
  var cats = document.getElementById('cats');
  var count = document.getElementById('count');

  var watch = 'IntersectionObserver' in window && !reduced ? new IntersectionObserver(function (entries) {
    entries.forEach(function (en) {
      if (en.isIntersecting) en.target.play().catch(function () {}); else en.target.pause();
    });
  }, { threshold: 0.4 }) : null;

  function el(tag, cls, txt) {
    var e = document.createElement(tag);
    if (cls) e.className = cls;
    if (txt) e.textContent = txt;
    return e;
  }

  items.forEach(function (it) {
    var li = el('li', it.pixel ? 'pixel' : '');
    li.dataset.tags = it.tags.join('|');
    var v = document.createElement('video');
    v.muted = true; v.loop = true; v.playsInline = true; v.preload = 'none';
    v.poster = it.poster; v.src = it.video;
    v.setAttribute('aria-label', it.title + ', clip');
    v.addEventListener('click', function () { open(it); });
    var h = el('h2');
    if (it.example) {
      var a = el('a', '', it.title);
      a.href = it.example;
      h.appendChild(a);
    } else {
      h.textContent = it.title;
    }
    var p = el('p', 'desc', it.description);
    var meta = el('p', 'meta', it.tags.join(', ') + (it.scene ? '. Also builds as a scene' : '') + (it.example ? '. In the repository as an example' : ''));
    var cr = el('p', 'credit', it.credit.text);
    if (it.credit.url) {
      cr.append(', ');
      var s = el('a', '', it.credit.site || 'Source');
      s.href = it.credit.url;
      cr.appendChild(s);
    }
    li.append(v, h, p, meta, cr);
    wall.appendChild(li);
    if (watch) watch.observe(v);
  });

  function chip(tag, n) {
    var b = el('button');
    b.type = 'button';
    b.dataset.tag = tag;
    b.append(tag || 'All', ' ', el('span', '', String(n)));
    b.addEventListener('click', function () { show(tag, true); });
    cats.appendChild(b);
  }
  chip('', items.length);
  TAGS.forEach(function (t) {
    var n = items.filter(function (it) { return it.tags.indexOf(t) >= 0; }).length;
    if (n) chip(t, n);
  });

  function show(tag, push) {
    var n = 0;
    wall.querySelectorAll('li').forEach(function (li) {
      var on = !tag || li.dataset.tags.split('|').indexOf(tag) >= 0;
      li.hidden = !on;
      if (on) n++;
    });
    cats.querySelectorAll('button').forEach(function (b) { b.setAttribute('aria-pressed', String(b.dataset.tag === tag)); });
    count.textContent = tag ? n + ' in ' + tag : n + ' wallpapers';
    if (push) history.replaceState(null, '', tag ? '#' + encodeURIComponent(tag) : location.pathname);
  }
  var start = decodeURIComponent(location.hash.slice(1));
  show(TAGS.indexOf(start) >= 0 ? start : '', false);

  var big = document.getElementById('big');
  var bigVideo = big.querySelector('video');
  function open(it) {
    bigVideo.poster = it.poster; bigVideo.src = it.video;
    bigVideo.classList.toggle('pixel', !!it.pixel);
    big.querySelector('p').textContent = it.title;
    big.showModal();
    if (!reduced) bigVideo.play().catch(function () {});
  }
  big.querySelector('.close').addEventListener('click', function () { big.close(); });
  big.addEventListener('click', function (e) { if (e.target === big) big.close(); });
  big.addEventListener('close', function () { bigVideo.pause(); });
})();
