/* Бухгалтерия: кешируется только оболочка; список АВР всегда свежий. */
var CACHE = 'avr-buh-v2', SHELL = ['./', './index.html', './manifest.webmanifest', './buh-192.png', './buh-512.png'];
self.addEventListener('install', function (e) { e.waitUntil(caches.open(CACHE).then(function (c) { return Promise.all(SHELL.map(function (u) { return c.add(u).catch(function () {}); })); }).then(function () { return self.skipWaiting(); })); });
self.addEventListener('activate', function (e) { e.waitUntil(caches.keys().then(function (ks) { return Promise.all(ks.filter(function (k) { return k !== CACHE; }).map(function (k) { return caches.delete(k); })); }).then(function () { return self.clients.claim(); })); });
self.addEventListener('fetch', function (e) {
  var u = e.request.url; if (e.request.method !== 'GET' || /script\.google|googleusercontent|google\.com/.test(u)) return;
  if (e.request.mode === 'navigate') { e.respondWith(fetch(e.request, { cache: 'no-store' }).then(function (r) { var c = r.clone(); caches.open(CACHE).then(function (x) { x.put('./index.html', c); }); return r; }).catch(function () { return caches.match('./index.html'); })); return; }
  e.respondWith(caches.match(e.request).then(function (m) { return m || fetch(e.request); }));
});
