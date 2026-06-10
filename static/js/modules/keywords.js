/* ============================================================
   关键词回复管理模块
   ============================================================ */

(function() {

  var currentPage = 1;
  var pageSize = 20;
  var currentKeyword = '';
  var currentData = []; // 缓存当前页数据用于编辑

  // ============================================================
  // 渲染入口
  // ============================================================
  function render(container) {
    container.innerHTML = `
      <div class="page-header">
        <h2 class="page-title">关键词回复</h2>
      </div>
      <div class="card u-mb-20">
        <div class="table-toolbar">
          <div class="search-box">
            <input type="text" id="keywordSearchInput" placeholder="搜索关键词..." value="">
            <button class="btn btn-outline" id="keywordSearchBtn">搜索</button>
            <select id="keywordMatchTypeFilter" class="filter-select">
              <option value="">全部类型</option>
              <option value="1">精确匹配</option>
              <option value="2">模糊匹配</option>
            </select>
          </div>
          <button class="btn btn-primary" id="keywordCreateBtn">+ 新建关键词</button>
        </div>
        <div id="keywordTableContainer">
          <div class="loading"><div class="spinner"></div>加载中...</div>
        </div>
        <div class="pagination-bar" id="keywordPaginationBar">
          <span class="pagination-info">共 <strong id="keywordPaginationTotal">0</strong> 条</span>
          <div class="pagination" id="keywordPagination"></div>
        </div>
      </div>
      <div class="test-panel" id="keywordTestPanel">
        <div class="panel-title">🧪 测试匹配</div>
        <div class="test-input-row">
          <input type="text" class="form-control" id="testKeywordInput" placeholder="输入关键词进行测试...">
          <button class="btn btn-primary" id="testKeywordBtn">测试</button>
        </div>
        <div id="testResult"></div>
      </div>
    `;

    document.getElementById('keywordCreateBtn').addEventListener('click', showCreateModal);
    document.getElementById('keywordSearchBtn').addEventListener('click', function() {
      currentKeyword = document.getElementById('keywordSearchInput').value.trim();
      currentPage = 1;
      loadList();
    });
    document.getElementById('keywordSearchInput').addEventListener('keydown', function(e) {
      if (e.key === 'Enter') {
        currentKeyword = this.value.trim();
        currentPage = 1;
        loadList();
      }
    });
    document.getElementById('keywordMatchTypeFilter').addEventListener('change', function() {
      currentPage = 1;
      loadList();
    });
    document.getElementById('testKeywordBtn').addEventListener('click', testKeyword);
    document.getElementById('testKeywordInput').addEventListener('keydown', function(e) {
      if (e.key === 'Enter') testKeyword();
    });

    loadList();
  }

  // ============================================================
  // 加载列表（支持分页和搜索）
  // ============================================================
  function loadList() {
    var container = document.getElementById('keywordTableContainer');
    container.innerHTML = '<div class="loading"><div class="spinner"></div>加载中...</div>';
    var paginationEl = document.getElementById('keywordPagination');
    var paginationBar = document.getElementById('keywordPaginationBar');

    var matchTypeFilter = document.getElementById('keywordMatchTypeFilter').value;

    var url = '/wechat/keywords';
    var params = { page: currentPage, page_size: pageSize };
    if (matchTypeFilter) {
      params.match_type = parseInt(matchTypeFilter, 10);
    }

    if (currentKeyword) {
      url = '/wechat/keywords/search';
      params.keyword = currentKeyword;
    }

    api.get(url, params).then(function(data) {
      var list = [];
      var total = 0;

      if (Array.isArray(data)) {
        list = data;
        total = data.length;
      } else if (data && data.list) {
        list = data.list || [];
        total = data.total || list.length;
      } else {
        total = 0;
      }

      currentData = list;

      if (list.length === 0 && !currentKeyword) {
        container.innerHTML = buildEmptyGuide();
        if (paginationBar) paginationBar.style.display = 'none';
        return;
      }

      if (paginationBar) paginationBar.style.display = '';
      renderTable(container, list);

      document.getElementById('keywordPaginationTotal').textContent = total;
      var totalPages = Math.max(1, Math.ceil(total / pageSize));
      Admin.renderPagination(paginationEl, currentPage, totalPages, total, function(page) {
        currentPage = page;
        loadList();
      });
    }).catch(function() {
      container.innerHTML = '<div class="empty-state"><div class="empty-icon">❌</div><div class="empty-text">加载失败</div></div>';
      if (paginationBar) paginationBar.style.display = 'none';
    });
  }

  // ============================================================
  // 空状态引导
  // ============================================================
  function buildEmptyGuide() {
    return '<div class="empty-state">'
      + '<div class="empty-icon">🔑</div>'
      + '<div class="empty-text">暂无关键词回复</div>'
      + '<div class="keyword-empty-hint">点击「新建关键词」添加自动回复，让您的公众号更智能地服务用户</div>'
      + '</div>';
  }

  // ============================================================
  // 渲染关键词回复类型图标和名称
  // ============================================================
  var replyTypeInfo = {
    text:  { label: '文本', icon: '📝' },
    image: { label: '图片', icon: '🖼' },
    voice: { label: '语音', icon: '🎤' },
    video: { label: '视频', icon: '🎬' },
    news:  { label: '图文', icon: '📰' }
  };

  function getReplyTypeLabel(type) {
    return replyTypeInfo[type] ? replyTypeInfo[type].label : type;
  }

  function getReplyTypeIcon(type) {
    return replyTypeInfo[type] ? replyTypeInfo[type].icon : '📄';
  }



  // ============================================================
  // 渲染表格
  // ============================================================
  function renderTable(container, data) {
    if (data.length === 0) {
      container.innerHTML = '<div class="empty-state"><div class="empty-icon">📭</div><div class="empty-text">无匹配结果</div></div>';
      return;
    }

    var columns = [
      { label: 'ID', field: 'id' },
      {
        label: '关键词',
        render: function(row) {
          return getReplyTypeIcon(row.reply_type) + ' ' + Admin.escapeHtml(row.keyword);
        }
      },
      {
        label: '匹配方式',
        render: function(row) {
          return row.match_type === 1
            ? '<span class="badge badge-info">精确</span>'
            : '<span class="badge badge-warning">模糊</span>';
        }
      },
      {
        label: '回复类型',
        render: function(row) {
          var label = getReplyTypeLabel(row.reply_type);
          return getReplyTypeIcon(row.reply_type) + ' ' + label;
        }
      },
      {
        label: '回复内容',
        render: function(row) {
          var content = '';
          if (row.reply_type === 'text') {
            content = row.content || '-';
          } else if (row.reply_type === 'news') {
            content = row.title || '(图文回复)';
          } else {
            content = row.media_id || row.content || '-';
          }
          var display = content.substring(0, 50);
          if (content.length > 50) display += '...';
          return Admin.escapeHtml(display);
        }
      },
      {
        label: '命中',
        field: 'hit_count'
      },
      {
        label: '创建时间',
        render: function(row) {
          if (!row.created_at) return '-';
          var d = new Date(row.created_at);
          if (isNaN(d.getTime())) return row.created_at;
          return d.toLocaleString('zh-CN', { hour12: false });
        }
      },
      {
        label: '状态',
        render: function(row) {
          var on = row.status === 1;
          var checked = on ? 'checked' : '';
          return '<label class="toggle-switch" data-id="' + row.id + '">'
            + '<input type="checkbox" ' + checked + '>'
            + '<span class="toggle-slider"></span></label>';
        }
      },
      {
        label: '操作',
        render: function(row) {
          return '<div class="table-actions">'
            + '<button class="btn btn-text btn-sm kw-edit" data-id="' + row.id + '">编辑</button>'
            + '<button class="btn btn-text btn-sm danger kw-delete" data-id="' + row.id + '" data-name="' + Admin.escapeHtml(row.keyword) + '">删除</button>'
            + '</div>';
        }
      }
    ];

    Admin.renderTable(container, columns, data);

    bindTableEvents(container, data);
  }

  // ============================================================
  // 绑定表格事件
  // ============================================================
  function bindTableEvents(container, data) {
    container.querySelectorAll('.toggle-switch').forEach(function(el) {
      el.addEventListener('change', function() {
        var id = parseInt(this.dataset.id);
        toggleStatus(id);
      });
    });

    container.querySelectorAll('.kw-edit').forEach(function(el) {
      el.addEventListener('click', function() {
        var id = parseInt(this.dataset.id);
        var item = data.find(function(d) { return d.id === id; });
        if (item) {
          showEditModal(item);
        } else {
          // 尝试通过 API 获取
          api.get('/wechat/keywords/' + id).then(function(kw) {
            showEditModal(kw);
          }).catch(function() {
            Admin.showToast('未找到关键词数据', 'error');
          });
        }
      });
    });

    container.querySelectorAll('.kw-delete').forEach(function(el) {
      el.addEventListener('click', function() {
        var id = parseInt(this.dataset.id);
        var name = this.dataset.name;
        deleteKeyword(id, name);
      });
    });
  }

  // ============================================================
  // 构建表单 HTML（动态字段）
  // ============================================================
  function buildKeywordFormHtml(data) {
    data = data || {};
    var matchType = String(data.match_type || '1');
    var replyType = data.reply_type || 'text';
    var sortOrder = data.sort_order !== undefined ? data.sort_order : 100;
    var status = data.status !== undefined ? String(data.status) : '1';

    function val(key) { return data[key] !== undefined ? Admin.escapeHtml(String(data[key])) : ''; }
    function sel(val, target) { return String(val) === String(target) ? ' selected' : ''; }

    var html = '';

    // ---- 公共字段：关键词 ----
    html += '<div class="form-group">'
      + '<label class="required">关键词</label>'
      + '<input class="form-control" type="text" id="field_keyword" value="' + val('keyword') + '" placeholder="请输入关键词，最多30个字符" maxlength="30" required>'
      + '<span class="form-hint">不超过30个字符（中文/英文/数字均按1个字符计）</span>'
      + '</div>';

    // ---- 公共字段：匹配方式 ----
    html += '<div class="form-group">'
      + '<label>匹配方式</label>'
      + '<select class="form-control" id="field_match_type">'
      + '<option value="1"' + sel(matchType, '1') + '>精确匹配</option>'
      + '<option value="2"' + sel(matchType, '2') + '>模糊匹配</option>'
      + '</select></div>';

    // ---- 公共字段：回复类型（切换开关）----
    html += '<div class="form-group">'
      + '<label>回复类型</label>'
      + '<select class="form-control" id="field_reply_type">'
      + '<option value="text"' + sel(replyType, 'text') + '>📝 文本</option>'
      + '<option value="image"' + sel(replyType, 'image') + '>🖼 图片</option>'
      + '<option value="voice"' + sel(replyType, 'voice') + '>🎤 语音</option>'
      + '<option value="video"' + sel(replyType, 'video') + '>🎬 视频</option>'
      + '<option value="news"' + sel(replyType, 'news') + '>📰 图文</option>'
      + '</select></div>';

    // ---- 类型专属字段 (text) ----
    html += '<div class="form-group kw-type-fields kw-type-text">'
      + '<label class="required">回复内容</label>'
      + '<textarea class="form-control" id="field_content" placeholder="输入文本回复内容，最多2048字节（约682个中文字符）" rows="4">' + val('content') + '</textarea>'
      + '<span class="form-hint">最多2048字节（UTF-8编码，约682个中文/2048个英文）；当前：<span id="contentByteCounter">0</span> 字节</span>'
      + '</div>';

    // ---- 类型专属字段 (image / voice / video) ----
    html += '<div class="form-group kw-type-fields kw-type-image kw-type-voice kw-type-video">'
      + '<label class="required">素材 MediaID</label>'
      + '<input class="form-control" type="text" id="field_media_id" value="' + val('media_id') + '" placeholder="微信素材的 MediaID" maxlength="128">'
      + '<span class="form-hint">从微信素材库获取，不超过128个字符</span>'
      + '</div>';

    // ---- 类型专属字段 (news 图文) ----
    html += '<div class="form-group kw-type-fields kw-type-news">'
      + '<label class="required">图文标题</label>'
      + '<input class="form-control" type="text" id="field_title" value="' + val('title') + '" placeholder="图文消息标题，最多64个字符" maxlength="64">'
      + '<span class="form-hint">不超过64个字符</span>'
      + '</div>';

    html += '<div class="form-group kw-type-fields kw-type-news">'
      + '<label>图文描述</label>'
      + '<textarea class="form-control" id="field_description" placeholder="图文消息摘要，最多512个字符" rows="2" maxlength="512">' + val('description') + '</textarea>'
      + '<span class="form-hint">不超过512个字符；当前：<span id="descCharCounter">0</span> 字符</span>'
      + '</div>';

    html += '<div class="form-group kw-type-fields kw-type-news">'
      + '<label>封面图 URL</label>'
      + '<input class="form-control" type="text" id="field_pic_url" value="' + val('pic_url') + '" placeholder="https://... 不超过256字符" maxlength="256">'
      + '</div>';

    html += '<div class="form-group kw-type-fields kw-type-news">'
      + '<label>跳转链接</label>'
      + '<input class="form-control" type="text" id="field_url" value="' + val('url') + '" placeholder="https://... 不超过256字符" maxlength="256">'
      + '<span class="form-hint">留空则不可点击跳转</span>'
      + '</div>';

    // ---- 公共字段：排序号 ----
    html += '<div class="form-group">'
      + '<label>排序号</label>'
      + '<input class="form-control" type="number" id="field_sort_order" value="' + sortOrder + '" placeholder="0-9999，数字越小越靠前" min="0" max="9999">'
      + '</div>';

    // ---- 公共字段：状态 ----
    html += '<div class="form-group">'
      + '<label>状态</label>'
      + '<select class="form-control" id="field_status">'
      + '<option value="1"' + sel(status, '1') + '>启用</option>'
      + '<option value="0"' + sel(status, '0') + '>禁用</option>'
      + '</select></div>';

    return html;
  }

  // ============================================================
  // 设置回复类型动态切换
  // ============================================================
  function setupReplyTypeToggle() {
    var select = document.getElementById('field_reply_type');
    if (!select) return;

    select.addEventListener('change', function() {
      toggleReplyTypeFields(this.value);
    });

    // 初始状态
    toggleReplyTypeFields(select.value);

    // 初始化字符计数器
    setupCounters();
  }

  // ============================================================
  // 切换回复类型字段显隐
  // ============================================================
  function toggleReplyTypeFields(type) {
    var allFields = document.querySelectorAll('.kw-type-fields');
    allFields.forEach(function(el) {
      el.classList.add('u-hidden');
      // 禁用隐藏字段避免自动聚焦跳转
      var inputs = el.querySelectorAll('input, textarea, select');
      inputs.forEach(function(input) {
        input.disabled = true;
      });
    });

    // 显示对应类型的字段
    var visibleSelector = '.kw-type-' + type;
    var visibleFields = document.querySelectorAll(visibleSelector);
    visibleFields.forEach(function(el) {
      el.classList.remove('u-hidden');
      var inputs = el.querySelectorAll('input, textarea, select');
      inputs.forEach(function(input) {
        input.disabled = false;
      });
    });
  }

  // ============================================================
  // 字符计数器（文本回复：字节数；图文描述：字符数）
  // ============================================================
  function setupCounters() {
    // 文本回复内容 -> 字节计数器
    var contentEl = document.getElementById('field_content');
    var contentCounter = document.getElementById('contentByteCounter');
    if (contentEl && contentCounter) {
      function updateContentByteCount() {
        // 使用 encodeURIComponent 计算 UTF-8 字节数
        var bytes = 0;
        var val = contentEl.value || '';
        // 遍历字符计算UTF-8字节
        for (var i = 0; i < val.length; i++) {
          var c = val.charCodeAt(i);
          if (c <= 0x7F) bytes += 1;
          else if (c <= 0x7FF) bytes += 2;
          else if (c >= 0xD800 && c <= 0xDBFF) { bytes += 4; i++; } // surrogate pair
          else bytes += 3;
        }
        contentCounter.textContent = bytes;
        contentCounter.className = bytes > 2048 ? 'counter-warn' : 'counter-ok';
      }
      contentEl.addEventListener('input', updateContentByteCount);
      updateContentByteCount(); // 初始值
    }

    // 图文描述 -> 字符计数器
    var descEl = document.getElementById('field_description');
    var descCounter = document.getElementById('descCharCounter');
    if (descEl && descCounter) {
      function updateDescCharCount() {
        var len = (descEl.value || '').length;
        descCounter.textContent = len;
        descCounter.className = len > 512 ? 'counter-warn' : 'counter-ok';
      }
      descEl.addEventListener('input', updateDescCharCount);
      updateDescCharCount(); // 初始值
    }
  }

  // ============================================================
  // 收集表单数据（仅启用字段）
  // ============================================================
  function collectKeywordFormData() {
    var data = {};
    var fieldNames = ['keyword', 'match_type', 'reply_type', 'content', 'media_id',
                       'title', 'description', 'pic_url', 'url', 'sort_order', 'status'];

    fieldNames.forEach(function(name) {
      var el = document.getElementById('field_' + name);
      if (el && !el.disabled) {
        var val = el.value;
        // 数值类型转换
        if (name === 'match_type' || name === 'sort_order') {
          val = parseInt(val, 10) || 0;
        } else if (name === 'status') {
          val = parseInt(val, 10) || 0;
        }
        data[name] = val;
      }
    });

    return data;
  }

  // ============================================================
  // 构建发送到后端的 payload（仅当前回复类型所需字段）
  // ============================================================
  function buildPayload(data) {
    var payload = {
      keyword: data.keyword || '',
      match_type: data.match_type || 1,
      reply_type: data.reply_type || 'text',
      sort_order: data.sort_order || 100,
      status: data.status !== undefined ? data.status : 1
    };

    switch (data.reply_type) {
      case 'text':
        payload.content = data.content || '';
        break;
      case 'image':
      case 'voice':
      case 'video':
        payload.media_id = data.media_id || '';
        break;
      case 'news':
        payload.title = data.title || '';
        payload.description = data.description || '';
        payload.pic_url = data.pic_url || '';
        payload.url = data.url || '';
        break;
    }

    return payload;
  }

  // ============================================================
  // 计算 UTF-8 字节数
  // ============================================================
  function calcUTF8Bytes(str) {
    var bytes = 0;
    for (var i = 0; i < str.length; i++) {
      var c = str.charCodeAt(i);
      if (c <= 0x7F) bytes += 1;
      else if (c <= 0x7FF) bytes += 2;
      else if (c >= 0xD800 && c <= 0xDBFF) { bytes += 4; i++; }
      else bytes += 3;
    }
    return bytes;
  }

  // ============================================================
  // 创建关键词
  // ============================================================
  function showCreateModal() {
    var formHtml = buildKeywordFormHtml(null);

    Admin.showModal({
      title: '新建关键词',
      body: formHtml,
      confirmText: '创建',
      onOpen: function() {
        setupReplyTypeToggle();
      },
      onConfirm: function() {
        var data = collectKeywordFormData();
        if (!data.keyword || !data.keyword.trim()) {
          Admin.showToast('请输入关键词', 'warning');
          return;
        }
        // 前端关键词长度校验
        if (data.keyword.length > 30) {
          Admin.showToast('关键词不能超过30个字符（当前' + data.keyword.length + '个）', 'warning');
          return;
        }

        var replyType = data.reply_type || 'text';

        // 根据回复类型校验必填字段
        if (replyType === 'text') {
          if (!(data.content || '').trim()) {
            Admin.showToast('请输入回复内容', 'warning');
            return;
          }
          // 前端字节数校验
          var byteCount = calcUTF8Bytes(data.content || '');
          if (byteCount > 2048) {
            Admin.showToast('文本回复不能超过2048字节（当前' + byteCount + '字节）', 'warning');
            return;
          }
        }
        if ((replyType === 'image' || replyType === 'voice' || replyType === 'video') && !(data.media_id || '').trim()) {
          Admin.showToast('请输入素材 MediaID', 'warning');
          return;
        }
        if (replyType === 'news') {
          if (!(data.title || '').trim()) {
            Admin.showToast('请输入图文标题', 'warning');
            return;
          }
          if (data.title.length > 64) {
            Admin.showToast('图文标题不能超过64个字符（当前' + data.title.length + '个）', 'warning');
            return;
          }
          if ((data.description || '').length > 512) {
            Admin.showToast('图文描述不能超过512个字符（当前' + data.description.length + '个）', 'warning');
            return;
          }
        }

        var payload = buildPayload(data);

        api.post('/wechat/keywords', payload).then(function(resp) {
          // 注意：api.js 已自动解包 body.data，resp 为 {id: 123}
          // 仅当后端返回 code != 0 时才会进 catch
          Admin.showToast('关键词创建成功');
          Admin.closeModal();
          currentPage = 1;
          loadList();
        }).catch(function(err) {
          Admin.showToast(err && err.message || '创建失败，请重试', 'error');
        });
      }
    });
  }

  // ============================================================
  // 编辑关键词
  // ============================================================
  function showEditModal(item) {
    var formHtml = buildKeywordFormHtml(item);

    Admin.showModal({
      title: '编辑关键词',
      body: formHtml,
      confirmText: '保存',
      onOpen: function() {
        setupReplyTypeToggle();
      },
      onConfirm: function() {
        var data = collectKeywordFormData();
        if (!data.keyword || !data.keyword.trim()) {
          Admin.showToast('请输入关键词', 'warning');
          return;
        }
        // 前端关键词长度校验
        if (data.keyword.length > 30) {
          Admin.showToast('关键词不能超过30个字符（当前' + data.keyword.length + '个）', 'warning');
          return;
        }

        var replyType = data.reply_type || item.reply_type || 'text';

        if (replyType === 'text') {
          if (!(data.content || '').trim()) {
            Admin.showToast('请输入回复内容', 'warning');
            return;
          }
          var byteCount = calcUTF8Bytes(data.content || '');
          if (byteCount > 2048) {
            Admin.showToast('文本回复不能超过2048字节（当前' + byteCount + '字节）', 'warning');
            return;
          }
        }
        if ((replyType === 'image' || replyType === 'voice' || replyType === 'video') && !(data.media_id || '').trim()) {
          Admin.showToast('请输入素材 MediaID', 'warning');
          return;
        }
        if (replyType === 'news') {
          if (!(data.title || '').trim()) {
            Admin.showToast('请输入图文标题', 'warning');
            return;
          }
          if (data.title.length > 64) {
            Admin.showToast('图文标题不能超过64个字符（当前' + data.title.length + '个）', 'warning');
            return;
          }
          if ((data.description || '').length > 512) {
            Admin.showToast('图文描述不能超过512个字符（当前' + data.description.length + '个）', 'warning');
            return;
          }
        }

        var payload = buildPayload(data);

        api.put('/wechat/keywords/' + item.id, payload).then(function(resp) {
          Admin.showToast('关键词已更新');
          Admin.closeModal();
          loadList();
        }).catch(function(err) {
          Admin.showToast(err && err.message || '更新失败，请重试', 'error');
        });
      }
    });
  }

  // ============================================================
  // 删除关键词
  // ============================================================
  function deleteKeyword(id, name) {
    Admin.confirm({
      text: '确定要删除关键词「' + Admin.escapeHtml(name) + '」吗？',
      confirmText: '删除',
      danger: true,
      onOk: function() {
        api.del('/wechat/keywords/' + id).then(function(resp) {
          Admin.showToast('关键词已删除');
          loadList();
        }).catch(function(err) {
          Admin.showToast(err && err.message || '删除失败', 'error');
        });
      }
    });
  }

  // ============================================================
  // 切换状态
  // ============================================================
  function toggleStatus(id) {
    api.post('/wechat/keywords/' + id + '/toggle').then(function(resp) {
      Admin.showToast('状态已切换');
      loadList();
    }).catch(function(err) {
      Admin.showToast(err && err.message || '操作失败', 'error');
      loadList();
    });
  }

  // ============================================================
  // 测试匹配
  // ============================================================
  function testKeyword() {
    var keyword = document.getElementById('testKeywordInput').value.trim();
    if (!keyword) {
      Admin.showToast('请输入要测试的关键词', 'warning');
      return;
    }

    var resultEl = document.getElementById('testResult');
    resultEl.innerHTML = '<div class="inline-loading"><div class="spinner"></div>匹配中...</div>';

    api.post('/wechat/keywords/test', { keyword: keyword }).then(function(data) {
      if (data && data.matched && data.reply) {
        var r = data.reply;
        var html = '<div class="test-result-box">';
        html += '<div class="result-label">✅ 匹配成功</div>';
        html += '<div class="result-value"><strong>关键词：</strong>' + Admin.escapeHtml(r.keyword) + '</div>';
        html += '<div class="result-value"><strong>匹配方式：</strong>' + (r.match_type === 1 ? '精确匹配' : '模糊匹配') + '</div>';
        html += '<div class="result-value"><strong>回复类型：</strong>' + getReplyTypeLabel(r.reply_type) + '</div>';
        if (r.content) html += '<div class="result-value"><strong>回复内容：</strong>' + Admin.escapeHtml(r.content) + '</div>';
        if (r.title) html += '<div class="result-value"><strong>图文标题：</strong>' + Admin.escapeHtml(r.title) + '</div>';
        if (r.media_id) html += '<div class="result-value"><strong>MediaID：</strong>' + Admin.escapeHtml(r.media_id) + '</div>';
        if (r.hit_count !== undefined) html += '<div class="result-value"><strong>命中次数：</strong>' + r.hit_count + '</div>';
        html += '</div>';
        resultEl.innerHTML = html;
      } else {
        resultEl.innerHTML = '<div class="test-result-box"><div class="result-label">❌ 未匹配</div><div class="result-value">' + Admin.escapeHtml(data && data.message ? data.message : '无匹配结果，检查关键词是否存在且已启用') + '</div></div>';
      }
    }).catch(function() {
      resultEl.innerHTML = '<div class="test-result-box"><div class="result-label">❌ 测试失败</div><div class="result-value">请求出错，请重试</div></div>';
    });
  }

  // 注册模块
  window.AdminModule = { render: render };
})();
