// Wallpaper walls shared by the home page and the gallery: tiles of silent clips laid out
// as a bento grid that always fills its rows, and a larger view with the details.
(function () {
  'use strict';
  var reduced = window.matchMedia('(prefers-reduced-motion: reduce)').matches;
  var watcher = 'IntersectionObserver' in window && !reduced ? new IntersectionObserver(function (entries) {
    entries.forEach(function (en) {
      if (en.isIntersecting) en.target.play().catch(function () {}); else en.target.pause();
    });
  }, { threshold: 0.35 }) : null;

  function el(tag, cls, txt) {
    var e = document.createElement(tag);
    if (cls) e.className = cls;
    if (txt) e.textContent = txt;
    return e;
  }

  // ---- layout ----
  // Blocks of [column, row, width, height] cells that fill whole rows of a four-column grid.
  var BLOCKS4 = {
    bigLeft: [[1, 1, 2, 2], [3, 1, 1, 2], [4, 1, 1, 1], [4, 2, 1, 1]],
    mixed: [[1, 1, 2, 1], [3, 1, 1, 1], [4, 1, 1, 1], [1, 2, 1, 1], [2, 2, 1, 1], [3, 2, 2, 1]],
    bigRight: [[3, 1, 2, 2], [2, 1, 1, 2], [1, 1, 1, 1], [1, 2, 1, 1]],
    mixedRight: [[1, 1, 1, 1], [2, 1, 1, 1], [3, 1, 2, 1], [1, 2, 2, 1], [3, 2, 1, 1], [4, 2, 1, 1]],
    row1: [[1, 1, 4, 2]],
    row2: [[1, 1, 2, 1], [3, 1, 2, 1]],
    row3: [[1, 1, 2, 1], [3, 1, 1, 1], [4, 1, 1, 1]]
  };
  var CYCLE4 = ['bigLeft', 'mixed', 'bigRight', 'mixedRight'];
  // How a short tail is split so the last rows are full too.
  var TAIL4 = { 1: ['row1'], 2: ['row2'], 3: ['row3'], 4: ['bigLeft'], 5: ['row3', 'row2'], 6: ['mixed'],
    7: ['bigLeft', 'row3'], 8: ['bigLeft', 'bigRight'], 9: ['mixed', 'row3'] };

  function plan4(n) {
    var names = [], left = n, i = 0;
    while (left >= 10) { var b = CYCLE4[i++ % 4]; names.push(b); left -= BLOCKS4[b].length; }
    if (left) names = names.concat(TAIL4[left]);
    var cells = [], top = 1;
    names.forEach(function (name) {
      var h = 1;
      BLOCKS4[name].forEach(function (c) {
        cells.push([c[0], top + c[1] - 1, c[2], c[3]]);
        h = Math.max(h, c[1] + c[3] - 1);
      });
      top += h;
    });
    return cells;
  }
  // Two columns: a big tile, then pairs, now and then a wide one; a lone last tile goes wide.
  function plan2(n) {
    var cells = [], row = 1, i = 0, k = 0;
    while (i < n) {
      var step = k++ % 4, left = n - i;
      if (step === 0 && left !== 2) { cells.push([1, row, 2, 2]); row += 2; i++; }
      else if (step === 2 || left === 1) { cells.push([1, row, 2, 1]); row++; i++; }
      else { cells.push([1, row, 1, 1], [2, row, 1, 1]); row++; i += 2; }
    }
    return cells;
  }

  // Lays the tiles of a wall out for its current column count, and again when that changes.
  function layout(wall) {
    var cols = parseInt(getComputedStyle(wall).getPropertyValue('--cols'), 10) || 1;
    var tiles = Array.prototype.filter.call(wall.children, function (li) { return !li.hidden; });
    var cells = cols >= 4 ? plan4(tiles.length) : cols === 2 ? plan2(tiles.length) : null;
    tiles.forEach(function (li, i) {
      var c = cells && cells[i];
      li.style.gridColumn = c ? c[0] + ' / span ' + c[2] : '';
      li.style.gridRow = c ? c[1] + ' / span ' + c[3] : '';
      li.classList.toggle('big', !!c && c[2] > 1 && c[3] > 1);
    });
  }
  var walls = [];
  var mqs = [window.matchMedia('(min-width: 1000px)'), window.matchMedia('(min-width: 560px)')];
  mqs.forEach(function (mq) {
    var again = function () { walls.forEach(layout); };
    if (mq.addEventListener) mq.addEventListener('change', again); else mq.addListener(again);
  });

  // ---- the larger view ----
  var view = null;
  function open(it) {
    if (!view) {
      view = el('dialog', 'view');
      view.setAttribute('aria-label', 'Wallpaper');
      view.innerHTML = '<video muted loop playsinline></video><div class="view-text"><h2></h2><p class="desc"></p><p class="meta"></p><p class="credit"></p></div><button type="button" class="close">Close</button>';
      document.body.appendChild(view);
      view.querySelector('.close').addEventListener('click', function () { view.close(); });
      view.addEventListener('click', function (e) { if (e.target === view) view.close(); });
      view.addEventListener('close', function () { view.querySelector('video').pause(); });
    }
    var v = view.querySelector('video');
    v.poster = it.poster; v.src = it.video;
    v.classList.toggle('pixel', !!it.pixel);
    var h = view.querySelector('h2');
    h.textContent = '';
    if (it.example) {
      var a = el('a', '', it.title);
      a.href = it.example;
      h.appendChild(a);
    } else {
      h.textContent = it.title;
    }
    view.querySelector('.desc').textContent = it.description;
    view.querySelector('.meta').textContent = it.tags.join(', ') + (it.example ? '. In the repository as an example, with its picture and settings.' : '');
    var cr = view.querySelector('.credit');
    cr.textContent = it.drawn ? 'Drawn from scratch by Claude, in code.' : it.credit.text;
    if (!it.drawn && it.credit.url) {
      cr.append(', ');
      var s = el('a', '', it.credit.site || 'Source');
      s.href = it.credit.url;
      cr.appendChild(s);
    }
    view.showModal();
    if (!reduced) v.play().catch(function () {});
  }

  // ---- tiles ----
  function tile(it) {
    var li = el('li', it.pixel ? 'pixel' : '');
    li.dataset.tags = it.tags.join('|');
    li.dataset.drawn = it.drawn ? '1' : '';
    li.dataset.living = it.living ? '1' : '';
    var v = document.createElement('video');
    v.muted = true; v.loop = true; v.playsInline = true; v.preload = 'none';
    v.poster = it.poster; v.src = it.video;
    v.setAttribute('aria-hidden', 'true');
    var b = el('button', 'tile');
    b.type = 'button';
    b.setAttribute('aria-label', it.title + ': open');
    b.addEventListener('click', function () { open(it.full || it); });
    var cap = el('span', 'cap');
    cap.append(el('span', 'name', it.title), el('span', 'by', it.by));
    b.appendChild(cap);
    li.append(v, b);
    if (watcher) watcher.observe(v);
    return li;
  }

  // Fills a <ul class="bento"> with tiles for the given entries of window.GALLERY.
  function wall(ul, items) {
    items.forEach(function (it) { ul.appendChild(tile(it)); });
    walls.push(ul);
    layout(ul);
  }

  window.Clips = { wall: wall, layout: layout, open: open, reduced: reduced };
})();
