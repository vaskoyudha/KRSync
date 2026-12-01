(function () {
  var path = location.pathname.replace(/\/+$/, "") || "/";
  var links = document.querySelectorAll(".sidebar a[href]");
  var best = null;
  var bestLen = -1;

  links.forEach(function (link) {
    var href = (link.getAttribute("href") || "").replace(/\/+$/, "") || "/";
    if (href === "/") return;
    if ((path === href || path.startsWith(href + "/")) && href.length > bestLen) {
      best = link;
      bestLen = href.length;
    }
  });

  if (best) {
    best.classList.add("is-active");
    best.setAttribute("aria-current", "page");
  }
})();
