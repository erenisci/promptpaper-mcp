// Promptpaper gallery page: every wallpaper best first, filtered by Workshop category; the first one shown is large.
(function () {
  'use strict';
  var TAGS = ['Abstract', 'Animal', 'Anime', 'Cartoon', 'CGI', 'Cyberpunk', 'Fantasy', 'Game', 'Girls', 'Guys',
    'Landscape', 'Medieval', 'Memes', 'MMD', 'Music', 'Nature', 'Pixel art', 'Relaxing', 'Retro',
    'Sci-Fi', 'Sports', 'Technology', 'Television', 'Vehicle'];
  var DRAWN = 'Drawn by Claude';
  var items = window.GALLERY || [];
  var wall = document.getElementById('wall');
  var cats = document.getElementById('cats');
  var count = document.getElementById('count');
  var big = document.getElementById('big');
  var bigVideo = big.querySelector('video');

  function open(it) {
    bigVideo.poster = it.poster; bigVideo.src = it.video;
    bigVideo.classList.toggle('pixel', !!it.pixel);
    big.querySelector('p').textContent = it.title;
    big.showModal();
    if (!window.Clips.reduced) bigVideo.play().catch(function () {});
  }
  big.querySelector('.close').addEventListener('click', function () { big.close(); });
  big.addEventListener('click', function (e) { if (e.target === big) big.close(); });
  big.addEventListener('close', function () { bigVideo.pause(); });

  items.forEach(function (it) { wall.appendChild(window.Clips.card(it, { heading: 'h2', onOpen: open })); });

  function matches(li, tag) {
    if (!tag) return true;
    if (tag === DRAWN) return li.dataset.drawn === '1';
    return li.dataset.tags.split('|').indexOf(tag) >= 0;
  }
  function chip(tag, label, n) {
    var b = document.createElement('button');
    b.type = 'button';
    b.dataset.tag = tag;
    var span = document.createElement('span');
    span.textContent = String(n);
    b.append(label, ' ', span);
    b.addEventListener('click', function () { show(tag, true); });
    cats.appendChild(b);
  }
  chip('', 'All', items.length);
  chip(DRAWN, DRAWN, items.filter(function (it) { return it.drawn; }).length);
  TAGS.forEach(function (t) {
    var n = items.filter(function (it) { return it.tags.indexOf(t) >= 0; }).length;
    if (n) chip(t, t, n);
  });

  function show(tag, remember) {
    var n = 0;
    wall.querySelectorAll('li').forEach(function (li) {
      var on = matches(li, tag);
      li.hidden = !on;
      li.classList.toggle('lead', on && n === 0);
      if (on) n++;
    });
    cats.querySelectorAll('button').forEach(function (b) { b.setAttribute('aria-pressed', String(b.dataset.tag === tag)); });
    count.textContent = (tag ? n + ' in ' + tag : n + ' wallpapers') + ', best first';
    if (remember) history.replaceState(null, '', tag ? '#' + encodeURIComponent(tag) : location.pathname);
  }
  var start = decodeURIComponent(location.hash.slice(1));
  show(start === DRAWN || TAGS.indexOf(start) >= 0 ? start : '', false);
})();
