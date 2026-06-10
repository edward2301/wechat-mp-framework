/* ============================================================
   素材管理模块 - 网格卡片 / 表格双视图 + 点击预览
   ============================================================ */

(function() {

  var currentPage = 1;
  var currentType = '';
  var currentKeyword = '';
  var viewMode = 'grid'; // grid | table
  var uploading = false;
  var selectedUploadType = ''; // 用户选择的素材上传类型
  var currentMediaTab = 'permanent'; // permanent | temporary

  // 批量选择
  var selectedIds = {};   // { "id": true }
  var pageData = [];      // 当前页数据

  // 微信公众平台素材格式与大小限制（与后端 handler.go 保持一致）
  var MEDIA_LIMITS = {
    image: { maxSize: 2 * 1024 * 1024, label: '2 MB', exts: ['bmp','png','jpg','jpeg','gif'], desc: '图片 (BMP/PNG/JPG/GIF) ≤ 2MB' },
    voice: { maxSize: 2 * 1024 * 1024, label: '2 MB', exts: ['mp3','wma','wav','amr','m4a','ogg'], desc: '语音 (MP3/WMA/WAV/AMR) ≤ 2MB, ≤ 60秒' },
    video: { maxSize: 10 * 1024 * 1024, label: '10 MB', exts: ['mp4'], desc: '视频 (MP4) ≤ 10MB' },
    thumb: { maxSize: 64 * 1024, label: '64 KB', exts: ['jpg','jpeg'], desc: '缩略图 (JPG) ≤ 64KB' }
  };

  // ============================================================
  // 渲染入口
  // ============================================================
  function render(container) {
    container.innerHTML = `
      <div class="page-header" style="flex-wrap:wrap;">
        <h2 class="page-title">素材</h2>
        <div class="page-tabs" id="mediaTabs" style="display:flex;gap:0;">
          <button class="tab-btn active" data-tab="permanent" id="tabPermanent" style="padding:8px 16px;font-size:14px;border:1.5px solid var(--border-default);background:var(--md-primary);color:#fff;cursor:pointer;border-radius:6px 0 0 6px;">📦 永久素材</button>
          <button class="tab-btn" data-tab="temporary" id="tabTemporary" style="padding:8px 16px;font-size:14px;border:1.5px solid var(--border-default);border-left:none;background:var(--bg-card);color:var(--text-secondary);cursor:pointer;border-radius:0 6px 6px 0;">⏳ 临时素材</button>
        </div>
      </div>

      <div class="upload-area" id="uploadArea">
        <div class="upload-type-selector">
          <div class="upload-type-label">请选择素材类型：</div>
          <div class="upload-type-btns" id="uploadTypeBtns">
            <button class="upload-type-btn" data-type="image">🖼 图片</button>
            <button class="upload-type-btn" data-type="voice">🎵 语音</button>
            <button class="upload-type-btn" data-type="video">🎬 视频</button>
            <button class="upload-type-btn" data-type="thumb">📌 缩略图</button>
            <button class="upload-type-btn permanent-only" data-type="news" id="newsTypeBtn">📰 新建图文</button>
          </div>
        </div>
        <div class="upload-dropzone disabled" id="uploadDropzone">
          <div class="upload-icon">📁</div>
          <div class="upload-text" id="uploadText">请先选择素材类型</div>
          <div class="upload-hint" id="uploadHint">选择类型后可点击或拖拽文件上传</div>
          <input type="file" id="uploadFileInput" class="hide-input" accept="">
          <div class="upload-progress-bar" id="uploadProgress">
            <div class="progress-track"><div class="progress-fill" id="uploadProgressFill"></div></div>
            <div class="progress-text" id="uploadProgressText"></div>
          </div>
        </div>
      </div>

      <div class="media-stat-row" id="mediaStatRow"></div>

      <div class="temp-notice-info" id="tempNoticeInfo" style="display:none;padding:10px 14px;background:var(--bg-secondary);border:1px solid var(--border-subtle);border-radius:6px;margin-bottom:14px;font-size:13px;color:var(--text-secondary);line-height:1.6;">
        ⚠️ <strong>微信 API 限制</strong>：微信官方未提供「获取临时素材列表」接口（<code>batchget_material</code> 仅适用于永久素材），因此临时素材不支持「从微信同步」功能。已上传的临时素材可在本地列表查看和管理。
      </div>

      <div class="media-toolbar">
        <div class="media-toolbar-left">
          <select id="mediaTypeFilter" class="form-control filter-select-inline">
            <option value="">全部类型</option>
            <option value="image">图片</option>
            <option value="voice">语音</option>
            <option value="video">视频</option>
            <option value="thumb">缩略图</option>
            <option value="news" class="permanent-only">图文</option>
          </select>
          <div class="search-field">
            <div class="search-input-wrap">
              <svg class="search-icon" width="20" height="20" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round"><circle cx="11" cy="11" r="8"/><line x1="21" y1="21" x2="16.65" y2="16.65"/></svg>
              <input type="text" id="mediaSearchInput" class="search-input" placeholder="搜索素材..." autocomplete="off">
            </div>
            <button class="btn btn-primary btn-sm" id="mediaSearchBtn">搜索</button>
          </div>
        </div>
        <div class="media-toolbar-right">
          <button class="btn btn-outline btn-sm permanent-only" id="mediaSyncBtn">从微信同步</button>
          <div class="view-toggle">
            <button class="view-btn active" id="viewGridBtn" title="网格视图">▦</button>
            <button class="view-btn" id="viewTableBtn" title="列表视图">☰</button>
          </div>
        </div>
      </div>

      <div class="batch-actions-bar u-hidden" id="batchActionsBar" style="display:flex;align-items:center;gap:10px;padding:10px 16px;background:var(--md-primary);color:#fff;border-radius:8px;margin-bottom:14px;font-size:14px;">
        <span class="batch-count" id="batchCountText" style="font-weight:600;">已选 0 项</span>
        <span style="flex:1;"></span>
        <button class="btn btn-sm" id="batchSelectAllBtn" style="background:rgba(255,255,255,0.2);color:#fff;border:1px solid rgba(255,255,255,0.3);">全选</button>
        <button class="btn btn-sm" id="batchDeleteBtn" style="background:#dc3545;color:#fff;border:none;">🗑 批量删除</button>
        <button class="btn btn-sm" id="batchClearBtn" style="background:rgba(255,255,255,0.15);color:#fff;border:1px solid rgba(255,255,255,0.3);">✕ 取消</button>
      </div>

      <div id="mediaListContainer"><div class="media-empty-hint">👆 请选择素材类型后查看</div></div>
      <div class="pagination-bar u-hidden" id="mediaPaginationBar">
        <span class="pagination-info">共 <strong id="mediaPaginationTotal">0</strong> 条</span>
        <div class="pagination" id="mediaPagination"></div>
      </div>

      <!-- 视频信息填写弹窗 -->
      <div class="modal-overlay u-hidden" id="videoInfoModal">
        <div class="modal">
          <div class="modal-header">
            <h3>🎬 视频素材信息</h3>
            <button class="modal-close" id="videoInfoClose">×</button>
          </div>
          <div class="modal-body">
            <p class="video-modal-hint">上传视频素材需要填写标题和简介</p>
            <div class="form-group">
              <label class="form-label">视频标题 <span class="required"></span></label>
              <input type="text" id="videoTitleInput" class="form-control" placeholder="请输入视频标题，最多64个字符" maxlength="64">
            </div>
            <div class="form-group">
              <label class="form-label">视频简介</label>
              <textarea id="videoIntroInput" class="form-control" placeholder="请输入视频简介（选填），最多120个字符" rows="3" maxlength="120"></textarea>
            </div>
          </div>
          <div class="modal-footer">
            <button class="btn btn-outline" id="videoInfoCancel">取消</button>
            <button class="btn btn-primary" id="videoInfoSubmit">确认上传</button>
          </div>
        </div>
      </div>

      <!-- 图文创建弹窗 -->
      <div class="modal-overlay u-hidden" id="newsFormModal">
        <div class="modal modal-news">
          <div class="modal-header">
            <h3>📰 新建图文素材</h3>
            <button class="modal-close" id="newsFormClose">×</button>
          </div>
          <div class="modal-body">
            <p class="news-form-hint">提交后将通过微信 API 上传永久图文素材</p>
            <div class="form-group">
              <label class="form-label">标题 <span class="required"></span></label>
              <input type="text" id="newsTitleInput" class="form-control" placeholder="请输入图文标题，最多64个字符" maxlength="64">
            </div>
            <div class="form-group">
              <label class="form-label">作者</label>
              <input type="text" id="newsAuthorInput" class="form-control" placeholder="请输入作者名（选填）" maxlength="64">
            </div>
            <div class="form-group">
              <label class="form-label">封面缩略图 <span class="required"></span></label>
              <div class="thumb-picker" id="newsThumbPicker" style="position:relative;">
                <div class="thumb-picker-search" style="display:flex;gap:8px;margin-bottom:6px;">
                  <input type="text" id="field_thumb_name" class="form-control" placeholder="输入缩略图名称搜索…" style="flex:1;" autocomplete="off">
                  <input type="hidden" id="newsThumbInput" value="">
                  <button type="button" class="btn btn-sm btn-outline" id="btnPickThumb">浏览…</button>
                </div>
                <div id="thumbAutocompleteDropdown" style="display:none;position:absolute;top:100%;left:0;right:48px;z-index:9999;max-height:240px;overflow-y:auto;background:var(--bg-primary);border:1px solid var(--border-color);border-top:none;border-radius:0 0 6px 6px;box-shadow:0 8px 24px rgba(0,0,0,0.15);"></div>
                <div class="thumb-picker-display" id="thumbPickerDisplay" style="display:none;"></div>
              </div>
            </div>
            <div class="form-group">
              <label class="form-label">摘要</label>
              <textarea id="newsDigestInput" class="form-control" placeholder="请输入图文摘要（选填），最多120个字符" rows="2" maxlength="120"></textarea>
            </div>
            <div class="form-group">
              <label class="form-label">正文内容 <span class="required"></span></label>
              <textarea id="newsContentInput" class="form-control news-content-input" placeholder="请输入图文正文（支持 HTML）"></textarea>
            </div>
            <div class="form-group">
              <label class="form-label">原文链接（选填）</label>
              <input type="text" id="newsSourceUrlInput" class="form-control" placeholder="https://... (选填)" maxlength="255">
            </div>
            <div class="form-group">
              <label class="form-label">是否显示封面</label>
              <select id="newsShowCoverInput" class="form-control" style="width:auto;">
                <option value="1">显示封面</option>
                <option value="0">不显示封面</option>
              </select>
            </div>
          </div>
          <div class="modal-footer">
            <button class="btn btn-outline" id="newsFormCancel">取消</button>
            <button class="btn btn-primary" id="newsFormSubmit">提交图文</button>
          </div>
        </div>
      </div>

      <!-- 缩略图选择器弹窗 -->
      <div class="modal-overlay u-hidden" id="thumbPickerModal">
        <div class="modal modal-thumb-picker">
          <div class="modal-header">
            <h3>📌 选择封面缩略图</h3>
            <button class="modal-close" id="thumbPickerClose">×</button>
          </div>
          <div class="modal-body">
            <div class="thumb-picker-search" style="margin-bottom:12px;display:flex;gap:8px;">
              <input type="text" id="thumbSearchInput" class="form-control" placeholder="搜索缩略图名称..." style="flex:1;">
              <button class="btn btn-sm btn-outline" id="thumbSearchBtn">搜索</button>
            </div>
            <div class="thumb-picker-grid" id="thumbPickerGrid">
              <p class="u-text-muted u-text-13" style="grid-column:1/-1;text-align:center;padding:24px 0;">输入名称后点击搜索</p>
            </div>
          </div>
          <div class="modal-footer">
            <span class="thumb-picker-selected-hint" id="thumbPickerHint" style="font-size:12px;color:var(--text-tertiary);flex:1;"></span>
            <button class="btn btn-outline" id="thumbPickerCancel">取消</button>
            <button class="btn btn-primary" id="thumbPickerConfirm" disabled>确认选择</button>
          </div>
        </div>
      </div>
    `;

    // 事件绑定
    // 类型选择按钮
    container.querySelectorAll('.upload-type-btn').forEach(function(btn) {
      btn.addEventListener('click', function(e) {
        e.stopPropagation();
        var type = this.dataset.type;
        // 临时素材不支持图文
        if (type === 'news' && currentMediaTab === 'temporary') {
          Admin.showToast('临时素材不支持图文类型', 'warning');
          return;
        }
        selectUploadType(type);
      });
    });

    // 上传区域点击（需先选择类型）
    var dropzone = document.getElementById('uploadDropzone');
    dropzone.addEventListener('click', function(e) {
      if (uploading) return;
      if (!selectedUploadType) {
        Admin.showToast('请先选择素材类型', 'warning');
        return;
      }
      if (selectedUploadType === 'news') {
        showNewsForm();
        return;
      }
      document.getElementById('uploadFileInput').click();
    });

    // 文件选择事件
    document.getElementById('uploadFileInput').addEventListener('change', function(e) {
      if (this.files && this.files[0]) uploadFile(this.files[0]);
    });
    document.getElementById('mediaTypeFilter').addEventListener('change', function() {
      currentType = this.value;
      currentPage = 1;
      updateStatActive();
      loadList();
      // news 类型时激活上传区为"新建图文"模式
      if (this.value === 'news') {
        selectUploadType('news');
      } else if (this.value && MEDIA_LIMITS[this.value]) {
        selectUploadType(this.value);
      }
    });
    document.getElementById('mediaSearchBtn').addEventListener('click', function() {
      currentKeyword = document.getElementById('mediaSearchInput').value.trim();
      currentPage = 1;
      loadList();
    });
    document.getElementById('mediaSearchInput').addEventListener('keydown', function(e) {
      if (e.key === 'Enter') {
        currentKeyword = this.value.trim();
        currentPage = 1;
        loadList();
      }
    });
    document.getElementById('mediaSyncBtn').addEventListener('click', syncFromWechat);
    document.getElementById('viewGridBtn').addEventListener('click', function() {
      viewMode = 'grid';
      this.classList.add('active');
      document.getElementById('viewTableBtn').classList.remove('active');
      loadList();
    });
    document.getElementById('viewTableBtn').addEventListener('click', function() {
      viewMode = 'table';
      this.classList.add('active');
      document.getElementById('viewGridBtn').classList.remove('active');
      loadList();
    });

    // 拖拽上传（需先选择类型）
    var uploadArea = document.getElementById('uploadArea');
    uploadArea.addEventListener('dragover', function(e) {
      e.preventDefault();
      if (!uploading && selectedUploadType) this.classList.add('dragover');
    });
    uploadArea.addEventListener('dragleave', function() {
      this.classList.remove('dragover');
    });
    uploadArea.addEventListener('drop', function(e) {
      e.preventDefault();
      this.classList.remove('dragover');
      if (!selectedUploadType) {
        Admin.showToast('请先选择素材类型', 'warning');
        return;
      }
      if (!uploading && e.dataTransfer.files && e.dataTransfer.files[0]) {
        uploadFile(e.dataTransfer.files[0]);
      }
    });

    // 点击网格卡片 -> 预览/lightbox（事件委托，绑定到 document 防止容器重建后丢失）
    document.addEventListener('click', function(e) {
      // 仅处理 #mediaListContainer 内的事件
      if (!e.target.closest('#mediaListContainer')) return;
      // 不拦截 checkbox、按钮、链接
      if (e.target.closest('input[type="checkbox"], button, a, label')) return;
      var card = e.target.closest('.media-card');
      if (!card) return;
      var url = card.dataset.url;
      var type = card.dataset.type;
      var name = card.dataset.name;
      if (!url) return;

      if (type === 'video') {
        openVideoLightbox(url, name);
      } else if (type === 'voice') {
        openAudioLightbox(url, name);
      } else if (type === 'image' || type === 'thumb') {
        openLightbox(url, name);
      }
    });

    // checkbox 勾选 —— 单独用 change 事件委托，不跟 lightbox 混
    document.addEventListener('change', function(e) {
      var cb = e.target.closest('.media-batch-check');
      if (cb) {
        toggleSelect(cb.dataset.id, cb.checked);
        return;
      }
      var selAll = e.target.closest('#selectAllCheckbox');
      if (selAll) {
        var container = document.getElementById('mediaListContainer');
        if (!container) return;
        container.querySelectorAll('.media-batch-check').forEach(function(c) {
          c.checked = selAll.checked;
          toggleSelect(c.dataset.id, selAll.checked);
        });
      }
    });

    // 批量操作栏按钮
    document.getElementById('batchSelectAllBtn').addEventListener('click', toggleSelectAll);
    document.getElementById('batchDeleteBtn').addEventListener('click', batchDelete);
    document.getElementById('batchClearBtn').addEventListener('click', clearSelection);

    // ESC 关闭 lightbox / video lightbox / news form
    document.addEventListener('keydown', function(e) {
      if (e.key === 'Escape') { closeLightbox(); closeVideoLightbox(); closeAudioLightbox(); closeNewsForm(); }
    });

    // 图文创建弹窗事件
    document.getElementById('newsFormClose').addEventListener('click', closeNewsForm);
    document.getElementById('newsFormCancel').addEventListener('click', closeNewsForm);
    document.getElementById('newsFormSubmit').addEventListener('click', submitNews);
    // 点击遮罩关闭
    document.getElementById('newsFormModal').addEventListener('click', function(e) {
      if (e.target === this) closeNewsForm();
    });

    // 缩略图选择器事件
    document.getElementById('btnPickThumb').addEventListener('click', openThumbPicker);
    document.getElementById('thumbPickerClose').addEventListener('click', closeThumbPicker);
    document.getElementById('thumbPickerCancel').addEventListener('click', closeThumbPicker);
    document.getElementById('thumbPickerConfirm').addEventListener('click', confirmThumbSelect);
    document.getElementById('thumbPickerModal').addEventListener('click', function(e) {
      if (e.target === this) closeThumbPicker();
    });
    document.getElementById('thumbSearchBtn').addEventListener('click', function() { loadThumbList(); });
    document.getElementById('thumbSearchInput').addEventListener('keydown', function(e) {
      if (e.key === 'Enter') { e.preventDefault(); loadThumbList(); }
    });

    // Tab 切换
    document.querySelectorAll('#mediaTabs .tab-btn').forEach(function(btn) {
      btn.addEventListener('click', function() {
        switchMediaTab(this.dataset.tab);
      });
    });

    loadCount();
  }

  // ============================================================
  // Tab 切换：永久素材 / 临时素材
  // ============================================================
  function switchMediaTab(tab) {
    if (currentMediaTab === tab) return;
    currentMediaTab = tab;

    // 按钮高亮（inline 样式切换）
    document.querySelectorAll('#mediaTabs .tab-btn').forEach(function(b) {
      var isActive = b.dataset.tab === tab;
      b.style.background = isActive ? 'var(--md-primary)' : 'var(--bg-card)';
      b.style.color = isActive ? '#fff' : 'var(--text-secondary)';
      b.classList.toggle('active', isActive);
    });

    // 永久素材专属元素的显隐
    var permElems = document.querySelectorAll('.permanent-only');
    var isPermanent = tab === 'permanent';

    permElems.forEach(function(el) {
      el.style.display = isPermanent ? '' : 'none';
      if (el.tagName === 'OPTION') {
        el.disabled = !isPermanent;
      }
    });

    // 临时素材专属提示
    var tempNotice = document.getElementById('tempNoticeInfo');
    if (tempNotice) {
      tempNotice.style.display = tab === 'temporary' ? '' : 'none';
    }

    // 临时素材没有图文类型，如果当前选中了 news 则重置
    if (!isPermanent && currentType === 'news') {
      currentType = '';
      var typeFilter = document.getElementById('mediaTypeFilter');
      if (typeFilter) typeFilter.value = '';
    }

    // 临时素材没有 news，如果选中了 news 的上传类型也重置
    if (!isPermanent && selectedUploadType === 'news') {
      selectedUploadType = '';
      var dropzone = document.getElementById('uploadDropzone');
      if (dropzone) dropzone.classList.add('disabled');
      var uploadText = document.getElementById('uploadText');
      if (uploadText) uploadText.textContent = '请先选择素材类型';
    }

    // 重载
    currentPage = 1;
    loadList();
    loadCount();
    loadTabStats();
  }

  // Tab 统计
  function loadTabStats() {
    if (currentMediaTab !== 'permanent') return;
    // 永久素材页面顶部统计由 loadCount 处理
  }

  // ============================================================
  // 加载列表
  // ============================================================
  function loadList() {
    // 换页/筛选时清空勾选
    selectedIds = {};
    pageData = [];
    var container = document.getElementById('mediaListContainer');
    container.innerHTML = Components.loading('加载中...');

    var params = '?page=' + currentPage + '&page_size=' + pageSize();
    if (currentType) params += '&type=' + currentType;
    if (currentKeyword) params += '&keyword=' + encodeURIComponent(currentKeyword);
    // 临时素材筛选
    if (currentMediaTab === 'temporary') {
      params += '&is_temporary=true';
    } else if (currentMediaTab === 'permanent') {
      params += '&is_temporary=false';
    }

    var url = currentKeyword ? '/wechat/media/search' + params : '/wechat/media' + params;

    api.get(url).then(function(data) {
      var list = data && data.list ? data.list : (Array.isArray(data) ? data : []);
      var total = data && data.total ? data.total : (Array.isArray(data) ? data.length : 0);

      if (viewMode === 'grid') {
        renderGrid(container, list);
      } else {
        renderTableView(container, list);
      }

      // 分页
      var pages = Math.ceil(total / pageSize()) || 1;
      var bar = document.getElementById('mediaPaginationBar');
      document.getElementById('mediaPaginationTotal').textContent = total;
      bar.classList.toggle('u-hidden', total <= 0);

      Admin.renderPagination(document.getElementById('mediaPagination'), currentPage, pages, total, function(page) {
        currentPage = page;
        loadList();
      });
    }).catch(function() {
      container.innerHTML = Components.emptyState('加载失败', '❌', false);
      document.getElementById('mediaPaginationBar').classList.add('u-hidden');
    });
  }

  function pageSize() { return viewMode === 'grid' ? 24 : 20; }

  // ============================================================
  // 分类统计卡片
  // ============================================================
  function loadCount() {
    var countUrl = '/wechat/media/count';
    if (currentMediaTab === 'temporary') {
      countUrl += '?is_temporary=true';
    } else if (currentMediaTab === 'permanent') {
      countUrl += '?is_temporary=false';
    }
    api.get(countUrl).then(function(counts) {
      var el = document.getElementById('mediaStatRow');
      // 即使没有素材数据（空对象或接口异常），也始终渲染类型卡片
      counts = counts || {};

      var types = [
        { key: 'image', icon: '🖼', label: '图片' },
        { key: 'voice', icon: '🎵', label: '语音' },
        { key: 'video', icon: '🎬', label: '视频' },
        { key: 'news',  icon: '📰', label: '图文', permanentOnly: true },
        { key: 'thumb', icon: '📌', label: '缩略图' }
      ];

      var html = '';
      types.forEach(function(t) {
        if (t.permanentOnly && currentMediaTab === 'temporary') return;
        var cnt = counts[t.key] || 0;
        html += '<div class="media-stat-card' + (currentType === t.key ? ' active' : '') +
                '" data-type="' + t.key + '" onclick="AdminModule._selectType(\'' + t.key + '\')">' +
                '<div class="stat-icon">' + t.icon + '</div>' +
                '<div class="stat-info">' +
                '<span class="stat-count">' + cnt + '</span>' +
                '<span class="stat-label">' + t.label + '</span>' +
                '</div></div>';
      });

      el.innerHTML = html;
    }).catch(function() {
      // 接口失败时也兜底渲染类型卡片
      var el = document.getElementById('mediaStatRow');
      if (!el || el.children.length > 0) return;

      var types = [
        { key: 'image', icon: '🖼', label: '图片' },
        { key: 'voice', icon: '🎵', label: '语音' },
        { key: 'video', icon: '🎬', label: '视频' },
        { key: 'news',  icon: '📰', label: '图文', permanentOnly: true },
        { key: 'thumb', icon: '📌', label: '缩略图' }
      ];
      var html = '';
      types.forEach(function(t) {
        if (t.permanentOnly && currentMediaTab === 'temporary') return;
        html += '<div class="media-stat-card" data-type="' + t.key + '" onclick="AdminModule._selectType(\'' + t.key + '\')">' +
                '<div class="stat-icon">' + t.icon + '</div>' +
                '<div class="stat-info">' +
                '<span class="stat-count">0</span>' +
                '<span class="stat-label">' + t.label + '</span>' +
                '</div></div>';
      });
      el.innerHTML = html;
    });
  }

  // 更新卡片高亮
  window.updateStatActive = function() {
    var cards = document.querySelectorAll('.media-stat-card');
    cards.forEach(function(c) {
      c.classList.toggle('active', c.dataset.type === currentType);
    });
  };

  // ============================================================
  // 网格视图
  // ============================================================
  function renderGrid(container, data) {
    pageData = data || [];
    if (!data || data.length === 0) {
      container.innerHTML = Components.emptyState('暂无素材', '📭', false);
      updateBatchBar();
      return;
    }

    var html = '<div class="media-grid">';
    data.forEach(function(item) {
      var ck = selectedIds[item.id] ? ' checked' : '';
      html += '<div class="media-card-wrapper" style="position:relative;">';
      html += '<input type="checkbox" class="media-checkbox media-batch-check" data-id="' + item.id + '"' + ck + ' style="position:absolute;top:6px;left:6px;z-index:10;width:20px;height:20px;cursor:pointer;accent-color:var(--md-primary);">';
      html += Components.mediaCard(item);
      html += '</div>';
    });
    html += '</div>';
    container.innerHTML = html;
    updateBatchBar();
  }

  // ============================================================
  // 表格视图
  // ============================================================
  function renderTableView(container, data) {
    pageData = data || [];
    var columns = [
      {
        label: '<input type="checkbox" id="selectAllCheckbox" title="全选/取消全选" style="cursor:pointer;">',
        width: '40px',
        render: function(row) {
          var ck = selectedIds[row.id] ? ' checked' : '';
          return '<input type="checkbox" class="media-batch-check" data-id="' + row.id + '"' + ck + ' style="cursor:pointer;">';
        }
      },
      { label: 'ID', field: 'id' },
      {
        label: '类型',
        render: function(row) {
          var icons = {image:'🖼', voice:'🎵', video:'🎬', thumb:'📌', news:'📰'};
          return (icons[row.media_type] || '📄') + ' ' + (row.media_type || '-');
        }
      },
      {
        label: '名称',
        render: function(row) { return Components.escapeHtml(row.name || '-'); }
      },
      {
        label: '媒体ID',
        render: function(row) { return '<code class="code-inline">' + Components.escapeHtml(row.media_id || '-') + '</code>'; }
      },
      {
        label: '大小',
        render: function(row) { return row.file_size ? Admin.formatSize(row.file_size) : '-'; }
      },
      {
        label: '更新时间',
        render: function(row) { return Admin.formatTime(row.update_time) || Admin.formatTime(row.updated_at); }
      },
      {
        label: '操作',
        render: function(row) {
          var html = '<div class="table-actions">';
          // 所有可预览类型统一走后端代理接口
          if (row.media_id) {
            var proxyUrl = (row.is_temporary)
              ? '/wechat/media/temp/download/' + row.media_id
              : '/wechat/media/download/' + row.media_id;
            if (row.media_type === 'video' || row.media_type === 'voice') {
              html += '<a class="btn btn-text btn-sm" href="' + Components.escapeHtml(proxyUrl) + '" target="_blank" title="播放">▶</a>';
            } else if (row.media_type === 'image' || row.media_type === 'thumb') {
              html += '<a class="btn btn-text btn-sm" href="' + Components.escapeHtml(proxyUrl) + '" target="_blank" title="查看原图">🔗</a>';
            }
          }
          html += '<button class="btn btn-text btn-sm danger" onclick="AdminModule._deleteMedia(\'' + row.id + '\')">删除</button>';
          html += '</div>';
          return html;
        }
      }
    ];
    Admin.renderTable(container, columns, data);
    updateBatchBar();
  }

  // ============================================================
  // 上传文件
  // ============================================================
  function uploadFile(file) {
    if (uploading) return;

    // 使用用户选择的类型
    var type = selectedUploadType;
    if (!type) {
      Admin.showToast('请先选择素材类型', 'warning');
      return;
    }

    // 获取扩展名
    var ext = (file.name || '').split('.').pop().toLowerCase();

    var limit = MEDIA_LIMITS[type];

    // 1. 先校验文件格式
    if (limit && limit.exts && limit.exts.length > 0) {
      if (limit.exts.indexOf(ext) === -1) {
        var fmts = limit.exts.join('/').toUpperCase();
        Admin.showToast(
          '不支持的格式：.' + ext + '，' + typeMap(type) + '仅支持 ' + fmts + ' 格式',
          'error'
        );
        return;
      }
    }

    // 2. 再校验文件大小
    if (limit && file.size > limit.maxSize) {
      var sizeStr = file.size > 1024 * 1024 ? (file.size / (1024 * 1024)).toFixed(1) + ' MB' : (file.size / 1024).toFixed(0) + ' KB';
      Admin.showToast(
        '文件过大：' + sizeStr + '（' + typeMap(type) + '最大 ' + limit.label + '），请压缩后重新上传',
        'error'
      );
      return;
    }

    // 视频需要先填写标题和简介
    if (type === 'video') {
      showVideoInfoModal(file);
      return;
    }

    doUpload(file, type);
  }

  // 选择上传类型
  function selectUploadType(type) {
    selectedUploadType = type;

    // 更新按钮高亮
    document.querySelectorAll('.upload-type-btn').forEach(function(btn) {
      btn.classList.toggle('active', btn.dataset.type === type);
    });

    // 更新上传区域
    var dropzone = document.getElementById('uploadDropzone');
    var uploadText = document.getElementById('uploadText');
    var uploadHint = document.getElementById('uploadHint');
    var uploadInput = document.getElementById('uploadFileInput');

    dropzone.classList.remove('disabled');

    if (type === 'news') {
      uploadText.textContent = '新建图文素材';
      uploadHint.textContent = '点击此处通过表单创建图文消息';
      uploadInput.accept = '';
      return;
    }

    uploadText.textContent = '点击或拖拽文件到此处上传';

    var limit = MEDIA_LIMITS[type];
    if (limit) {
      uploadHint.textContent = limit.desc;
      // 根据类型设置 accept
      var acceptMap = {
        image: 'image/*',
        voice: 'audio/*',
        video: 'video/*',
        thumb: 'image/jpeg'
      };
      uploadInput.accept = acceptMap[type] || '';
    }

    // 清空已选文件
    uploadInput.value = '';
  }

  // 获取素材类型中文名
  function typeMap(type) {
    var map = { image: '图片', voice: '语音', video: '视频', thumb: '缩略图' };
    return map[type] || type;
  }

  // 执行实际上传
  function doUpload(file, type, extraFields) {
    uploading = true;

    var progressBar = document.getElementById('uploadProgress');
    var progressFill = document.getElementById('uploadProgressFill');
    var progressText = document.getElementById('uploadProgressText');

    progressBar.classList.add('visible');
    progressFill.style.width = '0%';
    progressText.textContent = '准备上传: ' + file.name;

    var formData = new FormData();
    formData.append('file', file);
    formData.append('type', type);

    // 附加额外字段（如视频的 title / introduction）
    if (extraFields) {
      Object.keys(extraFields).forEach(function(k) {
        formData.append(k, extraFields[k]);
      });
    }

    // 模拟进度（真实上传时后端无进度回调，用脉冲动画代替）
    var simProgress = 0;
    var timer = setInterval(function() {
      simProgress = Math.min(simProgress + Math.random() * 15, 85);
      progressFill.style.width = simProgress + '%';
      progressText.textContent = '上传中: ' + file.name + ' (' + Math.round(simProgress) + '%)';
    }, 300);

    // 临时/永久都用同一个上传接口，传递 is_temporary 区分
    if (currentMediaTab === 'temporary') {
      formData.append('is_temporary', 'true');
    }
    api.upload('/wechat/media/upload', formData).then(function() {
      clearInterval(timer);
      progressFill.style.width = '100%';
      progressText.textContent = '上传完成: ' + file.name;
      Admin.showToast('上传成功: ' + file.name);
      // 上传成功后自动切换到当前素材类型筛选
      currentType = type;
      currentPage = 1;
      var typeFilter = document.getElementById('mediaTypeFilter');
      if (typeFilter) typeFilter.value = type;
      updateStatActive();
      loadList();
      loadCount();
    }).catch(function(err) {
      clearInterval(timer);
      progressBar.classList.remove('visible');
      Admin.showToast((err && err.message) || '上传失败，请重试', 'error');
    }).finally(function() {
      setTimeout(function() {
        progressBar.classList.remove('visible');
        uploading = false;
      }, 1200);
    });
  }

  // ============================================================
  // 图文创建弹窗
  // ============================================================
  function showNewsForm() {
    var modal = document.getElementById('newsFormModal');
    document.getElementById('newsTitleInput').value = '';
    document.getElementById('newsAuthorInput').value = '';
    document.getElementById('newsThumbInput').value = '';
    var nameInput = document.getElementById('field_thumb_name');
    if (nameInput) nameInput.value = '';
    document.getElementById('thumbPickerDisplay').style.display = 'none';
    document.getElementById('thumbPickerDisplay').innerHTML = '';
    thumbSelectedMediaId = ''; thumbSelectedName = ''; thumbSelectedUrl = '';
    document.getElementById('newsDigestInput').value = '';
    document.getElementById('newsContentInput').value = '';
    document.getElementById('newsSourceUrlInput').value = '';
    document.getElementById('newsShowCoverInput').value = '1';
    modal.classList.remove('u-hidden');
    initThumbAutocomplete();
    document.getElementById('newsTitleInput').focus();
  }

  function closeNewsForm() {
    document.getElementById('newsFormModal').classList.add('u-hidden');
  }

  function submitNews() {
    var title = document.getElementById('newsTitleInput').value.trim();
    var author = document.getElementById('newsAuthorInput').value.trim();
    var thumbMediaId = document.getElementById('newsThumbInput').value.trim();
    var digest = document.getElementById('newsDigestInput').value.trim();
    var content = document.getElementById('newsContentInput').value.trim();
    var sourceUrl = document.getElementById('newsSourceUrlInput').value.trim();
    var showCover = parseInt(document.getElementById('newsShowCoverInput').value) || 1;

    if (!title) { Admin.showToast('请输入图文标题', 'warning'); document.getElementById('newsTitleInput').focus(); return; }
    if (!thumbMediaId) { Admin.showToast('请填写封面缩略图 Media ID', 'warning'); document.getElementById('newsThumbInput').focus(); return; }
    if (!content) { Admin.showToast('请输入正文内容', 'warning'); document.getElementById('newsContentInput').focus(); return; }

    var btn = document.getElementById('newsFormSubmit');
    btn.disabled = true;
    btn.textContent = '提交中...';

    api.post('/wechat/media/news', {
      articles: [{
        title: title,
        author: author,
        thumb_media_id: thumbMediaId,
        digest: digest,
        content: content,
        content_source_url: sourceUrl,
        show_cover_pic: showCover
      }]
    }).then(function() {
      closeNewsForm();
      Admin.showToast('图文素材创建成功');
      currentType = 'news';
      currentPage = 1;
      var typeFilter = document.getElementById('mediaTypeFilter');
      if (typeFilter) typeFilter.value = 'news';
      updateStatActive();
      loadList();
      loadCount();
    }).catch(function(err) {
      Admin.showToast((err && err.message) || '创建图文失败', 'error');
    }).finally(function() {
      btn.disabled = false;
      btn.textContent = '提交图文';
    });
  }

  // ============================================================
  // 缩略图选择器 —— 实时模糊搜索 + 弹窗后备
  // ============================================================
  var thumbSelectedMediaId = '';
  var thumbSelectedName = '';
  var thumbSelectedUrl = '';
  var thumbSearchTimer = null;

  // 初始化输入框的实时搜索下拉
  function initThumbAutocomplete() {
    var nameInput = document.getElementById('field_thumb_name');
    if (!nameInput || nameInput.dataset.acInit) return;
    nameInput.dataset.acInit = '1';

    var dropdown = document.getElementById('thumbAutocompleteDropdown');
    var wrapper = document.getElementById('newsThumbPicker');

    function selectMedia(id, name, url) {
      document.getElementById('newsThumbInput').value = id;
      nameInput.value = name;
      thumbSelectedMediaId = id;
      thumbSelectedName = name;
      thumbSelectedUrl = url;
      dropdown.style.display = 'none';
      // 预览
      var display = document.getElementById('thumbPickerDisplay');
      display.style.display = 'block';
      display.innerHTML = '<div class="thumb-picker-preview"><img src="' + url + '" alt="' + name + '"><span class="thumb-picker-preview-name">' + name + '</span><button type="button" class="btn btn-xs btn-outline" id="btnClearThumb" style="margin-left:8px;">移除</button></div>';
      document.getElementById('btnClearThumb').addEventListener('click', function(e) {
        e.stopPropagation();
        clearThumbInput();
      });
    }

    function clearThumbInput() {
      document.getElementById('newsThumbInput').value = '';
      nameInput.value = '';
      thumbSelectedMediaId = '';
      thumbSelectedName = '';
      thumbSelectedUrl = '';
      document.getElementById('thumbPickerDisplay').style.display = 'none';
      document.getElementById('thumbPickerDisplay').innerHTML = '';
    }

    nameInput.addEventListener('input', function() {
      clearTimeout(thumbSearchTimer);
      var kw = nameInput.value.trim();
      if (!kw) { dropdown.style.display = 'none'; return; }
      dropdown.innerHTML = '<div style="padding:12px;color:var(--text-tertiary);font-size:13px;text-align:center;">搜索中…</div>';
      dropdown.style.display = 'block';
      thumbSearchTimer = setTimeout(function() {
        doThumbSearch(kw, dropdown, selectMedia);
      }, 300);
    });

    nameInput.addEventListener('keydown', function(e) {
      if (e.key === 'ArrowDown' && dropdown.style.display !== 'none') {
        e.preventDefault();
        var first = dropdown.querySelector('.thumb-dd-item');
        if (first) first.focus();
      }
    });

    document.addEventListener('click', function(e) {
      if (!wrapper.contains(e.target)) dropdown.style.display = 'none';
    });

    dropdown.addEventListener('click', function(e) {
      var item = e.target.closest('.thumb-dd-item');
      if (item) selectMedia(item.dataset.id, item.dataset.name, item.dataset.url);
    });
    dropdown.addEventListener('keydown', function(e) {
      var items = dropdown.querySelectorAll('.thumb-dd-item');
      if (!items.length) return;
      var cur = dropdown.querySelector('.thumb-dd-item:focus');
      var idx = Array.from(items).indexOf(cur);
      if (e.key === 'ArrowDown') { e.preventDefault(); items[Math.min(idx + 1, items.length - 1)].focus(); }
      if (e.key === 'ArrowUp') { e.preventDefault(); items[Math.max(idx - 1, 0)].focus(); }
      if (e.key === 'Enter' && cur) { e.preventDefault(); selectMedia(cur.dataset.id, cur.dataset.name, cur.dataset.url); }
    });
  }

  function doThumbSearch(keyword, dropdown, onSelect) {
    // 图文封面必须使用永久素材的 media_id，加 is_temporary=false 排除临时素材
    api.get('/wechat/media/search?keyword=' + encodeURIComponent(keyword) + '&type=thumb&is_temporary=false').then(function(res) {
      var items = (res && res.list) || [];
      if (!items.length) {
        dropdown.innerHTML = '<div style="padding:12px;color:var(--text-tertiary);font-size:13px;text-align:center;">无匹配缩略图</div>';
        return;
      }
      var html = '';
      items.forEach(function(item) {
        var name = item.name || '未命名';
        var imgUrl = '/wechat/media/download/' + (item.media_id || '');
        html += '<div class="thumb-dd-item" tabindex="0" data-id="' + (item.media_id || '') + '" data-name="' + name.replace(/"/g, '&quot;') + '" data-url="' + imgUrl + '"' +
                ' style="padding:8px 12px;cursor:pointer;font-size:13px;border-bottom:1px solid var(--border-subtle);outline:none;display:flex;align-items:center;gap:8px;"' +
                ' onmouseenter="this.style.background=\'var(--bg-secondary)\'" onmouseleave="this.style.background=\'\'">' +
                '<img src="' + imgUrl + '" style="width:36px;height:36px;object-fit:cover;border-radius:3px;flex-shrink:0;" onerror="this.style.display=\'none\'">' +
                '<span>' + name + '</span></div>';
      });
      dropdown.innerHTML = html;
    }).catch(function() {
      dropdown.innerHTML = '<div style="padding:12px;color:var(--color-danger);font-size:13px;text-align:center;">搜索失败</div>';
    });
  }

  function openThumbPicker() {
    thumbSelectedMediaId = document.getElementById('newsThumbInput').value || '';
    document.getElementById('thumbPickerModal').classList.remove('u-hidden');
    document.getElementById('thumbSearchInput').value = '';
    var grid = document.getElementById('thumbPickerGrid');
    grid.innerHTML = '<p class="u-text-muted u-text-13" style="grid-column:1/-1;text-align:center;padding:24px 0;">输入名称后点击搜索</p>';
    setTimeout(function() { document.getElementById('thumbSearchInput').focus(); }, 150);
  }

  function closeThumbPicker() {
    document.getElementById('thumbPickerModal').classList.add('u-hidden');
  }

  function loadThumbList() {
    var grid = document.getElementById('thumbPickerGrid');
    var keyword = document.getElementById('thumbSearchInput').value.trim();
    if (!keyword) {
      grid.innerHTML = '<p class="u-text-muted u-text-13" style="grid-column:1/-1;text-align:center;padding:24px 0;">输入名称后点击搜索</p>';
      return;
    }
    grid.innerHTML = '<p class="u-text-muted u-text-13" style="grid-column:1/-1;text-align:center;padding:24px 0;">搜索中…</p>';

    // 图文封面必须使用永久素材的 media_id，加 is_temporary=false 排除临时素材
    api.get('/wechat/media/search?keyword=' + encodeURIComponent(keyword) + '&type=thumb&is_temporary=false').then(function(res) {
      var items = (res && res.list) || [];

      if (!items.length) {
        grid.innerHTML = '<p class="u-text-muted u-text-13" style="grid-column:1/-1;text-align:center;padding:24px 0;">无匹配缩略图</p>';
        return;
      }

      var html = '';
      items.forEach(function(item) {
        var isSelected = item.media_id === thumbSelectedMediaId;
        var imgUrl = '/wechat/media/download/' + (item.media_id || '');
        html += '<div class="thumb-picker-item' + (isSelected ? ' selected' : '') +
                '" data-id="' + item.media_id + '" data-name="' + (item.name || '') + '" data-url="' + (imgUrl) + '">' +
                '<div class="thumb-picker-img"><img src="' + (imgUrl) + '" alt="' + (item.name || '') + '" loading="lazy" onerror="this.parentElement.innerHTML=\'📌\'"></div>' +
                '<div class="thumb-picker-name" title="' + (item.name || '') + '">' + (item.name || '未命名') + '</div>' +
                (isSelected ? '<div class="thumb-picker-check">✓</div>' : '') +
                '</div>';
      });
      grid.innerHTML = html;

      grid.querySelectorAll('.thumb-picker-item').forEach(function(el) {
        el.addEventListener('click', function() {
          grid.querySelectorAll('.thumb-picker-item').forEach(function(i) { i.classList.remove('selected'); var c = i.querySelector('.thumb-picker-check'); if (c) c.remove(); });
          this.classList.add('selected');
          if (!this.querySelector('.thumb-picker-check')) {
            var check = document.createElement('div'); check.className = 'thumb-picker-check'; check.textContent = '✓'; this.appendChild(check);
          }
          thumbSelectedMediaId = this.dataset.id;
          thumbSelectedName = this.dataset.name || '';
          thumbSelectedUrl = this.dataset.url || '';
          document.getElementById('thumbPickerConfirm').disabled = false;
          document.getElementById('thumbPickerHint').textContent = '已选: ' + thumbSelectedName;
        });
      });
    }).catch(function() {
      grid.innerHTML = '<p class="u-text-muted u-text-13" style="grid-column:1/-1;text-align:center;padding:24px 0;color:var(--color-danger);">搜索失败，请重试</p>';
    });
  }

  function confirmThumbSelect() {
    if (!thumbSelectedMediaId) return;
    document.getElementById('newsThumbInput').value = thumbSelectedMediaId;
    var nameInput = document.getElementById('field_thumb_name');
    if (nameInput) nameInput.value = thumbSelectedName;
    var display = document.getElementById('thumbPickerDisplay');
    display.style.display = 'block';
    display.innerHTML = '<div class="thumb-picker-preview"><img src="' + thumbSelectedUrl + '" alt="' + thumbSelectedName + '"><span class="thumb-picker-preview-name">' + thumbSelectedName + '</span><button type="button" class="btn btn-xs btn-outline" id="btnClearThumb" style="margin-left:8px;">移除</button></div>';
    document.getElementById('btnClearThumb').addEventListener('click', function(e) {
      e.stopPropagation();
      clearThumbInput();
    });
    closeThumbPicker();
  }

  function clearThumbInput() {
    document.getElementById('newsThumbInput').value = '';
    var nameInput = document.getElementById('field_thumb_name');
    if (nameInput) nameInput.value = '';
    thumbSelectedMediaId = '';
    thumbSelectedName = '';
    thumbSelectedUrl = '';
    document.getElementById('thumbPickerDisplay').style.display = 'none';
    document.getElementById('thumbPickerDisplay').innerHTML = '';
  }

  // 视频信息弹窗
  function showVideoInfoModal(file) {
    var modal = document.getElementById('videoInfoModal');
    var titleInput = document.getElementById('videoTitleInput');
    var introInput = document.getElementById('videoIntroInput');

    titleInput.value = '';
    introInput.value = '';
    modal.classList.remove('u-hidden');
    titleInput.focus();

    function cleanup() {
      modal.classList.add('u-hidden');
    }

    function submit() {
      var title = titleInput.value.trim();
      if (!title) {
        Admin.showToast('请输入视频标题', 'error');
        titleInput.focus();
        return;
      }
      if (title.length > 64) {
        Admin.showToast('视频标题不能超过64个字符', 'error');
        titleInput.focus();
        return;
      }
      var introduction = introInput.value.trim();
      if (introduction.length > 120) {
        Admin.showToast('视频简介不能超过120个字符', 'error');
        introInput.focus();
        return;
      }
      cleanup();
      doUpload(file, 'video', { title: title, introduction: introduction });
    }

    document.getElementById('videoInfoSubmit').onclick = submit;
    document.getElementById('videoInfoCancel').onclick = cleanup;
    document.getElementById('videoInfoClose').onclick = cleanup;
    titleInput.onkeydown = function(e) { if (e.key === 'Enter') submit(); };
  }

  // ============================================================
  // 图片 Lightbox 放大预览
  // ============================================================
  function openLightbox(url, name) {
    closeLightbox();
    closeVideoLightbox();
    closeAudioLightbox();
    var overlay = document.createElement('div');
    overlay.className = 'media-lightbox-overlay';
    overlay.id = 'mediaLightbox';
    overlay.innerHTML =
      '<button class="media-lightbox-close" onclick="AdminModule._closeLightbox()">×</button>' +
      '<img class="media-lightbox-img" src="' + url + '" alt="' + Components.escapeHtml(name || '') + '" referrerpolicy="no-referrer">' +
      '<div class="media-lightbox-info">' + Components.escapeHtml(name || '') + '</div>';
    overlay.addEventListener('click', function(e) {
      if (e.target === overlay) closeLightbox();
    });
    document.body.appendChild(overlay);
    document.body.classList.add('body-lock');
  }

  function closeLightbox() {
    var el = document.getElementById('mediaLightbox');
    if (el) el.remove();
    document.body.classList.remove('body-lock');
  }

  // ============================================================
  // 视频 Lightbox 播放预览
  // ============================================================
  function openVideoLightbox(url, name) {
    closeLightbox();
    closeVideoLightbox();
    closeAudioLightbox();
    var overlay = document.createElement('div');
    overlay.className = 'media-lightbox-overlay';
    overlay.id = 'mediaVideoLightbox';

    var closeBtn = document.createElement('button');
    closeBtn.className = 'media-lightbox-close';
    closeBtn.textContent = '×';
    closeBtn.onclick = closeVideoLightbox;

    var video = document.createElement('video');
    video.className = 'media-lightbox-video';
    video.src = url;
    video.controls = true;
    video.autoplay = true;
    video.setAttribute('referrerpolicy', 'no-referrer');
    video.onerror = function() {
      if (overlay.parentNode) {
        overlay.innerHTML = '';
        var errClose = document.createElement('button');
        errClose.className = 'media-lightbox-close';
        errClose.textContent = '×';
        errClose.onclick = closeVideoLightbox;
        var errBox = document.createElement('div');
        errBox.className = 'media-error-overlay';
        var errText = document.createElement('p');
        errText.className = 'media-error-text';
        errText.textContent = '视频加载失败，请稍后重试';
        var retryBtn = document.createElement('button');
        retryBtn.className = 'media-retry-btn';
        retryBtn.textContent = '↻ 重新加载';
        retryBtn.onclick = function(e) {
          e.stopPropagation();
          overlay.remove();
          openVideoLightbox(url + '&_t=' + Date.now(), name);
        };
        errBox.appendChild(errText);
        errBox.appendChild(retryBtn);
        overlay.appendChild(errClose);
        overlay.appendChild(errBox);
      }
    };

    var info = document.createElement('div');
    info.className = 'media-lightbox-info';
    info.textContent = name || '';

    overlay.appendChild(closeBtn);
    overlay.appendChild(video);
    overlay.appendChild(info);

    overlay.addEventListener('click', function(e) {
      if (e.target === overlay) closeVideoLightbox();
    });
    document.body.appendChild(overlay);
    document.body.classList.add('body-lock');
  }

  function closeVideoLightbox() {
    var el = document.getElementById('mediaVideoLightbox');
    if (el) {
      var video = el.querySelector('video');
      if (video) { video.pause(); video.src = ''; }
      el.remove();
    }
    document.body.classList.remove('body-lock');
  }

  // ============================================================
  // 语音 Lightbox 播放预览
  // ============================================================
  function openAudioLightbox(url, name) {
    closeLightbox();
    closeVideoLightbox();
    closeAudioLightbox();
    var overlay = document.createElement('div');
    overlay.className = 'media-lightbox-overlay';
    overlay.id = 'mediaAudioLightbox';

    var wrap = document.createElement('div');
    wrap.className = 'media-audio-wrap';

    var closeBtn = document.createElement('button');
    closeBtn.className = 'media-lightbox-close audio-close';
    closeBtn.textContent = '×';
    closeBtn.onclick = closeAudioLightbox;

    var icon = document.createElement('div');
    icon.className = 'media-audio-icon';
    icon.textContent = '🎵';

    var audioName = document.createElement('div');
    audioName.className = 'media-audio-name';
    audioName.textContent = name || '';

    var audio = document.createElement('audio');
    audio.className = 'media-audio-player';
    audio.src = url;
    audio.controls = true;
    audio.autoplay = true;
    audio.setAttribute('referrerpolicy', 'no-referrer');
    audio.onerror = function() {
      audioName.textContent = '音频加载失败';
    };

    wrap.appendChild(closeBtn);
    wrap.appendChild(icon);
    wrap.appendChild(audioName);
    wrap.appendChild(audio);
    overlay.appendChild(wrap);

    overlay.addEventListener('click', function(e) {
      if (e.target === overlay) closeAudioLightbox();
    });
    document.body.appendChild(overlay);
    document.body.classList.add('body-lock');
  }

  function closeAudioLightbox() {
    var el = document.getElementById('mediaAudioLightbox');
    if (el) {
      var audio = el.querySelector('audio');
      if (audio) { audio.pause(); audio.src = ''; }
      el.remove();
    }
    document.body.classList.remove('body-lock');
  }
  // ============================================================
  // 批量选择工具函数
  // ============================================================
  function toggleSelect(id, checked) {
    var key = String(id);
    if (checked) {
      var item = pageData.find(function(d) { return String(d.id) === key; });
      if (item) selectedIds[key] = true;
    } else {
      delete selectedIds[key];
    }
    updateBatchBar();
  }

  function updateBatchBar() {
    var bar = document.getElementById('batchActionsBar');
    var countText = document.getElementById('batchCountText');
    if (!bar || !countText) return;

    var count = Object.keys(selectedIds).length;
    if (count > 0) {
      bar.classList.remove('u-hidden');
      countText.textContent = '已选 ' + count + ' 项';
    } else {
      bar.classList.add('u-hidden');
    }

    var selAllCb = document.getElementById('selectAllCheckbox');
    if (selAllCb) {
      selAllCb.checked = pageData.length > 0 && count === pageData.length;
    }
  }

  function toggleSelectAll() {
    if (!pageData.length) return;
    var allSelected = Object.keys(selectedIds).length === pageData.length;

    var container = document.getElementById('mediaListContainer');
    if (allSelected) {
      selectedIds = {};
      if (container) container.querySelectorAll('.media-batch-check').forEach(function(cb) { cb.checked = false; });
    } else {
      selectedIds = {};
      pageData.forEach(function(item) { selectedIds[String(item.id)] = true; });
      if (container) container.querySelectorAll('.media-batch-check').forEach(function(cb) { cb.checked = true; });
    }
    updateBatchBar();
  }

  function clearSelection() {
    selectedIds = {};
    var container = document.getElementById('mediaListContainer');
    if (container) container.querySelectorAll('.media-batch-check').forEach(function(cb) { cb.checked = false; });
    var selAllCb = document.getElementById('selectAllCheckbox');
    if (selAllCb) selAllCb.checked = false;
    updateBatchBar();
  }

  function batchDelete() {
    var ids = Object.keys(selectedIds).map(function(k) { return parseInt(k); });
    if (!ids.length) {
      Admin.showToast('请先选择要删除的素材', 'warning');
      return;
    }
    Admin.confirm({
      text: '确定要删除选中的 ' + ids.length + ' 个素材吗？<br><small>会同步删除微信端素材</small>',
      confirmText: '删除 ' + ids.length + ' 个',
      danger: true,
      onOk: function() {
        var bar = document.getElementById('batchActionsBar');
        if (bar) {
          bar.style.opacity = '0.5';
          bar.style.pointerEvents = 'none';
        }
        api.post('/wechat/media/batch-delete-local', { local_ids: ids }).then(function(resp) {
          // api.post 已自动解包 body.data，resp = {deleted, failed, message}
          var msg = resp.message || ('删除完成：' + (resp.deleted || 0) + ' 成功' + (resp.failed > 0 ? '，' + resp.failed + ' 失败' : ''));
          Admin.showToast(msg, resp.failed > 0 ? 'warning' : 'success');
          selectedIds = {};
          pageData = [];
          currentPage = 1;
          loadList();
          loadCount();
        }).catch(function(err) {
          Admin.showToast(err && err.message || '批量删除失败，请重试', 'error');
        }).finally(function() {
          if (bar) {
            bar.style.opacity = '';
            bar.style.pointerEvents = '';
          }
        });
      }
    });
  }

  // ============================================================
  // 删除素材
  // ============================================================
  // _deleteMedia 现在接收 DB 主键 id（数字），不再依赖 media_id 字符串。
  function deleteMedia(localId) {
    if (!localId) return;
    Admin.confirm({
      text: '确定要删除该素材吗？<br><small>会同步删除微信端素材</small>',
      confirmText: '删除',
      danger: true,
      onOk: function() {
        api.del('/wechat/media/local/' + localId).then(function(resp) {
          if (resp && resp.code === 0) {
            Admin.showToast('素材已删除');
            // 如果删的是当前页最后一条，回退一页
            if (currentPage > 1 && pageData.length <= 1) {
              currentPage--;
            }
            loadList();
            loadCount();
          } else {
            Admin.showToast(resp && resp.message || '删除失败', 'error');
          }
        }).catch(function(err) {
          Admin.showToast(err && err.message || '删除失败，请重试', 'error');
        });
      }
    });
  }

  // ============================================================
  // 从微信同步
  // ============================================================
  function syncFromWechat() {
    var syncType = currentType || 'image';
    var typeLabels = { image: '图片', voice: '语音', video: '视频', thumb: '缩略图', news: '图文' };
    var typeLabel = typeLabels[syncType] || syncType;

    Admin.confirm({
      text: '从微信服务器同步' + typeLabel + '素材？<br><small>将获取微信端素材并更新到本地</small>',
      confirmText: '同步',
      onOk: function() {
        var btn = document.getElementById('mediaSyncBtn');
        btn.classList.add('loading');
        btn.disabled = true;
        Admin.showToast('正在同步...', 'info');

        api.get('/wechat/media/sync?type=' + syncType).then(function(d) {
          if (d) {
            var msg = d.message || ('同步完成：' + (d.synced || 0) + ' 成功，' + (d.failed || 0) + ' 失败');
            Admin.showToast(msg, d.failed > 0 ? 'warning' : 'success');
            loadList();
            loadCount();
          } else {
            Admin.showToast('同步失败', 'error');
          }
        }).catch(function(err) {
          Admin.showToast((err && err.message) || '同步失败，请重试', 'error');
        }).finally(function() {
          btn.classList.remove('loading');
          btn.disabled = false;
        });
      }
    });
  }

  // 注册模块
  // 统计卡片点击：切换类型并加载
  function selectType(type) {
    currentType = type;
    currentPage = 1;
    document.getElementById('mediaTypeFilter').value = type;
    updateStatActive();
    loadList();
    // 同步设置上传类型（排除不可上传的类型如 news）
    if (type && MEDIA_LIMITS[type]) {
      selectUploadType(type);
    }
    // news 类型：激活上传区为"新建图文"模式
    if (type === 'news') {
      selectUploadType('news');
    }
  }

  window.AdminModule = {
    render: render,
    _selectType: selectType,
    _loadList: loadList,
    _deleteMedia: deleteMedia,
    _closeLightbox: closeLightbox,
    _closeVideoLightbox: closeVideoLightbox,
    _closeAudioLightbox: closeAudioLightbox,
    _closeNewsForm: closeNewsForm,
    _toggleSelectAll: toggleSelectAll,
    _batchDelete: batchDelete,
    _clearSelection: clearSelection
  };
})();
