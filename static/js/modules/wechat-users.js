/* ============================================================
   微信用户管理
   ============================================================ */
(function() {
  'use strict';

  // ============================================================
  // 常量
  // ============================================================
  const PAGE_SIZE = 20;
  const MAX_PAGE_SIZE = 100;
  const WS_REFRESH_DELAY = 2000; // WebSocket 事件后刷新延迟（ms）
  const BATCH_OP_DELAY = 600;    // 批量操作间隔（ms，避免微信频率限制）

  let currentPage = 1;
  let currentKeyword = '';
  let currentFilters = {
    subscribe_status: -1,
    blacklist_status: -1,
    tag_id: 0,
  };
  // 缓存标签列表供筛选下拉使用
  let cachedTags = [];
  // WebSocket 订阅（共享连接）
  let wsOffFns = [];
  let cancelled = false;  // 导航离开时置 true，阻止异步回调操作旧 DOM

  // 关注状态选项
  const SUBSCRIBE_OPTIONS = [
    { value: -1, label: '全部' },
    { value: 1, label: '已关注' },
    { value: 0, label: '未关注' },
  ];

  // 黑名单状态选项
  const BLACKLIST_OPTIONS = [
    { value: -1, label: '全部' },
    { value: 1, label: '已拉黑' },
    { value: 0, label: '未拉黑' },
  ];

  async function render(container) {
    cancelled = false;
    container.innerHTML = `<div class="loading"><div class="spinner"></div>加载中...</div>`;

    // 启动 WebSocket 实时推送（共享连接，仅订阅 user_subscribe / user_unsubscribe）
    startWebSocket(container);

    // 加载标签列表供筛选下拉使用
    try {
      const tagsResult = await api.get('/wechat/tags/local');
      cachedTags = Array.isArray(tagsResult) ? tagsResult : (tagsResult.tags || tagsResult.list || []);
    } catch (_) {
      cachedTags = [];
    }
    await loadList(container, 1);
  }

  // ============================================================
  // WebSocket 实时推送（共享连接，仅订阅 user_subscribe / user_unsubscribe）
  // ============================================================
  function startWebSocket(container) {
    stopWebSocket();
    var handler = function(data, raw) { handleWSMessage(raw, container); };
    wsOffFns = [
      WSShared.on('user_subscribe', handler),
      WSShared.on('user_unsubscribe', handler)
    ];
  }

  function stopWebSocket() {
    wsOffFns.forEach(function(off) { off(); });
    wsOffFns = [];
  }

  // 处理 WebSocket 消息
  function handleWSMessage(msg, container) {
    switch (msg.type) {
      case 'user_subscribe':
        Admin.showToast('新用户关注: ' + (msg.data && msg.data.openid ? msg.data.openid.substring(0, 18) + '...' : '未知'), 'success');
        // 延迟刷新列表，给后端同步留时间
        setTimeout(function() {
          if (!cancelled) loadList(container, currentPage);
        }, WS_REFRESH_DELAY);
        break;

      case 'user_unsubscribe':
        Admin.showToast('用户取关: ' + (msg.data && msg.data.openid ? msg.data.openid.substring(0, 18) + '...' : '未知'), 'warning');
        setTimeout(function() {
          if (!cancelled) loadList(container, currentPage);
        }, WS_REFRESH_DELAY);
        break;

      default:
        // 其他 ws 消息（sparkline 等）忽略
        break;
    }
  }

  async function loadList(container, page) {
    currentPage = page;
    try {
      const params = { page: page, page_size: PAGE_SIZE };
      if (currentKeyword) params.keyword = currentKeyword;
      if (currentFilters.subscribe_status >= 0) params.subscribe_status = currentFilters.subscribe_status;
      if (currentFilters.blacklist_status >= 0) params.blacklist_status = currentFilters.blacklist_status;
      if (currentFilters.tag_id > 0) params.tag_id = currentFilters.tag_id;
      const result = await api.get('/wechat/users/local', params);

      const list = result.list || result.data || result.rows || result.items || [];
      const total = result.total || result.count || result.total_count || 0;
      const pages = Math.ceil(total / PAGE_SIZE) || 1;

      let html = '';

      // 工具栏
      html += `
        <div class="page-header">
          <div class="page-title">微信用户</div>
          <button class="btn btn-outline" id="batchSyncBtn">🔄 增量同步</button>
        </div>
        <div class="table-toolbar">
          <div class="search-box search-box-narrow">
            <input type="text" id="openidSearchInput" placeholder="搜索 OpenID / 备注..." value="${Admin.escapeHtml(currentKeyword)}">
            <button class="btn btn-outline" id="searchBtn">搜索</button>
          </div>
          <div class="filter-group">
            <select id="filterSubscribe" class="filter-select">
              ${SUBSCRIBE_OPTIONS.map(opt =>
                `<option value="${opt.value}" ${currentFilters.subscribe_status === opt.value ? 'selected' : ''}>${opt.label}</option>`
              ).join('')}
            </select>
            <select id="filterBlacklist" class="filter-select">
              ${BLACKLIST_OPTIONS.map(opt =>
                `<option value="${opt.value}" ${currentFilters.blacklist_status === opt.value ? 'selected' : ''}>${opt.label}</option>`
              ).join('')}
            </select>
            <select id="filterTag" class="filter-select">
              <option value="0" ${currentFilters.tag_id === 0 ? 'selected' : ''}>全部标签</option>
              ${cachedTags.map(t =>
                `<option value="${t.id}" ${currentFilters.tag_id === t.id ? 'selected' : ''}>${Admin.escapeHtml(t.name)}</option>`
              ).join('')}
            </select>
          </div>
        </div>
      `;

      // 表格卡片（包含批量操作栏和表格）
      html += `<div class="table-wrapper">`;

      // 批量操作栏（内嵌于 table-wrapper，默认隐藏）
      html += `
        <div class="batch-action-bar" id="batchActionBar">
          <span class="batch-count" id="selectedCount"></span>
          <div class="batch-actions">
            <button class="btn btn-primary btn-sm" id="batchTagBtn">🏷 管理标签</button>
            <button class="btn btn-primary btn-sm" id="batchBlacklistBtn">🚫 管理黑名单</button>
            <button class="btn btn-text btn-sm" id="cancelBatchBtn">取消选择</button>
          </div>
        </div>
      `;

      // 表格（⚠ 自 2021-12-27 起微信不再返回头像/昵称/性别/地区，已移除这些列）
      html += `<table class="data-table"><thead><tr>`;
      html += `<th class="col-checkbox"><input type="checkbox" id="selectAll"></th><th class="col-num">#</th><th>OpenID</th><th>关注时间</th><th>备注</th><th>关注状态</th><th>黑名单</th><th class="col-actions-wide">操作</th>`;
      html += `</tr></thead><tbody>`;

      if (list.length === 0) {
        html += `<tr><td colspan="8" class="table-empty">暂无微信用户数据</td></tr>`;
      } else {
        list.forEach((user, idx) => {
          const subscribeTime = user.subscribe_time
            ? Admin.formatTime(typeof user.subscribe_time === 'number' ? new Date(user.subscribe_time * 1000).toISOString() : user.subscribe_time)
            : '-';

          const isSubscribed = user.subscribe_status == 1;
          const subBadge = isSubscribed
            ? '<span class="badge-status badge-success">已关注</span>'
            : '<span class="badge-status badge-danger">未关注</span>';

          const isBlacklisted = user.blacklist_status == 1;
          const blBadge = isBlacklisted
            ? '<span class="badge-status badge-danger">已拉黑</span>'
            : '<span class="badge-status">未拉黑</span>';

          html += `<tr>
            <td><input type="checkbox" class="user-checkbox" value="${Admin.escapeHtml(user.openid)}"></td>
            <td class="col-num">${(currentPage - 1) * PAGE_SIZE + idx + 1}</td>
            <td class="col-openid">${Admin.escapeHtml(user.openid || '-')}</td>
            <td>${subscribeTime}</td>
            <td>${Admin.escapeHtml(user.remark || '-')}</td>
            <td>${subBadge}</td>
            <td>${blBadge}</td>
            <td>
              <div class="table-actions">
                <button class="btn btn-text btn-sm" onclick="window.AdminModule._showDetail('${Admin.escapeHtml(user.openid)}')">详情</button>
                <button class="btn btn-text btn-sm" onclick="window.AdminModule._showRemark('${Admin.escapeHtml(user.openid)}')">备注</button>
                <button class="btn btn-text btn-sm" onclick="window.AdminModule._syncUser('${Admin.escapeHtml(user.openid)}')">同步</button>
              </div>
            </td>
          </tr>`;
        });
      }

      html += `</tbody></table>`;
      html += `<div class="pagination-bar" id="wxUserPagination">
        <span class="pagination-info">共 <strong>${total}</strong> 条记录</span>
        <div class="pagination" id="wxUserPaginationBtns"></div>
      </div></div>`; // close table-wrapper

      container.innerHTML = html;

      // 分页
      const paginationEl = document.getElementById('wxUserPaginationBtns');
      if (paginationEl) {
        Admin.renderPagination(paginationEl, currentPage, pages, total, (p) => {
          loadList(container, p);
        });
      }

      // 搜索
      document.getElementById('searchBtn').addEventListener('click', function() {
        currentKeyword = document.getElementById('openidSearchInput').value.trim();
        loadList(container, 1);
      });
      document.getElementById('openidSearchInput').addEventListener('keydown', function(e) {
        if (e.key === 'Enter') document.getElementById('searchBtn').click();
      });

      // ============================================================
      // 筛选控件联动
      // ============================================================
      document.getElementById('filterSubscribe').addEventListener('change', function() {
        currentFilters.subscribe_status = parseInt(this.value);
        loadList(container, 1);
      });
      document.getElementById('filterBlacklist').addEventListener('change', function() {
        currentFilters.blacklist_status = parseInt(this.value);
        loadList(container, 1);
      });
      document.getElementById('filterTag').addEventListener('change', function() {
        currentFilters.tag_id = parseInt(this.value);
        loadList(container, 1);
      });

      // ============================================================
      // 复选框联动 + 批量操作栏
      // ============================================================
      const selectAll = document.getElementById('selectAll');
      const batchActionBar = document.getElementById('batchActionBar');
      const selectedCount = document.getElementById('selectedCount');
      const batchTagBtn = document.getElementById('batchTagBtn');
      const batchBlacklistBtn = document.getElementById('batchBlacklistBtn');
      const cancelBatchBtn = document.getElementById('cancelBatchBtn');

      function updateBatchUI() {
        const checkboxes = document.querySelectorAll('.user-checkbox');
        const checked = document.querySelectorAll('.user-checkbox:checked');
        const n = checked.length;

        // 切换列表栏显示
        batchActionBar.classList.toggle('active', n > 0);
        selectedCount.textContent = '已选择 ' + n + ' 个用户';

        // 更新全选复选框状态
        selectAll.checked = n > 0 && n === checkboxes.length;
        selectAll.indeterminate = n > 0 && n < checkboxes.length;

        // 行高亮
        checkboxes.forEach(cb => {
          cb.closest('tr').classList.toggle('row-selected', cb.checked);
        });
      }

      if (selectAll) {
        selectAll.addEventListener('change', function() {
          document.querySelectorAll('.user-checkbox').forEach(cb => { cb.checked = this.checked; });
          updateBatchUI();
        });
      }

      document.querySelectorAll('.user-checkbox').forEach(cb => {
        cb.addEventListener('change', updateBatchUI);
      });

      // 取消选择
      cancelBatchBtn.addEventListener('click', function() {
        selectAll.checked = false;
        document.querySelectorAll('.user-checkbox').forEach(cb => { cb.checked = false; });
        updateBatchUI();
      });

      // 管理标签（统一入口）
      batchTagBtn.addEventListener('click', function() {
        showTagManager(container);
      });

      // 管理黑名单（统一入口）
      batchBlacklistBtn.addEventListener('click', function() {
        showBlacklistManager(container);
      });

      // 增量同步
      document.getElementById('batchSyncBtn').addEventListener('click', function() {
        Admin.confirm({
          text: '将从微信服务器增量同步用户数据（仅处理新增和取关用户），消耗少量 API 调用。全量同步由定时任务每日凌晨自动执行。',
          confirmText: '开始增量同步',
          onOk: async function() {
            Admin.showToast('开始增量同步...', 'info');
            try {
              const res = await api.post('/wechat/users/sync/incremental');
              const data = res.data || res;
              Admin.showToast(`增量同步完成：新增 ${data.new_count} 人，取关 ${data.unsub_count} 人，消耗 ${data.api_calls} 次 API 调用`);
              loadList(container, currentPage);
            } catch (err) {
              Admin.showToast('增量同步失败：' + err.message, 'error');
            }
          }
        });
      });

    } catch (err) {
      container.innerHTML = `
        <div class="empty-state">
          <div class="empty-icon">⚠️</div>
          <div class="empty-text">加载微信用户列表失败：${Admin.escapeHtml(err.message)}</div>
          <button class="btn btn-primary" onclick="AdminModule.render(document.getElementById('pageContent'))">重试</button>
        </div>
      `;
    }
  }

  // ============================================================
  // 关注来源映射（微信官方 subscribe_scene 枚举值）
  // ============================================================
  const SCENE_MAP = {
    'ADD_SCENE_SEARCH': '公众号搜索',
    'ADD_SCENE_ACCOUNT_MIGRATION': '公众号迁移',
    'ADD_SCENE_PROFILE_CARD': '名片分享',
    'ADD_SCENE_QR_CODE': '扫描二维码',
    'ADD_SCENE_PROFILE_LINK': '图文页内名称点击',
    'ADD_SCENE_PROFILE_ITEM': '图文页右上角菜单',
    'ADD_SCENE_PAID': '支付后关注',
    'ADD_SCENE_WECHAT_ADVERTISEMENT': '微信广告',
    'ADD_SCENE_REPRINT': '他人转载',
    'ADD_SCENE_LIVESTREAM': '视频号直播',
    'ADD_SCENE_CHANNELS': '视频号',
    'ADD_SCENE_OTHERS': '其他',
  };

  // ============================================================
  // 用户详情（⚠ 自 2021-12-27 起微信不再返回头像/昵称/性别/地区/语言，已移除这些字段）
  // ============================================================
  async function showDetail(openid) {
    try {
      const [user, tagsResult] = await Promise.all([
        api.get('/wechat/users/local/' + openid),
        api.get('/wechat/tags/local').catch(() => null),
      ]);

      const subscribeTime = user.subscribe_time
        ? Admin.formatTime(typeof user.subscribe_time === 'number' ? new Date(user.subscribe_time * 1000).toISOString() : user.subscribe_time)
        : '-';

      const unsubscribeTime = user.unsubscribe_time
        ? Admin.formatTime(typeof user.unsubscribe_time === 'number' ? new Date(user.unsubscribe_time * 1000).toISOString() : user.unsubscribe_time)
        : '-';

      // 关注来源中文映射
      const sceneLabel = SCENE_MAP[user.source] || user.source || '-';

      // 标签 ID → 名称映射
      let tagLabel = '-';
      if (user.tagid_list && user.tagid_list.length) {
        const tags = tagsResult || [];
        const tagMap = {};
        tags.forEach(t => { tagMap[t.id] = t.name; });
        tagLabel = user.tagid_list.map(tid => tagMap[tid] || ('标签' + tid)).join(', ');
      }

      const rows = [
        { label: 'OpenID', value: user.openid },
        { label: 'UnionID', value: user.unionid || '-' },
        { label: '关注状态', value: user.subscribe_status == 1 ? '已关注' : '未关注' },
        { label: '关注时间', value: subscribeTime },
        { label: '取关时间', value: user.subscribe_status == 0 ? unsubscribeTime : '-' },
        { label: '关注来源', value: sceneLabel },
        { label: '黑名单', value: user.blacklist_status == 1 ? '已拉黑' : '未拉黑' },
        { label: '备注', value: user.remark || '-' },
        { label: '标签', value: tagLabel },
        { label: '二维码场景(scene_str)', value: user.qr_scene_str || '-' },
      ];
      let bodyHtml = '';
      rows.forEach(r => {
        bodyHtml += `<div class="detail-row">
          <span class="detail-label">${Admin.escapeHtml(r.label)}</span>
          <span class="detail-value">${Admin.escapeHtml(String(r.value))}</span>
        </div>`;
      });

      Admin.showDrawer({
        title: '用户详情 - ' + user.openid,
        body: bodyHtml,
      });
    } catch (err) {
      Admin.showToast('获取用户详情失败：' + err.message, 'error');
    }
  }

  // ============================================================
  // 编辑备注
  // ============================================================
  function showRemark(openid) {
    const fields = [
      { name: 'remark', label: '备注名称', type: 'text', required: true, placeholder: '输入备注名称' },
    ];

    Admin.showModal({
      title: '设置备注',
      body: Admin.buildForm(fields),
      confirmText: '保存',
      onConfirm: async function() {
        const data = Admin.getFormValues(fields);
        if (!data.remark) {
          Admin.showToast('请输入备注名称', 'warning');
          return;
        }
        try {
          await api.put('/wechat/users/' + openid + '/remark', data);
          Admin.closeModal();
          Admin.showToast('备注更新成功');
          loadList(document.getElementById('pageContent'), currentPage);
        } catch (err) {
          Admin.showToast(err.message, 'error');
        }
      }
    });
  }

  // ============================================================
  // 同步单个用户
  // ============================================================
  async function syncUser(openid) {
    Admin.showToast('正在同步...', 'info');
    try {
      await api.post('/wechat/users/' + openid + '/sync');
      Admin.showToast('同步成功');
      loadList(document.getElementById('pageContent'), currentPage);
    } catch (err) {
      Admin.showToast('同步失败：' + err.message, 'error');
    }
  }

  // ============================================================
  // 标签管理（统一打标签 / 取消标签）
  // ============================================================
  async function showTagManager(container) {
    const selected = Array.from(document.querySelectorAll('.user-checkbox:checked')).map(cb => cb.value);
    if (selected.length === 0) {
      Admin.showToast('请先选择用户', 'warning');
      return;
    }

    try {
      const tagsResult = await api.get('/wechat/tags/local');
      const tagList = Array.isArray(tagsResult) ? tagsResult : (tagsResult.tags || tagsResult.list || []);
      if (tagList.length === 0) {
        Admin.showToast('暂无可用的标签，请先去「用户标签」创建', 'warning');
        return;
      }

      // 每个标签三种状态，用 Map 跟踪：'none' | 'add' | 'remove'
      const tagStates = new Map();
      tagList.forEach(t => tagStates.set(t.id, 'none'));

      function renderTagChips() {
        const grid = document.getElementById('tagChipGrid');
        if (!grid) return;
        let html = '';
        tagList.forEach(t => {
          const state = tagStates.get(t.id);
          let cls = '';
          let icon = '';
          if (state === 'add') {
            cls = 'add';
            icon = '➕ ';
          } else if (state === 'remove') {
            cls = 'remove';
            icon = '➖ ';
          }
          html += `<span class="tag-select-chip ${cls}" data-tag-id="${t.id}">${icon}${Admin.escapeHtml(t.name)}</span>`;
        });
        grid.innerHTML = html;

        // 绑定点击事件
        grid.querySelectorAll('.tag-select-chip').forEach(chip => {
          chip.addEventListener('click', function() {
            const tagId = parseInt(this.dataset.tagId);
            const current = tagStates.get(tagId);
            // 循环：none → add → remove → none
            const next = current === 'none' ? 'add' : (current === 'add' ? 'remove' : 'none');
            tagStates.set(tagId, next);
            renderTagChips();
            updateSummary();
          });
        });
        updateSummary();
      }

      function updateSummary() {
        const summaryEl = document.getElementById('tagOpSummary');
        if (!summaryEl) return;
        const addTags = tagList.filter(t => tagStates.get(t.id) === 'add').map(t => t.name);
        const removeTags = tagList.filter(t => tagStates.get(t.id) === 'remove').map(t => t.name);
        if (addTags.length === 0 && removeTags.length === 0) {
          summaryEl.innerHTML = '<span class="batch-summary-hint">点击标签切换操作：➕ 添加 / ➖ 移除 / 不操作</span>';
        } else {
          let lines = [];
          if (addTags.length) lines.push(`➕ 为 <strong>${selected.length}</strong> 个用户<b>添加</b>标签：${addTags.join('、')}`);
          if (removeTags.length) lines.push(`➖ 为 <strong>${selected.length}</strong> 个用户<b>移除</b>标签：${removeTags.join('、')}`);
          summaryEl.innerHTML = lines.join('<br>');
        }
      }

      const bodyHtml = `
        <div class="tag-select-hint">
          已选择 <strong>${selected.length}</strong> 个用户 — 点击标签切换操作
        </div>
        <div class="tag-select-grid" id="tagChipGrid"></div>
        <div class="batch-summary" id="tagOpSummary"></div>
      `;

      Admin.showModal({
        title: '管理标签',
        body: bodyHtml,
        confirmText: '确认',
        onConfirm: async function() {
          const addOps = tagList.filter(t => tagStates.get(t.id) === 'add').map(t => t.id);
          const removeOps = tagList.filter(t => tagStates.get(t.id) === 'remove').map(t => t.id);

          if (addOps.length === 0 && removeOps.length === 0) {
            Admin.showToast('请选择要操作的标签', 'warning');
            return;
          }

          const confirmBtn = document.getElementById('modalConfirmBtn');
          if (confirmBtn) {
            confirmBtn.disabled = true;
            confirmBtn.textContent = '处理中...';
          }

          try {
            const totalOps = addOps.length + removeOps.length;
            const sleep = ms => new Promise(r => setTimeout(r, ms));

            // 串行执行，每次间隔避免微信频率限制
            for (let i = 0; i < addOps.length; i++) {
              if (confirmBtn) confirmBtn.textContent = `添加 ${i + 1}/${totalOps}...`;
              await api.post('/wechat/tags/batch', { openids: selected, tagid: addOps[i] });
              if (i < totalOps - 1) await sleep(BATCH_OP_DELAY);
            }
            for (let i = 0; i < removeOps.length; i++) {
              if (confirmBtn) confirmBtn.textContent = `移除 ${i + 1}/${totalOps}...`;
              await api.del('/wechat/tags/batch', { openids: selected, tagid: removeOps[i] });
              if (i < totalOps - 1) await sleep(BATCH_OP_DELAY);
            }

            Admin.closeModal();
            const tips = [];
            if (addOps.length) tips.push(addOps.length + ' 个标签添加');
            if (removeOps.length) tips.push(removeOps.length + ' 个标签移除');
            Admin.showToast('操作成功：' + tips.join('，'));
            loadList(container, currentPage);
          } catch (err) {
            Admin.showToast('操作失败：' + err.message, 'error');
          }
        },
        onOpen: function() {
          renderTagChips();
        }
      });

    } catch (err) {
      Admin.showToast('获取标签列表失败：' + err.message, 'error');
    }
  }

  // ============================================================
  // 黑名单管理（批量拉黑 / 取消拉黑）
  // ============================================================
  async function showBlacklistManager(container) {
    const selected = Array.from(document.querySelectorAll('.user-checkbox:checked')).map(cb => cb.value);
    if (selected.length === 0) {
      Admin.showToast('请先选择用户', 'warning');
      return;
    }

    let op = ''; // 'add' | 'remove'

    function updateUI() {
      const summaryEl = document.getElementById('blOpSummary');
      const addChip = document.getElementById('blAddChip');
      const removeChip = document.getElementById('blRemoveChip');

      addChip.classList.toggle('add', op === 'add');
      removeChip.classList.toggle('remove', op === 'remove');

      if (op === 'add') {
        summaryEl.innerHTML = '⬛ 将为 <strong>' + selected.length + '</strong> 个用户<b>添加到黑名单</b>';
      } else if (op === 'remove') {
        summaryEl.innerHTML = '🟩 将为 <strong>' + selected.length + '</strong> 个用户<b>移出黑名单</b>';
      } else {
        summaryEl.innerHTML = '<span class="batch-summary-hint">点击下方选项选择操作：拉黑 / 取消拉黑</span>';
      }
    }

    const bodyHtml = `
      <div class="tag-select-hint">
        已选择 <strong>${selected.length}</strong> 个用户 — 选择操作
      </div>
      <div class="u-flex-16 u-flex-justify-center">
        <span class="tag-select-chip" id="blAddChip">⬛ 拉黑</span>
        <span class="tag-select-chip" id="blRemoveChip">🟩 取消拉黑</span>
      </div>
      <div class="batch-summary" id="blOpSummary">
        <span class="batch-summary-hint">点击下方选项选择操作：拉黑 / 取消拉黑</span>
      </div>
    `;

    Admin.showModal({
      title: '管理黑名单',
      body: bodyHtml,
      confirmText: '确认',
      onConfirm: async function() {
        if (!op) {
          Admin.showToast('请选择操作（拉黑 / 取消拉黑）', 'warning');
          return;
        }

        const confirmBtn = document.getElementById('modalConfirmBtn');
        if (confirmBtn) {
          confirmBtn.disabled = true;
          confirmBtn.textContent = '处理中...';
        }

        try {
          if (op === 'add') {
            await api.post('/wechat/users/blacklist/batch', { openids: selected });
            Admin.closeModal();
            Admin.showToast('已拉黑 ' + selected.length + ' 个用户');
          } else {
            await api.del('/wechat/users/blacklist/batch', { openids: selected });
            Admin.closeModal();
            Admin.showToast('已取消拉黑 ' + selected.length + ' 个用户');
          }
          loadList(container, currentPage);
        } catch (err) {
          Admin.showToast('操作失败：' + err.message, 'error');
          if (confirmBtn) {
            confirmBtn.disabled = false;
            confirmBtn.textContent = '确认';
          }
        }
      },
      onOpen: function() {
        updateUI();

        document.getElementById('blAddChip').addEventListener('click', function() {
          op = op === 'add' ? '' : 'add';
          updateUI();
        });
        document.getElementById('blRemoveChip').addEventListener('click', function() {
          op = op === 'remove' ? '' : 'remove';
          updateUI();
        });
      }
    });
  }

  // ============================================================
  // 暴露模块
  // ============================================================
  function cleanup() {
    cancelled = true;
    stopWebSocket();
  }

  window.AdminModule = {
    render: render,
    cleanup: cleanup,
    _showDetail: showDetail,
    _showRemark: showRemark,
    _syncUser: syncUser,
  };
})();
