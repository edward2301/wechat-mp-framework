/* ============================================================
   就医助手模块
   后端 API：
     POST /wechat/medical/send  - 发送就医渠道消息
   ============================================================ */
(function() {
  'use strict';

  function render(container) {
    container.innerHTML =
      '<div class="page-header">' +
        '<div class="page-title">🏥 就医助手</div>' +
        '<div class="page-desc">通过微信渠道推送就医消息给用户</div>' +
      '</div>' +
      '<div id="medicalContent"></div>';
    renderContent();
  }

  function renderContent() {
    var el = document.getElementById('medicalContent');
    el.innerHTML = buildSection('发送就医消息', true,
      '<div class="form-group"><label>用户 OpenID</label><input class="form-control" id="medOpenid" placeholder="输入用户 OpenID"></div>' +
      '<div class="form-group"><label>消息内容 (JSON)</label><textarea class="form-control" id="medContent" rows="6" placeholder=\'{"appid":"xxx","title":"就诊提醒","description":"您有新的就诊提醒"...}\'></textarea></div>' +
      '<button class="btn btn-primary" onclick="AdminModule._send()">发送</button>' +
      '<div id="medResult" class="u-mt-12"></div>'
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
    if (body) {
      body.classList.toggle('open');
      if (arrow) arrow.classList.toggle('u-rotate-90', body.classList.contains('open'));
    }
  }

  function _send() {
    var openid = (document.getElementById('medOpenid').value || '').trim();
    var contentStr = (document.getElementById('medContent').value || '').trim();
    var resultEl = document.getElementById('medResult');
    if (!openid) { Admin.showToast('请输入用户 OpenID', 'warning'); return; }
    var content;
    try { content = JSON.parse(contentStr); } catch(e) { content = contentStr; }
    resultEl.innerHTML = '<div class="loading u-p-20"><div class="spinner"></div>发送中...</div>';
    api.post('/wechat/medical/send', { touser: openid, content: content }).then(function(data) {
      resultEl.innerHTML = '<div class="text-success" style="padding:8px 0;">消息发送成功</div>';
      Admin.showToast('发送成功', 'success');
    }).catch(function(err) {
      resultEl.innerHTML = '<div class="loc-error-result">' + Admin.escapeHtml(err.message || '发送失败') + '</div>';
    });
  }

  window.AdminModule = {
    render: render,
    _toggleSection: _toggleSection,
    _send: _send
  };
})();
