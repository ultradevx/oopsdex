// The Oopsdex view on the left of VS Code: Project health, Problems, Errors in logs and
// Tools. It only shows what the extension already knows. What a row says comes from
// oopsdex.js, and what a click does is a command in extension.js.
"use strict";

const vscode = require("vscode");
const oopsdex = require("./oopsdex");

const icon = (name, color) => new vscode.ThemeIcon(name, color && new vscode.ThemeColor(color));
const STATUS = {
  ok: () => icon("pass-filled", "testing.iconPassed"),
  warning: () => icon("warning", "problemsWarningIcon.foreground"),
  problem: () => icon("error", "problemsErrorIcon.foreground"),
  skipped: () => icon("circle-slash", "disabledForeground"),
};

// row is one line of a view. data is what its commands get.
function row({ label, description, tooltip, iconPath, uri, command, context, children, data }) {
  const item = new vscode.TreeItem(label, children
    ? vscode.TreeItemCollapsibleState.Expanded : vscode.TreeItemCollapsibleState.None);
  item.description = description || "";
  item.tooltip = tooltip || label;
  item.iconPath = iconPath;
  item.resourceUri = uri;
  item.contextValue = context;
  const out = { item, children, data };
  if (command) {
    item.command = { command, title: label, arguments: [out] };
  }
  return out;
}

class Rows {
  constructor(roots) {
    this.roots = roots;
    this.changed = new vscode.EventEmitter();
    this.onDidChangeTreeData = this.changed.event;
  }

  getTreeItem(r) {
    return r.item;
  }

  getChildren(r) {
    return r ? r.children || [] : this.roots();
  }
}

// Sidebar shows the folders that list() returns: { key, name, uri, problems, health }.
// problems is undefined before the first check, and health before the first look. busy() says
// if a look is running.
class Sidebar {
  constructor(list, busy) {
    this.list = list;
    this.busy = busy;
    this.views = {};
    this.rows = {
      health: new Rows(() => this.health()),
      problems: new Rows(() => this.problems()),
      logs: new Rows(() => this.logs()),
      tools: new Rows(tools),
    };
    for (const [name, treeDataProvider] of Object.entries(this.rows)) {
      this.views[name] = vscode.window.createTreeView("oopsdex." + name, { treeDataProvider });
    }
  }

  // needsHealth says if somebody looks at a view that needs oopsdex doctor.
  get needsHealth() {
    return this.views.health.visible || this.views.logs.visible;
  }

  onNeedsHealth(fn) {
    return vscode.Disposable.from(
      ...[this.views.health, this.views.logs].map((v) => v.onDidChangeVisibility((e) => e.visible && fn())));
  }

  // update draws the views again. It also sets what the texts of the empty views and the
  // buttons depend on (see "when" in package.json).
  update() {
    const folders = this.list();
    const problems = folders.flatMap((f) => f.problems || []);
    const looked = folders.filter((f) => f.health);
    const set = (key, value) => vscode.commands.executeCommand("setContext", "oopsdex." + key, value);
    set("busy", this.busy());
    set("checked", folders.some((f) => f.problems));
    set("canFix", oopsdex.certainFixes(problems).length > 0);
    set("logs", looked.length === 0 ? "" : looked.some((f) => !f.health.logs) ? "old" : "read");
    const n = problems.length;
    this.views.problems.badge = n > 0
      ? { value: n, tooltip: n === 1 ? "1 possible security problem" : `${n} possible security problems` }
      : undefined;
    for (const rows of Object.values(this.rows)) {
      rows.changed.fire();
    }
  }

  health() {
    const looked = this.list().filter((f) => f.health);
    const rowsOf = (f) => oopsdex.healthRows(f.health).map((r) => row({
      ...r,
      iconPath: r.kind === "project" ? icon("repo") : r.kind === "online" ? icon("cloud") : STATUS[r.status](),
      command: r.kind === "online" ? "oopsdex.checkOnline"
        : r.view ? `oopsdex.${r.view}.focus`
          : r.area === "Oopsdex" && r.status === "warning" ? "oopsdex.update"
            : r.details ? "oopsdex.showDetails" : undefined,
      context: r.kind,
      data: { area: r.area, folder: f },
    }));
    if (looked.length < 2) {
      return looked.flatMap(rowsOf);
    }
    return looked.map((f) => {
      const [project, ...rest] = rowsOf(f);
      return row({ label: f.name, description: project.item.description, iconPath: icon("repo"), children: rest });
    });
  }

  problems() {
    const folders = new Map(this.list().map((f) => [f.key, f]));
    const all = [...folders.values()].flatMap((f) => (f.problems || []).map((p) => ({ ...p, folder: f.key })));
    return oopsdex.problemGroups(all).map((g) => row({
      ...g,
      iconPath: STATUS.problem(),
      context: "check",
      data: { id: g.id },
      children: g.places.map((p) => row({
        ...p,
        iconPath: vscode.ThemeIcon.File,
        uri: placeOf(folders.get(p.problem.folder), p.problem.file),
        command: "oopsdex.openPlace",
        context: p.canFix ? "place fix" : "place",
        data: { id: p.problem.id, line: p.problem.line, problem: p.problem },
      })),
    }));
  }

  logs() {
    const folders = new Map(this.list().map((f) => [f.key, f]));
    const all = [...folders.values()].flatMap((f) => (f.health?.logs || []).map((l) => ({ ...l, folder: f.key })));
    return oopsdex.logGroups(all).map((g) => row({
      ...g,
      iconPath: icon("output"),
      children: g.errors.map((e) => row({
        ...e,
        iconPath: STATUS.warning(),
        command: "oopsdex.openLog",
        context: "log",
        data: { id: e.log.id, line: e.log.line, uri: placeOf(folders.get(e.log.folder), e.log.file) },
      })),
    }));
  }

  // snapshot is the text of every view, for the tests.
  snapshot() {
    const text = (r) => ({
      label: r.item.label,
      description: r.item.description,
      command: r.item.command?.command || "",
      context: r.item.contextValue || "",
      row: r,
      children: (r.children || []).map(text),
    });
    const out = { badge: this.views.problems.badge?.value };
    for (const [name, rows] of Object.entries(this.rows)) {
      out[name] = rows.getChildren().map(text);
    }
    return out;
  }

  dispose() {
    for (const view of Object.values(this.views)) {
      view.dispose();
    }
  }
}

function placeOf(folder, file) {
  return vscode.Uri.joinPath(folder.uri, ...oopsdex.fileParts(file));
}

function tools() {
  return [
    ["Explain an error…", "lightbulb", "oopsdex.explain", "Paste an error message, and get the cause and the fix."],
    ["Hide secrets in a log…", "eye-closed", "oopsdex.redact",
      "Get a copy of a log without passwords, keys, email and IP addresses, to share it."],
    ["Open a sample with a problem", "beaker", "oopsdex.openSample", "Try Oopsdex on a small file."],
    ["Open an example…", "library", "oopsdex.openExample", "Choose a security check, and see it on a small, real file."],
  ].map(([label, name, command, tooltip]) => {
    const r = row({ label, tooltip, iconPath: icon(name), command });
    r.item.command.arguments = []; // these commands take a text or nothing
    return r;
  });
}

module.exports = { Sidebar };
