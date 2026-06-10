/* ============================================================
   黑名单管理
   ============================================================ */
(function() {
  'use strict';

  let currentPage = 1;
  let currentKeyword = '';

  async function render(container) {
    container.innerHTML = '<div class="loading"><div class="spinner"></div>加载中...</div>';
    await loadList(container, 1);
  }

  async function loadList(container, page) {
    currentPage = page;
    try {
      const params = { page: page, page_size: 20 };
      if (currentKeyword) params.keyword = currentKeyword;
      const result = await api.get('/wechat/users/blacklist/local', params);

      const list = result.data || result.list || result.rows || result.items || [];
      const total = result.total || 0;
      const pages = Math.ceil(total / 20) || 1;

      let html = '';

      // 顶部标题和操作
      html += `
        <div class="page-header">
          <div class="page-title">黑名单</div>
          <div class="page-header-actions">
            <button class="btn btn-outline" id="syncBlacklistBtn">🔄 从微信同步</button>
          </div>
        </div>
        <div class="table-toolbar">
          <div class="search-box search-box-wide">
            <input type="text" id="blacklistSearchInput" placeholder="搜索 OpenID..." value="${Admin.escapeHtml(currentKeyword)}">
            <button class="btn btn-outline" id="searchBtn">搜索</button>
          </div>
        </div>
      `;

      // 表格
      html += '<div class="table-wrapper">';

      // 批量操作栏
      html += `
        <div class="batch-action-bar" id="batchActionBar">
          <span class="batch-count" id="selectedCount"></span>
          <div class="batch-actions">
            <button class="btn btn-primary btn-sm" id="batchUnblacklistBtn">🔓 批量取消拉黑</button>
            <button class="btn btn-text btn-sm" id="cancelBatchBtn">取消选择</button>
          </div>
        </div>
      `;

      // 表格（⚠ 自 2021-12-27 起微信不再返回头像/昵称/性别，已移除这些列）
      html += '<table class="data-table"><thead><tr>';
      html += '<th class="col-checkbox"><input type="checkbox" id="selectAll"></th>';
      html += '<th class="col-num">#</th>';
      html += '<th>OpenID</th>';
      html += '<th>关注状态</th>';
      html += '<th>拉黑时间</th>';
      html += '<th>黑名单状态</th>';
      html += '<th class="col-actions-wide">操作</th>';
      html += '</tr></thead><tbody>';

      if (list.length === 0) {
        html += '<tr><td colspan="7" class="table-empty">暂无黑名单用户数据</td></tr>';
      } else {
        list.forEach((user, idx) => {

          const isSubscribed = user.subscribe_status == 1;
          const subBadge = isSubscribed
            ? '<span class="badge-status badge-success">已关注</span>'
            : '<span class="badge-status badge-danger">未关注</span>';

          const isBlacklisted = user.blacklist_status == 1;
          const statusBadge = isBlacklisted
            ? '<span class="badge-status badge-danger">已拉黑</span>'
            : '<span class="badge-status badge-success">未拉黑</span>';

          const blTime = user.updated_at
            ? Admin.formatTime(typeof user.updated_at === 'number' ? new Date(user.updated_at * 1000).toISOString() : user.updated_at)
            : '-';

          html += '<tr>';
          html += '<td><input type="checkbox" class="user-checkbox" value="' + Admin.escapeHtml(user.openid) + '"></td>';
          html += '<td class="col-num">' + ((currentPage - 1) * 20 + idx + 1) + '</td>';
          html += '<td class="col-openid">' + Admin.escapeHtml(user.openid || '-') + '</td>';
          html += '<td>' + subBadge + '</td>';
          html += '<td>' + blTime + '</td>';
          html += '<td>' + statusBadge + '</td>';
          html += '<td>';
          html += '<div class="table-actions">';
          html += '<button class="btn btn-text btn-sm danger" onclick="window.AdminModule._unblacklistSingle(\'' + Admin.escapeHtml(user.openid) + '\')">取消拉黑</button>';
          html += '</div></td>';
          html += '</tr>';
        });
      }

      html += '</tbody></table>';
      html += '<div class="pagination-bar" id="blPagination">';
      html += '<span class="pagination-info">共 <strong>' + total + '</strong> 条记录</span>';
      html += '<div class="pagination" id="blPaginationBtns"></div>';
      html += '</div></div>'; // close table-wrapper

      container.innerHTML = html;

      // 分页
      const paginationEl = document.getElementById('blPaginationBtns');
      if (paginationEl) {
        Admin.renderPagination(paginationEl, currentPage, pages, total, function(p) {
          loadList(container, p);
        });
      }

      // 搜索
      document.getElementById('searchBtn').addEventListener('click', function() {
        currentKeyword = document.getElementById('blacklistSearchInput').value.trim();
        loadList(container, 1);
      });
      document.getElementById('blacklistSearchInput').addEventListener('keydown', function(e) {
        if (e.key === 'Enter') document.getElementById('searchBtn').click();
      });

      // 同步按钮
      document.getElementById('syncBlacklistBtn').addEventListener('click', function() {
        Admin.confirm({
          text: '将从微信服务器同步黑名单数据，是否继续？',
          confirmText: '开始同步',
          onOk: async function() {
            Admin.showToast('正在同步...', 'info');
            try {
              const result = await api.post('/wechat/users/blacklist/sync');
              const updated = result.synced || 0;
              const totalWechat = result.total_wechat || 0;
              const msg = updated > 0
                ? '同步完成，微信黑名单共 ' + totalWechat + ' 人，已更新 ' + updated + ' 条'
                : '同步完成，微信黑名单共 ' + totalWechat + ' 人，数据已是最新无需更新';
              Admin.showToast(msg);
              loadList(container, currentPage);
            } catch (err) {
              Admin.showToast('同步失败：' + err.message, 'error');
            }
          }
        });
      });

      // ============================================================
      // 复选框联动 + 批量操作栏
      // ============================================================
      const selectAll = document.getElementById('selectAll');
      const batchActionBar = document.getElementById('batchActionBar');
      const selectedCount = document.getElementById('selectedCount');
      const batchUnblacklistBtn = document.getElementById('batchUnblacklistBtn');
      const cancelBatchBtn = document.getElementById('cancelBatchBtn');

      function updateBatchUI() {
        const checkboxes = document.querySelectorAll('.user-checkbox');
        const checked = document.querySelectorAll('.user-checkbox:checked');
        const n = checked.length;

        batchActionBar.classList.toggle('active', n > 0);
        selectedCount.textContent = '已选择 ' + n + ' 个用户';

        selectAll.checked = n > 0 && n === checkboxes.length;
        selectAll.indeterminate = n > 0 && n < checkboxes.length;

        checkboxes.forEach(function(cb) {
          cb.closest('tr').classList.toggle('row-selected', cb.checked);
        });
      }

      selectAll.addEventListener('change', function() {
        document.querySelectorAll('.user-checkbox').forEach(function(cb) { cb.checked = this.checked; }.bind(this));
        updateBatchUI();
      });

      document.querySelectorAll('.user-checkbox').forEach(function(cb) {
        cb.addEventListener('change', updateBatchUI);
      });

      cancelBatchBtn.addEventListener('click', function() {
        selectAll.checked = false;
        document.querySelectorAll('.user-checkbox').forEach(function(cb) { cb.checked = false; });
        updateBatchUI();
      });

      // 批量取消拉黑
      batchUnblacklistBtn.addEventListener('click', function() {
        const selected = Array.from(document.querySelectorAll('.user-checkbox:checked')).map(function(cb) { return cb.value; });
        if (selected.length === 0) {
          Admin.showToast('请先选择用户', 'warning');
          return;
        }

        Admin.confirm({
          text: '确定取消拉黑已选择的 ' + selected.length + ' 个用户？',
          confirmText: '取消拉黑',
          danger: true,
          onOk: async function() {
            try {
              await api.del('/wechat/users/blacklist/batch', { openids: selected });
              Admin.showToast('已取消拉黑 ' + selected.length + ' 个用户');
              loadList(container, currentPage);
            } catch (err) {
              Admin.showToast('操作失败：' + err.message, 'error');
            }
          }
        });
      });

    } catch (err) {
      container.innerHTML = `
        <div class="empty-state">
          <div class="empty-icon">⚠️</div>
          <div class="empty-text">加载黑名单失败：${Admin.escapeHtml(err.message)}</div>
          <button class="btn btn-primary" onclick="AdminModule.render(document.getElementById('pageContent'))">重试</button>
        </div>
      `;
    }
  }

  // ============================================================
  // 单个取消拉黑
  // ============================================================
  async function unblacklistSingle(openid) {
    Admin.confirm({
      text: '确定取消拉黑 ' + openid + ' 吗？',
      confirmText: '取消拉黑',
      danger: true,
      onOk: async function() {
        try {
          await api.del('/wechat/users/blacklist/batch', { openids: [openid] });
          Admin.showToast('已取消拉黑');
          loadList(document.getElementById('pageContent'), currentPage);
        } catch (err) {
          Admin.showToast('操作失败：' + err.message, 'error');
        }
      }
    });
  }

  // ============================================================
  // 暴露模块
  // ============================================================
  window.AdminModule = {
    render: render,
    _unblacklistSingle: unblacklistSingle,
  };
})();
