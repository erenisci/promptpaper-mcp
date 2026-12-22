// Wallpaper cards shared by the home page and the gallery: a silent clip that plays
// only while on screen, the title, what moves, and where the picture came from.
(function () {
  'use strict';
  var reduced = window.matchMedia('(prefers-reduced-motion: reduce)').matches;
  var watcher = 'IntersectionObserver' in window && !reduced ? new IntersectionObserver(function (entries) {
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

  // it: an entry of window.GALLERY. opts.onOpen(it) is called when the clip is clicked;
  // opts.inRepo leaves out the repository note where every card is an example.
  function card(it, opts) {
    opts = opts || {};
    var li = el('li', it.pixel ? 'pixel' : '');
    li.dataset.tags = it.tags.join('|');
    li.dataset.drawn = it.drawn ? '1' : '';
    var v = document.createElement('video');
    v.muted = true; v.loop = true; v.playsInline = true; v.preload = 'none';
    v.poster = it.poster; v.src = it.video;
    v.setAttribute('aria-label', it.title + ', clip');
    if (opts.onOpen) v.addEventListener('click', function () { opts.onOpen(it); });
    var h = el(opts.heading || 'h3');
    if (it.example) {
      var a = el('a', '', it.title);
      a.href = it.example;
      h.appendChild(a);
    } else {
      h.textContent = it.title;
    }
    var p = el('p', 'desc', it.description);
    var meta = el('p', 'meta');
    if (it.drawn) meta.appendChild(el('span', 'drawn', 'Drawn from scratch by Claude'));
    meta.append((it.drawn ? '. ' : '') + it.tags.join(', ') + (it.example && !opts.inRepo ? '. In the repository as an example' : ''));
    li.append(v, h, p, meta);
    if (!it.drawn) {
      var cr = el('p', 'credit', it.credit.text);
      if (it.credit.url) {
        cr.append(', ');
        var s = el('a', '', it.credit.site || 'Source');
        s.href = it.credit.url;
        cr.appendChild(s);
      }
      li.appendChild(cr);
    }
    if (watcher) watcher.observe(v);
    return li;
  }

  window.Clips = { card: card, reduced: reduced };
})();
