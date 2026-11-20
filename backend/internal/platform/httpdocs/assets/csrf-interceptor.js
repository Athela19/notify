(function () {
  'use strict';

  function readCookie(name) {
    var prefix = name + '=';
    var parts = document.cookie ? document.cookie.split(';') : [];
    for (var i = 0; i < parts.length; i++) {
      var part = parts[i].trim();
      if (part.indexOf(prefix) === 0) {
        return decodeURIComponent(part.slice(prefix.length));
      }
    }
    return '';
  }

  var MUTATING = ['POST', 'PUT', 'PATCH', 'DELETE'];

  window.notifyCsrfInterceptor = function (request) {
    var method = (request.method || 'GET').toUpperCase();
    if (MUTATING.indexOf(method) !== -1) {
      var token = readCookie('notify_csrf');
      if (token) {
        request.headers = request.headers || {};
        request.headers['X-CSRF-Token'] = token;
      }
    }
    // Cookie sesi same-origin ikut terkirim pada request Try It Out.
    request.credentials = 'same-origin';
    return request;
  };
})();
