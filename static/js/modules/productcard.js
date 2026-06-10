/* ============================================================
   商品卡片管理模块
   后端 API：
     POST /wechat/productcard  - 获取商品卡片信息
   ============================================================ */
(function() {
  'use strict';

  function render(container) {
    container.innerHTML =
      '<div class="page-header">' +
        '<div class="page-title">🃏 商品卡片</div>' +
        '<div class="page-desc">查询和管理微信商品卡片信息</div>' +
      '</div>' +
      '<div id="pcContent"></div>';
    renderContent();
  }

  function renderContent() {
    var el = document.getElementById('pcContent');
    el.innerHTML = buildSection('查询商品卡片', true,
      '<div class="form-group"><label>商品参数</label>' +
        '<textarea class="form-control" id="pcParams" rows="4" placeholder=\'{"product_id":"xxx"}\' style="font-family:monospace;"></textarea></div>' +
      '<div class="u-mb-8 text-muted" style="font-size:13px;">输入查询参数 JSON，如 {"product_id":"商品ID"} 或 {"out_product_id":"商户商品ID"}</div>' +
      '<button class="btn btn-primary" onclick="AdminModule._query()">查询</button>' +
      '<div id="pcResult" class="u-mt-12"></div>'
    );

    _query();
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

  function _query() {
    var paramsStr = (document.getElementById('pcParams').value || '{}').trim();
    var resultEl = document.getElementById('pcResult');
    var params;
    try { params = JSON.parse(paramsStr); } catch(e) { params = {}; }
    resultEl.innerHTML = '<div class="loading u-p-20"><div class="spinner"></div>查询中...</div>';
    api.post('/wechat/productcard', params).then(function(data) {
      resultEl.innerHTML = '<div class="loc-user-card"><div class="loc-card-header">商品卡片信息</div><pre style="white-space:pre-wrap;font-size:12px;">' + Admin.escapeHtml(JSON.stringify(data, null, 2)) + '</pre></div>';
    }).catch(function(err) {
      resultEl.innerHTML = '<div class="loc-error-result">' + Admin.escapeHtml(err.message || '查询失败') + '</div>';
    });
  }

  window.AdminModule = { render: render, _toggleSection: _toggleSection, _query: _query };
})();
