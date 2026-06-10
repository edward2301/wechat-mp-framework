/* ============================================================
   发布管理模块 — 完整版
   功能：统计看板 / 状态筛选 / 发布列表 / 提交发布 / 详情 /
         自动轮询发布中状态 / 批量操作
   ============================================================ */

(function() {

  var currentPage = 1;
  var searchKeyword = '';
  var statusFilter = ''; // '' / 'published' / 'publishing' / 'failed'
  var publishFormLoading = false;
  var pollingTimer = null; // 发布中状态自动轮询定时器

  // ============================================================
  // 渲染入口
  // ============================================================
  function render(container) {
    container.innerHTML = `
      <div class="page-header">
        <h2 class="page-title">发布管理</h2>
      </div>

      <!-- 统计看板 -->
      <div class="stats-row" style="display:grid;grid-template-columns:repeat(4,1fr);gap:12px;margin-bottom:16px;">
        <div class="stat-card" style="background:#f0fdf4;border:1px solid #bbf7d0;border-radius:8px;padding:14px 16px;">
          <div style="font-size:12px;color:#16a34a;">总发布</div>
          <div style="font-size:24px;font-weight:700;color:#15803d;margin-top:2px;" id="statTotal">-</div>
        </div>
        <div class="stat-card" style="background:#f0fdf4;border:1px solid #bbf7d0;border-radius:8px;padding:14px 16px;">
          <div style="font-size:12px;color:#16a34a;">已发布</div>
          <div style="font-size:24px;font-weight:700;color:#15803d;margin-top:2px;" id="statPublished">-</div>
        </div>
        <div class="stat-card" style="background:#fffbeb;border:1px solid #fde68a;border-radius:8px;padding:14px 16px;">
          <div style="font-size:12px;color:#d97706;">发布中</div>
          <div style="font-size:24px;font-weight:700;color:#b45309;margin-top:2px;" id="statPublishing">-</div>
        </div>
        <div class="stat-card" style="background:#fef2f2;border:1px solid #fecaca;border-radius:8px;padding:14px 16px;">
          <div style="font-size:12px;color:#dc2626;">失败</div>
          <div style="font-size:24px;font-weight:700;color:#b91c1c;margin-top:2px;" id="statFailed">-</div>
        </div>
      </div>

      <!-- 工具栏：筛选 + 搜索 + 操作 -->
      <div class="media-toolbar">
        <div class="media-toolbar-left">
          <!-- 状态筛选标签 -->
          <div class="filter-tabs" style="display:flex;gap:4px;margin-right:12px;">
            <button class="filter-tab active" data-filter="">全部</button>
            <button class="filter-tab" data-filter="published">已发布</button>
            <button class="filter-tab" data-filter="publishing">发布中</button>
            <button class="filter-tab" data-filter="failed">失败</button>
          </div>
          <div class="search-field">
            <div class="search-input-wrap">
              <svg class="search-icon" width="20" height="20" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round"><circle cx="11" cy="11" r="8"/><line x1="21" y1="21" x2="16.65" y2="16.65"/></svg>
              <input type="text" id="publishSearchInput" class="search-input" placeholder="搜索标题/发布ID..." autocomplete="off">
            </div>
            <button class="btn btn-primary btn-sm" id="publishSearchBtn">搜索</button>
            <button class="btn btn-outline btn-sm" id="publishClearSearchBtn" style="display:none;">清除</button>
          </div>
        </div>
        <div class="media-toolbar-right" style="display:flex;gap:8px;align-items:center;">
          <span id="refreshHint" style="font-size:12px;color:#999;"></span>
          <button class="btn btn-outline btn-sm" id="publishRefreshBtn" title="刷新列表">🔄 刷新</button>
          <button class="btn btn-primary btn-sm" id="publishSubmitBtn">📡 提交发布</button>
        </div>
      </div>

      <!-- 正在发布中的提示横幅 -->
      <div id="publishingBanner" class="u-hidden" style="background:#fffbeb;border:1px solid #fde68a;border-radius:8px;padding:10px 16px;margin-bottom:12px;display:flex;align-items:center;gap:10px;font-size:13px;color:#92400e;">
        <span style="display:inline-block;width:8px;height:8px;background:#f59e0b;border-radius:50%;animation:pulse 1.5s infinite;"></span>
        <span>有发布任务正在处理中，系统每 8 秒自动刷新状态</span>
        <button class="btn btn-text btn-sm" style="margin-left:auto;color:#d97706;" id="stopPollingBtn">停止自动刷新</button>
      </div>

      <!-- 列表 -->
      <div id="publishListContainer">${Components.loading('加载中...')}</div>
      <div class="pagination-bar u-hidden" id="publishPaginationBar">
        <span class="pagination-info">共 <strong id="publishPaginationTotal">0</strong> 条</span>
        <div class="pagination" id="publishPagination"></div>
      </div>

      <!-- 提交发布弹窗 -->
      <div class="modal-overlay u-hidden" id="publishSubmitModal">
        <div class="modal modal-news">
          <div class="modal-header">
            <h3>📡 提交草稿发布</h3>
            <button class="modal-close" id="publishSubmitClose">×</button>
          </div>
          <div class="modal-body" id="publishSubmitBody">
            <p class="news-form-hint">选择草稿后提交到微信公众平台发布，发布后不可撤回</p>

            <!-- 步骤1：选择草稿 -->
            <div id="publishStepSelect">
              <div class="form-group">
                <label class="form-label">选择草稿 <span class="required"></span></label>
                <div class="draft-select-wrap">
                  <div style="display:flex;gap:8px;margin-bottom:6px;">
                    <input type="text" id="publishDraftFilterInput" class="form-control" placeholder="搜索草稿标题..." style="flex:1;">
                    <button class="btn btn-outline btn-sm" id="publishDraftFilterBtn">筛选</button>
                  </div>
                  <select id="publishDraftSelect" class="form-control" size="6" style="min-height:160px;">
                    <option value="">加载中...</option>
                  </select>
                  <div style="margin-top:6px;display:flex;gap:6px;align-items:center;">
                    <button class="btn btn-text btn-sm" id="publishDraftRefreshBtn">🔄 刷新列表</button>
                    <span id="publishDraftCount" style="font-size:12px;color:#999;"></span>
                  </div>
                </div>
              </div>
            </div>

            <!-- 步骤2：确认发布 -->
            <div id="publishStepConfirm" class="u-hidden">
              <div id="publishConfirmPreview" style="background:#f0fdf4;border:1px solid #bbf7d0;border-radius:8px;padding:14px;margin-bottom:12px;">
                <div style="font-size:14px;font-weight:600;margin-bottom:8px;">📄 即将发布以下草稿</div>
                <div id="publishConfirmContent" style="font-size:13px;line-height:1.7;"></div>
              </div>
              <div style="background:#fffbeb;border:1px solid #fde68a;border-radius:6px;padding:10px 12px;font-size:12px;color:#92400e;">
                ⚠️ 发布后内容将对外公开，不可撤回。请确认内容无误。
              </div>
            </div>

            <!-- 步骤3：发布结果 -->
            <div id="publishStepResult" class="u-hidden">
              <div id="publishResultContent" style="text-align:center;padding:20px 0;"></div>
            </div>
          </div>
          <div class="modal-footer" id="publishSubmitFooter">
            <button class="btn btn-outline" id="publishSubmitCancel">取消</button>
            <button class="btn btn-primary" id="publishSubmitConfirm" style="display:none;">确认发布</button>
            <button class="btn btn-primary" id="publishSubmitNext" style="display:none;">下一步 →</button>
            <button class="btn btn-outline" id="publishSubmitReset" style="display:none;">← 返回选择</button>
          </div>
        </div>
      </div>

      <!-- 发布详情弹窗 -->
      <div class="modal-overlay u-hidden" id="publishDetailModal">
        <div class="modal modal-lg">
          <div class="modal-header">
            <h3 id="publishDetailTitle">📡 发布详情</h3>
            <button class="modal-close" id="publishDetailClose">×</button>
          </div>
          <div class="modal-body" id="publishDetailBody" style="max-height:60vh;overflow-y:auto;">
            <p class="text-center text-muted">加载中...</p>
          </div>
          <div class="modal-footer">
            <button class="btn btn-outline" id="publishDetailCloseBtn">关闭</button>
          </div>
        </div>
      </div>

      <style id="publishModuleStyle">
        .filter-tab {
          padding:6px 14px;
          border:1px solid #e5e7eb;
          background:#fff;
          border-radius:6px;
          font-size:13px;
          cursor:pointer;
          color:#555;
          transition:all .2s;
        }
        .filter-tab:hover { background:#f3f4f6; }
        .filter-tab.active {
          background:#07c160;
          color:#fff;
          border-color:#07c160;
        }
        @keyframes pulse {
          0%,100% { opacity:1; }
          50% { opacity:0.4; }
        }
      </style>
    `;

    // 事件绑定
    document.getElementById('publishSubmitBtn').addEventListener('click', openPublishForm);
    document.getElementById('publishRefreshBtn').addEventListener('click', function() {
      resetSearch();
      loadPublishList();
    });
    document.getElementById('publishSearchBtn').addEventListener('click', doSearch);
    document.getElementById('publishClearSearchBtn').addEventListener('click', resetSearch);
    document.getElementById('publishSearchInput').addEventListener('keydown', function(e) {
      if (e.key === 'Enter') doSearch();
    });
    document.getElementById('publishSubmitClose').addEventListener('click', closePublishForm);
    document.getElementById('publishSubmitCancel').addEventListener('click', closePublishForm);
    document.getElementById('publishSubmitConfirm').addEventListener('click', doPublish);
    document.getElementById('publishSubmitNext').addEventListener('click', goToConfirmStep);
    document.getElementById('publishSubmitReset').addEventListener('click', goToSelectStep);
    document.getElementById('publishDraftRefreshBtn').addEventListener('click', loadDraftListForSelect);
    document.getElementById('publishDraftFilterBtn').addEventListener('click', filterDraftList);
    document.getElementById('publishDraftFilterInput').addEventListener('keydown', function(e) {
      if (e.key === 'Enter') filterDraftList();
    });
    document.getElementById('publishDraftSelect').addEventListener('change', function() {
      showDraftPreview(this.value);
    });
    document.getElementById('publishSubmitModal').addEventListener('click', function(e) {
      if (e.target === this) closePublishForm();
    });
    document.getElementById('publishDetailClose').addEventListener('click', closeDetailModal);
    document.getElementById('publishDetailCloseBtn').addEventListener('click', closeDetailModal);
    document.getElementById('publishDetailModal').addEventListener('click', function(e) {
      if (e.target === this) closeDetailModal();
    });
    document.getElementById('stopPollingBtn').addEventListener('click', stopPolling);

    // 草稿下拉选择时显示预览
    document.getElementById('publishDraftSelect').addEventListener('change', function() {
      showDraftPreview(this.value);
    });

    // 筛选标签切换
    document.querySelectorAll('.filter-tab').forEach(function(tab) {
      tab.addEventListener('click', function() {
        document.querySelectorAll('.filter-tab').forEach(function(t) { t.classList.remove('active'); });
        this.classList.add('active');
        statusFilter = this.dataset.filter;
        currentPage = 1;
        loadPublishList();
      });
    });

    loadPublishList();
  }

  // ============================================================
  // 筛选 / 搜索
  // ============================================================
  function doSearch() {
    searchKeyword = document.getElementById('publishSearchInput').value.trim();
    document.getElementById('publishClearSearchBtn').style.display = searchKeyword ? 'inline-block' : 'none';
    currentPage = 1;
    loadPublishList();
  }

  function resetSearch() {
    searchKeyword = '';
    document.getElementById('publishSearchInput').value = '';
    document.getElementById('publishClearSearchBtn').style.display = 'none';
    currentPage = 1;
  }

  // ============================================================
  // 发布中状态自动轮询
  // ============================================================
  function startPollingIfNeeded(list) {
    var hasPublishing = list.some(function(row) { return row.publish_status === 1; });
    var banner = document.getElementById('publishingBanner');
    if (hasPublishing) {
      banner.classList.remove('u-hidden');
      if (!pollingTimer) {
        pollingTimer = setInterval(function() {
          updatePublishingStatus();
        }, 8000);
      }
    } else {
      banner.classList.add('u-hidden');
      stopPolling();
    }
  }

  function stopPolling() {
    if (pollingTimer) {
      clearInterval(pollingTimer);
      pollingTimer = null;
    }
    document.getElementById('publishingBanner').classList.add('u-hidden');
  }

  function updatePublishingStatus() {
    // 静默刷新发布中的条目：只查第一页看是否有仍在发布中的
    api.post('/wechat/publish/batchget', { offset: 0, count: 20, no_content: 1 }).then(function(data) {
      var list = data && data.item ? (Array.isArray(data.item) ? data.item : [data.item]) : [];
      var hasPublishing = list.some(function(row) { return row.publish_status === 1; });
      if (!hasPublishing) {
        stopPolling();
        Admin.showToast('发布任务已完成', 'success');
        loadPublishList();
      }
    }).catch(function() {
      // 静默失败，不打扰用户
    });
  }

  // ============================================================
  // 加载发布列表
  // ============================================================
  var _cachedList = []; // 缓存全量列表用于统计

  function loadPublishList() {
    var container = document.getElementById('publishListContainer');
    container.innerHTML = Components.loading('加载中...');

    // 显示刷新时间
    document.getElementById('refreshHint').textContent = new Date().toLocaleTimeString();

    api.post('/wechat/publish/batchget', { offset: (currentPage - 1) * 20, count: 20, no_content: 1 }).then(function(data) {
      var list = data && data.item ? (Array.isArray(data.item) ? data.item : [data.item]) : [];
      _cachedList = list;
      var total = data && data.total_count ? data.total_count : list.length;

      // 更新统计看板
      updateStats(list, total);

      // 状态筛选
      if (statusFilter) {
        list = list.filter(function(row) {
          var s = row.publish_status;
          if (statusFilter === 'published') return s === 0 || s === undefined || s === null;
          if (statusFilter === 'publishing') return s === 1;
          if (statusFilter === 'failed') return s === 2 || row.fail_id;
          return true;
        });
        total = list.length;
      }

      // 客户端搜索过滤
      if (searchKeyword) {
        var kw = searchKeyword.toLowerCase();
        list = list.filter(function(row) {
          var title = getPublishTitle(row).toLowerCase();
          var pid = String(row.publish_id || row.article_id || '').toLowerCase();
          return title.indexOf(kw) !== -1 || pid.indexOf(kw) !== -1;
        });
        total = list.length;
      }

      renderPublishTable(container, list, total);
      startPollingIfNeeded(_cachedList);
    }).catch(function(err) {
      var msg = (err && err.message) || '请求失败，请检查网络连接';
      container.innerHTML = '<div class="empty-state">' +
        '<div class="empty-icon">❌</div>' +
        '<div class="empty-text">' + Components.escapeHtml(msg) + '</div>' +
        '<button class="btn btn-primary" onclick="AdminModule._reloadPublish()">重试</button>' +
        '</div>';
    });
  }

  // ============================================================
  // 统计看板
  // ============================================================
  function updateStats(list, total) {
    var published = 0, publishing = 0, failed = 0;
    list.forEach(function(row) {
      var s = row.publish_status;
      if (s === 0 || s === undefined || s === null) published++;
      else if (s === 1) publishing++;
      else if (s === 2 || row.fail_id) failed++;
    });
    document.getElementById('statTotal').textContent = total;
    document.getElementById('statPublished').textContent = published;
    document.getElementById('statPublishing').textContent = publishing;
    document.getElementById('statFailed').textContent = failed;
  }

  // ============================================================
  // 数据行工具
  // ============================================================
  function getPublishTitle(row) {
    var article = null;
    if (row.article_item && row.article_item.length) article = row.article_item[0];
    else if (row.content && row.content.news_item && row.content.news_item.length) article = row.content.news_item[0];
    return article ? (article.title || '-') : '-';
  }

  function getArticleCount(row) {
    if (row.article_item && row.article_item.length > 0) return row.article_item.length;
    if (row.content && row.content.news_item && row.content.news_item.length > 0) return row.content.news_item.length;
    return 1;
  }

  // ============================================================
  // 表格渲染
  // ============================================================
  function renderPublishTable(container, list, total) {
    if (!list || list.length === 0) {
      container.innerHTML = '<div class="empty-state"><div class="empty-icon">📭</div><div class="empty-text">' +
        (searchKeyword ? '未搜索到匹配的发布记录' : statusFilter ? '没有' + getFilterLabel() + '的发布记录' : '暂无发布内容，请先创建草稿并提交发布') +
        '</div></div>';
      return;
    }

    var columns = [
      { label: '序号', render: function(row, idx) { return idx + 1 + (currentPage - 1) * 20; } },
      {
        label: '标题',
        render: function(row) {
          var title = Admin.escapeHtml(getPublishTitle(row));
          var count = getArticleCount(row);
          return title + (count > 1 ? ' <span class="badge badge-info" style="font-size:11px;">多图(' + count + ')</span>' : '');
        }
      },
      {
        label: '发布 ID',
        render: function(row) {
          var pid = row.publish_id || row.article_id || '-';
          return '<code class="code-inline" style="font-size:12px;">' + Admin.escapeHtml(pid) + '</code>';
        }
      },
      {
        label: '状态',
        render: function(row) {
          return formatStatusBadge(row);
        }
      },
      {
        label: '发布时间',
        render: function(row) {
          var t = row.publish_time || row.update_time || row.updated_at;
          if (t && typeof t === 'number' && t > 10000000000) t = Math.floor(t / 1000);
          return Admin.formatTime(t) || '-';
        }
      },
      {
        label: '操作',
        render: function(row) {
          var html = '<div class="table-actions">';
          if (row.publish_id) {
            html += '<button class="btn btn-text btn-sm" data-action="view" data-publish-id="' + Admin.escapeHtml(row.publish_id) + '">🔍 查看</button>';
          }
          var articleId = row.article_id || '';
          var articleIdx = row.article_idx || 1;
          html += '<button class="btn btn-text btn-sm danger" data-action="delete" data-article-id="' + Admin.escapeHtml(articleId) + '" data-article-idx="' + articleIdx + '">删除</button>';
          html += '</div>';
          return html;
        }
      }
    ];

    Admin.renderTable(container, columns, list);

    container.querySelectorAll('[data-action]').forEach(function(btn) {
      btn.addEventListener('click', function() {
        var action = this.dataset.action;
        if (action === 'view') {
          viewPublish(this.dataset.publishId);
        } else if (action === 'delete') {
          deletePublish(this.dataset.articleId, this.dataset.articleIdx);
        }
      });
    });

    var pages = Math.ceil(total / 20) || 1;
    var bar = document.getElementById('publishPaginationBar');
    var totalEl = document.getElementById('publishPaginationTotal');
    if (totalEl) totalEl.textContent = total;
    if (bar) bar.classList.toggle('u-hidden', total <= 0);

    Admin.renderPagination(document.getElementById('publishPagination'), currentPage, pages, total, function(page) {
      currentPage = page;
      loadPublishList();
    });
  }

  function getFilterLabel() {
    var map = { 'published': '已发布', 'publishing': '发布中', 'failed': '失败' };
    return map[statusFilter] || '';
  }

  function formatStatusBadge(row) {
    var status = row.publish_status;
    if (status === 0 || status === undefined || status === null) {
      if (row.fail_id) return '<span class="badge badge-danger">发布失败</span>';
      return '<span class="badge badge-success">已发布</span>';
    }
    if (status === 1) return '<span class="badge badge-warning" style="position:relative;padding-left:18px;">' +
      '<span style="position:absolute;left:5px;top:50%;transform:translateY(-50%);width:6px;height:6px;background:#fff;border-radius:50%;animation:pulse 1.5s infinite;"></span>发布中</span>';
    if (status === 2) return '<span class="badge badge-danger">发布失败</span>';
    if (status === 3) return '<span class="badge badge-info">未发布</span>';
    return '<span class="badge">' + Admin.escapeHtml(String(status)) + '</span>';
  }

  // ============================================================
  // 提交发布表单 — 3 步向导：选择 → 确认 → 结果
  // ============================================================
  var _draftCache = {};
  var _draftFiltered = [];
  var _selectedPublishId = '';

  // ---- 步骤切换 ----
  function showStep(step) {
    var s1 = document.getElementById('publishStepSelect');
    var s2 = document.getElementById('publishStepConfirm');
    var s3 = document.getElementById('publishStepResult');
    var btnNext = document.getElementById('publishSubmitNext');
    var btnConfirm = document.getElementById('publishSubmitConfirm');
    var btnCancel = document.getElementById('publishSubmitCancel');
    var btnReset = document.getElementById('publishSubmitReset');

    s1.classList.add('u-hidden');
    s2.classList.add('u-hidden');
    s3.classList.add('u-hidden');
    btnNext.style.display = 'none';
    btnConfirm.style.display = 'none';
    btnCancel.style.display = 'none';
    btnReset.style.display = 'none';

    if (step === 'select') {
      s1.classList.remove('u-hidden');
      btnNext.style.display = 'inline-block';
      btnCancel.style.display = 'inline-block';
    } else if (step === 'confirm') {
      s2.classList.remove('u-hidden');
      btnConfirm.style.display = 'inline-block';
      btnReset.style.display = 'inline-block';
      btnCancel.style.display = 'inline-block';
    } else if (step === 'result') {
      s3.classList.remove('u-hidden');
      btnCancel.style.display = 'inline-block';
    }
  }

  // ---- 打开弹窗 ----
  function openPublishForm() {
    _selectedPublishId = '';
    document.getElementById('publishSubmitModal').classList.remove('u-hidden');
    showStep('select');
    loadDraftListForSelect();
  }

  // ---- 加载草稿列表 ----
  var _allDrafts = [];

  function loadDraftListForSelect() {
    var select = document.getElementById('publishDraftSelect');
    select.innerHTML = '<option value="">加载中...</option>';
    document.getElementById('publishDraftCount').textContent = '';

    api.get('/wechat/draft', { offset: 0, count: 50, no_content: 1 }).then(function(data) {
      var list = data && data.item ? (Array.isArray(data.item) ? data.item : [data.item]) : [];
      _allDrafts = list;
      _draftCache = {};

      list.forEach(function(d) {
        if (d && d.media_id) _draftCache[d.media_id] = d;
      });

      renderDraftSelect(list);
    }).catch(function() {
      select.innerHTML = '<option value="">加载失败，请点击"刷新列表"重试</option>';
      document.getElementById('publishDraftCount').textContent = '加载失败';
    });
  }

  function renderDraftSelect(list) {
    var select = document.getElementById('publishDraftSelect');
    var filterVal = document.getElementById('publishDraftFilterInput').value.trim().toLowerCase();

    _draftFiltered = list;
    if (filterVal) {
      _draftFiltered = list.filter(function(d) {
        if (!d) return false;
        var title = '';
        if (d.content && d.content.news_item && d.content.news_item[0]) {
          title = (d.content.news_item[0].title || '').toLowerCase();
        }
        return title.indexOf(filterVal) !== -1;
      });
    }

    if (_draftFiltered.length === 0) {
      select.innerHTML = '<option value="">' + (filterVal ? '未匹配到草稿' : '暂无可用草稿') + '</option>';
      document.getElementById('publishDraftCount').textContent = '0 / ' + list.length;
      return;
    }

    var html = '<option value="">请选择草稿</option>';
    _draftFiltered.forEach(function(draft) {
      if (!draft || !draft.media_id) return;
      var ni = draft.content && draft.content.news_item && draft.content.news_item[0];
      var title = ni ? (ni.title || '') : '';
      var t = draft.update_time;
      if (t && t > 10000000000) t = Math.floor(t / 1000);
      var timeStr = Admin.formatTime(t) || '';
      // 显示标题 + 更新时间 + 图文数
      var articlesCount = draft.content && draft.content.news_item ? draft.content.news_item.length : 1;
      var label = (title || draft.media_id) + ' (' + timeStr + ')';
      if (articlesCount > 1) label += ' [多图]';
      html += '<option value="' + Admin.escapeHtml(draft.media_id) + '">' + Admin.escapeHtml(label) + '</option>';
    });

    select.innerHTML = html;
    document.getElementById('publishDraftCount').textContent = _draftFiltered.length + ' / ' + list.length;
  }

  function filterDraftList() {
    renderDraftSelect(_allDrafts);
  }

  // ---- 草稿预览（步骤1 底部预览） ----
  function showDraftPreview(mediaId) {
    var draft = _draftCache[mediaId];
    var preview = document.getElementById('draftPreview');
    if (!preview) return; // 旧版预览已移除

    if (!mediaId || !draft) {
      document.getElementById('publishSubmitNext').disabled = true;
      return;
    }

    document.getElementById('publishSubmitNext').disabled = false;
  }

  // ---- 步骤2：确认发布 ----
  function goToConfirmStep() {
    var mediaId = document.getElementById('publishDraftSelect').value;
    if (!mediaId) {
      Admin.showToast('请先选择一个草稿', 'warning');
      return;
    }

    var draft = _draftCache[mediaId];
    if (!draft) {
      Admin.showToast('草稿数据异常，请刷新后重试', 'error');
      return;
    }

    var ni = draft.content && draft.content.news_item && draft.content.news_item[0];
    var title = ni ? (ni.title || '未知标题') : '未知标题';
    var author = ni ? (ni.author || '') : '';
    var digest = ni ? (ni.digest || '') : '';
    var bodyPreview = '';
    if (ni && ni.content) {
      bodyPreview = ni.content.replace(/<[^>]+>/g, '').substring(0, 150);
    }
    var articlesCount = draft.content && draft.content.news_item ? draft.content.news_item.length : 1;

    // 构建确认预览
    var html = '<div style="margin-bottom:6px;"><strong>📌 标题：</strong>' + Admin.escapeHtml(title) + '</div>';
    if (author) html += '<div style="margin-bottom:4px;"><strong>✍️ 作者：</strong>' + Admin.escapeHtml(author) + '</div>';
    html += '<div style="margin-bottom:4px;"><strong>📎 媒体ID：</strong><code style="font-size:12px;">' + Admin.escapeHtml(mediaId) + '</code></div>';
    html += '<div style="margin-bottom:4px;"><strong>📄 图文篇数：</strong>' + articlesCount + ' 篇</div>';
    if (digest) html += '<div style="margin-bottom:4px;"><strong>📝 摘要：</strong>' + Admin.escapeHtml(digest) + '</div>';
    if (bodyPreview) {
      html += '<div style="margin-top:4px;border-top:1px dashed #d1fae5;padding-top:4px;">';
      html += '<strong>📖 正文预览：</strong><br><span style="color:#555;">' + Admin.escapeHtml(bodyPreview) + (ni.content.length > 150 ? '...' : '') + '</span>';
      html += '</div>';
    }

    document.getElementById('publishConfirmContent').innerHTML = html;
    showStep('confirm');
  }

  // ---- 返回选择 ----
  function goToSelectStep() {
    showStep('select');
  }

  // ---- 步骤3：执行发布 ----
  function doPublish() {
    var mediaId = document.getElementById('publishDraftSelect').value;
    if (!mediaId) {
      Admin.showToast('请先选择一个草稿', 'warning');
      return;
    }

    // 二次确认
    Admin.confirm({
      text: '即将向微信公众平台提交发布，发布后内容将对用户公开且不可撤回。<br><strong>确认要发布吗？</strong>',
      confirmText: '确认发布',
      danger: false,
      onOk: function() {
        executePublish(mediaId);
      }
    });
  }

  function executePublish(mediaId) {
    showStep('result');
    var resultEl = document.getElementById('publishResultContent');
    resultEl.innerHTML = '<div class="loading"><div class="spinner"></div><p>正在提交发布请求...</p></div>';

    api.post('/wechat/publish/submit', { media_id: mediaId }).then(function(resp) {
      var publishId = (resp && resp.publish_id) || (resp && resp.data && resp.data.publish_id) || '';
      _selectedPublishId = publishId;

      var html = '<div style="font-size:40px;margin-bottom:12px;">✅</div>';
      html += '<div style="font-size:16px;font-weight:600;color:#15803d;margin-bottom:8px;">提交发布成功</div>';
      if (publishId) {
        html += '<div style="font-size:13px;color:#666;margin-bottom:4px;">发布任务ID：</div>';
        html += '<div><code style="background:#f0fdf4;padding:6px 12px;border-radius:4px;font-size:13px;">' + Admin.escapeHtml(publishId) + '</code></div>';
        html += '<div style="font-size:12px;color:#999;margin-top:8px;">💡 可在发布列表中查看状态更新，系统将自动刷新</div>';
      } else {
        html += '<div style="font-size:13px;color:#666;margin-top:4px;">请前往发布列表查看状态</div>';
      }
      resultEl.innerHTML = html;

      // 关闭按钮改为"完成"
      document.getElementById('publishSubmitCancel').textContent = '完成';
      // 重置弹窗标题
      document.querySelector('#publishSubmitModal .modal-header h3').textContent = '✅ 发布成功';

      // 自动关闭弹窗（5秒后）
      setTimeout(function() {
        closePublishForm();
        // 刷新列表
        currentPage = 1;
        searchKeyword = '';
        document.getElementById('publishSearchInput').value = '';
        document.getElementById('publishClearSearchBtn').style.display = 'none';
        loadPublishList();
      }, 5000);
    }).catch(function(err) {
      var msg = (err && err.message) || '提交发布失败';
      resultEl.innerHTML = '<div style="font-size:40px;margin-bottom:12px;">❌</div>' +
        '<div style="font-size:16px;font-weight:600;color:#dc2626;margin-bottom:8px;">提交发布失败</div>' +
        '<div style="font-size:13px;color:#666;">' + Admin.escapeHtml(msg) + '</div>' +
        '<button class="btn btn-primary" style="margin-top:12px;" onclick="AdminModule._retryPublish(\'' + Admin.escapeHtml(mediaId) + '\')">重试</button>';
      document.getElementById('publishSubmitCancel').textContent = '关闭';
    });
  }

  // ---- 重试发布 ----
  function retryPublish(mediaId) {
    executePublish(mediaId);
  }

  function closePublishForm() {
    document.getElementById('publishSubmitModal').classList.add('u-hidden');
    document.getElementById('publishSubmitCancel').textContent = '取消';
    document.querySelector('#publishSubmitModal .modal-header h3').textContent = '📡 提交草稿发布';
    showStep('select');
  }

  // ============================================================
  // 发布详情弹窗
  // ============================================================
  function closeDetailModal() {
    document.getElementById('publishDetailModal').classList.add('u-hidden');
  }

  function viewPublish(publishId) {
    if (!publishId) {
      Admin.showToast('发布ID为空', 'error');
      return;
    }

    var modal = document.getElementById('publishDetailModal');
    var titleEl = document.getElementById('publishDetailTitle');
    var bodyEl = document.getElementById('publishDetailBody');

    titleEl.textContent = '📡 发布详情';
    bodyEl.innerHTML = '<p class="text-center text-muted">加载中...</p>';
    modal.classList.remove('u-hidden');

    api.get('/wechat/publish/' + encodeURIComponent(publishId)).then(function(data) {
      if (!data) {
        bodyEl.innerHTML = '<p class="text-center text-danger">获取发布详情失败：响应为空</p>';
        return;
      }

      var html = '<div class="publish-detail">';

      // 基本信息
      html += '<div class="detail-section" style="margin-bottom:16px;">';
      html += '<h4 style="font-size:14px;color:#333;margin:0 0 8px;border-bottom:1px solid #eee;padding-bottom:6px;">发布基本信息</h4>';
      html += '<table class="detail-table" style="width:100%;font-size:13px;border-collapse:collapse;">';
      html += '<tr><td style="color:#999;width:100px;padding:4px 8px;">发布ID</td><td style="padding:4px 8px;"><code>' + Admin.escapeHtml(data.publish_id || '-') + '</code></td></tr>';
      html += '<tr><td style="color:#999;padding:4px 8px;">发布状态</td><td style="padding:4px 8px;">' + formatDetailStatus(data.publish_status) + '</td></tr>';
      html += '<tr><td style="color:#999;padding:4px 8px;">文章ID</td><td style="padding:4px 8px;"><code>' + Admin.escapeHtml(data.article_id || '-') + '</code></td></tr>';
      html += '<tr><td style="color:#999;padding:4px 8px;">发布时间</td><td style="padding:4px 8px;">' + (Admin.formatTime(data.publish_time) || '-') + '</td></tr>';
      if (data.fail_id) {
        html += '<tr><td style="color:#999;padding:4px 8px;">失败ID</td><td style="padding:4px 8px;color:#dc3545;"><code>' + Admin.escapeHtml(String(data.fail_id)) + '</code></td></tr>';
      }
      html += '</table>';

      // 如果发布中，显示手动刷新按钮
      if (data.publish_status === 1) {
        html += '<div style="margin-top:8px;text-align:right;">' +
          '<button class="btn btn-text btn-sm" onclick="AdminModule._refreshPublishStatus(\'' + Admin.escapeHtml(publishId) + '\')">🔄 刷新状态</button>' +
          '</div>';
      }

      html += '</div>';

      // 文章详情
      var articles = data.article_item || (data.content && data.content.news_item) || [];
      if (articles && articles.length > 0) {
        html += '<div class="detail-section" style="margin-bottom:8px;">';
        html += '<h4 style="font-size:14px;color:#333;margin:0 0 8px;border-bottom:1px solid #eee;padding-bottom:6px;">文章内容（共' + articles.length + '篇）</h4>';
        articles.forEach(function(article, idx) {
          if (!article) return;
          html += '<div class="article-card" style="background:#f9f9f9;border-radius:6px;padding:12px;margin-bottom:10px;">';
          html += '<h5 style="font-size:14px;margin:0 0 6px;color:#07c160;">📄 第' + (idx + 1) + '篇：' + Admin.escapeHtml(article.title || '无标题') + '</h5>';
          html += '<table style="width:100%;font-size:12px;border-collapse:collapse;">';
          html += '<tr><td style="color:#999;width:80px;padding:2px 4px;">作者</td><td style="padding:2px 4px;">' + Admin.escapeHtml(article.author || '-') + '</td></tr>';
          if (article.digest) html += '<tr><td style="color:#999;padding:2px 4px;">摘要</td><td style="padding:2px 4px;">' + Admin.escapeHtml(article.digest) + '</td></tr>';
          if (article.content_source_url) {
            html += '<tr><td style="color:#999;padding:2px 4px;">原文链接</td><td style="padding:2px 4px;"><a href="' + Admin.escapeHtml(article.content_source_url) + '" target="_blank" rel="noopener">' + Admin.escapeHtml(article.content_source_url) + '</a></td></tr>';
          }
          html += '<tr><td style="color:#999;padding:2px 4px;">封面</td><td style="padding:2px 4px;">' + (article.show_cover_pic ? '显示' : '不显示') + '</td></tr>';
          if (article.thumb_url) {
            html += '<tr><td style="color:#999;padding:2px 4px;">封面图</td><td style="padding:2px 4px;"><img src="' + Admin.escapeHtml(article.thumb_url) + '" style="max-width:120px;max-height:80px;border-radius:4px;object-fit:cover;" alt="封面" onerror="this.style.display=\'none\'"></td></tr>';
          }
          html += '</table>';
          if (article.content) {
            var preview = article.content.replace(/<[^>]+>/g, '').substring(0, 200);
            html += '<div style="margin-top:6px;font-size:12px;color:#666;line-height:1.5;border-top:1px dashed #e0e0e0;padding-top:6px;">';
            html += '<strong>正文预览：</strong>';
            html += '<p style="margin:4px 0 0;">' + Admin.escapeHtml(preview) + (article.content.length > 200 ? '...' : '') + '</p>';
            html += '</div>';
          }
          html += '</div>';
        });
        html += '</div>';
      } else {
        html += '<div class="detail-section">';
        html += '<p class="text-muted" style="text-align:center;padding:20px 0;">文章详情不可用（列表查询模式下未加载内容）</p>';
        html += '</div>';
      }

      html += '</div>';
      bodyEl.innerHTML = html;
      titleEl.textContent = '📡 发布详情：' + Admin.escapeHtml(data.publish_id || '');
    }).catch(function(err) {
      bodyEl.innerHTML = '<p class="text-center text-danger">' + Admin.escapeHtml((err && err.message) || '获取发布详情失败') + '</p>';
    });
  }

  function formatDetailStatus(status) {
    if (status === 0 || status === undefined || status === null) return '<span class="badge badge-success">已发布</span>';
    if (status === 1) return '<span class="badge badge-warning">发布中</span>';
    if (status === 2) return '<span class="badge badge-danger">发布失败</span>';
    if (status === 3) return '<span class="badge badge-info">未发布</span>';
    return '<span class="badge">' + Admin.escapeHtml(String(status)) + '</span>';
  }

  // 在详情弹窗中刷新发布状态
  function refreshPublishStatus(publishId) {
    api.get('/wechat/publish/' + encodeURIComponent(publishId)).then(function(data) {
      if (data && data.publish_status !== undefined) {
        Admin.showToast('状态已更新：' + (data.publish_status === 0 ? '已发布' : data.publish_status === 1 ? '发布中' : '失败'), 'info');
        viewPublish(publishId); // 重新加载详情
      }
    }).catch(function(err) {
      Admin.showToast((err && err.message) || '刷新状态失败', 'error');
    });
  }

  // ============================================================
  // 删除发布
  // ============================================================
  function deletePublish(articleId, articleIdx) {
    if (!articleId) {
      Admin.showToast('无法删除：缺少文章ID', 'error');
      return;
    }

    Admin.confirm({
      text: '确定要删除该发布吗？<br><small>会同步删除微信端已发布内容，删除后不可恢复</small>',
      confirmText: '删除',
      danger: true,
      onOk: function() {
        var index = parseInt(articleIdx, 10) || 1;
        api.del('/wechat/publish/' + encodeURIComponent(articleId), { article_id: articleId, index: index }).then(function() {
          Admin.showToast('发布已删除');
          loadPublishList();
        }).catch(function(err) {
          Admin.showToast((err && err.message) || '删除失败', 'error');
        });
      }
    });
  }

  // ============================================================
  // 生命周期
  // ============================================================
  function cleanup() {
    stopPolling();
    closePublishForm();
    closeDetailModal();
  }

  window.AdminModule = {
    render: render,
    cleanup: cleanup,
    _reloadPublish: function() { currentPage = 1; resetSearch(); loadPublishList(); },
    _refreshPublishStatus: refreshPublishStatus,
    _retryPublish: retryPublish,
    _viewPublish: viewPublish,
    _deletePublish: deletePublish
  };
})();
