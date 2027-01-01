(function () {
  "use strict";
  var $ = function (id) { return document.getElementById(id); };
  var still = matchMedia("(prefers-reduced-motion: reduce)");

  // ---- theme
  var root = document.documentElement, button = $("theme");
  var light = matchMedia("(prefers-color-scheme: light)");
  function theme() { return root.dataset.theme || (light.matches ? "light" : "dark"); }
  function label() { button.setAttribute("aria-label", "Use the " + (theme() === "light" ? "dark" : "light") + " theme"); }
  button.addEventListener("click", function () {
    root.dataset.theme = theme() === "light" ? "dark" : "light";
    try { localStorage.setItem("theme", root.dataset.theme); } catch (e) {}
    label();
  });
  light.addEventListener("change", label);
  label();

  // ---- copy buttons
  document.querySelectorAll("[data-copy]").forEach(function (b) {
    var timer;
    b.addEventListener("click", function () {
      var text = b.dataset.copy === "code" ? $("code").textContent : b.dataset.copy;
      function say(word) {
        b.textContent = word; $("status").textContent = word;
        clearTimeout(timer);
        timer = setTimeout(function () { b.textContent = "Copy"; $("status").textContent = ""; }, 1800);
      }
      if (!navigator.clipboard) return say("Select it");
      navigator.clipboard.writeText(text).then(function () { say("Copied"); }, function () { say("Select it"); });
    });
  });

  // ---- the demo
  var presets = window.PRESETS, input = $("name"), chips = $("presets"), run = 0;
  var raw = Terminal($("raw"), $("raw-title"), "without termtext");
  var safe = Terminal($("safe"), $("safe-title"), "with termtext");

  function show(r, what) {
    var id = ++run, a = raw.steps(r.raw), b = safe.steps(r.safe), i = 0;
    $("what").textContent = what;
    $("verdict").textContent = r.clean ? "IsClean is true: show the command." : "IsClean is false: show no command.";
    $("verdict").className = r.clean ? "ok" : "no";
    raw.reset(); safe.reset();
    if (still.matches) { a.forEach(raw.step); b.forEach(safe.step); raw.draw(); safe.draw(); return; }
    (function next() {
      if (id !== run) return;
      if (i < a.length) raw.step(a[i]);
      if (i < b.length) safe.step(b[i]);
      var slow = i < a.length && a[i].length > 1;
      i++;
      // What a program prints itself is not the point: go through it at once.
      if (i < r.raw.indexOf("file: ")) return next();
      raw.draw(); safe.draw();
      if (i < Math.max(a.length, b.length)) setTimeout(next, slow ? 420 : 22);
    })();
  }
  function press(n) {
    Array.prototype.forEach.call(chips.children, function (c, k) { c.setAttribute("aria-pressed", String(k === n)); });
  }
  presets.forEach(function (p, n) {
    var c = document.createElement("button");
    c.type = "button"; c.textContent = p.label;
    c.addEventListener("click", function () { typed++; press(n); input.value = p.exact; input.removeAttribute("aria-invalid"); show(p, p.what); });
    chips.appendChild(c);
  });

  // The library itself, as WebAssembly. It is loaded when a visitor goes to the
  // field, so that a reader of the page does not pay for it.
  var library, typed = 0;
  function load() {
    return library || (library = new Promise(function (ok, fail) {
      var s = document.createElement("script");
      s.src = "wasm_exec.js"; s.onload = ok; s.onerror = fail;
      document.head.appendChild(s);
    }).then(function () { return fetch("termtext.wasm"); }).then(function (r) {
      if (!r.ok) throw new Error(r.status);
      return r.arrayBuffer();
    }).then(function (bytes) {
      var go = new Go();
      return WebAssembly.instantiate(bytes, go.importObject).then(function (w) { go.run(w.instance); });
    }).catch(function (e) { library = null; throw e; }));
  }
  input.addEventListener("focus", function () { load().catch(function () {}); });
  input.addEventListener("input", function () {
    var mine = ++typed;
    press(-1);
    if (!window.termtextRun) $("what").textContent = "Loading the library\u2026";
    load().then(function () {
      if (mine !== typed) return;
      var out = window.termtextRun(input.value);
      input.setAttribute("aria-invalid", String(!out));
      if (!out) { $("what").textContent = "This is not a complete Go string yet. Write ESC as \\x1b, and a backslash as \\\\."; return; }
      var was = still; still = { matches: true }; // no replay on each key
      show(out, "Your own name, cleaned by the library in this page.");
      still = was;
    }, function () { if (mine === typed) $("what").textContent = "The library did not load. The examples above still work."; });
  });

  $("demo").hidden = false;
  $("replay").addEventListener("click", function () {
    var n = Array.prototype.findIndex.call(chips.children, function (c) { return c.getAttribute("aria-pressed") === "true"; });
    chips.children[n < 0 ? 0 : n].click();
  });
  chips.children[0].click();
})();
