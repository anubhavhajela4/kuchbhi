package server

import (
	"errors"
	"html/template"
	"net/http"
	"strconv"
	"strings"

	"github.com/anubhavhajela4/kuchbhi/services/api/internal/admin"
	"github.com/go-chi/chi/v5"
)

func handleAdminPage() http.HandlerFunc {
	page := template.Must(template.New("admin").Parse(adminHTML))

	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_ = page.Execute(w, nil)
	}
}

func handleAdminListTables(deps Dependencies) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if !authorizeAdmin(w, r, deps) {
			return
		}

		tables, err := deps.Admin.ListTables(r.Context())
		if err != nil {
			respondError(w, http.StatusInternalServerError, err.Error())
			return
		}

		respondJSON(w, http.StatusOK, map[string]any{"tables": tables})
	}
}

func handleAdminReadTable(deps Dependencies) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if !authorizeAdmin(w, r, deps) {
			return
		}

		limit := parsePositiveInt(r.URL.Query().Get("limit"), 50)
		offset := parsePositiveInt(r.URL.Query().Get("offset"), 0)
		table := chi.URLParam(r, "table")

		rows, err := deps.Admin.ReadTable(r.Context(), table, limit, offset)
		if err != nil {
			if errors.Is(err, admin.ErrTableNotFound) {
				respondError(w, http.StatusNotFound, "admin table not found")
				return
			}

			respondError(w, http.StatusInternalServerError, err.Error())
			return
		}

		respondJSON(w, http.StatusOK, rows)
	}
}

func authorizeAdmin(w http.ResponseWriter, r *http.Request, deps Dependencies) bool {
	if deps.Admin == nil {
		respondError(w, http.StatusInternalServerError, "admin service is not configured")
		return false
	}

	if deps.AdminToken == "" {
		respondError(w, http.StatusServiceUnavailable, "admin panel is disabled because ADMIN_TOKEN is not configured")
		return false
	}

	token := r.Header.Get("X-Admin-Token")
	if token == "" {
		token = strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer ")
	}

	if token != deps.AdminToken {
		respondError(w, http.StatusUnauthorized, "admin token is invalid")
		return false
	}

	return true
}

func parsePositiveInt(value string, fallback int) int {
	if value == "" {
		return fallback
	}

	parsed, err := strconv.Atoi(value)
	if err != nil || parsed < 0 {
		return fallback
	}

	return parsed
}

const adminHTML = `<!doctype html>
<html lang="en">
<head>
  <meta charset="utf-8" />
  <meta name="viewport" content="width=device-width, initial-scale=1" />
  <title>CP Journey Admin</title>
  <style>
    :root {
      color-scheme: light;
      --bg: #f5f6f8;
      --panel: #ffffff;
      --border: #d7dce2;
      --text: #1f2933;
      --muted: #667085;
      --brand: #0c4a6e;
      --brand-light: #e0f2fe;
      --danger: #b42318;
    }
    * { box-sizing: border-box; }
    body {
      margin: 0;
      background: var(--bg);
      color: var(--text);
      font: 14px/1.45 Arial, Helvetica, sans-serif;
    }
    header {
      background: #0f172a;
      color: #fff;
      padding: 14px 22px;
      display: flex;
      align-items: center;
      justify-content: space-between;
      gap: 18px;
    }
    header h1 { margin: 0; font-size: 18px; font-weight: 700; }
    header form {
      display: flex;
      align-items: center;
      gap: 8px;
      min-width: min(520px, 100%);
    }
    input, select, button {
      border: 1px solid var(--border);
      border-radius: 4px;
      font: inherit;
      min-height: 34px;
    }
    input {
      padding: 7px 9px;
      width: 100%;
    }
    button {
      background: var(--brand);
      border-color: var(--brand);
      color: #fff;
      cursor: pointer;
      font-weight: 700;
      padding: 7px 12px;
      white-space: nowrap;
    }
    main {
      display: grid;
      grid-template-columns: 260px minmax(0, 1fr);
      min-height: calc(100vh - 62px);
    }
    aside {
      background: var(--panel);
      border-right: 1px solid var(--border);
      padding: 18px;
    }
    aside h2, section h2 {
      font-size: 13px;
      letter-spacing: .04em;
      margin: 0 0 12px;
      text-transform: uppercase;
      color: var(--muted);
    }
    #tables {
      display: grid;
      gap: 6px;
    }
    .table-link {
      background: transparent;
      border: 1px solid transparent;
      color: var(--text);
      display: block;
      font-weight: 600;
      padding: 8px 10px;
      text-align: left;
      width: 100%;
    }
    .table-link.active {
      background: var(--brand-light);
      border-color: #bae6fd;
      color: var(--brand);
    }
    section {
      padding: 22px;
      min-width: 0;
    }
    .toolbar {
      align-items: center;
      display: flex;
      justify-content: space-between;
      gap: 12px;
      margin-bottom: 12px;
    }
    .status {
      color: var(--muted);
      margin: 0 0 14px;
    }
    .error { color: var(--danger); }
    .table-wrap {
      background: var(--panel);
      border: 1px solid var(--border);
      border-radius: 6px;
      overflow: auto;
      max-height: calc(100vh - 165px);
    }
    table {
      border-collapse: collapse;
      min-width: 100%;
      white-space: nowrap;
    }
    th, td {
      border-bottom: 1px solid var(--border);
      padding: 8px 10px;
      text-align: left;
      vertical-align: top;
    }
    th {
      background: #f8fafc;
      color: #344054;
      font-size: 12px;
      position: sticky;
      top: 0;
      z-index: 1;
    }
    td {
      max-width: 420px;
      overflow: hidden;
      text-overflow: ellipsis;
    }
    td.clickable-cell {
      cursor: pointer;
    }
    td.clickable-cell:hover {
      background: #f8fafc;
      color: var(--brand);
    }
    code {
      background: #f2f4f7;
      border-radius: 3px;
      padding: 2px 4px;
    }
    dialog {
      border: 1px solid var(--border);
      border-radius: 8px;
      box-shadow: 0 18px 60px rgba(15, 23, 42, .24);
      max-width: min(980px, calc(100vw - 32px));
      padding: 0;
      width: 980px;
    }
    dialog::backdrop {
      background: rgba(15, 23, 42, .45);
    }
    .modal-head {
      align-items: center;
      border-bottom: 1px solid var(--border);
      display: flex;
      justify-content: space-between;
      gap: 12px;
      padding: 14px 16px;
    }
    .modal-head h3 {
      font-size: 15px;
      margin: 0;
      min-width: 0;
      overflow: hidden;
      text-overflow: ellipsis;
      white-space: nowrap;
    }
    .modal-head button {
      min-height: 30px;
      padding: 5px 10px;
    }
    #modal-value {
      background: #0f172a;
      color: #e5e7eb;
      font: 13px/1.55 Consolas, "Liberation Mono", Menlo, monospace;
      margin: 0;
      max-height: min(72vh, 680px);
      overflow: auto;
      padding: 16px;
      white-space: pre-wrap;
      word-break: break-word;
    }
    @media (max-width: 780px) {
      header { align-items: stretch; flex-direction: column; }
      main { grid-template-columns: 1fr; }
      aside { border-right: 0; border-bottom: 1px solid var(--border); }
    }
  </style>
</head>
<body>
  <header>
    <h1>CP Journey Admin</h1>
    <form id="token-form">
      <input id="token" type="password" autocomplete="off" placeholder="ADMIN_TOKEN" />
      <button type="submit">Connect</button>
    </form>
  </header>
  <main>
    <aside>
      <h2>Database tables</h2>
      <div id="tables"></div>
    </aside>
    <section>
      <div class="toolbar">
        <div>
          <h2 id="title">Select a table</h2>
          <p class="status" id="status">Enter the admin token, then choose a table.</p>
        </div>
        <button id="refresh" type="button">Refresh</button>
      </div>
      <div class="table-wrap">
        <table id="rows"></table>
      </div>
    </section>
  </main>
  <dialog id="cell-modal">
    <div class="modal-head">
      <h3 id="modal-title">Value</h3>
      <button id="modal-close" type="button">Close</button>
    </div>
    <pre id="modal-value"></pre>
  </dialog>
  <script>
    const tokenInput = document.querySelector("#token");
    const tokenForm = document.querySelector("#token-form");
    const tablesEl = document.querySelector("#tables");
    const rowsEl = document.querySelector("#rows");
    const titleEl = document.querySelector("#title");
    const statusEl = document.querySelector("#status");
    const refreshEl = document.querySelector("#refresh");
    const modalEl = document.querySelector("#cell-modal");
    const modalTitleEl = document.querySelector("#modal-title");
    const modalValueEl = document.querySelector("#modal-value");
    const modalCloseEl = document.querySelector("#modal-close");
    let activeTable = "";

    tokenInput.value = localStorage.getItem("adminToken") || "";

    tokenForm.addEventListener("submit", async (event) => {
      event.preventDefault();
      localStorage.setItem("adminToken", tokenInput.value);
      await loadTables();
    });

    refreshEl.addEventListener("click", async () => {
      if (activeTable) {
        await loadRows(activeTable);
      } else {
        await loadTables();
      }
    });

    modalCloseEl.addEventListener("click", () => modalEl.close());
    modalEl.addEventListener("click", (event) => {
      if (event.target === modalEl) {
        modalEl.close();
      }
    });

    async function api(path) {
      const response = await fetch(path, {
        headers: { "X-Admin-Token": tokenInput.value }
      });
      const body = await response.json().catch(() => ({}));
      if (!response.ok) {
        throw new Error(body.error || "Request failed");
      }
      return body;
    }

    async function loadTables() {
      try {
        statusEl.textContent = "Loading tables...";
        statusEl.className = "status";
        const body = await api("/admin/api/tables");
        tablesEl.innerHTML = "";
        body.tables.forEach((table) => {
          const button = document.createElement("button");
          button.className = "table-link";
          button.type = "button";
          button.textContent = table.name;
          button.addEventListener("click", () => loadRows(table.name));
          tablesEl.appendChild(button);
        });
        statusEl.textContent = body.tables.length + " tables available.";
      } catch (error) {
        statusEl.textContent = error.message;
        statusEl.className = "status error";
      }
    }

    async function loadRows(tableName) {
      try {
        activeTable = tableName;
        titleEl.textContent = tableName;
        statusEl.textContent = "Loading rows...";
        statusEl.className = "status";
        document.querySelectorAll(".table-link").forEach((button) => {
          button.classList.toggle("active", button.textContent === tableName);
        });
        const body = await api("/admin/api/tables/" + encodeURIComponent(tableName) + "/rows?limit=100");
        renderRows(body.columns, body.rows);
        statusEl.textContent = body.rows.length + " rows shown.";
      } catch (error) {
        statusEl.textContent = error.message;
        statusEl.className = "status error";
      }
    }

    function renderRows(columns, rows) {
      rowsEl.innerHTML = "";
      const thead = document.createElement("thead");
      const headRow = document.createElement("tr");
      columns.forEach((column) => {
        const th = document.createElement("th");
        th.textContent = column;
        headRow.appendChild(th);
      });
      thead.appendChild(headRow);
      rowsEl.appendChild(thead);

      const tbody = document.createElement("tbody");
      rows.forEach((row) => {
        const tr = document.createElement("tr");
        columns.forEach((column) => {
          const td = document.createElement("td");
          const value = row[column];
          td.className = "clickable-cell";
          td.title = "Click to view full value";
          td.textContent = formatCellValue(value, false);
          td.addEventListener("click", () => openCellModal(column, value));
          tr.appendChild(td);
        });
        tbody.appendChild(tr);
      });
      rowsEl.appendChild(tbody);
    }

    function openCellModal(column, value) {
      modalTitleEl.textContent = activeTable + "." + column;
      modalValueEl.textContent = formatCellValue(value, true);
      modalEl.showModal();
    }

    function formatCellValue(value, pretty) {
      if (value === null || value === undefined) {
        return "";
      }
      if (typeof value === "object") {
        return JSON.stringify(value, null, pretty ? 2 : 0);
      }
      return String(value);
    }
  </script>
</body>
</html>`
