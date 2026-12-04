(function () {
  var body = document.body;

  // --- Sidebar aktif sesuai path saat ini ---
  var path = location.pathname.replace(/\/+$/, "") || "/";
  var links = document.querySelectorAll(".side-nav a[href]");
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

  // --- Ciutkan sidebar (desktop) ---
  var toggle = document.querySelector("[data-sidebar-toggle]");

  function setMini(mini) {
    body.classList.toggle("sidebar-mini", mini);
    if (toggle) toggle.setAttribute("aria-expanded", mini ? "false" : "true");
    try {
      localStorage.setItem("krsync-sidebar-mini", mini ? "1" : "0");
    } catch (err) {}
  }

  if (toggle) {
    var stored = null;
    try {
      stored = localStorage.getItem("krsync-sidebar-mini");
    } catch (err) {}
    if (stored === "1" && window.matchMedia("(min-width: 1021px)").matches) {
      setMini(true);
    }
    toggle.addEventListener("click", function () {
      setMini(!body.classList.contains("sidebar-mini"));
    });
  }

  // --- Drawer sidebar (mobile) ---
  var openBtn = document.querySelector("[data-sidebar-open]");

  function setDrawer(open) {
    body.classList.toggle("sidebar-open", open);
    if (openBtn) openBtn.setAttribute("aria-expanded", open ? "true" : "false");
  }

  if (openBtn) {
    openBtn.addEventListener("click", function () {
      setDrawer(true);
    });
  }

  document.querySelectorAll("[data-sidebar-close]").forEach(function (el) {
    el.addEventListener("click", function () {
      setDrawer(false);
    });
  });

  document.addEventListener("keydown", function (event) {
    if (event.key === "Escape" && body.classList.contains("sidebar-open")) {
      setDrawer(false);
    }
  });

  // --- Filter menu sidebar ---
  var search = document.querySelector("[data-nav-search]");
  if (search) {
    search.addEventListener("input", function () {
      var query = search.value.trim().toLowerCase();
      var sections = document.querySelectorAll(".side-nav .nav-section");

      document.querySelectorAll(".side-nav a[href]").forEach(function (link) {
        var match = !query || (link.textContent || "").toLowerCase().indexOf(query) !== -1;
        link.hidden = !match;
      });

      sections.forEach(function (section) {
        var next = section.nextElementSibling;
        var visible = false;
        while (next && !next.classList.contains("nav-section")) {
          if (next.tagName === "A" && !next.hidden) {
            visible = true;
            break;
          }
          next = next.nextElementSibling;
        }
        section.hidden = !visible;
      });
    });

    document.addEventListener("keydown", function (event) {
      var tag = (event.target.tagName || "").toLowerCase();
      if (event.key === "/" && tag !== "input" && tag !== "textarea" && tag !== "select") {
        event.preventDefault();
        search.focus();
      }
    });
  }

  // --- Tutup drawer setelah memilih menu di layar kecil ---
  document.querySelectorAll(".side-nav a[href]").forEach(function (link) {
    link.addEventListener("click", function () {
      if (window.matchMedia("(max-width: 1020px)").matches) setDrawer(false);
    });
  });
})();
