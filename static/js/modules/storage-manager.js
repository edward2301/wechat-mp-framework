/* ============================================================
   存储管理模块
   后端 API：
     POST   /storage/media                      - 上传文件
     GET    /storage/media/:bucket/:path         - 获取文件
     DEL    /storage/media/:bucket/:path         - 删除文件
     GET    /storage/presigned/:bucket/:path     - 预签名 URL
     GET    /storage/list/:bucket                - 文件列表
     GET    /storage/stats                       - 存储统计
     GET    /storage/health                      - 健康检查
   ============================================================ */
(function() {
  'use strict';
  var currentPage = 1;

  function render(container) {
    container.innerHTML =
      '<div class="page-header">' +
        '<div class="page-title">💾 存储管理</div>' +
        '<div class="page-desc">管理 MinIO 对象存储中的文件</div>' +
      '</div>' +
      '<div id="storContent"></div>';
    renderContent();
  }

  function renderContent() {
    var el = document.getElementById('storContent');
    el.innerHTML = '';

    // 统计概览
    el.innerHTML += buildSection('存储概览', true,
      '<div class="menu-toolbar" style="margin-bottom:8px;">' +
        '<button class="btn btn-primary" onclick="AdminModule._loadStats()">刷新统计</button>' +
        '<button class="btn btn-outline" onclick="AdminModule._healthCheck()">健康检查</button>' +
      '</div>' +
      '<div id="storStatsResult"><div class="loading"><div class="spinner"></div>加载中...</div></div>'
    );

    // 文件列表
    el.innerHTML += buildSection('文件列表', false,
      '<div class="form-inline" style="gap:12px;flex-wrap:wrap;margin-bottom:12px;">' +
        '<div class="form-group"><label>Bucket</label><input class="form-control" id="storBucket" placeholder="bucket 名称" value="wechat"></div>' +
        '<div class="form-group"><label>前缀</label><input class="form-control" id="storPrefix" placeholder="路径前缀(可选)"></div>' +
        '<button class="btn btn-primary" onclick="AdminModule._loadFileList()" style="margin-top:24px;">列出文件</button>' +
      '</div>' +
      '<div id="storFileList"><div class="text-muted">输入 bucket 后点击列出</div></div>' +
      '<div class="pagination" id="storPagination"></div>'
    );

    // 上传
    el.innerHTML += buildSection('上传文件', false,
      '<div class="form-group"><label>Bucket</label><input class="form-control" id="storUploadBucket" placeholder="bucket 名称" value="wechat"></div>' +
      '<div class="form-group"><label>存储路径</label><input class="form-control" id="storUploadPath" placeholder="如 images/logo.png"></div>' +
      '<div class="form-group"><label>选择文件</label><input type="file" class="form-control" id="storUploadFile"></div>' +
      '<button class="btn btn-primary" onclick="AdminModule._uploadFile()">上传</button>' +
      '<div id="storUploadResult" class="u-mt-12"></div>'
    );

    _loadStats();
  }

  function buildSection(title, open, bodyHtml) {
    return '<div class="pay-section">' +
      '<div class="pay-section-title" onclick="AdminModule._toggleSection(this)">' +
      '<span>' + title + '</span>' +
      '<span class="pay-section-arrow' + (open ? ' u-rotate-90' : '') + '">\u25B6</span></div>' +
      '<div class="pay-section-body' + (open ? ' open' : '') + '">' + bodyHtml + '</div></div>';
  }

  function _toggleSection(titleEl) {
    var body = titleEl.nextElementSibling;
    var arrow = titleEl.querySelector('.pay-section-arrow');
    if (body) { body.classList.toggle('open'); if (arrow) arrow.classList.toggle('u-rotate-90', body.classList.contains('open')); }
  }

  function _loadStats() {
    var el = document.getElementById('storStatsResult');
    el.innerHTML = '<div class="loading u-p-20"><div class="spinner"></div>加载中...</div>';
    api.get('/storage/stats').then(function(data) {
      el.innerHTML = '<div class="stats-grid">' +
        '<div class="stats-item"><div class="stats-num primary">' + (data.total_buckets || data.buckets || '0') + '</div><div class="stats-label">Bucket</div></div>' +
        '<div class="stats-item"><div class="stats-num info">' + (data.total_files || data.files || '0') + '</div><div class="stats-label">文件数</div></div>' +
        '<div class="stats-item"><div class="stats-num">' + Admin.formatSize(data.total_size || data.used_bytes || 0) + '</div><div class="stats-label">已用空间</div></div>' +
        '</div>';
    }).catch(function(err) {
      el.innerHTML = '<div class="loc-error-result">' + Admin.escapeHtml(err.message || '加载失败') + '</div>';
    });
  }

  function _healthCheck() {
    var el = document.getElementById('storStatsResult');
    el.innerHTML = '<div class="loading u-p-20"><div class="spinner"></div>检测中...</div>';
    api.get('/storage/health').then(function(data) {
      var status = data && data.status === 'ok' ? '<span class="badge badge-success">正常</span>' : '<span class="badge badge-danger">异常</span>';
      el.innerHTML = '<div class="loc-user-card"><div class="loc-card-header">健康状态 ' + status + '</div><pre style="white-space:pre-wrap;font-size:12px;">' + Admin.escapeHtml(JSON.stringify(data, null, 2)) + '</pre></div>';
    }).catch(function(err) {
      el.innerHTML = '<div class="loc-error-result">' + Admin.escapeHtml(err.message || '检测失败') + '</div>';
    });
  }

  function _loadFileList() {
    var bucket = (document.getElementById('storBucket').value || '').trim();
    var prefix = (document.getElementById('storPrefix').value || '').trim();
    var el = document.getElementById('storFileList');
    if (!bucket) { Admin.showToast('请输入 bucket', 'warning'); return; }
    el.innerHTML = '<div class="loading u-p-20"><div class="spinner"></div>加载中...</div>';
    api.get('/storage/list/' + bucket, { prefix: prefix }).then(function(data) {
      var list = Array.isArray(data) ? data : (data && data.files ? data.files : []);
      if (list.length === 0) {
        el.innerHTML = '<div class="empty-state"><div class="empty-icon">📭</div><div class="empty-text">暂无文件</div></div>';
        return;
      }
      var html = '<table class="table"><thead><tr><th>文件名</th><th>大小</th><th>修改时间</th></tr></thead><tbody>';
      list.forEach(function(f) {
        var name = f.name || f.path || f.key || '-';
        html += '<tr><td><code>' + Admin.escapeHtml(name) + '</code></td>' +
          '<td>' + Admin.formatSize(f.size || f.Size || 0) + '</td>' +
          '<td>' + Admin.formatTime(f.last_modified || f.LastModified || '') + '</td></tr>';
      });
      html += '</tbody></table>';
      el.innerHTML = html;
    }).catch(function(err) {
      el.innerHTML = '<div class="loc-error-result">' + Admin.escapeHtml(err.message || '加载失败') + '</div>';
    });
  }

  function _uploadFile() {
    var bucket = (document.getElementById('storUploadBucket').value || '').trim();
    var path = (document.getElementById('storUploadPath').value || '').trim();
    var fileInput = document.getElementById('storUploadFile');
    var resultEl = document.getElementById('storUploadResult');
    if (!bucket || !path) { Admin.showToast('请填写 bucket 和路径', 'warning'); return; }
    if (!fileInput || !fileInput.files || !fileInput.files[0]) { Admin.showToast('请选择文件', 'warning'); return; }
    var formData = new FormData();
    formData.append('file', fileInput.files[0]);
    formData.append('bucket', bucket);
    formData.append('path', path);
    resultEl.innerHTML = '<div class="loading u-p-20"><div class="spinner"></div>上传中...</div>';
    api.upload('/storage/media', formData).then(function(data) {
      resultEl.innerHTML = '<div class="text-success" style="padding:8px 0;">上传成功</div>';
      Admin.showToast('上传成功', 'success');
    }).catch(function(err) {
      resultEl.innerHTML = '<div class="loc-error-result">' + Admin.escapeHtml(err.message || '上传失败') + '</div>';
    });
  }

  window.AdminModule = {
    render: render,
    _toggleSection: _toggleSection,
    _loadStats: _loadStats,
    _healthCheck: _healthCheck,
    _loadFileList: _loadFileList,
    _uploadFile: _uploadFile
  };
})();
