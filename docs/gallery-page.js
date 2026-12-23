// Promptpaper gallery page: every wallpaper best first, filtered by Workshop category.
(function () {
  'use strict';
  var TAGS = ['Abstract', 'Animal', 'Anime', 'Cartoon', 'CGI', 'Cyberpunk', 'Fantasy', 'Game', 'Girls', 'Guys',
    'Landscape', 'Medieval', 'Memes', 'MMD', 'Music', 'Nature', 'Pixel art', 'Relaxing', 'Retro',
    'Sci-Fi', 'Sports', 'Technology', 'Television', 'Vehicle'];
  var DRAWN = 'Drawn by Claude', LIVING = 'Comes alive';
  var items = window.GALLERY || [];
  var wall = document.getElementById('wall');
  var cats = document.getElementById('cats');
  var count = document.getElementById('count');

  window.Clips.wall(wall, items);

  function matches(li, tag) {
    if (!tag) return true;
    if (tag === DRAWN) return li.dataset.drawn === '1';
    if (tag === LIVING) return li.dataset.living === '1';
    return li.dataset.tags.split('|').indexOf(tag) >= 0;
  }
  function chip(tag, n) {
    var b = document.createElement('button');
    b.type = 'button';
    b.dataset.tag = tag;
    var span = document.createElement('span');
    span.textContent = String(n);
    b.append(tag || 'All', ' ', span);
    b.addEventListener('click', function () { show(tag, true); });
    cats.appendChild(b);
  }
  chip('', items.length);
  chip(LIVING, items.filter(function (it) { return it.living; }).length);
  chip(DRAWN, items.filter(function (it) { return it.drawn; }).length);
  TAGS.forEach(function (t) {
    var n = items.filter(function (it) { return it.tags.indexOf(t) >= 0; }).length;
    if (n) chip(t, n);
  });

  function show(tag, remember) {
    var n = 0;
    Array.prototype.forEach.call(wall.children, function (li) {
      li.hidden = !matches(li, tag);
      if (!li.hidden) n++;
    });
    window.Clips.layout(wall);
    cats.querySelectorAll('button').forEach(function (b) { b.setAttribute('aria-pressed', String(b.dataset.tag === tag)); });
    count.textContent = (tag === LIVING ? n + ' with someone or something alive in them' : tag === DRAWN ? n + ' drawn by Claude' : tag ? n + ' in ' + tag : n + ' wallpapers') + ', best first. Open one for its story and credits.';
    if (remember) history.replaceState(null, '', tag ? '#' + encodeURIComponent(tag) : location.pathname);
  }
  var start = decodeURIComponent(location.hash.slice(1));
  show(start === DRAWN || start === LIVING || TAGS.indexOf(start) >= 0 ? start : '', false);
})();
