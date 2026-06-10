/* ============================================================
   草稿管理模块 — 完整版
   功能：统计看板 / 快速发布 / 查看详情 / 批量删除 /
         创建编辑表单 / 开关控制 / 搜索筛选
   ============================================================ */

(function() {

  var currentPage = 1;
  var currentKeyword = '';
  var editMediaId = null;
  var draftFormLoading = false;

  // 批量操作
  var selectedIds = {};

  // ============================================================
  // 渲染入口
  // ============================================================
  function render(container) {
    container.innerHTML = `
      <div class="page-header">
        <h2 class="page-title">草稿管理</h2>
      </div>

      <!-- 统计看板 -->
      <div class="stats-row" style="display:grid;grid-template-columns:repeat(4,1fr);gap:12px;margin-bottom:16px;">
        <div class="stat-card" style="background:#f0fdf4;border:1px solid #bbf7d0;border-radius:8px;padding:14px 16px;">
          <div style="font-size:12px;color:#16a34a;">草稿总数</div>
          <div style="font-size:24px;font-weight:700;color:#15803d;margin-top:2px;" id="draftStatTotal">-</div>
        </div>
        <div class="stat-card" style="background:#eff6ff;border:1px solid #bfdbfe;border-radius:8px;padding:14px 16px;">
          <div style="font-size:12px;color:#2563eb;">草稿箱</div>
          <div style="font-size:24px;font-weight:700;color:#1d4ed8;margin-top:2px;display:flex;align-items:center;gap:8px;">
            <span id="draftStatSwitch">-</span>
            <button class="btn btn-text btn-sm" id="draftQuickToggleBtn" style="font-size:12px;">⚡ 切换</button>
          </div>
        </div>
        <div class="stat-card" style="background:#fffbeb;border:1px solid #fde68a;border-radius:8px;padding:14px 16px;">
          <div style="font-size:12px;color:#d97706;">本页选中</div>
          <div style="font-size:24px;font-weight:700;color:#b45309;margin-top:2px;" id="draftStatSelected">0</div>
        </div>
        <div class="stat-card" style="background:#f0fdf4;border:1px solid #bbf7d0;border-radius:8px;padding:14px 16px;">
          <div style="font-size:12px;color:#16a34a;">图文总篇数</div>
          <div style="font-size:24px;font-weight:700;color:#15803d;margin-top:2px;" id="draftStatTotalArticles">-</div>
        </div>
      </div>

      <!-- 工具栏 -->
      <div class="media-toolbar">
        <div class="media-toolbar-left">
          <div class="search-field">
            <div class="search-input-wrap">
              <svg class="search-icon" width="20" height="20" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round"><circle cx="11" cy="11" r="8"/><line x1="21" y1="21" x2="16.65" y2="16.65"/></svg>
              <input type="text" id="draftSearchInput" class="search-input" placeholder="搜索草稿标题/媒体ID..." autocomplete="off">
            </div>
            <button class="btn btn-primary btn-sm" id="draftSearchBtn">搜索</button>
            <button class="btn btn-outline btn-sm" id="draftClearSearchBtn" style="display:none;">清除</button>
          </div>
        </div>
        <div class="media-toolbar-right" style="display:flex;gap:8px;align-items:center;">
          <button class="btn btn-outline btn-sm" id="draftBatchDeleteBtn" style="display:none;">🗑️ 批量删除 (<span id="batchDeleteCount">0</span>)</button>
          <button class="btn btn-outline btn-sm" id="draftRefreshBtn">🔄 刷新</button>
          <button class="btn btn-primary btn-sm" id="draftCreateBtn">📝 新建草稿</button>
        </div>
      </div>

      <!-- 列表 -->
      <div id="draftListContainer">${Components.loading('加载中...')}</div>
      <div class="pagination-bar u-hidden" id="draftPaginationBar">
        <span class="pagination-info">共 <strong id="draftPaginationTotal">0</strong> 条</span>
        <div class="pagination" id="draftPagination"></div>
      </div>

      <!-- 草稿编辑弹窗 -->
      <div class="modal-overlay u-hidden" id="draftFormModal">
        <div class="modal modal-news">
          <div class="modal-header">
            <h3 id="draftFormTitle">📝 新建草稿</h3>
            <button class="modal-close" id="draftFormClose">×</button>
          </div>
          <div class="modal-body">
            <p class="news-form-hint">草稿将保存到微信草稿箱</p>
            <div class="form-group">
              <label class="form-label">标题 <span class="required"></span></label>
              <input type="text" id="draftTitleInput" class="form-control" placeholder="请输入草稿标题" maxlength="50">
              <span class="form-hint">标题最多 50 个字，当前 <strong id="titleCharCount">0</strong>/50</span>
            </div>
            <div class="form-group">
              <label class="form-label">作者</label>
              <input type="text" id="draftAuthorInput" class="form-control" placeholder="请输入作者名（选填）" maxlength="20">
            </div>
            <div class="form-group">
              <label class="form-label">封面缩略图 Media ID <span class="required"></span></label>
              <input type="text" id="draftThumbInput" class="form-control" placeholder="从素材模块上传缩略图后获取 media_id">
              <span class="form-hint">请先在素材 → 缩略图中上传封面图，输入 media_id</span>
            </div>
            <div class="form-group">
              <label class="form-label">摘要</label>
              <textarea id="draftDigestInput" class="form-control" placeholder="请输入摘要（选填）" rows="2" maxlength="120"></textarea>
              <span class="form-hint">摘要最多 120 个字，当前 <strong id="digestCharCount">0</strong>/120</span>
            </div>
            <div class="form-group">
              <label class="form-label">正文内容 <span class="required"></span></label>
              <textarea id="draftContentInput" class="form-control news-content-input" placeholder="请输入正文（支持 HTML 标签）" rows="12"></textarea>
              <span class="form-hint">正文内容必填，支持 HTML</span>
            </div>
            <div class="form-group">
              <label class="form-label">原文链接（选填）</label>
              <input type="url" id="draftSourceUrlInput" class="form-control" placeholder="https://...">
              <span class="form-hint">请以 http:// 或 https:// 开头</span>
            </div>
            <div class="form-group">
              <label class="form-label">是否显示封面</label>
              <select id="draftShowCoverInput" class="form-control" style="width:auto;">
                <option value="1">显示封面</option>
                <option value="0">不显示封面</option>
              </select>
            </div>
          </div>
          <div class="modal-footer">
            <button class="btn btn-outline" id="draftFormCancel">取消</button>
            <button class="btn btn-primary" id="draftFormSubmit">保存草稿</button>
          </div>
        </div>
      </div>

      <!-- 草稿详情弹窗 -->
      <div class="modal-overlay u-hidden" id="draftDetailModal">
        <div class="modal modal-lg">
          <div class="modal-header">
            <h3 id="draftDetailTitle">📄 草稿详情</h3>
            <button class="modal-close" id="draftDetailClose">×</button>
          </div>
          <div class="modal-body" id="draftDetailBody" style="max-height:60vh;overflow-y:auto;">
            <p class="text-center text-muted">加载中...</p>
          </div>
          <div class="modal-footer">
            <button class="btn btn-primary" id="draftDetailEditBtn">✏️ 编辑</button>
            <button class="btn btn-outline" id="draftDetailCloseBtn">关闭</button>
          </div>
        </div>
      </div>

      <!-- 创建成功显示 -->
      <div class="modal-overlay u-hidden" id="draftCreateResultModal">
        <div class="modal">
          <div class="modal-header">
            <h3>✅ 草稿创建成功</h3>
            <button class="modal-close" id="draftCreateResultClose">×</button>
          </div>
          <div class="modal-body" style="text-align:center;padding:24px;">
            <div style="font-size:48px;margin-bottom:12px;">✅</div>
            <div id="draftCreateResultContent"></div>
          </div>
          <div class="modal-footer">
            <button class="btn btn-outline" id="draftCreateResultContinue">继续创建</button>
            <button class="btn btn-primary" id="draftCreateResultDone">完成</button>
          </div>
        </div>
      </div>

      <style id="draftModuleStyle">
        .sel-checkbox { width:18px;height:18px;cursor:pointer;accent-color:#07c160; }
        .batch-bar { display:flex;align-items:center;gap:8px;padding:8px 12px;background:#f0fdf4;border:1px solid #bbf7d0;border-radius:6px;margin-bottom:8px;font-size:13px; }
      </style>
    `;

    // 样式
    addSwitchStyles();

    // 事件绑定
    document.getElementById('draftCreateBtn').addEventListener('click', function() {
      openDraftForm(null);
    });
    document.getElementById('draftSearchBtn').addEventListener('click', doSearch);
    document.getElementById('draftClearSearchBtn').addEventListener('click', resetSearch);
    document.getElementById('draftSearchInput').addEventListener('keydown', function(e) {
      if (e.key === 'Enter') doSearch();
    });
    document.getElementById('draftFormClose').addEventListener('click', closeDraftForm);
    document.getElementById('draftFormCancel').addEventListener('click', closeDraftForm);
    document.getElementById('draftFormSubmit').addEventListener('click', submitDraft);
    document.getElementById('draftFormModal').addEventListener('click', function(e) {
      if (e.target === this) closeDraftForm();
    });
    document.getElementById('draftRefreshBtn').addEventListener('click', function() {
      resetSearch();
      loadAll();
    });
    document.getElementById('draftQuickToggleBtn').addEventListener('click', function() {
      var cb = document.getElementById('draftSwitchInput');
      if (cb) cb.click();
    });
    document.getElementById('draftBatchDeleteBtn').addEventListener('click', batchDeleteDrafts);
    document.getElementById('draftDetailClose').addEventListener('click', closeDetailModal);
    document.getElementById('draftDetailCloseBtn').addEventListener('click', closeDetailModal);
    document.getElementById('draftDetailEditBtn').addEventListener('click', function() {
      var mediaId = this.dataset.mediaId;
      if (mediaId) { closeDetailModal(); editDraft(mediaId); }
    });
    document.getElementById('draftDetailModal').addEventListener('click', function(e) {
      if (e.target === this) closeDetailModal();
    });
    document.getElementById('draftCreateResultClose').addEventListener('click', closeCreateResult);
    document.getElementById('draftCreateResultContinue').addEventListener('click', function() {
      closeCreateResult();
      openDraftForm(null);
    });
    document.getElementById('draftCreateResultDone').addEventListener('click', closeCreateResult);
    document.getElementById('draftCreateResultModal').addEventListener('click', function(e) {
      if (e.target === this) closeCreateResult();
    });

    // 字符计数
    document.getElementById('draftTitleInput').addEventListener('input', updateCharCounts);
    document.getElementById('draftDigestInput').addEventListener('input', updateCharCounts);

    loadAll();
  }

  function loadAll() {
    loadDraftCount();
    loadDraftSwitch();
    loadDraftList();
  }

  function updateCharCounts() {
    var title = document.getElementById('draftTitleInput').value.length;
    var digest = document.getElementById('draftDigestInput').value.length;
    var tEl = document.getElementById('titleCharCount');
    var dEl = document.getElementById('digestCharCount');
    if (tEl) tEl.textContent = title;
    if (dEl) dEl.textContent = digest;
  }

  // ============================================================
  // 开关样式
  // ============================================================
  function addSwitchStyles() {
    if (document.getElementById('draftSwitchStyle')) return;
    var style = document.createElement('style');
    style.id = 'draftSwitchStyle';
    style.textContent = `
      .draft-switch .draft-switch-slider::before {
        content: ""; position: absolute; height: 18px; width: 18px;
        left: 3px; bottom: 3px; background: #fff; border-radius: 50%; transition: .3s;
      }
      .draft-switch input:checked + .draft-switch-slider { background: #07c160; }
      .draft-switch input:checked + .draft-switch-slider::before { transform: translateX(20px); }
      .draft-switch input:disabled + .draft-switch-slider { opacity: 0.5; cursor: not-allowed; }
      .sel-checkbox { width:18px;height:18px;cursor:pointer;accent-color:#07c160; }
    `;
    document.head.appendChild(style);
  }

  // ============================================================
  // 搜索功能
  // ============================================================
  function doSearch() {
    currentKeyword = document.getElementById('draftSearchInput').value.trim();
    document.getElementById('draftClearSearchBtn').style.display = currentKeyword ? 'inline-block' : 'none';
    currentPage = 1;
    loadDraftList();
  }

  function resetSearch() {
    currentKeyword = '';
    document.getElementById('draftSearchInput').value = '';
    document.getElementById('draftClearSearchBtn').style.display = 'none';
    currentPage = 1;
  }

  // ============================================================
  // 加载草稿总数
  // ============================================================
  function loadDraftCount() {
    api.get('/wechat/draft/count').then(function(data) {
      var count = data && data.total_count !== undefined ? data.total_count : (data.count !== undefined ? data.count : '-');
      document.getElementById('draftStatTotal').textContent = count;
    }).catch(function() {
      document.getElementById('draftStatTotal').textContent = '获取失败';
    });
  }

  // ============================================================
  // 加载开关状态
  // ============================================================
  var _switchEnabled = false;

  function loadDraftSwitch() {
    api.get('/wechat/draft/switch').then(function(data) {
      _switchEnabled = data && data.can_be_draft !== undefined ? !!data.can_be_draft : (data.switch !== undefined ? !!data.switch : false);
      var el = document.getElementById('draftStatSwitch');
      el.textContent = _switchEnabled ? '已开启' : '已关闭';
      el.style.color = _switchEnabled ? '#16a34a' : '#999';
    }).catch(function() {
      document.getElementById('draftStatSwitch').textContent = '获取失败';
    });
  }

  function toggleDraftSwitch(enabled) {
    api.put('/wechat/draft/switch', { switch: enabled }).then(function() {
      _switchEnabled = enabled;
      var el = document.getElementById('draftStatSwitch');
      el.textContent = enabled ? '已开启' : '已关闭';
      el.style.color = enabled ? '#16a34a' : '#999';
      Admin.showToast(enabled ? '草稿箱已开启' : '草稿箱已关闭');
    }).catch(function(err) {
      Admin.showToast((err && err.message) || '更新开关失败', 'error');
    });
  }

  // ============================================================
  // 加载草稿列表
  // ============================================================
  var _allDraftList = [];

  function loadDraftList() {
    var container = document.getElementById('draftListContainer');
    container.innerHTML = Components.loading('加载中...');

    api.get('/wechat/draft', { offset: (currentPage - 1) * 20, count: 20, no_content: 1 }).then(function(data) {
      var list = data && data.item ? (Array.isArray(data.item) ? data.item : [data.item]) : [];
      _allDraftList = list;
      var total = data && data.total_count ? data.total_count : list.length;

      // 计算图文总篇数（遍历所有草稿的各篇图文）
      var totalArticles = 0;
      list.forEach(function(d) {
        if (d && d.content && d.content.news_item) totalArticles += d.content.news_item.length;
        else totalArticles += 1;
      });
      document.getElementById('draftStatTotalArticles').textContent = totalArticles;

      // 客户端搜索
      if (currentKeyword) {
        var kw = currentKeyword.toLowerCase();
        list = list.filter(function(item) {
          if (!item || !item.content || !item.content.news_item) return false;
          var title = (item.content.news_item[0] && item.content.news_item[0].title || '').toLowerCase();
          var mediaId = (item.media_id || '').toLowerCase();
          return title.indexOf(kw) !== -1 || mediaId.indexOf(kw) !== -1;
        });
        total = list.length;
      }

      renderDraftTable(container, list, total);
    }).catch(function(err) {
      var msg = (err && err.message) || '请求失败';
      container.innerHTML = '<div class="empty-state"><div class="empty-icon">❌</div>' +
        '<div class="empty-text">' + Components.escapeHtml(msg) + '</div>' +
        '<button class="btn btn-primary" onclick="AdminModule._reloadDraft()">重试</button></div>';
    });
  }

  function getDraftTitle(row) {
    return (row && row.content && row.content.news_item && row.content.news_item[0]) ?
      row.content.news_item[0].title : '-';
  }

  function getDraftArticleCount(row) {
    return (row && row.content && row.content.news_item) ? row.content.news_item.length : 1;
  }

  // ============================================================
  // 表格渲染
  // ============================================================
  function renderDraftTable(container, list, total) {
    if (!list || list.length === 0) {
      container.innerHTML = '<div class="empty-state"><div class="empty-icon">📭</div><div class="empty-text">' +
        (currentKeyword ? '未搜索到匹配的草稿' : '暂无草稿，点击上方"新建草稿"创建') + '</div></div>';
      updateBatchDeleteBtn();
      return;
    }

    // 批量选择条
    var batchHtml = '<div class="batch-bar u-hidden" id="draftBatchBar">' +
      '<input type="checkbox" id="draftSelectAll" class="sel-checkbox">' +
      '<label for="draftSelectAll" style="font-size:13px;cursor:pointer;">全选本页</label>' +
      '<span style="flex:1;"></span>' +
      '<span id="draftBatchInfo" style="font-size:12px;color:#666;"></span>' +
      '</div>';

    container.innerHTML = batchHtml;

    var columns = [
      {
        label: '<input type="checkbox" id="draftHeaderCheck" class="sel-checkbox">',
        render: function(row) {
          return '<input type="checkbox" class="sel-checkbox draft-row-check" data-media-id="' + Admin.escapeHtml(row.media_id || '') + '" ' +
            (selectedIds[row.media_id] ? 'checked' : '') + '>';
        }
      },
      { label: '序号', render: function(row, idx) { return idx + 1 + (currentPage - 1) * 20; } },
      {
        label: '标题',
        render: function(row) {
          var title = Admin.escapeHtml(getDraftTitle(row));
          var cnt = getDraftArticleCount(row);
          return title + (cnt > 1 ? ' <span class="badge badge-info" style="font-size:11px;">多图(' + cnt + ')</span>' : '');
        }
      },
      {
        label: '媒体ID',
        render: function(row) {
          return '<code class="code-inline" style="font-size:12px;">' + Admin.escapeHtml(row.media_id || '-') + '</code>';
        }
      },
      {
        label: '更新时间',
        render: function(row) {
          var t = row.update_time || row.updated_at;
          if (t && typeof t === 'number' && t > 10000000000) t = Math.floor(t / 1000);
          return Admin.formatTime(t) || '-';
        }
      },
      {
        label: '操作',
        render: function(row) {
          var safeId = Admin.escapeHtml(row.media_id || '');
          var html = '<div class="table-actions">';
          html += '<button class="btn btn-text btn-sm" data-action="detail" data-media-id="' + safeId + '">👁️ 查看</button>';
          html += '<button class="btn btn-text btn-sm" data-action="edit" data-media-id="' + safeId + '">✏️ 编辑</button>';
          html += '<button class="btn btn-text btn-sm" data-action="publish" data-media-id="' + safeId + '" title="直接提交发布">📡 发布</button>';
          html += '<button class="btn btn-text btn-sm danger" data-action="delete" data-media-id="' + safeId + '">删除</button>';
          html += '</div>';
          return html;
        }
      }
    ];

    Admin.renderTable(container, columns, list);

    // 复选框事件
    container.querySelectorAll('.draft-row-check').forEach(function(cb) {
      cb.addEventListener('change', function() {
        var mid = this.dataset.mediaId;
        if (this.checked) selectedIds[mid] = true;
        else delete selectedIds[mid];
        updateBatchDeleteBtn();
      });
    });

    var headerCheck = container.querySelector('#draftHeaderCheck');
    if (headerCheck) {
      headerCheck.addEventListener('change', function() {
        container.querySelectorAll('.draft-row-check').forEach(function(cb) {
          cb.checked = this.checked;
          var mid = cb.dataset.mediaId;
          if (this.checked) selectedIds[mid] = true;
          else delete selectedIds[mid];
        }.bind(this));
        updateBatchDeleteBtn();
      });
    }

    // 操作按钮事件
    container.querySelectorAll('[data-action]').forEach(function(btn) {
      btn.addEventListener('click', function() {
        var action = this.dataset.action;
        var mid = this.dataset.mediaId;
        if (action === 'detail') viewDraftDetail(mid);
        else if (action === 'edit') editDraft(mid);
        else if (action === 'publish') quickPublish(mid);
        else if (action === 'delete') deleteDraft(mid);
      });
    });

    // 分页
    var pages = Math.ceil(total / 20) || 1;
    var bar = document.getElementById('draftPaginationBar');
    var totalEl = document.getElementById('draftPaginationTotal');
    if (totalEl) totalEl.textContent = total;
    if (bar) bar.classList.toggle('u-hidden', total <= 0);

    Admin.renderPagination(document.getElementById('draftPagination'), currentPage, pages, total, function(page) {
      currentPage = page;
      loadDraftList();
    });
  }

  function updateBatchDeleteBtn() {
    var count = Object.keys(selectedIds).length;
    var btn = document.getElementById('draftBatchDeleteBtn');
    var countEl = document.getElementById('batchDeleteCount');
    if (countEl) countEl.textContent = count;
    if (btn) btn.style.display = count > 0 ? 'inline-block' : 'none';
    var stat = document.getElementById('draftStatSelected');
    if (stat) stat.textContent = count;
  }

  // ============================================================
  // 批量删除
  // ============================================================
  function batchDeleteDrafts() {
    var ids = Object.keys(selectedIds);
    if (ids.length === 0) return;

    Admin.confirm({
      text: '确定要删除选中的 <strong>' + ids.length + '</strong> 个草稿吗？<br><small>会同步删除微信端草稿</small>',
      confirmText: '全部删除',
      danger: true,
      onOk: function() {
        var deleted = 0;
        var failed = 0;
        var total = ids.length;

        ids.forEach(function(mid, idx) {
          api.del('/wechat/draft/' + encodeURIComponent(mid)).then(function() {
            deleted++;
            delete selectedIds[mid];
            if (deleted + failed === total) {
              Admin.showToast('已删除 ' + deleted + ' / ' + total + ' 个草稿' + (failed > 0 ? '，' + failed + ' 个失败' : ''), failed > 0 ? 'warning' : 'success');
              updateBatchDeleteBtn();
              loadDraftList();
              loadDraftCount();
            }
          }).catch(function() {
            failed++;
            if (deleted + failed === total) {
              Admin.showToast('已删除 ' + deleted + ' / ' + total + ' 个草稿' + (failed > 0 ? '，' + failed + ' 个失败' : ''), failed > 0 ? 'warning' : 'success');
              updateBatchDeleteBtn();
              loadDraftList();
              loadDraftCount();
            }
          });
        });
      }
    });
  }

  // ============================================================
  // 快速发布
  // ============================================================
  function quickPublish(mediaId) {
    if (!mediaId) return;
    Admin.confirm({
      text: '将草稿 <code>' + Admin.escapeHtml(mediaId) + '</code> 直接提交发布到微信公众平台？<br><small>发布后不可撤回</small>',
      confirmText: '确认发布',
      onOk: function() {
        api.post('/wechat/publish/submit', { media_id: mediaId }).then(function() {
          Admin.showToast('发布提交成功，可前往发布管理查看状态', 'success');
        }).catch(function(err) {
          Admin.showToast((err && err.message) || '发布失败', 'error');
        });
      }
    });
  }

  // ============================================================
  // 草稿表单
  // ============================================================
  function clearDraftForm() {
    document.getElementById('draftTitleInput').value = '';
    document.getElementById('draftAuthorInput').value = '';
    document.getElementById('draftThumbInput').value = '';
    document.getElementById('draftDigestInput').value = '';
    document.getElementById('draftContentInput').value = '';
    document.getElementById('draftSourceUrlInput').value = '';
    document.getElementById('draftShowCoverInput').value = '1';
    updateCharCounts();
  }

  function openDraftForm(draftData) {
    editMediaId = draftData ? draftData.media_id : null;
    document.getElementById('draftFormTitle').textContent = editMediaId ? '✏️ 编辑草稿' : '📝 新建草稿';
    document.getElementById('draftFormSubmit').textContent = '保存草稿';

    clearDraftForm();

    var newsItem = null;
    if (draftData && draftData.content && draftData.content.news_item) {
      newsItem = draftData.content.news_item[0];
    } else if (draftData && draftData.news_item) {
      newsItem = draftData.news_item[0];
    }
    if (newsItem) {
      var ni = newsItem;
      document.getElementById('draftTitleInput').value = ni.title || '';
      document.getElementById('draftAuthorInput').value = ni.author || '';
      document.getElementById('draftThumbInput').value = ni.thumb_media_id || '';
      document.getElementById('draftDigestInput').value = ni.digest || '';
      document.getElementById('draftContentInput').value = ni.content || '';
      document.getElementById('draftSourceUrlInput').value = ni.content_source_url || '';
      document.getElementById('draftShowCoverInput').value = (ni.show_cover_pic !== undefined) ? String(ni.show_cover_pic) : '1';
      updateCharCounts();
    }

    document.getElementById('draftFormModal').classList.remove('u-hidden');
    document.getElementById('draftTitleInput').focus();
  }

  function closeDraftForm() {
    document.getElementById('draftFormModal').classList.add('u-hidden');
    editMediaId = null;
  }

  function submitDraft() {
    if (draftFormLoading) return;

    var title = document.getElementById('draftTitleInput').value.trim();
    var author = document.getElementById('draftAuthorInput').value.trim();
    var thumbMediaId = document.getElementById('draftThumbInput').value.trim();
    var digest = document.getElementById('draftDigestInput').value.trim();
    var content = document.getElementById('draftContentInput').value.trim();
    var sourceUrl = document.getElementById('draftSourceUrlInput').value.trim();
    var showCover = parseInt(document.getElementById('draftShowCoverInput').value) || 1;

    if (!title) { Admin.showToast('请输入标题', 'warning'); return; }
    if (title.length > 50) { Admin.showToast('标题不能超过50个字', 'warning'); return; }
    if (!thumbMediaId) { Admin.showToast('请填写封面缩略图 Media ID', 'warning'); return; }
    if (!content) { Admin.showToast('请输入正文内容', 'warning'); return; }
    if (content.replace(/<[^>]+>/g, '').length < 2) { Admin.showToast('正文内容不能少于2个有效字符', 'warning'); return; }
    if (digest && digest.length > 120) { Admin.showToast('摘要不能超过120个字', 'warning'); return; }
    if (sourceUrl && !/^https?:\/\/.+/.test(sourceUrl)) { Admin.showToast('原文链接格式不正确', 'warning'); return; }

    var articles = [{
      title: title, author: author, thumb_media_id: thumbMediaId,
      digest: digest, content: content,
      content_source_url: sourceUrl, show_cover_pic: showCover
    }];

    draftFormLoading = true;
    var btn = document.getElementById('draftFormSubmit');
    btn.disabled = true;
    btn.textContent = '保存中...';

    var isNew = !editMediaId;
    var promise;
    if (editMediaId) {
      promise = api.put('/wechat/draft/' + encodeURIComponent(editMediaId), { media_id: editMediaId, index: 0, articles: articles });
    } else {
      promise = api.post('/wechat/draft', { articles: articles });
    }

    promise.then(function(resp) {
      closeDraftForm();
      if (isNew) {
        // 创建成功显示结果弹窗
        var newMediaId = (resp && resp.media_id) || '';
        showCreateResult(title, newMediaId);
      } else {
        Admin.showToast('草稿已更新');
      }
      currentPage = 1;
      resetSearch();
      loadDraftList();
      loadDraftCount();
    }).catch(function(err) {
      Admin.showToast((err && err.message) || '保存失败', 'error');
    }).finally(function() {
      draftFormLoading = false;
      btn.disabled = false;
      btn.textContent = '保存草稿';
    });
  }

  // ============================================================
  // 创建成功弹窗
  // ============================================================
  function showCreateResult(title, mediaId) {
    var el = document.getElementById('draftCreateResultContent');
    el.innerHTML = '<div style="font-size:16px;font-weight:600;margin-bottom:8px;">草稿「' + Admin.escapeHtml(title) + '」创建成功</div>' +
      (mediaId ? '<div style="font-size:13px;color:#666;margin-bottom:4px;">媒体ID：</div>' +
        '<div><code style="background:#f0fdf4;padding:6px 12px;border-radius:4px;font-size:13px;">' + Admin.escapeHtml(mediaId) + '</code></div>' : '') +
      '<div style="font-size:12px;color:#999;margin-top:8px;">💡 可在发布管理中将此草稿提交发布</div>';
    document.getElementById('draftCreateResultModal').classList.remove('u-hidden');
  }

  function closeCreateResult() {
    document.getElementById('draftCreateResultModal').classList.add('u-hidden');
  }

  // ============================================================
  // 草稿详情弹窗
  // ============================================================
  var _detailMediaId = null;

  function closeDetailModal() {
    document.getElementById('draftDetailModal').classList.add('u-hidden');
    _detailMediaId = null;
  }

  function viewDraftDetail(mediaId) {
    if (!mediaId) { Admin.showToast('无效的媒体ID', 'error'); return; }
    _detailMediaId = mediaId;

    var modal = document.getElementById('draftDetailModal');
    var bodyEl = document.getElementById('draftDetailBody');
    var editBtn = document.getElementById('draftDetailEditBtn');

    modal.classList.remove('u-hidden');
    bodyEl.innerHTML = '<p class="text-center text-muted">加载中...</p>';
    document.getElementById('draftDetailTitle').textContent = '📄 草稿详情';
    editBtn.dataset.mediaId = mediaId;

    api.get('/wechat/draft/' + encodeURIComponent(mediaId)).then(function(data) {
      if (!data) {
        bodyEl.innerHTML = '<p class="text-center text-danger">获取草稿失败：响应为空</p>';
        return;
      }

      var ni = null;
      if (data.content && data.content.news_item) ni = data.content.news_item[0];
      else if (data.news_item) ni = data.news_item[0];

      var html = '<div class="publish-detail">';

      // 基本信息
      html += '<div class="detail-section" style="margin-bottom:16px;">';
      html += '<h4 style="font-size:14px;color:#333;margin:0 0 8px;border-bottom:1px solid #eee;padding-bottom:6px;">基本信息</h4>';
      html += '<table style="width:100%;font-size:13px;border-collapse:collapse;">';
      html += '<tr><td style="color:#999;width:100px;padding:4px 8px;">媒体ID</td><td style="padding:4px 8px;"><code>' + Admin.escapeHtml(data.media_id || '-') + '</code></td></tr>';
      if (data.update_time) {
        var ut = data.update_time;
        if (ut > 10000000000) ut = Math.floor(ut / 1000);
        html += '<tr><td style="color:#999;padding:4px 8px;">更新时间</td><td style="padding:4px 8px;">' + (Admin.formatTime(ut) || '-') + '</td></tr>';
      }
      html += '</table>';
      html += '</div>';

      if (ni) {
        html += '<div class="detail-section" style="margin-bottom:8px;">';
        html += '<h4 style="font-size:14px;color:#333;margin:0 0 8px;border-bottom:1px solid #eee;padding-bottom:6px;">' +
          Admin.escapeHtml(ni.title || '无标题') + '</h4>';

        html += '<table style="width:100%;font-size:12px;border-collapse:collapse;">';
        html += '<tr><td style="color:#999;width:60px;padding:2px 4px;">作者</td><td style="padding:2px 4px;">' + Admin.escapeHtml(ni.author || '-') + '</td></tr>';
        if (ni.digest) html += '<tr><td style="color:#999;padding:2px 4px;">摘要</td><td style="padding:2px 4px;">' + Admin.escapeHtml(ni.digest) + '</td></tr>';
        if (ni.content_source_url) {
          html += '<tr><td style="color:#999;padding:2px 4px;">原文</td><td style="padding:2px 4px;"><a href="' + Admin.escapeHtml(ni.content_source_url) + '" target="_blank" rel="noopener">' + Admin.escapeHtml(ni.content_source_url) + '</a></td></tr>';
        }
        html += '<tr><td style="color:#999;padding:2px 4px;">封面</td><td style="padding:2px 4px;">' + (ni.show_cover_pic ? '显示' : '不显示') + ' (media_id: ' + Admin.escapeHtml(ni.thumb_media_id || '-') + ')</td></tr>';
        html += '</table>';

        if (ni.content) {
          html += '<div style="margin-top:8px;border-top:1px solid #eee;padding-top:8px;">';
          html += '<strong style="font-size:12px;">正文内容：</strong>';
          html += '<div style="margin-top:4px;font-size:13px;line-height:1.7;color:#333;max-height:300px;overflow-y:auto;padding:8px;background:#fff;border:1px solid #eee;border-radius:4px;">' + ni.content + '</div>';
          html += '</div>';
        }
        html += '</div>';
      } else {
        html += '<p class="text-muted" style="text-align:center;padding:20px;">草稿内容为空</p>';
      }

      html += '</div>';
      bodyEl.innerHTML = html;
      document.getElementById('draftDetailTitle').textContent = '📄 ' + Admin.escapeHtml(ni ? ni.title : '草稿详情');
    }).catch(function(err) {
      bodyEl.innerHTML = '<p class="text-center text-danger">' + Admin.escapeHtml((err && err.message) || '获取草稿失败') + '</p>';
    });
  }

  // ============================================================
  // 编辑 / 删除
  // ============================================================
  function editDraft(mediaId) {
    if (!mediaId) { Admin.showToast('无效的媒体ID', 'error'); return; }
    api.get('/wechat/draft/' + encodeURIComponent(mediaId)).then(function(data) {
      openDraftForm(data || {});
    }).catch(function(err) {
      Admin.showToast((err && err.message) || '获取草稿失败', 'error');
    });
  }

  function deleteDraft(mediaId) {
    if (!mediaId) { Admin.showToast('无效的媒体ID', 'error'); return; }
    Admin.confirm({
      text: '确定要删除该草稿吗？<br><small>会同步删除微信端草稿，删除后不可恢复</small>',
      confirmText: '删除',
      danger: true,
      onOk: function() {
        api.del('/wechat/draft/' + encodeURIComponent(mediaId)).then(function() {
          delete selectedIds[mediaId];
          Admin.showToast('草稿已删除');
          updateBatchDeleteBtn();
          loadDraftList();
          loadDraftCount();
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
    closeDraftForm();
    closeDetailModal();
    closeCreateResult();
  }

  window.AdminModule = {
    render: render,
    cleanup: cleanup,
    _reloadDraft: function() { currentPage = 1; resetSearch(); loadAll(); },
    _editDraft: editDraft,
    _deleteDraft: deleteDraft
  };
})();
