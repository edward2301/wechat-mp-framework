/* ============================================================
   二维码管理模块
   ============================================================ */

(function() {

  var currentPage = 1;
  var currentType = '';

  // ============================================================
  // 渲染入口
  // ============================================================
  function render(container) {
    container.innerHTML = [
      '<div class="page-header">',
      '  <h2 class="page-title">二维码</h2>',
      '</div>',
      '<div id="qrcodeStats"></div>',
      '<div class="menu-toolbar">',
      '  <div class="menu-toolbar-left">',
      '    <select id="qrcodeTypeFilter" class="form-control filter-select-inline">',
      '      <option value="">全部类型</option>',
      '      <option value="1">临时二维码</option>',
      '      <option value="2">永久二维码</option>',
      '    </select>',
      '  </div>',
      '  <div class="menu-toolbar-right">',
      '    <button class="btn btn-outline" id="qrcodeCleanupBtn">清理过期</button>',
      '    <button class="btn btn-primary" id="qrcodeCreateTempBtn">+ 临时二维码</button>',
      '    <button class="btn btn-primary" id="qrcodeCreatePermBtn">+ 永久二维码</button>',
      '  </div>',
      '</div>',
      '<div class="card">',
      '  <div id="qrcodeTableContainer"><div class="loading"><div class="spinner"></div>加载中...</div></div>',
      '  <div class="pagination" id="qrcodePagination"></div>',
      '</div>'
    ].join('\n');

    document.getElementById('qrcodeTypeFilter').addEventListener('change', function() {
      currentType = this.value;
      currentPage = 1;
      loadList();
    });
    document.getElementById('qrcodeCreateTempBtn').addEventListener('click', function() {
      showCreateModal('temp');
    });
    document.getElementById('qrcodeCreatePermBtn').addEventListener('click', function() {
      showCreateModal('perm');
    });
    document.getElementById('qrcodeCleanupBtn').addEventListener('click', cleanupExpired);

    loadStats();
    loadList();
  }

  // ============================================================
  // 加载统计
  // ============================================================
  function loadStats() {
    api.get('/wechat/qrcode/stats').then(function(stats) {
      // api.get 已返回 body.data
      var el = document.getElementById('qrcodeStats');
      el.innerHTML = [
        '<div class="stats-grid">',
        '  <div class="stats-item"><div class="stats-num primary">' + (stats && stats.total ? stats.total : 0) + '</div><div class="stats-label">总二维码</div></div>',
        '  <div class="stats-item"><div class="stats-num info">' + (stats && stats.temp_count ? stats.temp_count : 0) + '</div><div class="stats-label">临时</div></div>',
        '  <div class="stats-item"><div class="stats-num">' + (stats && stats.perm_count ? stats.perm_count : 0) + '</div><div class="stats-label">永久</div></div>',
        '  <div class="stats-item"><div class="stats-num warning">' + (stats && stats.total_scans ? stats.total_scans : 0) + '</div><div class="stats-label">总扫描</div></div>',
        '</div>'
      ].join('\n');
    }).catch(function() {
      document.getElementById('qrcodeStats').innerHTML = '';
    });
  }

  // ============================================================
  // 加载列表
  // ============================================================
  function loadList() {
    var container = document.getElementById('qrcodeTableContainer');
    container.innerHTML = '<div class="loading"><div class="spinner"></div>加载中...</div>';

    var params = '?page=' + currentPage + '&page_size=20';
    if (currentType) params += '&type=' + currentType;

    api.get('/wechat/qrcode' + params).then(function(data) {
      // api.get 已返回 body.data
      var list = data && data.list ? data.list : (Array.isArray(data) ? data : []);
      var total = data && data.total ? data.total : (Array.isArray(data) ? data.length : 0);

      renderTable(container, list);

      var pages = Math.ceil(total / 20) || 1;
      Admin.renderPagination(document.getElementById('qrcodePagination'), currentPage, pages, total, function(page) {
        currentPage = page;
        loadList();
      });
    }).catch(function() {
      container.innerHTML = '<div class="empty-state"><div class="empty-icon">❌</div><div class="empty-text">加载失败</div></div>';
    });
  }

  // ============================================================
  // 渲染表格
  // ============================================================
  function renderTable(container, data) {
    if (!data || data.length === 0) {
      container.innerHTML = '<div class="empty-state"><div class="empty-icon">📭</div><div class="empty-text">暂无二维码</div></div>';
      return;
    }

    var columns = [
      { label: 'ID', field: 'id' },
      {
        label: '场景值',
        render: function(row) {
          return row.scene_id ? 'ID: ' + row.scene_id : (row.scene_str || '-');
        }
      },
      {
        label: '类型',
        render: function(row) {
          return row.qr_type === 1
            ? '<span class="badge badge-info">临时</span>'
            : '<span class="badge badge-success">永久</span>';
        }
      },
      {
        label: 'Ticket',
        render: function(row) {
          var ticket = row.ticket || '';
          return '<code class="code-inline">' + Admin.escapeHtml(ticket.substring(0, 20) + (ticket.length > 20 ? '...' : '')) + '</code>';
        }
      },
      {
        label: '扫描',
        render: function(row) {
          return '<span class="u-font-600">' + (row.used_count || 0) + '</span>';
        }
      },
      {
        label: '过期时间',
        render: function(row) {
          if (row.qr_type === 1 && row.expires_at) {
            var exp = new Date(row.expires_at);
            var now = new Date();
            var expired = exp < now;
            return '<span class="' + (expired ? 'u-text-danger' : 'u-text-subtle') + '">'
              + Admin.formatTime(row.expires_at)
              + (expired ? ' (已过期)' : '')
              + '</span>';
          }
          return '<span class="u-text-muted">永久有效</span>';
        }
      },
      {
        label: '备注',
        render: function(row) {
          return Admin.escapeHtml(row.remark || '-');
        }
      },
      {
        label: '操作',
        render: function(row) {
          var html = '<div class="table-actions">';
          if (row.ticket) {
            html += '<button class="btn btn-text btn-sm qr-preview" data-id="' + row.id + '" title="查看二维码详情">📱</button>';
          }
          // 始终展示日志按钮，零扫码也可查看「暂无记录」
          html += '<button class="btn btn-text btn-sm qr-logs" data-id="' + row.id + '" title="扫码日志">📋</button>';
          html += '<button class="btn btn-text btn-sm danger qr-delete" data-id="' + row.id + '">删除</button>';
          html += '</div>';
          return html;
        }
      }
    ];

    Admin.renderTable(container, columns, data);

    // 绑定事件
    container.querySelectorAll('.qr-preview').forEach(function(el) {
      el.addEventListener('click', function() {
        showQRCodePreview(parseInt(this.dataset.id));
      });
    });
    container.querySelectorAll('.qr-delete').forEach(function(el) {
      el.addEventListener('click', function() {
        var id = parseInt(this.dataset.id);
        deleteQRCode(id);
      });
    });
    container.querySelectorAll('.qr-logs').forEach(function(el) {
      el.addEventListener('click', function() {
        var id = parseInt(this.dataset.id);
        showScanLogs(id);
      });
    });
  }

  // ============================================================
  // 创建二维码
  // ============================================================
  function showCreateModal(type) {
    var isTemp = type === 'temp';
    var title = isTemp ? '创建临时二维码' : '创建永久二维码';

    function buildFormHTML(sceneType) {
      if (isTemp) {
        return Admin.buildForm([
          { name: 'scene_id', label: '场景ID', type: 'number', required: true, placeholder: '正整数' },
          { name: 'remark', label: '备注说明', type: 'text', placeholder: '可选，用于标识用途' },
          { name: 'expire_seconds', label: '过期时间（秒）', type: 'number', default: '2592000', placeholder: '默认 2592000（30天）' }
        ], {});
      }
      if (sceneType === 'number') {
        return Admin.buildForm([
          { name: 'scene_id', label: '场景ID', type: 'number', required: true, placeholder: '1-100000 的整数' },
          { name: 'remark', label: '备注说明', type: 'text', placeholder: '可选，用于标识用途' }
        ], {});
      }
      return Admin.buildForm([
        { name: 'scene_str', label: '场景字符串', type: 'text', required: true, placeholder: '最长 64 字符，支持字母/数字/符号' },
        { name: 'remark', label: '备注说明', type: 'text', placeholder: '可选，用于标识用途' }
      ], {});
    }

    var body;
    if (isTemp) {
      body = buildFormHTML('number');
    } else {
      body = [
        '<div class="qrcode-form-row">',
        '  <label class="qrcode-form-option">',
        '    <input type="radio" name="qrSceneType" value="number" checked>',
        '    数字场景 (scene_id)',
        '  </label>',
        '  <label class="qrcode-form-option">',
        '    <input type="radio" name="qrSceneType" value="string">',
        '    字符串场景 (scene_str)',
        '  </label>',
        '</div>',
        '<div id="qrcodeFormBody">' + buildFormHTML('number') + '</div>'
      ].join('\n');
    }

    Admin.showModal({
      title: title,
      body: body,
      confirmText: '创建',
      onOpen: function() {
        // 用 onOpen 回调确保 DOM 已渲染完成，替代不可靠的 setTimeout
        if (!isTemp) {
          document.querySelectorAll('input[name="qrSceneType"]').forEach(function(el) {
            el.addEventListener('change', function() {
              var formBody = document.getElementById('qrcodeFormBody');
              if (formBody) formBody.innerHTML = buildFormHTML(this.value);
            });
          });
        }
      },
      onConfirm: function() {
        var confirmBtn = document.getElementById('modalConfirmBtn');
        if (confirmBtn) {
          confirmBtn.disabled = true;
          confirmBtn.textContent = '创建中...';
        }

        var apiCall;
        var curSceneType = isTemp ? 'number' : ((document.querySelector('input[name="qrSceneType"]:checked') || {}).value || 'number');
        var remark = (document.getElementById('field_remark') || {}).value || '';

        if (isTemp) {
          var sid = parseInt((document.getElementById('field_scene_id') || {}).value);
          if (!sid || sid <= 0) { 
            if (confirmBtn) { confirmBtn.disabled = false; confirmBtn.textContent = '创建'; }
            Admin.showToast('请输入有效的场景ID', 'warning'); return; 
          }
          var exp = parseInt((document.getElementById('field_expire_seconds') || {}).value) || 2592000;
          apiCall = api.post('/wechat/qrcode/temp', { scene_id: sid, expire_seconds: exp, remark: remark });
        } else if (curSceneType === 'number') {
          var pid = parseInt((document.getElementById('field_scene_id') || {}).value);
          if (!pid || pid <= 0 || pid > 100000) { 
            if (confirmBtn) { confirmBtn.disabled = false; confirmBtn.textContent = '创建'; }
            Admin.showToast('场景ID需为1-100000的整数', 'warning'); return; 
          }
          apiCall = api.post('/wechat/qrcode/perm', { scene_id: pid, remark: remark });
        } else {
          var sstr = ((document.getElementById('field_scene_str') || {}).value || '').trim();
          if (!sstr) { 
            if (confirmBtn) { confirmBtn.disabled = false; confirmBtn.textContent = '创建'; }
            Admin.showToast('请输入场景字符串', 'warning'); return; 
          }
          if (sstr.length > 64) { 
            if (confirmBtn) { confirmBtn.disabled = false; confirmBtn.textContent = '创建'; }
            Admin.showToast('场景字符串不能超过64字符', 'warning'); return; 
          }
          apiCall = api.post('/wechat/qrcode/perm/str', { scene_str: sstr, remark: remark });
        }

        apiCall.then(handleCreateSuccess).catch(function() { 
          Admin.showToast('创建失败，请重试', 'error'); 
        }).finally(function() {
          if (confirmBtn) {
            confirmBtn.disabled = false;
            confirmBtn.textContent = '创建';
          }
        });
      }
    });
  }

  // handleCreateSuccess: api 包装器已在业务码非 0 时抛错，至此即为成功
  function handleCreateSuccess() {
    Admin.showToast('二维码创建成功');
    Admin.closeModal();
    loadList();
    loadStats();
  }

  // ============================================================
  // 查看二维码图片（优化版：异步加载详情、加载态、信息卡、复制、下载）
  // ============================================================
  function showQRCodePreview(id) {
    var contentId = 'qrcodePreviewContent_' + id;

    // 先展示加载态 modal
    Admin.showModal({
      title: '二维码预览 #' + id,
      body: [
        '<div id="' + contentId + '" class="qr-preview-loading">',
        '  <div class="spinner"></div>',
        '  <span class="qr-preview-loading-text">加载二维码信息...</span>',
        '</div>'
      ].join('\n'),
      confirmText: '关闭',
      onOpen: function() {
        // modal-body 用 grid 居中，无须多层 flex 嵌套
        var mb = document.getElementById('modalBody');
        if (mb) { mb.style.cssText = 'display:grid;place-items:center;align-content:center'; }
        api.get('/wechat/qrcode/' + id).then(function(data) {
          renderQRPreview(contentId, data);
        }).catch(function() {
          var el = document.getElementById(contentId);
          if (el) {
            el.className = 'qr-preview-error';
            el.innerHTML = [
              '<div class="empty-state">',
              '  <div class="empty-icon">⚠️</div>',
              '  <div class="empty-text">加载失败</div>',
              '  <button class="btn btn-outline btn-sm u-mt-12 qr-preview-retry" data-id="' + id + '">重试</button>',
              '</div>'
            ].join('\n');
            // 绑定重试按钮
            var retryBtn = el.querySelector('.qr-preview-retry');
            if (retryBtn) {
              retryBtn.addEventListener('click', function() {
                Admin.closeModal();
                showQRCodePreview(parseInt(this.dataset.id));
              });
            }
          }
        });
      }
    });
  }

  // 渲染二维码预览 — 仅展示图片 + 下载/复制按钮（详细信息见列表）
  function renderQRPreview(contentId, data) {
    var container = document.getElementById(contentId);
    if (!container) return;

    var imgUrl = data.image_url || ('https://mp.weixin.qq.com/cgi-bin/showqrcode?ticket=' + encodeURIComponent(data.ticket));

    container.className = 'qr-preview';
    container.innerHTML = [
      '<img class="qr-preview-img" id="qrPreviewImg_' + data.id + '" src="' + imgUrl + '" alt="二维码 #' + data.id + '">',
      '<div class="qr-preview-actions">',
      '  <button class="btn btn-primary btn-sm qr-download-btn" data-url="' + imgUrl + '" data-id="' + data.id + '">下载</button>',
      '</div>'
    ].join('\n');

    // 图片加载/错误处理
    setTimeout(function() {
      var img = document.getElementById('qrPreviewImg_' + data.id);
      if (!img) return;

      if (img.complete) {
        img.classList.add(img.naturalWidth > 0 ? 'qr-preview-img--ok' : 'qr-preview-img--err');
      } else {
        img.addEventListener('load', function() { img.classList.add('qr-preview-img--ok'); });
        img.addEventListener('error', function() { img.classList.add('qr-preview-img--err'); });
      }
    }, 0);

    // 绑定复制按钮
    container.querySelectorAll('.qr-copy-btn').forEach(function(btn) {
      btn.addEventListener('click', function() {
        var text = this.dataset.copy;
        copyToClipboard(text, this);
      });
    });

    // 绑定下载按钮
    container.querySelectorAll('.qr-download-btn').forEach(function(btn) {
      btn.addEventListener('click', function() {
        var url = this.dataset.url;
        var qrId = this.dataset.id;
        downloadQRCodeImage(url, qrId, this);
      });
    });
  }

  // 复制到剪贴板
  function copyToClipboard(text, btn) {
    // 按钮状态
    var originalText = '';
    if (btn) {
      originalText = btn.textContent;
      btn.disabled = true;
      btn.textContent = '已复制!';
    }

    var done = function(success) {
      if (success) {
        Admin.showToast('已复制到剪贴板');
      } else {
        Admin.showToast('复制失败，请手动复制', 'warning');
      }
      if (btn) {
        btn.disabled = false;
        btn.textContent = originalText;
      }
    };

    if (navigator.clipboard && navigator.clipboard.writeText) {
      navigator.clipboard.writeText(text).then(function() { done(true); }).catch(function() { done(false); });
    } else {
      // Fallback
      var textarea = document.createElement('textarea');
      textarea.value = text;
      textarea.style.cssText = 'position:fixed;opacity:0;pointer-events:none';
      document.body.appendChild(textarea);
      textarea.select();
      try { document.execCommand('copy'); done(true); } catch (e) { done(false); }
      document.body.removeChild(textarea);
    }
  }

  // 下载二维码图片（同源用 fetch 直接下载，跨域 WeChat CDN 打开新标签页）
  function downloadQRCodeImage(imgUrl, id, btn) {
    if (btn) {
      btn.disabled = true;
      btn.textContent = '下载中...';
    }

    // 判断是否同源
    var isSameOrigin = imgUrl.indexOf(location.origin) === 0;

    if (isSameOrigin) {
      fetch(imgUrl)
        .then(function(resp) {
          if (!resp.ok) throw new Error('HTTP ' + resp.status);
          return resp.blob();
        })
        .then(function(blob) {
          var url = URL.createObjectURL(blob);
          var a = document.createElement('a');
          a.href = url;
          a.download = 'qrcode-' + id + '.jpg';
          document.body.appendChild(a);
          a.click();
          document.body.removeChild(a);
          URL.revokeObjectURL(url);
          Admin.showToast('下载完成');
        })
        .catch(function() {
          // fetch 失败（如跨域 CORS），回退到新窗口打开
          window.open(imgUrl, '_blank');
          Admin.showToast('已在新标签页打开，请右键保存');
        })
        .finally(function() {
          if (btn) {
            btn.disabled = false;
            btn.textContent = '下载';
          }
        });
    } else {
      // 跨域（WeChat CDN）直接新窗口打开
      window.open(imgUrl, '_blank');
      Admin.showToast('已在新标签页打开，请右键保存');
      if (btn) {
        btn.disabled = false;
        btn.textContent = '下载';
      }
    }
  }

  // ============================================================
  // 删除二维码
  // ============================================================
  function deleteQRCode(id) {
    Admin.confirm({
      text: '确定要删除该二维码吗？',
      confirmText: '删除',
      danger: true,
      onOk: function() {
        api.del('/wechat/qrcode/' + id).then(function() {
          Admin.showToast('二维码已删除');
          loadList();
          loadStats();
        }).catch(function() {
          Admin.showToast('删除失败，请重试', 'error');
        });
      }
    });
  }

  // ============================================================
  // 清理过期二维码
  // ============================================================
  function cleanupExpired() {
    Admin.confirm({
      text: '清理所有已过期的临时二维码？<br><small>此操作不可恢复</small>',
      confirmText: '清理',
      danger: true,
      onOk: function() {
        Admin.showToast('正在清理...', 'info');
        api.del('/wechat/qrcode/cleanup').then(function(data) {
          // api.del 已返回 body.data
          var count = data && data.deleted_count !== undefined ? data.deleted_count : 0;
          Admin.showToast('已清理 ' + count + ' 个过期二维码');
          loadList();
          loadStats();
        }).catch(function(err) {
          Admin.showToast(err && err.message ? err.message : '清理失败，请重试', 'error');
        });
      }
    });
  }

  // ============================================================
  // 查看扫码日志
  // ============================================================
  function showScanLogs(qrcodeID) {
    var logContainerId = 'qrcodeScanLogsBody';

    function loadLogPage(page) {
      var container = document.getElementById(logContainerId);
      if (!container) return;

      container.innerHTML = '<div class="loading"><div class="spinner"></div>加载中...</div>';

      api.get('/wechat/qrcode/' + qrcodeID + '/scan-logs?page=' + page + '&page_size=15').then(function(data) {
        var list = (data && data.list) || [];
        var total = (data && data.total) || 0;

        if (list.length === 0) {
          container.innerHTML = '<div class="empty-state"><div class="empty-icon">📭</div><div class="empty-text">暂无扫码记录</div></div>';
          return;
        }

        var tableHtml = '<table class="table"><thead><tr><th>OpenID</th><th>扫码时间</th><th>事件类型</th><th>场景值</th></tr></thead><tbody>';
        list.forEach(function(log) {
          var eventLabel = log.event_type === 'subscribe' ? '<span class="badge badge-primary">扫码关注</span>' : '<span class="badge badge-info">扫码进入</span>';
          var scene = log.scene_id ? 'ID: ' + log.scene_id : (log.scene_str || '-');
          tableHtml += '<tr><td><code class="code-inline">' + Admin.escapeHtml(log.openid || '-') + '</code></td>'
            + '<td>' + Admin.formatTime(log.scan_time) + '</td>'
            + '<td>' + eventLabel + '</td>'
            + '<td>' + Admin.escapeHtml(scene) + '</td></tr>';
        });
        tableHtml += '</tbody></table>';

        var pages = Math.ceil(total / 15) || 1;
        if (pages > 1) {
          tableHtml += '<div class="pagination u-mt-12">';
          for (var p = 1; p <= pages; p++) {
            tableHtml += '<button class="btn btn-text btn-sm' + (p === page ? ' active' : '') + '" data-page="' + p + '">' + p + '</button>';
          }
          tableHtml += '</div>';
        }

        container.innerHTML = tableHtml;

        // 事件委托：绑定分页按钮
        container.querySelectorAll('.pagination button[data-page]').forEach(function(el) {
          el.addEventListener('click', function() {
            loadLogPage(parseInt(this.dataset.page));
          });
        });
      }).catch(function() {
        var container = document.getElementById(logContainerId);
        if (container) container.innerHTML = '<div class="empty-state"><div class="empty-icon">❌</div><div class="empty-text">加载失败</div></div>';
      });
    }

    Admin.showModal({
      title: '扫码日志 - 二维码 #' + qrcodeID,
      body: '<div id="' + logContainerId + '"><div class="loading"><div class="spinner"></div>加载中...</div></div>',
      confirmText: '关闭',
      size: 'large'
    });

    loadLogPage(1);
  }

  // 注册模块
  window.AdminModule = { render: render, showQRCodePreview: showQRCodePreview };
})();
