(() => {
  const STORAGE_TOKEN = "pa_web_token";
  const STORAGE_PHONE = "pa_web_phone";
  const STORAGE_API = "pa_web_api_base";
  const AUTOSAVE_MS = 600;

  const $ = (id) => document.getElementById(id);

  const state = {
    token: localStorage.getItem(STORAGE_TOKEN) || "",
    phone: localStorage.getItem(STORAGE_PHONE) || "",
    apiBase: localStorage.getItem(STORAGE_API) || "",
    filter: "all",
    tab: "memos",
    editing: null,
    dirty: false,
    saving: false,
    saveTimer: null,
    aiAction: "general",
    aiMessages: [], // { role, content } for API (user/assistant only)
    aiBusy: false,
  };

  function apiBase() {
    if (state.apiBase) return state.apiBase.replace(/\/$/, "");
    if (location.protocol === "file:") {
      return "http://127.0.0.1:8080";
    }
    const port = location.port;
    if (port === "8080" || port === "" || port === "80" || port === "443") {
      return "";
    }
    return "http://127.0.0.1:8080";
  }

  async function api(path, options = {}) {
    const headers = {
      "Content-Type": "application/json",
      ...(options.headers || {}),
    };
    if (state.token) headers.Authorization = `Bearer ${state.token}`;
    const res = await fetch(`${apiBase()}${path}`, {
      ...options,
      headers,
    });
    const data = await res.json().catch(() => ({}));
    if (res.status === 401 && !options.skipAuthRedirect) {
      logout();
      setLoginMsg("登录已过期，请重新登录");
      throw new Error(data.message || "unauthorized");
    }
    if (!res.ok || (data.code !== undefined && data.code !== 0)) {
      const msg = data.message || res.statusText || "请求失败";
      throw new Error(msg);
    }
    return data;
  }

  function hideAllViews() {
    $("view-login").classList.add("hidden");
    $("view-shell").classList.add("hidden");
    $("view-editor").classList.add("hidden");
  }

  function showLogin() {
    hideAllViews();
    $("view-login").classList.remove("hidden");
  }

  function showShell(tab) {
    hideAllViews();
    $("view-shell").classList.remove("hidden");
    $("user-phone").textContent = state.phone || "";
    if (tab) state.tab = tab;
    switchTab(state.tab);
    loadMembership();
  }

  function switchTab(tab) {
    state.tab = tab || "memos";
    document.querySelectorAll(".nav-tab").forEach((btn) => {
      btn.classList.toggle("active", btn.dataset.tab === state.tab);
    });
    $("tab-memos").classList.toggle("hidden", state.tab !== "memos");
    $("tab-ai").classList.toggle("hidden", state.tab !== "ai");
    $("tab-ops").classList.toggle("hidden", state.tab !== "ops");
    if (state.tab === "memos") loadMemos();
    if (state.tab === "ai") renderAiMessages();
  }

  function setLoginMsg(text, ok = false) {
    const el = $("login-msg");
    el.textContent = text || "";
    el.className = "msg" + (ok ? " ok" : "");
  }

  function setListMsg(text, ok = false) {
    const el = $("list-msg");
    el.textContent = text || "";
    el.className = "msg" + (ok ? " ok" : "");
  }

  function setEditMsg(text, ok = false) {
    const el = $("edit-msg");
    el.textContent = text || "";
    el.className = "msg" + (ok ? " ok" : "");
  }

  function setAiMsg(text, ok = false) {
    const el = $("ai-msg");
    el.textContent = text || "";
    el.className = "msg" + (ok ? " ok" : "");
  }

  function setSaveStatus(text) {
    $("save-status").textContent = text || "";
  }

  async function sendCode() {
    const phone = $("phone").value.trim();
    if (!phone) return setLoginMsg("请输入手机号");
    $("btn-send").disabled = true;
    try {
      await api("/api/v1/auth/send-code", {
        method: "POST",
        body: JSON.stringify({ phone }),
        skipAuthRedirect: true,
      });
      setLoginMsg("验证码已发送（mock 请看后端日志）", true);
    } catch (e) {
      setLoginMsg(e.message);
    } finally {
      $("btn-send").disabled = false;
    }
  }

  async function login() {
    const phone = $("phone").value.trim();
    const code = $("code").value.trim();
    if (!phone || !code) return setLoginMsg("请输入手机号和验证码");
    $("btn-login").disabled = true;
    try {
      const res = await api("/api/v1/auth/login", {
        method: "POST",
        body: JSON.stringify({ phone, code }),
        skipAuthRedirect: true,
      });
      state.token = res.data.token;
      state.phone = res.data.phone || phone;
      localStorage.setItem(STORAGE_TOKEN, state.token);
      localStorage.setItem(STORAGE_PHONE, state.phone);
      setLoginMsg("登录成功", true);
      showShell("memos");
    } catch (e) {
      setLoginMsg(e.message);
    } finally {
      $("btn-login").disabled = false;
    }
  }

  function logout() {
    clearSaveTimer();
    state.token = "";
    state.phone = "";
    state.editing = null;
    state.dirty = false;
    state.aiMessages = [];
    localStorage.removeItem(STORAGE_TOKEN);
    localStorage.removeItem(STORAGE_PHONE);
    showLogin();
  }

  async function loadMembership() {
    try {
      const res = await api("/api/v1/membership");
      const st = res.data || {};
      const badge = $("member-badge");
      const tier = st.tier || "free";
      badge.textContent = st.active ? `${tier} · 有效` : tier;
      badge.className = "badge" + (st.active ? " pro" : "");
    } catch {
      $("member-badge").textContent = "";
    }
  }

  // —— Memos ——

  async function loadMemos() {
    setListMsg("加载中…");
    try {
      const q =
        state.filter === "all"
          ? ""
          : `?filter=${encodeURIComponent(state.filter)}`;
      const res = await api(`/api/v1/memos${q}`);
      const list = res.data || [];
      renderMemos(list);
      setListMsg(list.length ? "" : "暂无备忘录");
    } catch (e) {
      setListMsg(e.message);
    }
  }

  function formatTime(raw) {
    return (raw || "").toString().slice(0, 19).replace("T", " ");
  }

  function renderMemos(list) {
    const ul = $("memo-list");
    ul.innerHTML = "";
    for (const m of list) {
      const li = document.createElement("li");
      li.className = "memo-item" + (m.completed ? " done" : "");

      li.innerHTML = `
        <input type="checkbox" class="check" ${m.completed ? "checked" : ""} />
        <div class="body">
          <div class="title"></div>
          <div class="meta"></div>
          <div class="content"></div>
        </div>
        <button type="button" class="star-btn" title="星标"></button>`;

      const checkbox = li.querySelector(".check");
      const starBtn = li.querySelector(".star-btn");
      starBtn.textContent = m.starred ? "★" : "☆";
      starBtn.classList.toggle("on", !!m.starred);

      li.querySelector(".title").textContent = m.title || "(无标题)";
      li.querySelector(".meta").textContent = [m.tag, formatTime(m.updated_at || m.created_at)]
        .filter(Boolean)
        .join(" · ");
      li.querySelector(".content").textContent = m.content || "";

      checkbox.addEventListener("click", (ev) => ev.stopPropagation());
      checkbox.addEventListener("change", () => toggleComplete(m.id));

      starBtn.addEventListener("click", (ev) => {
        ev.stopPropagation();
        toggleStar(m.id, !m.starred);
      });

      li.addEventListener("click", () => openEditor(m.id));
      ul.appendChild(li);
    }
  }

  async function toggleComplete(id) {
    try {
      await api(`/api/v1/memos/${encodeURIComponent(id)}/complete`, {
        method: "PATCH",
      });
      loadMemos();
    } catch (e) {
      setListMsg(e.message);
      loadMemos();
    }
  }

  async function toggleStar(id, starred) {
    try {
      await api(`/api/v1/memos/${encodeURIComponent(id)}`, {
        method: "PATCH",
        body: JSON.stringify({ starred }),
      });
      loadMemos();
    } catch (e) {
      setListMsg(e.message);
    }
  }

  async function createMemo(ev) {
    ev.preventDefault();
    const title = $("new-title").value.trim();
    if (!title) return;
    try {
      const res = await api("/api/v1/memos", {
        method: "POST",
        body: JSON.stringify({ title, content: "", tag: "" }),
      });
      $("new-title").value = "";
      const memo = res.data;
      if (memo && memo.id) {
        openEditor(memo.id);
      } else {
        loadMemos();
      }
    } catch (e) {
      setListMsg(e.message);
    }
  }

  // —— Editor ——

  function clearSaveTimer() {
    if (state.saveTimer) {
      clearTimeout(state.saveTimer);
      state.saveTimer = null;
    }
  }

  async function openEditor(id) {
    clearSaveTimer();
    setEditMsg("");
    setSaveStatus("加载中…");
    try {
      const res = await api(`/api/v1/memos/${encodeURIComponent(id)}`);
      const m = res.data;
      if (!m) throw new Error("not found");
      state.editing = m;
      state.dirty = false;

      $("edit-title").value = m.title || "";
      $("edit-content").value = m.content || "";
      $("edit-tag").value = m.tag || "";
      $("edit-completed").checked = !!m.completed;
      updateStarButton(!!m.starred);

      hideAllViews();
      $("view-editor").classList.remove("hidden");
      setSaveStatus("已同步");
      $("edit-title").focus();
    } catch (e) {
      setListMsg(e.message);
      showShell("memos");
    }
  }

  function updateStarButton(starred) {
    const btn = $("btn-star");
    btn.textContent = starred ? "★" : "☆";
    btn.title = starred ? "取消星标" : "加星标";
  }

  function scheduleSave() {
    if (!state.editing) return;
    state.dirty = true;
    setSaveStatus("未保存");
    clearSaveTimer();
    state.saveTimer = setTimeout(() => {
      saveEditor(false);
    }, AUTOSAVE_MS);
  }

  async function saveEditor(force) {
    if (!state.editing) return;
    if (!force && !state.dirty) return;
    if (state.saving) return;

    const title = $("edit-title").value.trim();
    const content = $("edit-content").value;
    const tag = $("edit-tag").value.trim();
    const completed = $("edit-completed").checked;
    const starred = state.editing.starred;

    if (!title) {
      setSaveStatus("标题不能为空");
      return;
    }

    state.saving = true;
    setSaveStatus("保存中…");
    try {
      const res = await api(`/api/v1/memos/${encodeURIComponent(state.editing.id)}`, {
        method: "PATCH",
        body: JSON.stringify({ title, content, tag, completed, starred }),
      });
      state.editing = res.data || state.editing;
      state.dirty = false;
      setSaveStatus("已保存");
      setEditMsg("");
    } catch (e) {
      setSaveStatus("保存失败");
      setEditMsg(e.message);
    } finally {
      state.saving = false;
    }
  }

  async function leaveEditor() {
    clearSaveTimer();
    if (state.dirty && state.editing) {
      await saveEditor(true);
    }
    state.editing = null;
    state.dirty = false;
    showShell("memos");
  }

  async function toggleEditorStar() {
    if (!state.editing) return;
    const next = !state.editing.starred;
    state.editing.starred = next;
    updateStarButton(next);
    state.dirty = true;
    await saveEditor(true);
  }

  async function deleteEditing() {
    if (!state.editing) return;
    if (!confirm("确定删除这条备忘录？此操作不可恢复。")) return;
    clearSaveTimer();
    try {
      await api(`/api/v1/memos/${encodeURIComponent(state.editing.id)}`, {
        method: "DELETE",
      });
      state.editing = null;
      state.dirty = false;
      showShell("memos");
    } catch (e) {
      setEditMsg(e.message);
    }
  }

  // —— AI ——

  function setAiAction(action) {
    state.aiAction = action || "general";
    document.querySelectorAll(".action-chip").forEach((btn) => {
      btn.classList.toggle("active", btn.dataset.action === state.aiAction);
    });
  }

  function renderAiMessages() {
    const box = $("ai-messages");
    box.innerHTML = "";
    if (!state.aiMessages.length) {
      const empty = document.createElement("div");
      empty.className = "muted";
      empty.style.textAlign = "center";
      empty.style.margin = "auto";
      empty.textContent = "开始对话。可切换「总结 / 润色 / 生成待办」快捷动作。";
      box.appendChild(empty);
      return;
    }
    state.aiMessages.forEach((m, idx) => {
      const div = document.createElement("div");
      div.className = "ai-bubble " + (m.role === "user" ? "user" : "assistant");
      const text = document.createElement("div");
      text.textContent = m.content;
      div.appendChild(text);
      if (m.role === "assistant") {
        const row = document.createElement("div");
        row.className = "ai-actions-row";
        const btn = document.createElement("button");
        btn.type = "button";
        btn.className = "btn secondary sm";
        btn.textContent = "写入备忘录";
        btn.addEventListener("click", () => saveReplyAsMemo(m.content));
        row.appendChild(btn);
        div.appendChild(row);
      }
      box.appendChild(div);
    });
    box.scrollTop = box.scrollHeight;
  }

  async function sendAi(ev) {
    if (ev) ev.preventDefault();
    if (state.aiBusy) return;
    const input = $("ai-input");
    const text = input.value.trim();
    if (!text) return;

    state.aiMessages.push({ role: "user", content: text });
    input.value = "";
    renderAiMessages();
    setAiMsg("");
    state.aiBusy = true;
    $("btn-ai-send").disabled = true;

    try {
      const res = await api("/api/v1/ai/chat", {
        method: "POST",
        body: JSON.stringify({
          messages: state.aiMessages,
          action: state.aiAction,
        }),
      });
      const reply = (res.data && res.data.reply) || "";
      const isMock = res.data && res.data.mock;
      state.aiMessages.push({ role: "assistant", content: reply || "（空回复）" });
      renderAiMessages();
      if (isMock) {
        $("ai-hint").textContent =
          "当前为演示模式（未配置 AI_API_KEY）。配置后将调用真实模型。";
      } else if (res.data && res.data.model) {
        $("ai-hint").textContent = "模型：" + res.data.model;
      } else {
        $("ai-hint").textContent = "";
      }
    } catch (e) {
      state.aiMessages.pop();
      renderAiMessages();
      setAiMsg(e.message);
    } finally {
      state.aiBusy = false;
      $("btn-ai-send").disabled = false;
      input.focus();
    }
  }

  function clearAi() {
    if (state.aiMessages.length && !confirm("清空当前对话？")) return;
    state.aiMessages = [];
    setAiMsg("");
    $("ai-hint").textContent = "";
    renderAiMessages();
  }

  async function saveReplyAsMemo(content) {
    const title =
      content.trim().split(/\n/)[0].slice(0, 40) || "AI 回复";
    try {
      const res = await api("/api/v1/memos", {
        method: "POST",
        body: JSON.stringify({
          title,
          content: content,
          tag: "AI",
        }),
      });
      const memo = res.data;
      setAiMsg("已写入备忘录", true);
      if (memo && memo.id) {
        openEditor(memo.id);
      }
    } catch (e) {
      setAiMsg(e.message);
    }
  }

  // —— events ——

  $("btn-send").addEventListener("click", sendCode);
  $("btn-login").addEventListener("click", login);
  $("btn-logout").addEventListener("click", logout);
  $("btn-refresh").addEventListener("click", loadMemos);
  $("form-create").addEventListener("submit", createMemo);

  $("btn-back").addEventListener("click", leaveEditor);
  $("btn-star").addEventListener("click", toggleEditorStar);
  $("btn-delete").addEventListener("click", deleteEditing);

  $["edit-title", "edit-content", "edit-tag"].forEach((id) => {
    $(id).addEventListener("input", scheduleSave);
  });
  $("edit-completed").addEventListener("change", () => {
    state.dirty = true;
    saveEditor(true);
  });

  document.querySelectorAll(".nav-tab").forEach((btn) => {
    btn.addEventListener("click", () => switchTab(btn.dataset.tab));
  });

  document.querySelectorAll(".chip[data-filter]").forEach((btn) => {
    btn.addEventListener("click", () => {
      document
        .querySelectorAll(".chip[data-filter]")
        .forEach((b) => b.classList.remove("active"));
      btn.classList.add("active");
      state.filter = btn.dataset.filter || "all";
      loadMemos();
    });
  });

  document.querySelectorAll(".action-chip").forEach((btn) => {
    btn.addEventListener("click", () => setAiAction(btn.dataset.action));
  });
  $("form-ai").addEventListener("submit", sendAi);
  $("btn-ai-clear").addEventListener("click", clearAi);
  $("ai-input").addEventListener("keydown", (ev) => {
    if (ev.key === "Enter" && !ev.shiftKey) {
      ev.preventDefault();
      sendAi();
    }
  });

  $("btn-settings").addEventListener("click", () => {
    $("api-base").value = state.apiBase || apiBase() || "http://127.0.0.1:8080";
    $("dlg-settings").showModal();
  });
  $("dlg-settings")
    .querySelector("form")
    .addEventListener("submit", () => {
      state.apiBase = $("api-base").value.trim().replace(/\/$/, "");
      if (state.apiBase) {
        localStorage.setItem(STORAGE_API, state.apiBase);
      } else {
        localStorage.removeItem(STORAGE_API);
      }
      if (state.token) {
        if (state.editing) {
          openEditor(state.editing.id);
        } else {
          showShell(state.tab);
        }
      } else {
        setLoginMsg("API 地址已更新", true);
      }
    });

  // boot
  if (state.token) showShell("memos");
  else showLogin();
})();
