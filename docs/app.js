(function () {
  var root = document.documentElement;
  var button = document.querySelector("[data-theme-toggle]");
  if (!button) return;

  var meta = document.querySelector('meta[name="theme-color"]');
  var lightLabel = button.getAttribute("data-label-light") || "Switch to light theme";
  var darkLabel = button.getAttribute("data-label-dark") || "Switch to dark theme";

  function sync() {
    var dark = root.dataset.theme === "dark";
    button.setAttribute("aria-label", dark ? lightLabel : darkLabel);
    button.setAttribute("aria-pressed", dark ? "true" : "false");
    if (meta) meta.setAttribute("content", dark ? "#0d1215" : "#f4f7f9");
  }

  button.addEventListener("click", function () {
    var next = root.dataset.theme === "dark" ? "light" : "dark";
    root.dataset.theme = next;
    try {
      localStorage.setItem("iecscope-theme", next);
    } catch (err) {
      /* storage is a preference, not a requirement */
    }
    sync();
  });

  sync();
})();
