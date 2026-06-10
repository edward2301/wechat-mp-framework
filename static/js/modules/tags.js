/* ============================================================
   用户标签管理 — 标签→用户联动
   筛选模式 / 管理模式 切换，互不干扰
   ============================================================ */
(function() {
  'use strict';

  let currentTagId = -1;
  let currentPage = 1;
  let cachedTags = [];
  let isManageMode = false;
  const PAGE_SIZE = 20;

  async function render(container) {
    container.innerHTML = Components.loading('加载中...');
    await loadTagsAndTable(container, -1, 1);
  }

  // ─── 加载标签芯片 + 用户表格 ───────────────────────────────
  async function loadTagsAndTable(container, activeTagId, page) {
    isManageMode = false;

    try {
      cachedTags = await fetchTagList();

      // 初始不选中任何标签，由用户手动选择
      currentTagId = activeTagId;
      currentPage = page;

      let html = `
        <div class="page-header">
          <div class="page-title">用户标签</div>
          <div class="page-header-actions">
            <button class="btn btn-outline" id="syncTagsBtn"><span class="icon">🔄</span> 同步标签</button>
            <button class="btn btn-outline" id="manageTagsBtn">管理标签</button>
            <button class="btn btn-primary" id="createTagBtn">+ 新建标签</button>
          </div>
        </div>
        <div class="tag-filter-bar" id="tagFilterBar"></div>
        <div class="table-wrapper" id="tagUserTableWrapper"></div>
      `;

      container.innerHTML = html;

      // 渲染筛选芯片
      renderFilterChips(cachedTags, activeTagId);

      // 加载表格
      await loadUserTable(activeTagId, page);

      // 绑定按钮
      document.getElementById('syncTagsBtn').addEventListener('click', syncTags);
      document.getElementById('createTagBtn').addEventListener('click', showCreate);
      document.getElementById('manageTagsBtn').addEventListener('click', toggleManagePanel);

    } catch (err) {
      container.innerHTML = Components.emptyState('加载标签列表失败：' + err.message, '⚠️', true);
    }
  }

  // ─── 获取标签列表 ─────────────────────────────────────────
  async function fetchTagList() {
    const result = await api.get('/wechat/tags/local');
    return Array.isArray(result) ? result : (result.list || result.data || result.tags || result.rows || []);
  }

  // ─── 同步标签（从微信拉取标签 + 关联关系） ──────────────────
  async function syncTags() {
    const btn = document.getElementById('syncTagsBtn');
    btn.disabled = true;
    btn.innerHTML = '<span class="icon">⏳</span> 同步中...';

    try {
      const result = await api.post('/wechat/tags/reconcile', {});
      Admin.showToast(
        `同步完成：标签 +${result.tags_added || 0}/-${result.tags_removed || 0}，关联关系 +${result.rels_added || 0}/-${result.rels_removed || 0}`
      );
      // 刷新页面
      await loadTagsAndTable(document.getElementById('pageContent'), -1, 1);
    } catch (err) {
      Admin.showToast('同步失败：' + err.message, 'error');
    } finally {
      btn.disabled = false;
      btn.innerHTML = '<span class="icon">🔄</span> 同步标签';
    }
  }

  // ─── 筛选芯片栏 ────────────────────────────────────────────
  function renderFilterChips(tags, activeId) {
    const bar = document.getElementById('tagFilterBar');
    if (!bar) return;

    let html = '';

    tags.forEach(tag => {
      const isActive = (tag.id === activeId) ? ' active' : '';
      html += `<span class="tag-filter-chip${isActive}" data-tag-id="${tag.id}">
        ${Admin.escapeHtml(tag.name)}<span class="tag-count">${tag.count || 0}</span>
      </span>`;
    });

    bar.innerHTML = html;

    bar.querySelectorAll('.tag-filter-chip').forEach(chip => {
      chip.addEventListener('click', function() {
        const tagId = parseInt(this.dataset.tagId);
        if (tagId === currentTagId) return;

        bar.querySelectorAll('.tag-filter-chip').forEach(c => c.classList.remove('active'));
        this.classList.add('active');

        loadUserTable(tagId, 1);
      });
    });
  }

  // ─── 管理模式面板 (内联，不用弹窗) ───────────────────────────
  function toggleManagePanel() {
    const bar = document.getElementById('tagFilterBar');
    const btn = document.getElementById('manageTagsBtn');
    if (!bar || !btn) return;

    if (isManageMode) {
      // 切回筛选模式
      isManageMode = false;
      btn.textContent = '管理标签';
      btn.classList.remove('active');
      renderFilterChips(cachedTags, currentTagId);
    } else {
      // 切到管理模式
      isManageMode = true;
      btn.textContent = '完成管理';
      btn.classList.add('active');
      renderManagePanel(cachedTags);
    }
  }

  function renderManagePanel(tags) {
    const bar = document.getElementById('tagFilterBar');
    if (!bar) return;

    if (!tags || tags.length === 0) {
      bar.innerHTML = '<div class="tag-manage-empty">暂无标签</div>';
      return;
    }

    let html = '';
    tags.forEach(tag => {
      const userCount = tag.count || 0;
      const hasUsers = userCount > 0;
      const actionBtn = hasUsers
        ? `<span class="tag-manage-disabled" title="尚有 ${userCount} 位用户，请先移出">—</span>`
        : `<button class="btn btn-danger btn-sm"
                   data-tag-id="${tag.id}"
                   data-tag-name="${Admin.escapeHtml(tag.name)}"
                   data-tag-count="${userCount}">删除</button>`;

      html += `<div class="tag-manage-row">
        <span class="tag-manage-name">${Admin.escapeHtml(tag.name)}</span>
        <span class="tag-manage-meta">${userCount} 人</span>
        <span class="tag-manage-spacer"></span>
        ${actionBtn}
      </div>`;
    });

    bar.innerHTML = html;

    // 绑定删除按钮
    bar.querySelectorAll('.btn-danger').forEach(btn => {
      btn.addEventListener('click', function() {
        doDeleteTag(
          parseInt(this.dataset.tagId),
          this.dataset.tagName,
          parseInt(this.dataset.tagCount || '0')
        );
      });
    });
  }

  // ─── 执行删除 ──────────────────────────────────────────────
  function doDeleteTag(id, name, count) {
    if (count > 0) {
      Admin.showToast('标签「' + name + '」下尚有 ' + count + ' 位用户，请先将用户移出', 'warning');
      return;
    }

    Admin.confirm({
      text: '确定要删除标签「' + name + '」吗？',
      confirmText: '删除',
      danger: true,
      onOk: async function() {
        try {
          await api.del('/wechat/tags/' + id);
          Admin.showToast('标签已删除');
          // 关闭管理模式，刷新页面
          isManageMode = false;
          loadTagsAndTable(document.getElementById('pageContent'), currentTagId, 1);
        } catch (err) {
          Admin.showToast(err.message, 'error');
        }
      }
    });
  }

  // ─── 加载用户表格 ──────────────────────────────────────────
  async function loadUserTable(tagId, page) {
    currentTagId = tagId;
    currentPage = page;

    const wrapper = document.getElementById('tagUserTableWrapper');
    if (!wrapper) return;

    // 未选中标签时显示提示
    if (tagId < 0) {
      const emptyMsg = cachedTags.length === 0
        ? '暂无标签，请先创建标签'
        : '请选择一个标签查看用户';
      wrapper.innerHTML = '<div class="table-empty">' + emptyMsg + '</div>';
      return;
    }

    wrapper.innerHTML = `<div class="table-status-msg">
      <div class="spinner"></div>加载中...</div>`;

    try {
      const result = await api.get('/wechat/tags/' + tagId + '/users', {
        offset: (page - 1) * PAGE_SIZE,
        limit: PAGE_SIZE
      });
      const list = result.users || result.list || result.data || [];
      const total = result.total || 0;

      renderUserTable(wrapper, list, total, page);
    } catch (err) {
      wrapper.innerHTML = `<div class="table-status-error">
        加载失败：${Admin.escapeHtml(err.message)}</div>`;
    }
  }

  // ─── 渲染用户表格 ──────────────────────────────────────────
  function renderUserTable(container, list, total, page) {
    const pages = Math.ceil(total / PAGE_SIZE) || 1;
    const showActions = currentTagId > 0;  // 只有特定标签下才显示操作列
    const colSpan = showActions ? 4 : 3;

    // 表格（⚠ 自 2021-12-27 起微信不再返回头像/昵称，已移除这些列）
    let html = '<table class="data-table"><thead><tr>';
    html += '<th class="col-num">#</th>';
    html += '<th>OpenID</th>';
    html += '<th>标记时间</th>';
    if (showActions) html += '<th class="col-actions">操作</th>';
    html += '</tr></thead><tbody>';

    if (list.length === 0) {
      html += `<tr><td colspan="${colSpan}" class="table-empty">
        该标签下暂无用户</td></tr>`;
    } else {
      list.forEach((u, idx) => {
        const rowNum = (page - 1) * PAGE_SIZE + idx + 1;
        const openid = u.openid || u.OpenID || '';

        let taggedAt = '-';
        if (u.tagged_at) {
          const d = new Date(u.tagged_at * 1000);
          taggedAt = isNaN(d.getTime()) ? '-' : Admin.formatTime(d.toISOString());
        } else if (u.subscribe_time) {
          const d = new Date(u.subscribe_time * 1000);
          taggedAt = isNaN(d.getTime()) ? '-' : Admin.formatTime(d.toISOString());
        }

        html += `<tr>
          <td class="col-num">${rowNum}</td>
          <td class="col-openid">${Admin.escapeHtml(openid)}</td>
          <td class="col-tagged-at">${taggedAt}</td>`;

        if (showActions) {
          html += `<td class="col-actions">
            <button class="btn btn-sm btn-outline-danger tag-untag-btn"
                    data-openid="${Admin.escapeHtml(openid)}">移除标签</button></td>`;
        }

        html += `</tr>`;
      });
    }

    html += '</tbody></table>';

    html += `<div class="pagination-bar">
      <span class="pagination-info">共 <strong>${total}</strong> 条记录</span>
      <div class="pagination" id="tagUserPaginationBtns"></div>
    </div>`;

    container.innerHTML = html;

    // 绑定分页
    const paginationEl = document.getElementById('tagUserPaginationBtns');
    if (paginationEl) {
      Admin.renderPagination(paginationEl, currentPage, pages, total, (p) => {
        loadUserTable(currentTagId, p);
      });
    }

    // 绑定「移除标签」按钮
    container.querySelectorAll('.tag-untag-btn').forEach(btn => {
      btn.addEventListener('click', function() {
        untagUser(this.dataset.openid);
      });
    });
  }

  // ─── 移除用户标签 ─────────────────────────────────────────
  async function untagUser(openid) {
    if (currentTagId <= 0) return;

    // 先找到当前标签名称
    const tag = cachedTags.find(t => t.id === currentTagId);
    const tagName = tag ? tag.name : '该标签';

    Admin.confirm({
      text: '确定将该用户从「' + tagName + '」中移除吗？',
      confirmText: '移除',
      danger: true,
      onOk: async function() {
        try {
          await api.del('/wechat/tags/batch', {
            openids: [openid],
            tagid: currentTagId
          });
          Admin.showToast('已移除');
          // 刷新标签计数 + 用户表格
          cachedTags = await fetchTagList();
          renderFilterChips(cachedTags, currentTagId);
          loadUserTable(currentTagId, currentPage);
        } catch (err) {
          Admin.showToast('移除失败：' + err.message, 'error');
        }
      }
    });
  }

  // ─── 辅助函数 ─────────────────────────────────────────────
  // ─── 新建标签 ─────────────────────────────────────────────
  function showCreate() {
    const fields = [
      { name: 'name', label: '标签名称', type: 'text', required: true, placeholder: '输入标签名称' },
    ];

    Admin.showModal({
      title: '新建标签',
      body: Admin.buildForm(fields),
      confirmText: '创建',
      onConfirm: async function() {
        const data = Admin.getFormValues(fields);
        if (!data.name) {
          Admin.showToast('请输入标签名称', 'warning');
          return;
        }
        try {
          await api.post('/wechat/tags', data);
          Admin.closeModal();
          Admin.showToast('标签创建成功');
          loadTagsAndTable(document.getElementById('pageContent'), currentTagId, currentPage);
        } catch (err) {
          Admin.showToast(err.message, 'error');
        }
      }
    });
  }

  // ─── 暴露模块 ─────────────────────────────────────────────
  window.AdminModule = {
    render: render,
    _showCreate: showCreate,
    _doDeleteTag: doDeleteTag,
  };
})();
