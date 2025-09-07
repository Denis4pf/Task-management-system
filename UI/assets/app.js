const API = () => document.querySelector("#apiBase").value.trim();

// helpers
const el = (q) => document.querySelector(q);
const els = (q) => document.querySelectorAll(q);

// state
let S = {
  tasks: [],
  page: 1,
  limit: 6,
  total: 0,
  search: "",
  status: "all",
  editing: null,
};

// convert datetime-local to Go expected format
function toGoDate(val) {
  if (!val) return "";
  const d = new Date(val);
  return d.toISOString().slice(0, 16); // YYYY-MM-DDTHH:mm
}

// fetch list
async function loadTasks() {
  const params = new URLSearchParams();
  params.append("page", S.page);
  params.append("limit", S.limit);
  if (S.search) params.append("search", S.search);
  if (S.status !== "all") params.append("status", S.status);

  try {
    const res = await fetch(`${API()}/tasks?${params.toString()}`);
    const data = await res.json();
    S.tasks = data.data || data.tasks || [];
    S.total = (data.pagination && data.pagination.total) || data.total || 0;
    renderTasks();
    renderPager();
  } catch (err) {
    toast("Failed to load tasks", true);
  }
}

// render tasks
function renderTasks() {
  const list = el("#list");
  list.innerHTML = "";
  if (S.tasks.length === 0) {
    list.innerHTML = `<p>No tasks found</p>`;
    return;
  }

  for (const t of S.tasks) {
    const card = document.createElement("div");
    card.className = "card glass";

    let dueClass = "";
    const dueDate = new Date(t.due_date);
    const now = new Date();
    if (t.status === "completed") {
      dueClass = "ok";
    } else if (dueDate < now) {
      dueClass = "bad";
    } else if ((dueDate - now) / (1000 * 60 * 60 * 24) < 2) {
      dueClass = "warn";
    }

    card.innerHTML = `
      <div class="card-head">
        <h3>${t.title}</h3>
        <span class="chip ${dueClass}">${t.status}</span>
      </div>
      <div class="card-body">
        <p>${t.description || ""}</p>
        <small>Due: ${dueDate.toLocaleString()}</small>
      </div>
      <div class="card-actions">
        <button class="btn" onclick="editTask('${t.id}')">Edit</button>
        <button class="btn bad" onclick="deleteTask('${t.id}')">Delete</button>
      </div>
    `;
    list.appendChild(card);
  }
}

// pager
function renderPager() {
  const totalPages = Math.ceil(S.total / S.limit) || 1;
  el("#pageInfo").textContent = `Page ${S.page} of ${totalPages} (${S.total} items)`;
}

// load single
async function editTask(id) {
  const r = await fetch(`${API()}/tasks/${id}`);
  const t = await r.json();

  S.editing = t;
  el("#modalTitle").textContent = "Edit Task";
  el("#title").value = t.title;
  el("#status").value = t.status;
  el("#desc").value = t.description || "";
  el("#due").value = t.due_date
    ? new Date(t.due_date).toISOString().slice(0, 16)
    : "";

  showModal();
}

// create/update
async function saveTask(e) {
  e.preventDefault();

  const title = el("#title").value.trim();
  const dueVal = el("#due").value;
  if (!title || !dueVal) {
    toast("Title and Due Date are required", true);
    return;
  }

  const task = {
    title,
    status: el("#status").value,
    description: el("#desc").value.trim(),
    due_date: toGoDate(dueVal),
  };

  let url = `${API()}/tasks`;
  let method = "POST";
  if (S.editing) {
    url = `${API()}/tasks/${S.editing.id}`;
    method = "PUT";
  }

  try {
    const r = await fetch(url, {
      method,
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify(task),
    });

    if (r.ok) {
      toast("Saved!");
      closeModal();
      S.editing = null;
      loadTasks();
    } else {
      const err = await r.json();
      toast("Error: " + (err.error || "Failed"), true);
    }
  } catch (err) {
    toast("Network error", true);
  }
}

// delete
async function deleteTask(id) {
  if (!confirm("Delete this task?")) return;

  try {
    const r = await fetch(`${API()}/tasks/${id}`, { method: "DELETE" });
    if (r.ok) {
      toast("Deleted!");
      loadTasks();
    } else {
      toast("Delete failed", true);
    }
  } catch {
    toast("Delete failed", true);
  }
}

// modal controls
function showModal() {
  el("#modal").style.display = "flex";
}
function closeModal() {
  el("#modal").style.display = "none";
  el("#form").reset();
  S.editing = null;
}

// toast
function toast(msg, bad) {
  const t = el("#toast");
  t.textContent = msg;
  t.className = "toast " + (bad ? "bad" : "ok");
  t.classList.add("show");
  setTimeout(() => t.classList.remove("show"), 2000);
}

// events
el("#form").addEventListener("submit", saveTask);
el("#cancel").addEventListener("click", closeModal);
el("#close").addEventListener("click", closeModal);
el("#new").addEventListener("click", () => {
  el("#modalTitle").textContent = "New Task";
  S.editing = null;
  showModal();
});
el("#refresh").addEventListener("click", loadTasks);
el("#search").addEventListener("input", (e) => {
  S.search = e.target.value;
  S.page = 1;
  loadTasks();
});
els(".seg-btn").forEach((b) =>
  b.addEventListener("click", () => {
    els(".seg-btn").forEach((x) => x.classList.remove("active"));
    b.classList.add("active");
    S.status = b.dataset.status;
    S.page = 1;
    loadTasks();
  })
);
el("#prev").addEventListener("click", () => {
  if (S.page > 1) {
    S.page--;
    loadTasks();
  }
});
el("#next").addEventListener("click", () => {
  const totalPages = Math.ceil(S.total / S.limit);
  if (S.page < totalPages) {
    S.page++;
    loadTasks();
  }
});

// init
document.addEventListener("DOMContentLoaded", () => {
  el("#year").textContent = new Date().getFullYear();
  loadTasks();
});
