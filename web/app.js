(() => {
  const STORAGE_TOKEN = "pa_web_token";
  const STORAGE_PHONE = "pa_web_phone";
  const STORAGE_API = "pa_web_api_base";
  const AUTOSAVE_MS = 600;
  const DEFAULT_PORTS = { RDP: 3389, VNC: 5900, SSH: 22 };

  const $ = (id) => document.getElementById(id);

  const state = {
    token: localStorage.getItem(STORAGE_TOKEN) || "",
    phone: localStorage.getItem(STORAGE_PHONE) || "",
    apiBase: localStorage.getItem(STORAGE_API) || "",
    filter: "all",
    tab: "memos",
    opsSub: "rd",
    histTool: "",
    editing: null,
    dirty: false,
    saving: false,
    pendingSave: false,
    saveTimer: null,
    aiAction: "general",
    aiMessages: [],
    aiBusy: false,
  };

  function apiBase() {
    if (state.apiBase) return state.apiBase.replace(/\/$/, "");
    if (location.protocol === "file:") return "http://127.0.0.1:8080";
    const port = location.port;
    if (port === "8080" || port === "" || port === "80" || port === "443") return "";
    return "http://127.0.0.1:8080";
  }

  async function api(path, options = {}) {
    const headers = {
      "Content-Type": "application/json",
      ...(options.headers || {}),
    };
    if (state.token) headers.Authorization = `Bearer ${state.token}`;
    const res = await fetch(`${apiBase()}${path}`, { ...options, headers });
    const data = await res.json().catch(() => ({}));
    if (res.status === 401 && !options.skipAuthRedirect) {
      logout();
      setLoginMsg("登录已过期，请重新登录");
      throw new Error(data.message || "unauthorized");
    }
    if (!res.ok || (data.code !== undefined && data.code !== 0)) {
      throw new Error(data.message || res.statusText || "请求失败");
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
    if (state.tab === "ops") switchOpsSub(state.opsSub);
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
  function setRdMsg(text, ok = false) {
    const el = $("rd-msg");
    el.textContent = text || "";
    el.className = "msg" + (ok ? " ok" : "");
  }
  function setHistMsg(text, ok = false) {
    const el = $("hist-msg");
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

  async function loadMemos() {
    setListMsg("加载中…");
    try {
      const q =
        state.filter === "all" ? "" : `?filter=${encodeURIComponent(state.filter)}`;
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
      await api(`/api/v1/memos/${encodeURIComponent(id)}/complete`, { method: "PATCH" });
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
      if (memo && memo.id) openEditor(memo.id);
      else loadMemos();
    } catch (e) {
      setListMsg(e.message);
    }
  }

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
    state.saveTimer = setTimeout(() => saveEditor(false), AUTOSAVE_MS);
  }

  async function saveEditor(force) {
    if (!state.editing) return;
    if (!force && !state.dirty) return;
    if (state.saving) {
      state.pendingSave = true;
      return;
    }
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
    state.pendingSave = false;
    setSaveStatus("保存中…");
    try {
      const res = await api(`/api/v1/memos/${encodeURIComponent(state.editing.id)}`, {
        method: "PATCH",
        body: JSON.stringify({ title, content, tag, completed, starred }),
      });
      state.editing = res.data || state.editing;
      if (!state.pendingSave) {
        state.dirty = false;
        setSaveStatus("已保存");
      }
      setEditMsg("");
    } catch (e) {
      setSaveStatus("保存失败");
      setEditMsg(e.message);
    } finally {
      state.saving = false;
      if (state.pendingSave && state.editing) {
        state.pendingSave = false;
        await saveEditor(true);
      }
    }
  }

  async function leaveEditor() {
    clearSaveTimer();
    if (state.dirty && state.editing) await saveEditor(true);
    state.editing = null;
    state.dirty = false;
    showShell("memos");
  }

  async function toggleEditorStar() {
    if (!state.editing) return;
    state.editing.starred = !state.editing.starred;
    updateStarButton(state.editing.starred);
    state.dirty = true;
    await saveEditor(true);
  }

  async function deleteEditing() {
    if (!state.editing) return;
    if (!confirm("确定删除这条备忘录？此操作不可恢复。")) return;
    clearSaveTimer();
    try {
      await api(`/api/v1/memos/${encodeURIComponent(state.editing.id)}`, { method: "DELETE" });
      state.editing = null;
      state.dirty = false;
      showShell("memos");
    } catch (e) {
      setEditMsg(e.message);
    }
  }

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
    state.aiMessages.forEach((m) => {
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
        body: JSON.stringify({ messages: state.aiMessages, action: state.aiAction }),
      });
      const reply = (res.data && res.data.reply) || "";
      state.aiMessages.push({ role: "assistant", content: reply || "（空回复）" });
      renderAiMessages();
      if (res.data && res.data.mock) {
        $("ai-hint").textContent =
          "当前为演示模式（未配置 AI_API_KEY）。配置后将调用真实模型。";
      } else if (res.data && res.data.model) {
        $("ai-hint").textContent = "模型：" + res.data.model;
      } else $("ai-hint").textContent = "";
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
    const title = content.trim().split(/\n/)[0].slice(0, 40) || "AI 回复";
    try {
      const res = await api("/api/v1/memos", {
        method: "POST",
        body: JSON.stringify({ title, content, tag: "AI" }),
      });
      const memo = res.data;
      setAiMsg("已写入备忘录", true);
      if (memo && memo.id) openEditor(memo.id);
    } catch (e) {
      setAiMsg(e.message);
    }
  }

  // —— Ops ——

  function switchOpsSub(sub) {
    state.opsSub = sub || "rd";
    document.querySelectorAll(".ops-sub").forEach((btn) => {
      btn.classList.toggle("active", btn.dataset.ops === state.opsSub);
    });
    $("ops-rd").classList.toggle("hidden", state.opsSub !== "rd");
    $("ops-history").classList.toggle("hidden", state.opsSub !== "history");
    if (state.opsSub === "rd") loadRdProfiles();
    if (state.opsSub === "history") loadHistory();
  }

  async function loadRdProfiles() {
    setRdMsg("加载中…");
    try {
      const res = await api("/api/v1/ops/remote-desktop");
      const list = res.data || [];
      renderRdList(list);
      setRdMsg(list.length ? "" : "暂无远程桌面配置");
    } catch (e) {
      setRdMsg(e.message);
    }
  }

  function renderRdList(list) {
    const ul = $("rd-list");
    ul.innerHTML = "";
    for (const p of list) {
      const li = document.createElement("li");
      li.className = "ops-item";
      const title = document.createElement("div");
      title.className = "ops-item-title";
      title.textContent = p.name || "(未命名)";
      const meta = document.createElement("div");
      meta.className = "ops-item-meta";
      meta.textContent = [
        p.protocol,
        `${p.host || ""}:${p.port || ""}`,
        p.connect_mode || "external",
        p.username,
      ]
        .filter(Boolean)
        .join(" · ");
      const actions = document.createElement("div");
      actions.className = "ops-item-actions";
      const btnOpen = document.createElement("button");
      btnOpen.type = "button";
      btnOpen.className = "btn primary sm";
      btnOpen.textContent = "连接";
      btnOpen.addEventListener("click", () => openRdProfile(p));
      const btnEdit = document.createElement("button");
      btnEdit.type = "button";
      btnEdit.className = "btn secondary sm";
      btnEdit.textContent = "编辑";
      btnEdit.addEventListener("click", () => showRdForm(p));
      const btnDel = document.createElement("button");
      btnDel.type = "button";
      btnDel.className = "btn danger sm";
      btnDel.textContent = "删除";
      btnDel.addEventListener("click", () => deleteRdProfile(p.id));
      actions.append(btnOpen, btnEdit, btnDel);
      li.append(title, meta, actions);
      ul.appendChild(li);
    }
  }

  function openRdProfile(p) {
    const mode = p.connect_mode || "external";
    if (mode === "gateway") {
      if (!p.gateway_url) {
        setRdMsg("网关模式需要填写 gateway_url");
        return;
      }
      let parsedUrl = null;
      try {
        parsedUrl = new URL(p.gateway_url);
      } catch (_) {}
      if (!parsedUrl || (parsedUrl.protocol !== "http:" && parsedUrl.protocol !== "https:")) {
        setRdMsg("网关 URL 必须以 http:// 或 https:// 开头");
        return;
      }
      window.open(parsedUrl.toString(), "_blank", "noopener,noreferrer");
      return;
    }
    if (mode === "native") {
      setRdMsg("native 模式需主机 Agent，Web 端仅管理配置");
      return;
    }
    const proto = (p.protocol || "RDP").toUpperCase();
    const host = p.host || "";
    const port = p.port || DEFAULT_PORTS[proto] || 3389;
    const user = p.username || "";
    let url = "";
    if (proto === "SSH") {
      url = user ? `ssh://${encodeURIComponent(user)}@${host}:${port}` : `ssh://${host}:${port}`;
    } else if (proto === "VNC") {
      url = `vnc://${host}:${port}`;
    } else {
      url = user
        ? `rdp://${encodeURIComponent(user)}@${host}:${port}`
        : `rdp://${host}:${port}`;
    }
    window.location.href = url;
    setRdMsg("已尝试唤起系统客户端：" + url, true);
  }

  function showRdForm(profile) {
    $("form-rd").classList.remove("hidden");
    if (profile) {
      $("rd-form-title").textContent = "编辑远程桌面";
      $("rd-id").value = profile.id || "";
      $("rd-name").value = profile.name || "";
      $("rd-protocol").value = profile.protocol || "RDP";
      $("rd-port").value = profile.port || DEFAULT_PORTS[profile.protocol] || 3389;
      $("rd-host").value = profile.host || "";
      $("rd-username").value = profile.username || "";
      $("rd-mode").value = profile.connect_mode || "external";
      $("rd-gateway").value = profile.gateway_url || "";
      $("rd-note").value = profile.note || "";
    } else {
      $("rd-form-title").textContent = "新建远程桌面";
      $("rd-id").value = "";
      $("rd-name").value = "";
      $("rd-protocol").value = "RDP";
      $("rd-port").value = 3389;
      $("rd-host").value = "";
      $("rd-username").value = "";
      $("rd-mode").value = "external";
      $("rd-gateway").value = "";
      $("rd-note").value = "";
    }
    $("rd-name").focus();
  }

  function hideRdForm() {
    $("form-rd").classList.add("hidden");
  }

  async function submitRdForm(ev) {
    ev.preventDefault();
    const id = $("rd-id").value.trim();
    const body = {
      name: $("rd-name").value.trim(),
      protocol: $("rd-protocol").value,
      host: $("rd-host").value.trim(),
      port: parseInt($("rd-port").value, 10) || 0,
      username: $("rd-username").value.trim(),
      note: $("rd-note").value.trim(),
      connect_mode: $("rd-mode").value,
      gateway_url: $("rd-gateway").value.trim(),
    };
    if (!body.name) {
      setRdMsg("名称必填");
      return;
    }
    if (body.connect_mode === "gateway") {
      if (!body.gateway_url) {
        setRdMsg("网关模式需要填写网关 URL");
        return;
      }
    } else if (!body.host) {
      setRdMsg("非网关模式主机必填");
      return;
    }
    try {
      if (id) {
        await api(`/api/v1/ops/remote-desktop/${encodeURIComponent(id)}`, {
          method: "PUT",
          body: JSON.stringify(body),
        });
      } else {
        await api("/api/v1/ops/remote-desktop", {
          method: "POST",
          body: JSON.stringify(body),
        });
      }
      hideRdForm();
      setRdMsg("已保存", true);
      loadRdProfiles();
    } catch (e) {
      setRdMsg(e.message);
    }
  }

  async function deleteRdProfile(id) {
    if (!confirm("确定删除该配置？")) return;
    try {
      await api(`/api/v1/ops/remote-desktop/${encodeURIComponent(id)}`, {
        method: "DELETE",
      });
      loadRdProfiles();
    } catch (e) {
      setRdMsg(e.message);
    }
  }

  async function loadHistory() {
    setHistMsg("加载中…");
    try {
      const q = state.histTool
        ? `?tool=${encodeURIComponent(state.histTool)}&limit=50`
        : "?limit=50";
      const res = await api(`/api/v1/ops/history${q}`);
      const list = res.data || [];
      renderHistory(list);
      setHistMsg(list.length ? "" : "暂无历史记录（由移动端探测工具上传）");
    } catch (e) {
      setHistMsg(e.message);
    }
  }

  function renderHistory(list) {
    const ul = $("hist-list");
    ul.innerHTML = "";
    for (const h of list) {
      const li = document.createElement("li");
      li.className = "ops-item";
      const title = document.createElement("div");
      title.className = "ops-item-title";
      title.textContent = `${h.tool || "tool"} · ${h.target || "-"}`;
      const meta = document.createElement("div");
      meta.className = "ops-item-meta";
      meta.textContent = [h.summary, formatTime(h.created_at)].filter(Boolean).join(" · ");
      if (h.detail) {
        const detail = document.createElement("pre");
        detail.className = "ops-detail";
        detail.textContent =
          h.detail.length > 400 ? h.detail.slice(0, 400) + "…" : h.detail;
        li.append(title, meta, detail);
      } else {
        li.append(title, meta);
      }
      const actions = document.createElement("div");
      actions.className = "ops-item-actions";
      const btnDel = document.createElement("button");
      btnDel.type = "button";
      btnDel.className = "btn danger sm";
      btnDel.textContent = "删除";
      btnDel.addEventListener("click", () => deleteHistory(h.id));
      actions.appendChild(btnDel);
      li.appendChild(actions);
      ul.appendChild(li);
    }
  }

  async function deleteHistory(id) {
    if (!confirm("删除这条历史？")) return;
    try {
      await api(`/api/v1/ops/history/${encodeURIComponent(id)}`, { method: "DELETE" });
      loadHistory();
    } catch (e) {
      setHistMsg(e.message);
    }
  }

  // events
  $("btn-send").addEventListener("click", sendCode);
  $("btn-login").addEventListener("click", login);
  $("btn-logout").addEventListener("click", logout);
  $("btn-refresh").addEventListener("click", loadMemos);
  $("form-create").addEventListener("submit", createMemo);
  $("btn-back").addEventListener("click", leaveEditor);
  $("btn-star").addEventListener("click", toggleEditorStar);
  $("btn-delete").addEventListener("click", deleteEditing);
  ["edit-title", "edit-content", "edit-tag"].forEach((id) => {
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
      document.querySelectorAll(".chip[data-filter]").forEach((b) => b.classList.remove("active"));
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

  document.querySelectorAll(".ops-sub").forEach((btn) => {
    btn.addEventListener("click", () => switchOpsSub(btn.dataset.ops));
  });
  $("btn-rd-new").addEventListener("click", () => showRdForm(null));
  $("btn-rd-cancel").addEventListener("click", hideRdForm);
  $("form-rd").addEventListener("submit", submitRdForm);
  $("rd-protocol").addEventListener("change", () => {
    const proto = $("rd-protocol").value;
    if (DEFAULT_PORTS[proto]) $("rd-port").value = DEFAULT_PORTS[proto];
  });
  $("btn-hist-refresh").addEventListener("click", loadHistory);
  document.querySelectorAll(".hist-chip").forEach((btn) => {
    btn.addEventListener("click", () => {
      document.querySelectorAll(".hist-chip").forEach((b) => b.classList.remove("active"));
      btn.classList.add("active");
      state.histTool = btn.dataset.tool || "";
      loadHistory();
    });
  });

  $("btn-settings").addEventListener("click", () => {
    $("api-base").value = state.apiBase || apiBase() || "http://127.0.0.1:8080";
    $("dlg-settings").showModal();
  });
  $("dlg-settings")
    .querySelector("form")
    .addEventListener("submit", () => {
      state.apiBase = $("api-base").value.trim().replace(/\/$/, "");
      if (state.apiBase) localStorage.setItem(STORAGE_API, state.apiBase);
      else localStorage.removeItem(STORAGE_API);
      if (state.token) {
        if (state.editing) openEditor(state.editing.id);
        else showShell(state.tab);
      } else setLoginMsg("API 地址已更新", true);
    });

  if (state.token) showShell("memos");
  else showLogin();
})();
