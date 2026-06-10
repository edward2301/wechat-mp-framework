/* ============================================================
   自动回复管理模块
   后端 API：
     GET /wechat/autoreply  - 获取自动回复规则
   ============================================================ */
(function() {
  'use strict';

  function render(container) {
    container.innerHTML =
      '<div class="page-header">' +
        '<div class="page-title">🤖 自动回复</div>' +
        '<div class="page-desc">查看微信公众号自动回复规则配置</div>' +
      '</div>' +
      '<div class="menu-toolbar">' +
        '<div class="menu-toolbar-left">' +
          '<button class="btn btn-primary" onclick="AdminModule._loadRules()">刷新规则</button>' +
        '</div>' +
      '</div>' +
      '<div class="card"><div id="autoreplyContent">点击"刷新规则"加载自动回复配置</div></div>';
  }

  function _loadRules() {
    var el = document.getElementById('autoreplyContent');
    el.innerHTML = '<div class="loading"><div class="spinner"></div>加载中...</div>';
    api.get('/wechat/autoreply').then(function(data) {
      if (!data) {
        el.innerHTML = '<div class="empty-state"><div class="empty-icon">📭</div><div class="empty-text">暂无自动回复规则</div></div>';
        return;
      }
      var html = '<div class="loc-user-card">';
      Object.keys(data).forEach(function(key) {
        var val = typeof data[key] === 'object' ? JSON.stringify(data[key], null, 2) : String(data[key]);
        html += '<div class="detail-row"><span class="detail-label">' + Admin.escapeHtml(key) + '</span>' +
          '<span class="detail-value"><pre class="u-m-0" style="white-space:pre-wrap;max-height:200px;overflow:auto;font-size:12px;">' + Admin.escapeHtml(val) + '</pre></span></div>';
      });
      html += '</div>';
      el.innerHTML = html;
      Admin.showToast('加载成功', 'success');
    }).catch(function(err) {
      el.innerHTML = '<div class="empty-state"><div class="empty-icon">❌</div><div class="empty-text">加载失败：' + Admin.escapeHtml(err.message) + '</div></div>';
    });
  }

  window.AdminModule = { render: render, _loadRules: _loadRules };
})();
