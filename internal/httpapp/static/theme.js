(function () {
  "use strict";

  var storageKey = "northstar-theme";
  var root = document.documentElement;
  var systemPreference = window.matchMedia("(prefers-color-scheme: dark)");

  function savedTheme() {
    try {
      var value = localStorage.getItem(storageKey);
      return value === "light" || value === "dark" ? value : "";
    } catch (_) {
      return "";
    }
  }

  function applyTheme(theme) {
    root.dataset.theme = theme;
    root.style.colorScheme = theme;

    var meta = document.querySelector('meta[name="theme-color"]');
    if (meta) {
      meta.content = theme === "dark" ? "#101713" : "#f3f5f2";
    }

    document.querySelectorAll("[data-theme-toggle]").forEach(function (button) {
      var dark = theme === "dark";
      button.setAttribute("aria-pressed", String(dark));
      button.setAttribute("aria-label", "Switch to " + (dark ? "light" : "dark") + " theme");
      var label = button.querySelector(".theme-toggle-label");
      if (label) label.textContent = dark ? "Light" : "Dark";
    });
  }

  // Resolve the theme before CSS and body content render to prevent a flash.
  applyTheme(savedTheme() || (systemPreference.matches ? "dark" : "light"));

  document.addEventListener("DOMContentLoaded", function () {
    applyTheme(root.dataset.theme);
    document.addEventListener("click", function (event) {
      var button = event.target.closest("[data-theme-toggle]");
      if (!button) return;

      var next = root.dataset.theme === "dark" ? "light" : "dark";
      try {
        localStorage.setItem(storageKey, next);
      } catch (_) {
        // The selected theme still applies for this page when storage is blocked.
      }
      applyTheme(next);
    });
  });

  systemPreference.addEventListener("change", function (event) {
    if (!savedTheme()) applyTheme(event.matches ? "dark" : "light");
  });
})();
