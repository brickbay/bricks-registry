const CAPABILITY_KEYS = ["offline", "network", "durable", "single-writer", "needs-admin"];

const state = {
  bricks: [],
  sources: new Map(),
  query: "",
  repo: "all",
  language: "all",
  kind: "all",
  sort: "id",
  activeId: null,
  readmeCache: new Map(),
  lastTrigger: null,
};

const els = {
  stats: {
    bricks: document.getElementById("stat-bricks"),
    repos: document.getElementById("stat-repos"),
    languages: document.getElementById("stat-languages"),
    kinds: document.getElementById("stat-kinds"),
  },
  search: document.getElementById("search"),
  repoFilters: document.getElementById("repo-filters"),
  languageFilter: document.getElementById("language-filter"),
  kindFilter: document.getElementById("kind-filter"),
  sort: document.getElementById("sort"),
  reset: document.getElementById("reset-filters"),
  count: document.getElementById("result-count"),
  grid: document.getElementById("brick-grid"),
  empty: document.getElementById("empty-state"),
  error: document.getElementById("load-error"),
  drawer: document.getElementById("drawer"),
  backdrop: document.getElementById("drawer-backdrop"),
  drawerRepo: document.getElementById("drawer-repo"),
  drawerTitle: document.getElementById("drawer-title"),
  drawerBadges: document.getElementById("drawer-badges"),
  drawerBody: document.getElementById("drawer-body"),
  drawerClose: document.getElementById("drawer-close"),
  themeToggle: document.getElementById("theme-toggle"),
};

function escapeHtml(value) {
  return String(value ?? "")
    .replaceAll("&", "&amp;")
    .replaceAll("<", "&lt;")
    .replaceAll(">", "&gt;")
    .replaceAll('"', "&quot;")
    .replaceAll("'", "&#39;");
}

function uniqueSorted(values) {
  return [...new Set(values.filter((value) => value !== null && value !== undefined && value !== ""))].sort((a, b) =>
    a.localeCompare(b),
  );
}

function countBy(items, key) {
  const counts = new Map();
  for (const item of items) {
    const value = item[key];
    counts.set(value, (counts.get(value) ?? 0) + 1);
  }
  return counts;
}

function option(value, label, selected) {
  return `<option value="${escapeHtml(value)}"${selected ? " selected" : ""}>${escapeHtml(label)}</option>`;
}

function renderStats() {
  els.stats.bricks.textContent = String(state.bricks.length);
  els.stats.repos.textContent = String(uniqueSorted(state.bricks.map((brick) => brick.repo)).length);
  els.stats.languages.textContent = String(uniqueSorted(state.bricks.map((brick) => brick.language)).length);
  els.stats.kinds.textContent = String(uniqueSorted(state.bricks.map((brick) => brick.kind)).length);
}

function renderRepoFilters() {
  const counts = countBy(state.bricks, "repo");
  const repos = [...counts.keys()].sort();
  const entries = [["all", "All repos", state.bricks.length], ...repos.map((repo) => [repo, repo, counts.get(repo)])];
  els.repoFilters.innerHTML = entries
    .map(
      ([value, label, count]) =>
        `<button type="button" class="chip" data-repo="${escapeHtml(value)}" aria-pressed="${
          state.repo === value ? "true" : "false"
        }">${escapeHtml(label)}<span class="chip-count">${count}</span></button>`,
    )
    .join("");
}

function renderSelects() {
  const languages = uniqueSorted(state.bricks.map((brick) => brick.language));
  const kinds = uniqueSorted(state.bricks.map((brick) => brick.kind));
  els.languageFilter.innerHTML =
    option("all", "All", state.language === "all") +
    languages.map((language) => option(language, language, state.language === language)).join("");
  els.kindFilter.innerHTML =
    option("all", "All", state.kind === "all") +
    kinds.map((kind) => option(kind, kind, state.kind === kind)).join("");
  els.sort.value = state.sort;
}

function filteredBricks() {
  const query = state.query.trim().toLowerCase();
  const terms = query ? query.split(/\s+/) : [];
  const matches = state.bricks.filter((brick) => {
    if (state.repo !== "all" && brick.repo !== state.repo) return false;
    if (state.language !== "all" && brick.language !== state.language) return false;
    if (state.kind !== "all" && brick.kind !== state.kind) return false;
    if (terms.length === 0) return true;
    const haystack = [
      brick.id,
      brick.name,
      brick.repo,
      brick.package,
      brick.module,
      brick.when_to_use,
      ...(brick.failure_modes ?? []),
    ]
      .join(" ")
      .toLowerCase();
    return terms.every((term) => haystack.includes(term));
  });

  const compare = (a, b) => {
    if (state.sort === "name") return a.name.localeCompare(b.name) || a.repo.localeCompare(b.repo);
    if (state.sort === "repo") return a.repo.localeCompare(b.repo) || a.name.localeCompare(b.name);
    return a.id.localeCompare(b.id);
  };
  return matches.sort(compare);
}

function activeCapabilities(brick) {
  const capabilities = brick.capabilities ?? {};
  return CAPABILITY_KEYS.filter((key) => capabilities[key] === true);
}

function cardMarkup(brick) {
  const caps = activeCapabilities(brick)
    .map((key) => `<span class="tag tag-cap">${escapeHtml(key)}</span>`)
    .join("");
  return `
    <button type="button" class="card" data-brick-id="${escapeHtml(brick.id)}" aria-label="Open details for ${escapeHtml(brick.id)}">
      <span class="card-head">
        <span class="card-name">${escapeHtml(brick.name)}</span>
        <span class="repo-badge">${escapeHtml(brick.repo)}</span>
      </span>
      <span class="card-label">When to use</span>
      <span class="card-desc">${escapeHtml(brick.when_to_use ?? "")}</span>
      <span class="card-meta">
        <span class="tag tag-lang">${escapeHtml(brick.language)}</span>
        <span class="tag tag-kind tag-kind-${escapeHtml(brick.kind)}">${escapeHtml(brick.kind)}</span>
        ${caps}
      </span>
    </button>`;
}

function renderGrid() {
  const bricks = filteredBricks();
  els.grid.innerHTML = bricks.map(cardMarkup).join("");
  els.empty.hidden = bricks.length > 0;
  els.count.textContent = `${bricks.length} of ${state.bricks.length} bricks`;
}

function render() {
  renderGrid();
}

function selectRepo(repo) {
  state.repo = repo;
  renderRepoFilters();
  render();
}

function resetFilters() {
  state.query = "";
  state.repo = "all";
  state.language = "all";
  state.kind = "all";
  state.sort = "id";
  els.search.value = "";
  renderRepoFilters();
  renderSelects();
  render();
}

function sourceFor(brick) {
  return state.sources.get(brick.repo) ?? { url: `https://github.com/brickbay/${brick.repo}`, ref: "main" };
}

function sourceUrl(brick) {
  const source = sourceFor(brick);
  return `${source.url.replace(/\/$/, "")}/tree/${encodeURIComponent(source.ref)}/${brick.path}`;
}

function manifestUrl(brick) {
  const source = sourceFor(brick);
  return `${source.url.replace(/\/$/, "")}/blob/${encodeURIComponent(source.ref)}/${brick.manifest}`;
}

function readmeRawUrl(brick) {
  const source = sourceFor(brick);
  const match = source.url.match(/^https?:\/\/github\.com\/([^/]+)\/([^/]+?)(?:\.git)?\/?$/);
  if (!match) return null;
  return `https://raw.githubusercontent.com/${match[1]}/${match[2]}/${encodeURIComponent(source.ref)}/${brick.readme}`;
}

function githubBlobBase(brick) {
  const source = sourceFor(brick);
  const readmeDir = brick.readme.includes("/") ? brick.readme.slice(0, brick.readme.lastIndexOf("/") + 1) : "";
  return `${source.url.replace(/\/$/, "")}/blob/${encodeURIComponent(source.ref)}/${readmeDir}`;
}

function safeHref(href, context) {
  const trimmed = String(href ?? "").trim();
  if (!trimmed) return null;
  if (/^(https?:|mailto:)/i.test(trimmed)) return trimmed;
  if (trimmed.startsWith("#")) return trimmed;
  if (/^[a-z][a-z0-9+.-]*:/i.test(trimmed)) return null;
  try {
    return new URL(trimmed, context.baseUrl).href;
  } catch {
    return null;
  }
}

function renderInline(text, context) {
  let value = escapeHtml(text);
  const codeSpans = [];
  value = value.replace(/`([^`\n]+)`/g, (_, code) => {
    const marker = `\u0000INLINE${codeSpans.length}\u0000`;
    codeSpans.push(`<code>${code}</code>`);
    return marker;
  });

  value = value.replace(/!\[([^\]]*)\]\(([^)\s]+)(?:\s+"[^"]*")?\)/g, (match, alt, src) => {
    const resolved = safeHref(src.replaceAll("&amp;", "&"), context);
    if (!resolved || !/^https?:/i.test(resolved)) return match;
    return `<img src="${escapeHtml(resolved)}" alt="${alt}" loading="lazy">`;
  });

  value = value.replace(/\[([^\]]+)\]\(([^)\s]+)(?:\s+"[^"]*")?\)/g, (match, label, href) => {
    const resolved = safeHref(href.replaceAll("&amp;", "&"), context);
    if (!resolved) return label;
    const external = /^https?:/i.test(resolved);
    return `<a href="${escapeHtml(resolved)}"${external ? ' target="_blank" rel="noopener noreferrer"' : ""}>${label}</a>`;
  });

  value = value.replace(/\*\*([^*]+)\*\*/g, "<strong>$1</strong>");
  value = value.replace(/__([^_]+)__/g, "<strong>$1</strong>");
  value = value.replace(/(^|[^*])\*([^*\n]+)\*/g, "$1<em>$2</em>");
  value = value.replace(/\u0000INLINE(\d+)\u0000/g, (_, index) => codeSpans[Number(index)]);
  return value;
}

function splitTableRow(line) {
  return line
    .trim()
    .replace(/^\|/, "")
    .replace(/\|$/, "")
    .split("|")
    .map((cell) => cell.trim());
}

function isTableSeparator(line) {
  return /^\s*\|?\s*:?-{2,}:?\s*(\|\s*:?-{2,}:?\s*)+\|?\s*$/.test(line) || /^\s*\|?\s*:?-{2,}:?\s*\|?\s*$/.test(line);
}

function isBlockStart(lines, index) {
  const line = lines[index];
  if (!line.trim()) return true;
  if (/^#{1,6}\s/.test(line)) return true;
  if (/^\s*(```|~~~)/.test(line)) return true;
  if (/^\s*>\s?/.test(line)) return true;
  if (/^\s*([-*+]|\d+\.)\s+/.test(line)) return true;
  if (/^\s*(\*\*\*|---|___)\s*$/.test(line)) return true;
  if (/^\s*\|/.test(line) && index + 1 < lines.length && isTableSeparator(lines[index + 1])) return true;
  return false;
}

function renderMarkdown(markdown, context) {
  const lines = String(markdown ?? "").replace(/\r\n?/g, "\n").split("\n");
  const out = [];
  let index = 0;

  while (index < lines.length) {
    const line = lines[index];

    if (!line.trim()) {
      index++;
      continue;
    }

    const fence = line.match(/^\s*(```|~~~)\s*([\w+-]*)\s*$/);
    if (fence) {
      const marker = fence[1];
      const language = fence[2];
      const code = [];
      index++;
      while (index < lines.length && !new RegExp(`^\\s*${marker}`).test(lines[index])) {
        code.push(lines[index]);
        index++;
      }
      if (index < lines.length) index++;
      const cls = language ? ` class="language-${escapeHtml(language)}"` : "";
      out.push(`<pre><code${cls}>${escapeHtml(code.join("\n"))}</code></pre>`);
      continue;
    }

    const heading = line.match(/^(#{1,6})\s+(.*?)\s*#*\s*$/);
    if (heading) {
      const level = heading[1].length;
      out.push(`<h${level}>${renderInline(heading[2], context)}</h${level}>`);
      index++;
      continue;
    }

    if (/^\s*(\*\*\*|---|___)\s*$/.test(line)) {
      out.push("<hr>");
      index++;
      continue;
    }

    if (/^\s*\|/.test(line) && index + 1 < lines.length && isTableSeparator(lines[index + 1])) {
      const headers = splitTableRow(line);
      index += 2;
      const rows = [];
      while (index < lines.length && /^\s*\|/.test(lines[index])) {
        rows.push(splitTableRow(lines[index]));
        index++;
      }
      const head = headers.map((cell) => `<th>${renderInline(cell, context)}</th>`).join("");
      const body = rows
        .map((row) => `<tr>${row.map((cell) => `<td>${renderInline(cell, context)}</td>`).join("")}</tr>`)
        .join("");
      out.push(`<table><thead><tr>${head}</tr></thead><tbody>${body}</tbody></table>`);
      continue;
    }

    if (/^\s*>\s?/.test(line)) {
      const quote = [];
      while (index < lines.length && /^\s*>\s?/.test(lines[index])) {
        quote.push(lines[index].replace(/^\s*>\s?/, ""));
        index++;
      }
      out.push(`<blockquote>${renderMarkdown(quote.join("\n"), context)}</blockquote>`);
      continue;
    }

    const listMatch = line.match(/^(\s*)([-*+]|\d+\.)\s+(.*)$/);
    if (listMatch) {
      const ordered = /\d+\./.test(listMatch[2]);
      const tag = ordered ? "ol" : "ul";
      const items = [];
      let baseIndent = listMatch[1].length;
      while (index < lines.length) {
        const current = lines[index];
        const match = current.match(/^(\s*)([-*+]|\d+\.)\s+(.*)$/);
        if (match && match[1].length >= baseIndent && (/\d+\./.test(match[2]) === ordered || match[1].length > baseIndent)) {
          if (match[1].length === baseIndent && /\d+\./.test(match[2]) !== ordered) break;
          let item = match[3];
          index++;
          const continuation = [];
          while (
            index < lines.length &&
            lines[index].trim() &&
            !/^\s*([-*+]|\d+\.)\s+/.test(lines[index]) &&
            !isBlockStart(lines, index)
          ) {
            continuation.push(lines[index].trim());
            index++;
          }
          if (continuation.length > 0) item += ` ${continuation.join(" ")}`;
          items.push(`<li>${renderInline(item, context)}</li>`);
        } else if (current.trim() && /^\s+/.test(current) && match === null) {
          index++;
        } else {
          break;
        }
      }
      out.push(`<${tag}>${items.join("")}</${tag}>`);
      continue;
    }

    const paragraph = [line.trim()];
    index++;
    while (index < lines.length && !isBlockStart(lines, index)) {
      paragraph.push(lines[index].trim());
      index++;
    }
    out.push(`<p>${renderInline(paragraph.join(" "), context)}</p>`);
  }

  return out.join("\n");
}

function readmePageUrl(brick) {
  const source = sourceFor(brick);
  return `${source.url.replace(/\/$/, "")}/blob/${encodeURIComponent(source.ref)}/${brick.readme}`;
}

function detailMarkup(brick) {
  const capabilities = brick.capabilities ?? {};
  const capItems = CAPABILITY_KEYS.map((key) => {
    const on = capabilities[key] === true;
    return `<span class="tag ${on ? "tag-cap" : "tag-cap-off"}" title="${
      on ? "Declared true in brick.json" : "Not declared in brick.json"
    }">${escapeHtml(key)}</span>`;
  }).join("");
  const failures = brick.failure_modes ?? [];
  const failuresMarkup =
    failures.length > 0
      ? `<ul class="failure-list">${failures.map((mode) => `<li>${escapeHtml(mode)}</li>`).join("")}</ul>`
      : '<p class="readme-status">None declared.</p>';

  const metaRows = [
    ["id", brick.id],
    ["repo", brick.repo],
    ["language", brick.language],
    ["kind", brick.kind],
    ["type", brick.type],
    ["spec", brick.spec],
    ["concurrency", brick.concurrency],
    ["port", brick.port ?? "none"],
    ["module", brick.module],
    ["package", brick.package],
    ["path", brick.path],
  ];

  return `
    <section class="detail-section">
      <h3>When to use</h3>
      <p class="detail-desc">${escapeHtml(brick.when_to_use ?? "")}</p>
    </section>

    <section class="detail-section">
      <h3>Capabilities</h3>
      <div class="cap-chips">${capItems}</div>
    </section>

    <section class="detail-section">
      <h3>Manifest</h3>
      <dl class="detail-grid">
        ${metaRows.map(([label, value]) => `<dt>${escapeHtml(label)}</dt><dd><code>${escapeHtml(value)}</code></dd>`).join("")}
      </dl>
    </section>

    <section class="detail-section">
      <h3>Failure modes${failures.length > 0 ? ` (${failures.length})` : ""}</h3>
      ${failuresMarkup}
    </section>

    <section class="detail-section">
      <h3>Links</h3>
      <div class="detail-links">
        <a class="detail-link" href="${escapeHtml(sourceUrl(brick))}" target="_blank" rel="noopener noreferrer">Source on GitHub</a>
        <a class="detail-link" href="${escapeHtml(manifestUrl(brick))}" target="_blank" rel="noopener noreferrer">brick.json</a>
        <a class="detail-link" href="${escapeHtml(readmePageUrl(brick))}" target="_blank" rel="noopener noreferrer">README.md</a>
      </div>
    </section>

    <section class="detail-section">
      <h3>README</h3>
      <div class="readme" id="readme-content"><p class="readme-status">Loading README…</p></div>
    </section>`;
}

async function loadReadme(brick) {
  const container = document.getElementById("readme-content");
  if (!container) return;
  const rawUrl = readmeRawUrl(brick);
  if (!rawUrl) {
    container.innerHTML = '<p class="readme-status">README preview unavailable for this source.</p>';
    return;
  }
  try {
    let markdown = state.readmeCache.get(rawUrl);
    if (markdown === undefined) {
      const response = await fetch(rawUrl);
      if (!response.ok) throw new Error(`HTTP ${response.status}`);
      markdown = await response.text();
      state.readmeCache.set(rawUrl, markdown);
    }
    if (state.activeId !== brick.id) return;
    container.innerHTML = renderMarkdown(markdown, { baseUrl: githubBlobBase(brick) });
  } catch (error) {
    if (state.activeId !== brick.id) return;
    container.innerHTML = `<p class="readme-status">Could not load README (${escapeHtml(
      error.message,
    )}). <a href="${escapeHtml(rawUrl)}" target="_blank" rel="noopener noreferrer">Open it on GitHub</a>.</p>`;
  }
}

function openDrawer(brick, trigger) {
  state.activeId = brick.id;
  state.lastTrigger = trigger ?? null;
  els.drawerRepo.textContent = brick.repo;
  els.drawerTitle.textContent = brick.name;
  els.drawerBadges.innerHTML = [brick.language, brick.kind, `spec ${brick.spec}`, brick.concurrency]
    .map((value) => `<span class="tag">${escapeHtml(value)}</span>`)
    .join("");
  els.drawerBody.innerHTML = detailMarkup(brick);
  els.drawerBody.scrollTop = 0;
  els.drawer.hidden = false;
  els.backdrop.hidden = false;
  document.body.style.overflow = "hidden";
  els.drawerClose.focus();
  loadReadme(brick);
}

function closeDrawer({ updateHash = true } = {}) {
  if (state.activeId === null) return;
  state.activeId = null;
  els.drawer.hidden = true;
  els.backdrop.hidden = true;
  els.drawerBody.innerHTML = "";
  document.body.style.overflow = "";
  if (updateHash && location.hash) {
    history.replaceState(null, "", location.pathname + location.search);
  }
  const trigger = state.lastTrigger;
  state.lastTrigger = null;
  if (trigger && document.contains(trigger)) trigger.focus();
}

function openById(id, trigger) {
  const brick = state.bricks.find((candidate) => candidate.id === id);
  if (!brick) return;
  openDrawer(brick, trigger);
}

function syncFromHash() {
  const raw = location.hash.replace(/^#/, "");
  if (!raw) {
    if (state.activeId !== null) closeDrawer({ updateHash: false });
    return;
  }
  let id;
  try {
    id = decodeURIComponent(raw);
  } catch {
    id = raw;
  }
  if (id === state.activeId) return;
  const brick = state.bricks.find((candidate) => candidate.id === id);
  if (brick) {
    openDrawer(brick, null);
  }
}

function wireEvents() {
  els.search.addEventListener("input", () => {
    state.query = els.search.value;
    render();
  });

  els.repoFilters.addEventListener("click", (event) => {
    const button = event.target.closest("[data-repo]");
    if (!button) return;
    selectRepo(button.dataset.repo);
  });

  els.languageFilter.addEventListener("change", () => {
    state.language = els.languageFilter.value;
    render();
  });

  els.kindFilter.addEventListener("change", () => {
    state.kind = els.kindFilter.value;
    render();
  });

  els.sort.addEventListener("change", () => {
    state.sort = els.sort.value;
    render();
  });

  els.reset.addEventListener("click", resetFilters);

  els.grid.addEventListener("click", (event) => {
    const card = event.target.closest("[data-brick-id]");
    if (!card) return;
    const id = card.dataset.brickId;
    state.lastTrigger = card;
    history.replaceState(null, "", `#${id}`);
    openById(id, card);
  });

  els.backdrop.addEventListener("click", () => closeDrawer());
  els.drawerClose.addEventListener("click", () => closeDrawer());

  document.addEventListener("keydown", (event) => {
    if (event.key === "Escape" && state.activeId !== null) {
      event.preventDefault();
      closeDrawer();
    }
    if (event.key === "Tab" && state.activeId !== null) {
      const focusable = els.drawer.querySelectorAll(
        'button, [href], input, select, textarea, [tabindex]:not([tabindex="-1"])',
      );
      if (focusable.length === 0) return;
      const first = focusable[0];
      const last = focusable[focusable.length - 1];
      if (event.shiftKey && document.activeElement === first) {
        event.preventDefault();
        last.focus();
      } else if (!event.shiftKey && document.activeElement === last) {
        event.preventDefault();
        first.focus();
      }
    }
  });

  window.addEventListener("hashchange", syncFromHash);

  els.themeToggle.addEventListener("click", () => {
    const isDark =
      document.documentElement.getAttribute("data-theme") === "dark" ||
      (!document.documentElement.hasAttribute("data-theme") && window.matchMedia("(prefers-color-scheme: dark)").matches);
    const next = isDark ? "light" : "dark";
    document.documentElement.setAttribute("data-theme", next);
    try {
      localStorage.setItem("bb-registry-theme", next);
    } catch (error) {}
  });
}

async function init() {
  wireEvents();
  try {
    const response = await fetch("catalog.json");
    if (!response.ok) throw new Error(`HTTP ${response.status}`);
    const catalog = await response.json();
    state.bricks = catalog.bricks ?? [];
    state.sources = new Map((catalog.sources ?? []).map((source) => [source.repo, source]));
    renderStats();
    renderRepoFilters();
    renderSelects();
    render();
    syncFromHash();
  } catch (error) {
    els.error.hidden = false;
    els.error.textContent = `Could not load catalog.json: ${error.message}`;
  }
}

init();
