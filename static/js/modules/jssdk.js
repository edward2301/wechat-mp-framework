/* ============================================================
   JS-SDK 签名配置模块
   后端 API：
     POST /wechat/jssdk/config  - 获取 JS-SDK 签名配置
   ============================================================ */
(function() {
  'use strict';

  function render(container) {
    container.innerHTML =
      '<div class="page-header">' +
        '<div class="page-title">🔐 JS-SDK 签名配置</div>' +
        '<div class="page-desc">生成微信公众号 JS-SDK 调用所需的签名信息</div>' +
      '</div>' +
      '<div id="jssdkContent"></div>';
    renderContent();
  }

  function renderContent() {
    var el = document.getElementById('jssdkContent');
    el.innerHTML = buildSection('生成签名配置', true,
      '<div class="form-group"><label>当前页面 URL</label><input class="form-control" id="jssdkUrl" placeholder="如 https://mp.weixin.qq.com/page" value="' + Admin.escapeHtml(window.location.href.split('#')[0]) + '"></div>' +
      '<div class="u-mb-8 text-muted" style="font-size:13px;">传入调用 JS-SDK 的页面完整 URL（不含#hash部分）</div>' +
      '<button class="btn btn-primary" onclick="AdminModule._getConfig()">生成签名</button>' +
      '<div id="jssdkResult" class="u-mt-12"></div>'
    );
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

  function _getConfig() {
    var url = (document.getElementById('jssdkUrl').value || '').trim();
    var resultEl = document.getElementById('jssdkResult');
    if (!url) { Admin.showToast('请输入页面 URL', 'warning'); return; }
    resultEl.innerHTML = '<div class="loading u-p-20"><div class="spinner"></div>生成中...</div>';
    api.post('/wechat/jssdk/config', { url: url }).then(function(data) {
      resultEl.innerHTML = '<div class="loc-user-card"><div class="loc-card-header">JS-SDK 签名配置</div>' +
        '<div class="detail-row"><span class="detail-label">AppID</span><span class="detail-value"><code>' + Admin.escapeHtml(data.appid || data.AppID || '-') + '</code></span></div>' +
        '<div class="detail-row"><span class="detail-label">Timestamp</span><span class="detail-value"><code>' + (data.timestamp || data.Timestamp || '-') + '</code></span></div>' +
        '<div class="detail-row"><span class="detail-label">NonceStr</span><span class="detail-value"><code>' + Admin.escapeHtml(data.noncestr || data.NonceStr || '-') + '</code></span></div>' +
        '<div class="detail-row"><span class="detail-label">Signature</span><span class="detail-value" style="word-break:break-all;"><code>' + Admin.escapeHtml(data.signature || data.Signature || '-') + '</code></span></div></div>' +
        '<div class="u-mt-12"><pre style="background:var(--bg-secondary);padding:12px;border-radius:6px;font-size:13px;white-space:pre-wrap;">' +
        'wx.config({\n' +
        '  debug: false,\n' +
        '  appId: \'' + Admin.escapeHtml(data.appid || data.AppID || '') + '\',\n' +
        '  timestamp: ' + (data.timestamp || data.Timestamp || '') + ',\n' +
        '  nonceStr: \'' + Admin.escapeHtml(data.noncestr || data.NonceStr || '') + '\',\n' +
        '  signature: \'' + Admin.escapeHtml(data.signature || data.Signature || '') + '\',\n' +
        '  jsApiList: []\n' +
        '});</pre></div>';
    }).catch(function(err) {
      resultEl.innerHTML = '<div class="loc-error-result">' + Admin.escapeHtml(err.message || '生成失败') + '</div>';
    });
  }

  window.AdminModule = { render: render, _toggleSection: _toggleSection, _getConfig: _getConfig };
})();
