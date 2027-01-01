// A small terminal: enough to show what a name can do to a real one. It knows
// cursor moves, erasing, the window title, and color, also with the
// one-character forms. Both windows of the demo use it. It writes text nodes
// only, never HTML.
window.Terminal = function (body, title, name) {
  var COLORS = { 31: "red", 33: "yellow", 36: "cyan" };
  var rows, y, x, look;

  function reset() { rows = [[]]; y = x = 0; look = ""; title.textContent = name; }

  function put(ch) {
    while (rows[y].length < x) rows[y].push({ ch: " ", look: "" });
    // A character without a width belongs to the one before it.
    if (x > 0 && /^[\p{M}\p{Cf}]$/u.test(ch) && !/[\u202a-\u202e\u2066-\u2069]/.test(ch)) { rows[y][x - 1].ch += ch; return; }
    if (x > 0 && rows[y][x - 1].ch.endsWith("\u200d")) { rows[y][x - 1].ch += ch; return; }
    rows[y][x++] = { ch: ch, look: look };
  }

  function csi(args, final) {
    var n = parseInt(args, 10) || 0, i;
    if (final === "A") y = Math.max(0, y - (n || 1));
    else if (final === "B") { y = y + (n || 1); while (rows.length <= y) rows.push([]); }
    else if (final === "C") x += Math.min(n || 1, 200);
    else if (final === "D") x = Math.max(0, x - (n || 1));
    else if (final === "G") x = Math.max(0, Math.min(n, 200) - 1);
    else if (final === "H") { y = x = 0; }
    else if (final === "J") { if (n >= 2) { rows = rows.map(function () { return []; }); } else rows = rows.slice(0, y + 1); }
    else if (final === "K") { if (n === 2) rows[y] = []; else if (n === 0) rows[y] = rows[y].slice(0, x); }
    else if (final === "m") (args || "0").split(";").forEach(function (code) {
      i = +code;
      if (i === 0) look = "";
      else if (COLORS[i]) look = look.replace(/red|yellow|cyan/, "") + " " + COLORS[i];
      else if (i === 39) look = look.replace(/red|yellow|cyan/, "");
      else if (i === 4) look += " under";
      else if (i === 24) look = look.replace("under", "");
    });
  }

  // The steps of a text: each is a character or a whole sequence, so that the
  // demo can show them one after the other.
  function steps(text) {
    var all = text.match(/(?:\x1b\[|\u009b)[0-9;:?]*[@-~]|(?:\x1b\]|\u009d)[^\x07\x1b]*(?:\x07|\x1b\\)|[^]/gu) || [];
    return all;
  }

  function step(s) {
    var m;
    if ((m = /^(?:\x1b\[|\u009b)([0-9;:?]*)([@-~])$/.exec(s))) csi(m[1], m[2]);
    else if ((m = /^(?:\x1b\]|\u009d)([^\x07\x1b]*)/.exec(s))) { if (/^[02];/.test(m[1])) title.textContent = m[1].slice(2, 60); }
    else if (s === "\n") { y++; x = 0; if (rows.length <= y) rows.push([]); }
    else if (s === "\r") x = 0;
    else if (s === "\b") x = Math.max(0, x - 1);
    else if (s === "\t") x += 8 - x % 8;
    else if (!/[\x00-\x1f\x7f-\x9f]/.test(s)) put(s);
  }

  function draw() {
    body.textContent = "";
    rows.forEach(function (row) {
      var line = document.createElement("div"), i = 0, span, now;
      while (i < row.length) {
        now = row[i].look; span = document.createElement("span"); span.className = now.trim();
        for (var s = ""; i < row.length && row[i].look === now; i++) s += row[i].ch;
        span.textContent = s; line.appendChild(span);
      }
      if (!row.length) line.textContent = "\u00a0";
      body.appendChild(line);
    });
  }

  reset();
  return { reset: reset, steps: steps, step: step, draw: draw };
};
