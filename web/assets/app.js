/* Event Permit & NOC Tracker — the local interface.
 *
 * Every rule lives in the Go package behind /api: the apply-by arithmetic, the
 * status levels, and the event verdict. This file reads the answers and draws
 * them; it works nothing out for itself, so there is no second copy of the
 * logic to drift out of step with the one that is tested.
 *
 * Everything is built with createElement and textContent, never innerHTML: a
 * permit name, a note or a link is whatever the user typed, and it goes into the
 * page as text and never as markup. */
(function () {
  "use strict";

  /* ---------- helpers ---------- */

  function el(tag, className, text) {
    var node = document.createElement(tag);
    if (className) node.className = className;
    if (text !== undefined && text !== null) node.textContent = String(text);
    return node;
  }
  function clear(node) { while (node.firstChild) node.removeChild(node.firstChild); }
  function byId(id) { return document.getElementById(id); }

  function flash(message, level) {
    var box = byId("flash");
    box.textContent = message || "";
    if (level) box.setAttribute("data-level", level); else box.removeAttribute("data-level");
    box.hidden = !message;
  }

  function query(params) {
    var parts = [];
    Object.keys(params).forEach(function (key) {
      var v = params[key];
      if (v === undefined || v === null || v === "") return;
      parts.push(encodeURIComponent(key) + "=" + encodeURIComponent(v));
    });
    return parts.length ? "?" + parts.join("&") : "";
  }

  function api(method, path, body) {
    var options = { method: method, headers: {} };
    if (body !== undefined) {
      options.headers["Content-Type"] = "application/json";
      options.body = JSON.stringify(body);
    }
    return fetch(path, options).then(function (res) {
      var type = res.headers.get("Content-Type") || "";
      if (type.indexOf("application/json") < 0) {
        if (!res.ok) throw new Error("the tool returned " + res.status);
        return res.text();
      }
      return res.json().then(function (payload) {
        if (!res.ok) throw new Error((payload && payload.error) || ("the tool returned " + res.status));
        return payload;
      });
    });
  }
  function fail(err) { flash(err && err.message ? err.message : String(err), "bad"); }

  /* ---------- state ---------- */

  var state = null;        // last /api/state
  var current = null;      // last /api/event for the selected event
  var selectedId = "";
  try { selectedId = localStorage.getItem("epnt-event") || ""; } catch (e) {}

  function asOf() { var v = byId("asof").value; return v || ""; }
  function scopeQuery(extra) {
    var p = { asOf: asOf() };
    if (extra) Object.keys(extra).forEach(function (k) { p[k] = extra[k]; });
    return query(p);
  }

  /* ---------- tabs ---------- */

  var tabs = Array.prototype.slice.call(document.querySelectorAll("[data-tab]"));
  function show(name) {
    tabs.forEach(function (b) {
      var on = b.getAttribute("data-tab") === name;
      b.setAttribute("aria-pressed", on ? "true" : "false");
      var panel = byId("panel-" + b.getAttribute("data-tab"));
      if (panel) panel.hidden = !on;
    });
    flash("");
    if (name === "docs") renderDocs();
    if (name === "events") renderEventList();
    if (name === "lists") renderLists();
  }
  tabs.forEach(function (b) { b.addEventListener("click", function () { show(b.getAttribute("data-tab")); }); });

  /* ---------- load ---------- */

  function loadState() {
    return api("GET", "/api/state" + scopeQuery()).then(function (s) {
      state = s;
      byId("data-file").textContent = s.dataFile;
      byId("data-file-full").textContent = s.dataFile;
      byId("s-planner").value = s.settings.planner || "";
      byId("s-duesoon").value = s.settings.dueSoonDays;
      byId("builtin-name").textContent = s.builtInName;
      fillStageSelect(byId("p-stage"));
      renderEventSelect();
      renderLists();
      renderEventList();
    });
  }

  function fillStageSelect(sel) {
    clear(sel);
    state.stages.forEach(function (st) {
      var o = el("option", null, st.label);
      o.value = st.code;           // explicit value, never the label text
      sel.appendChild(o);
    });
  }

  function renderEventSelect() {
    var sel = byId("event-select");
    clear(sel);
    if (!state.events.length) {
      var o = el("option", null, "No events yet — add one under Events");
      o.value = "";
      sel.appendChild(o);
      selectedId = "";
      loadEvent("");
      return;
    }
    var ids = {};
    state.events.forEach(function (e) {
      ids[e.event.id] = true;
      var o = el("option", null, eventOptionLabel(e));
      o.value = e.event.id;
      sel.appendChild(o);
    });
    if (!ids[selectedId]) selectedId = state.events[0].event.id;
    sel.value = selectedId;
    loadEvent(selectedId);
  }

  function eventOptionLabel(e) {
    var bits = [e.event.name];
    if (e.event.date) bits.push(e.event.date);
    if (e.event.city) bits.push(e.event.city);
    return bits.join(" · ");
  }

  byId("event-select").addEventListener("change", function () {
    selectedId = this.value;
    try { localStorage.setItem("epnt-event", selectedId); } catch (e) {}
    loadEvent(selectedId);
  });

  byId("asof").addEventListener("change", function () {
    loadState().then(function () { if (selectedId) loadEvent(selectedId); }).catch(fail);
  });

  function loadEvent(id) {
    try { localStorage.setItem("epnt-event", id); } catch (e) {}
    if (!id) {
      current = null;
      renderEmptyBoard();
      renderDocs();
      return Promise.resolve();
    }
    return api("GET", "/api/event" + scopeQuery({ id: id })).then(function (r) {
      current = r;
      renderBoard();
      renderDocs();
    }).catch(fail);
  }

  /* ---------- board ---------- */

  function renderEmptyBoard() {
    byId("verdict").textContent = "";
    clear(byId("counts"));
    clear(byId("board"));
    byId("board-actions").hidden = true;
    byId("gaps-head").hidden = true;
    byId("gaps-hint").hidden = true;
    clear(byId("gaps"));
    var v = el("div", "verdict amber");
    v.appendChild(el("div", "k", "No event selected"));
    v.appendChild(el("div", "v", "Add an event to begin."));
    v.appendChild(el("p", "scope", "Open the Events tab, give your event a name and a date, then add the permits it needs from a starting list and track each one to granted."));
    byId("verdict").appendChild(v);
  }

  function renderBoard() {
    var ev = current.event, v = current.verdict;

    // verdict
    var host = byId("verdict");
    clear(host);
    var box = el("div", "verdict " + v.colour);
    box.appendChild(el("div", "k", verdictKicker(v) + " · as of " + current.asOf));
    box.appendChild(el("div", "v", v.headline));
    if (v.blockingTotal > 0) {
      box.appendChild(el("div", "scope", v.blockingGranted + " of " + v.blockingTotal + " blocking permits granted."));
    }
    if (v.outstanding && v.outstanding.length) {
      var ul = el("ul", "out");
      v.outstanding.forEach(function (o) {
        var li = el("li");
        li.appendChild(el("span", "what", o.label));
        li.appendChild(el("span", "why", o.detail));
        ul.appendChild(li);
      });
      box.appendChild(ul);
    }
    if (v.gapCount > 0) {
      box.appendChild(el("p", "gaps-note", v.gapCount + " permit" + (v.gapCount === 1 ? "" : "s") + " from the built-in starting list " + (v.gapCount === 1 ? "is" : "are") + " not on this event — see below and decide whether each applies."));
    }
    box.appendChild(el("p", "scope", v.scope));
    host.appendChild(box);

    // counts
    var c = current.counts, counts = byId("counts");
    clear(counts);
    [["red", c.red, "need action"], ["amber", c.amber, "in progress"], ["green", c.green, "granted"], ["grey", c.grey, "other"]].forEach(function (pair) {
      if (!pair[1]) return;
      var cell = el("div", "c " + pair[0]);
      cell.appendChild(el("div", "n", pair[1]));
      cell.appendChild(el("div", "l", pair[2]));
      counts.appendChild(cell);
    });

    // actions
    byId("board-actions").hidden = false;
    byId("export-link").setAttribute("href", "api/board.csv" + scopeQuery({ event: ev.id }));

    // rows
    var board = byId("board");
    clear(board);
    if (!current.rows.length) {
      board.appendChild(el("p", "empty", "No permits on this event yet. Open the Starting lists tab to add the usual set, or add one under “Add or edit a permit”."));
    }
    current.rows.forEach(function (row) { board.appendChild(recCard(row)); });

    // gaps
    var gaps = byId("gaps");
    clear(gaps);
    var hasGaps = current.gaps && current.gaps.length;
    byId("gaps-head").hidden = !hasGaps;
    byId("gaps-hint").hidden = !hasGaps;
    if (hasGaps) current.gaps.forEach(function (t) { gaps.appendChild(gapCard(t)); });
  }

  function verdictKicker(v) {
    switch (v.status) {
      case "clear": return "On this event's list";
      case "blocked": return "Outstanding";
      case "noDate": return "No date";
      case "empty": return "Empty";
      default: return "Check";
    }
  }

  var SHORT = {
    granted: "granted", onTrack: "on track", pending: "applied", dueSoon: "apply soon",
    overdue: "overdue", rejected: "rejected", missed: "missed", noDate: "no date", skipped: "not needed"
  };

  function recCard(row) {
    var p = row.permit;
    var card = el("div", "rec " + row.colour);

    var head = el("div", "head");
    var chip = el("span", "chip " + row.colour, SHORT[row.level] || row.level);
    head.appendChild(chip);
    var name = el("span", "name", p.label);
    if (p.blocking) name.appendChild(el("span", "tagb block", "blocking"));
    if (p.unverified) name.appendChild(el("span", "tagb unver", "unverified"));
    head.appendChild(name);
    card.appendChild(head);

    card.appendChild(el("p", "status", row.label));

    var dl = el("dl");
    dl.appendChild(meta("Apply by", row.hasApplyBy ? row.applyBy : "set an event date"));
    dl.appendChild(meta("Event in", row.hasApplyBy ? daysWord(row.daysToEvent) : "—"));
    if (p.authority) dl.appendChild(meta("Authority", p.authority));
    dl.appendChild(meta("Documents", row.ready.total ? (row.ready.done + " / " + row.ready.total) : "none listed"));
    if (p.refNo) dl.appendChild(meta("Reference", p.refNo));
    if (p.link) dl.appendChild(meta("Link (copy)", p.link));
    card.appendChild(dl);

    var actions = el("div", "actions");
    var f = el("div", "field");
    var lab = el("label", null, "Stage");
    var selId = "stage-" + p.kind;
    lab.setAttribute("for", selId);
    f.appendChild(lab);
    var sel = el("select");
    sel.id = selId;
    fillStageSelect(sel);
    sel.value = p.stage;
    sel.addEventListener("change", function () { setStage(p, sel.value); });
    f.appendChild(sel);
    actions.appendChild(f);

    var sp = el("span", "sp");
    actions.appendChild(sp);
    var edit = el("button", null, "Edit");
    edit.type = "button";
    edit.addEventListener("click", function () { editPermit(p); });
    actions.appendChild(edit);
    var rm = el("button", "danger", "Remove");
    rm.type = "button";
    rm.addEventListener("click", function () { removePermit(p); });
    actions.appendChild(rm);
    card.appendChild(actions);

    if (p.unverified || p.source) {
      var src = el("div", "src");
      if (p.unverified) src.appendChild(el("span", null, "Unverified — confirm this applies, and the office, timing and documents, before you rely on it. "));
      if (p.source) src.appendChild(el("span", null, "Source: " + p.source));
      card.appendChild(src);
    }
    return card;
  }

  function meta(k, v) {
    var d = el("div");
    d.appendChild(el("dt", null, k));
    d.appendChild(el("dd", null, v));
    return d;
  }
  function daysWord(n) {
    if (n === 0) return "today";
    if (n < 0) return (-n) + (n === -1 ? " day ago" : " days ago");
    return n + (n === 1 ? " day" : " days");
  }

  function setStage(permit, stage) {
    var copy = Object.assign({}, permit, { stage: stage });
    api("PUT", "/api/permit" + query({ event: current.event.id }), copy)
      .then(function () { return loadState(); }).then(reselect).catch(fail);
  }
  function removePermit(permit) {
    if (!window.confirm("Remove " + permit.label + " from this event?")) return;
    api("DELETE", "/api/permit" + query({ event: current.event.id, kind: permit.kind }))
      .then(function () { return loadState(); }).then(reselect).catch(fail);
  }
  function reselect() { return loadEvent(selectedId); }

  function gapCard(t) {
    var card = el("div", "gap");
    card.appendChild(el("h4", null, t.label));
    card.appendChild(el("p", null, t.authority || "Confirm the issuing office"));
    var b = el("button", null, "Add to this event");
    b.type = "button";
    b.addEventListener("click", function () {
      api("POST", "/api/preset" + query({ event: current.event.id, kind: t.kind }))
        .then(function () { flash("Added " + t.label + ". Set its dates and stage.", "ok"); return loadState(); })
        .then(reselect).catch(fail);
    });
    card.appendChild(b);
    return card;
  }

  /* ---------- permit form ---------- */

  function editPermit(p) {
    byId("p-editing").value = p.kind;
    byId("p-label").value = p.label;
    byId("p-kind").value = p.kind;
    byId("p-authority").value = p.authority || "";
    byId("p-link").value = p.link || "";
    byId("p-stage").value = p.stage;
    byId("p-lead").value = p.leadDays;
    byId("p-applied").value = p.appliedOn || "";
    byId("p-decided").value = p.decidedOn || "";
    byId("p-ref").value = p.refNo || "";
    byId("p-blocking").checked = !!p.blocking;
    byId("p-unverified").checked = !!p.unverified;
    byId("p-source").value = p.source || "";
    byId("p-notes").value = p.notes || "";
    show("permits");
    byId("p-label").focus();
  }

  byId("permit-form").addEventListener("submit", function (e) {
    e.preventDefault();
    if (!current) { flash("Pick or add an event first.", "bad"); return; }
    var editing = byId("p-editing").value;
    var existing = null;
    if (editing) current.event.permits.forEach(function (p) { if (p.kind === editing) existing = p; });
    var permit = {
      kind: editing || byId("p-kind").value,
      label: byId("p-label").value,
      authority: byId("p-authority").value,
      link: byId("p-link").value,
      blocking: byId("p-blocking").checked,
      leadDays: Number(byId("p-lead").value) || 0,
      stage: byId("p-stage").value,
      appliedOn: byId("p-applied").value || "",
      decidedOn: byId("p-decided").value || "",
      refNo: byId("p-ref").value,
      notes: byId("p-notes").value,
      unverified: byId("p-unverified").checked,
      source: byId("p-source").value,
      docs: existing ? existing.docs : []
    };
    if (!permit.kind && !permit.label) { flash("A permit needs a name.", "bad"); return; }
    api("PUT", "/api/permit" + query({ event: current.event.id }), permit)
      .then(function (saved) {
        flash("Saved " + saved.label + ".", "ok");
        byId("permit-form").reset();
        byId("p-editing").value = "";
        return loadState();
      }).then(reselect).then(function () { show("board"); }).catch(fail);
  });
  byId("permit-reset").addEventListener("click", function () { byId("p-editing").value = ""; });

  /* ---------- documents ---------- */

  function renderDocs() {
    var host = byId("docs-body");
    clear(host);
    if (!current || !current.event.permits.length) {
      host.appendChild(el("p", "empty", "No permits on this event yet, so there is nothing to gather documents for. Add a permit first."));
      return;
    }
    current.event.permits.forEach(function (p) { host.appendChild(docSheet(p)); });
  }

  function docSheet(p) {
    var sheet = el("div", "sheet");
    sheet.appendChild(el("h3", null, p.label));
    sheet.appendChild(el("p", "where2", p.authority || "Confirm the issuing office"));
    var ul = el("ul", "ticks");
    (p.docs || []).forEach(function (d, i) {
      var li = el("li");
      if (d.have) li.className = "done";
      var label = el("label");
      var cb = el("input");
      cb.type = "checkbox";
      cb.checked = !!d.have;
      cb.addEventListener("change", function () { tickDoc(p, i, cb.checked); });
      label.appendChild(cb);
      label.appendChild(el("span", null, d.name));
      li.appendChild(label);
      var rm = el("button", "rm", "remove");
      rm.type = "button";
      rm.setAttribute("aria-label", "Remove document: " + d.name);
      rm.addEventListener("click", function () { removeDoc(p, i); });
      li.appendChild(rm);
      ul.appendChild(li);
    });
    sheet.appendChild(ul);

    var add = el("div", "adddoc");
    var inp = el("input");
    inp.type = "text";
    inp.placeholder = "Add a document to gather";
    inp.setAttribute("aria-label", "New document for " + p.label);
    var btn = el("button", null, "Add");
    btn.type = "button";
    btn.addEventListener("click", function () {
      var name = inp.value.trim();
      if (!name) return;
      var docs = (p.docs || []).slice();
      docs.push({ name: name, have: false });
      putPermitDocs(p, docs);
    });
    add.appendChild(inp);
    add.appendChild(btn);
    sheet.appendChild(add);
    return sheet;
  }

  function tickDoc(p, index, have) {
    api("PUT", "/api/doc", { event: current.event.id, kind: p.kind, index: index, have: have })
      .then(function () { return loadEvent(selectedId); }).then(renderDocs).catch(fail);
  }
  function removeDoc(p, index) {
    var docs = (p.docs || []).slice();
    docs.splice(index, 1);
    putPermitDocs(p, docs);
  }
  function putPermitDocs(p, docs) {
    var copy = Object.assign({}, p, { docs: docs });
    api("PUT", "/api/permit" + query({ event: current.event.id }), copy)
      .then(function () { return loadEvent(selectedId); }).then(renderDocs).catch(fail);
  }

  byId("docs-print").addEventListener("click", function () { window.print(); });
  byId("print-btn").addEventListener("click", function () { show("board"); window.print(); });

  /* ---------- events ---------- */

  byId("event-form").addEventListener("submit", function (e) {
    e.preventDefault();
    var payload = {
      id: byId("e-editing").value || "",
      name: byId("e-name").value,
      city: byId("e-city").value,
      venue: byId("e-venue").value,
      date: byId("e-date").value || "",
      notes: byId("e-notes").value
    };
    if (!payload.name.trim()) { flash("An event needs a name.", "bad"); return; }
    api("PUT", "/api/event", payload).then(function (saved) {
      flash("Saved " + saved.name + ".", "ok");
      selectedId = saved.id;
      byId("event-form").reset();
      byId("e-editing").value = "";
      return loadState();
    }).catch(fail);
  });
  byId("event-reset").addEventListener("click", function () { byId("e-editing").value = ""; });

  function renderEventList() {
    if (!state) return;
    var host = byId("event-list");
    clear(host);
    if (!state.events.length) {
      host.appendChild(el("p", "empty", "No events yet. Fill the form above to add your first one."));
      return;
    }
    state.events.forEach(function (e) {
      var row = el("div", "evrow");
      var left = el("div");
      left.appendChild(el("span", "ename", e.event.name));
      var meta = [];
      if (e.event.date) meta.push(e.event.date);
      if (e.event.city) meta.push(e.event.city);
      meta.push(e.permitCount + (e.permitCount === 1 ? " permit" : " permits"));
      left.appendChild(el("div", "emeta", meta.join(" · ")));
      row.appendChild(left);
      row.appendChild(el("span", "chip " + (e.verdictColour || "grey"), verdictWord(e.verdictStatus)));
      row.appendChild(el("span", "sp"));
      var open = el("button", null, "Open");
      open.type = "button";
      open.addEventListener("click", function () { selectedId = e.event.id; byId("event-select").value = e.event.id; loadEvent(e.event.id); show("board"); });
      row.appendChild(open);
      var edit = el("button", null, "Edit");
      edit.type = "button";
      edit.addEventListener("click", function () { fillEventForm(e.event); });
      row.appendChild(edit);
      var del = el("button", "danger", "Delete");
      del.type = "button";
      del.addEventListener("click", function () { deleteEvent(e.event); });
      row.appendChild(del);
      host.appendChild(row);
    });
  }

  function verdictWord(status) {
    switch (status) {
      case "clear": return "list granted";
      case "blocked": return "outstanding";
      case "noDate": return "no date";
      case "empty": return "no permits";
      default: return "check";
    }
  }

  function fillEventForm(ev) {
    byId("e-editing").value = ev.id;
    byId("e-name").value = ev.name;
    byId("e-city").value = ev.city || "";
    byId("e-venue").value = ev.venue || "";
    byId("e-date").value = ev.date || "";
    byId("e-notes").value = ev.notes || "";
    byId("e-name").focus();
  }
  function deleteEvent(ev) {
    if (!window.confirm("Delete " + ev.name + " and all its permits? This cannot be undone.")) return;
    api("DELETE", "/api/event" + query({ id: ev.id })).then(function () {
      if (selectedId === ev.id) selectedId = "";
      flash("Deleted " + ev.name + ".", "ok");
      return loadState();
    }).catch(fail);
  }

  /* ---------- starting lists ---------- */

  function renderLists() {
    if (!state) return;
    var host = byId("builtin-list");
    clear(host);
    state.builtIn.forEach(function (t) { host.appendChild(templateCard(t)); });

    var cities = byId("city-list");
    clear(cities);
    if (!state.cities.length) {
      cities.appendChild(el("p", "empty", "No saved lists yet. Build an event's permit set, then save it here for reuse."));
    }
    state.cities.forEach(function (c) { cities.appendChild(cityRow(c)); });
  }

  function templateCard(t) {
    var card = el("div", "tmpl");
    var h = el("h4", null, t.label);
    if (t.blocking) h.appendChild(el("span", "tagb block", "blocking"));
    if (t.unverified) h.appendChild(el("span", "tagb unver", "unverified"));
    card.appendChild(h);
    card.appendChild(el("p", "auth", (t.authority || "Confirm the issuing office") + " · suggested lead " + t.leadDays + " days"));
    if (t.note) card.appendChild(el("p", "desc", t.note));
    if (t.source) card.appendChild(el("p", "src", "Source: " + t.source));
    var b = el("button", null, "Add to this event");
    b.type = "button";
    b.addEventListener("click", function () {
      if (!current) { flash("Pick or add an event first.", "bad"); return; }
      api("POST", "/api/preset" + query({ event: current.event.id, kind: t.kind }))
        .then(function () { flash("Added " + t.label + ".", "ok"); return loadState(); })
        .then(reselect).catch(fail);
    });
    card.appendChild(b);
    return card;
  }

  byId("add-builtin").addEventListener("click", function () {
    if (!current) { flash("Pick or add an event first.", "bad"); return; }
    api("POST", "/api/preset" + query({ event: current.event.id }))
      .then(function (r) {
        flash(r.added.length ? ("Added " + r.added.length + " permits. Confirm each applies, then set dates and stages.") : "Everything in the list is already on this event.", "ok");
        return loadState();
      }).then(reselect).catch(fail);
  });

  byId("city-save-btn").addEventListener("click", function () {
    if (!current) { flash("Pick an event whose permits you want to save.", "bad"); return; }
    var name = byId("city-name").value.trim();
    if (!name) { flash("Give the list a name.", "bad"); return; }
    var templates = current.event.permits.map(function (p) {
      return { kind: p.kind, label: p.label, authority: p.authority, link: p.link, blocking: p.blocking, leadDays: p.leadDays, docs: (p.docs || []).map(function (d) { return { name: d.name, have: false }; }), note: p.notes, unverified: p.unverified, source: p.source };
    });
    api("PUT", "/api/city", { name: name, templates: templates })
      .then(function () { flash("Saved the list “" + name + "”.", "ok"); byId("city-name").value = ""; return loadState(); })
      .catch(fail);
  });

  function cityRow(c) {
    var row = el("div", "evrow");
    var left = el("div");
    left.appendChild(el("span", "ename", c.name));
    left.appendChild(el("div", "emeta", (c.templates ? c.templates.length : 0) + " permits"));
    row.appendChild(left);
    row.appendChild(el("span", "sp"));
    var add = el("button", null, "Add to this event");
    add.type = "button";
    add.addEventListener("click", function () {
      if (!current) { flash("Pick or add an event first.", "bad"); return; }
      api("POST", "/api/preset" + query({ event: current.event.id, list: c.name }))
        .then(function (r) { flash(r.added.length ? ("Added " + r.added.length + " permits from “" + c.name + "”.") : "Everything in that list is already on this event.", "ok"); return loadState(); })
        .then(reselect).catch(fail);
    });
    row.appendChild(add);
    var del = el("button", "danger", "Delete list");
    del.type = "button";
    del.addEventListener("click", function () {
      if (!window.confirm("Delete the saved list “" + c.name + "”?")) return;
      api("DELETE", "/api/city" + query({ name: c.name })).then(function () { flash("Deleted “" + c.name + "”.", "ok"); return loadState(); }).catch(fail);
    });
    row.appendChild(del);
    return row;
  }

  /* ---------- settings ---------- */

  byId("settings-save").addEventListener("click", function () {
    api("PUT", "/api/settings", { planner: byId("s-planner").value, dueSoonDays: Number(byId("s-duesoon").value) || 0 })
      .then(function (s) { state = s; flash("Settings saved.", "ok"); return loadState(); })
      .then(function () { if (selectedId) loadEvent(selectedId); }).catch(fail);
  });

  /* ---------- go ---------- */

  loadState().then(function () { show("board"); }).catch(function (err) {
    flash("The tool could not be reached: " + (err.message || err), "bad");
  });
})();
