/* ============================================================
   电子发票管理模块
   后端 API：
     POST /wechat/invoice/bizattr              - 设置商户属性
     POST /wechat/invoice/authdata             - 获取授权数据
     POST /wechat/invoice/authurl              - 获取授权URL
     POST /wechat/invoice/reject               - 拒绝插入发票
     POST /wechat/invoice/seturl               - 设置发票URL
     GET  /wechat/invoice/platform/pdf         - 获取PDF
     POST /wechat/invoice/platform/pdf         - 上传PDF
     POST /wechat/invoice/platform/status      - 更新状态
     POST /wechat/invoice/platform/card        - 创建发票卡券
     POST /wechat/invoice/insert               - 插入发票卡券
     POST /wechat/invoice/reimburse/info       - 获取报销信息
     POST /wechat/invoice/reimburse/status     - 更新报销状态
     POST /wechat/invoice/reimburse/status/batch - 批量更新报销状态
     POST /wechat/invoice/reimburse/info/batch - 批量获取报销信息
     POST /wechat/invoice/biz/usertitle        - 用户抬头URL
     POST /wechat/invoice/biz/selecttitle      - 选择抬头URL
     POST /wechat/invoice/scantitle            - 扫码抬头
   ============================================================ */
(function() {
  'use strict';

  function render(container) {
    container.innerHTML =
      '<div class="page-header">' +
        '<div class="page-title">🧾 电子发票</div>' +
        '<div class="page-desc">管理微信电子发票功能</div>' +
      '</div>' +
      '<div id="invContent"></div>';
    renderContent();
  }

  function renderContent() {
    var el = document.getElementById('invContent');
    el.innerHTML = '';

    // 发票卡券管理
    el.innerHTML += buildSection('发票卡券', true,
      '<div class="form-inline" style="gap:12px;flex-wrap:wrap;">' +
        '<div class="form-group"><label>用户 OpenID</label><input class="form-control" id="invOpenid" placeholder="用户 OpenID"></div>' +
        '<button class="btn btn-outline" onclick="AdminModule._getAuthData()">获取授权数据</button>' +
        '<button class="btn btn-outline" onclick="AdminModule._getAuthUrl()">获取授权URL</button>' +
      '</div>' +
      '<div id="invAuthResult" class="u-mt-12"></div>'
    );

    // 报销管理
    el.innerHTML += buildSection('报销管理', false,
      '<div class="form-inline" style="gap:12px;flex-wrap:wrap;">' +
        '<div class="form-group"><label>发票代码</label><input class="form-control" id="invCode" placeholder="发票代码"></div>' +
        '<div class="form-group"><label>发票号码</label><input class="form-control" id="invNo" placeholder="发票号码"></div>' +
        '<button class="btn btn-primary" onclick="AdminModule._getReimburseInfo()">查询报销信息</button>' +
      '</div>' +
      '<div id="invReimburseResult" class="u-mt-12"></div>'
    );

    // PDF 操作
    el.innerHTML += buildSection('PDF 操作', false,
      '<div class="form-inline" style="gap:12px;flex-wrap:wrap;">' +
        '<div class="form-group"><label>发票代码</label><input class="form-control" id="invPdfCode" placeholder="发票代码"></div>' +
        '<div class="form-group"><label>发票号码</label><input class="form-control" id="invPdfNo" placeholder="发票号码"></div>' +
        '<button class="btn btn-outline" onclick="AdminModule._getPDF()">获取PDF</button>' +
      '</div>' +
      '<div id="invPdfResult" class="u-mt-12"></div>'
    );

    // 商户属性
    el.innerHTML += buildSection('商户属性', false,
      '<div class="form-inline" style="gap:12px;flex-wrap:wrap;">' +
        '<button class="btn btn-outline" onclick="AdminModule._setBizAttr()">设置商户属性</button>' +
      '</div>' +
      '<div id="invBizResult" class="u-mt-12"></div>'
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

  function _getAuthData() {
    var openid = (document.getElementById('invOpenid').value || '').trim();
    var resultEl = document.getElementById('invAuthResult');
    if (!openid) { Admin.showToast('请输入 OpenID', 'warning'); return; }
    resultEl.innerHTML = '<div class="loading u-p-20"><div class="spinner"></div>获取中...</div>';
    api.post('/wechat/invoice/authdata', { openid: openid }).then(function(data) {
      resultEl.innerHTML = '<div class="loc-user-card"><div class="loc-card-header">授权数据</div><pre style="white-space:pre-wrap;font-size:12px;">' + Admin.escapeHtml(JSON.stringify(data, null, 2)) + '</pre></div>';
    }).catch(function(err) {
      resultEl.innerHTML = '<div class="loc-error-result">' + Admin.escapeHtml(err.message || '获取失败') + '</div>';
    });
  }

  function _getAuthUrl() {
    var openid = (document.getElementById('invOpenid').value || '').trim();
    var resultEl = document.getElementById('invAuthResult');
    if (!openid) { Admin.showToast('请输入 OpenID', 'warning'); return; }
    resultEl.innerHTML = '<div class="loading u-p-20"><div class="spinner"></div>获取中...</div>';
    api.post('/wechat/invoice/authurl', { openid: openid }).then(function(data) {
      resultEl.innerHTML = '<div class="loc-user-card"><div class="loc-card-header">授权URL</div>' +
        '<div class="detail-row"><span class="detail-label">URL</span><span class="detail-value" style="word-break:break-all;">' + Admin.escapeHtml(data.auth_url || '-') + '</span></div></div>';
    }).catch(function(err) {
      resultEl.innerHTML = '<div class="loc-error-result">' + Admin.escapeHtml(err.message || '获取失败') + '</div>';
    });
  }

  function _getReimburseInfo() {
    var code = (document.getElementById('invCode').value || '').trim();
    var no = (document.getElementById('invNo').value || '').trim();
    var resultEl = document.getElementById('invReimburseResult');
    if (!code || !no) { Admin.showToast('请输入发票代码和号码', 'warning'); return; }
    resultEl.innerHTML = '<div class="loading u-p-20"><div class="spinner"></div>查询中...</div>';
    api.post('/wechat/invoice/reimburse/info', { fpqzh: code, fpdm: no }).then(function(data) {
      resultEl.innerHTML = '<div class="loc-user-card"><div class="loc-card-header">报销信息</div><pre style="white-space:pre-wrap;font-size:12px;">' + Admin.escapeHtml(JSON.stringify(data, null, 2)) + '</pre></div>';
    }).catch(function(err) {
      resultEl.innerHTML = '<div class="loc-error-result">' + Admin.escapeHtml(err.message || '查询失败') + '</div>';
    });
  }

  function _getPDF() {
    var code = (document.getElementById('invPdfCode').value || '').trim();
    var no = (document.getElementById('invPdfNo').value || '').trim();
    var resultEl = document.getElementById('invPdfResult');
    if (!code || !no) { Admin.showToast('请输入发票代码和号码', 'warning'); return; }
    resultEl.innerHTML = '<div class="loading u-p-20"><div class="spinner"></div>获取中...</div>';
    api.get('/wechat/invoice/platform/pdf', { fpqzh: code, fpdm: no }).then(function(data) {
      resultEl.innerHTML = '<div class="text-success" style="padding:8px 0;">PDF 信息获取成功</div>';
    }).catch(function(err) {
      resultEl.innerHTML = '<div class="loc-error-result">' + Admin.escapeHtml(err.message || '获取失败') + '</div>';
    });
  }

  function _setBizAttr() {
    var resultEl = document.getElementById('invBizResult');
    resultEl.innerHTML = '<div class="loading u-p-20"><div class="spinner"></div>设置中...</div>';
    api.post('/wechat/invoice/bizattr', {}).then(function() {
      resultEl.innerHTML = '<div class="text-success" style="padding:8px 0;">商户属性设置成功</div>';
      Admin.showToast('设置成功', 'success');
    }).catch(function(err) {
      resultEl.innerHTML = '<div class="loc-error-result">' + Admin.escapeHtml(err.message || '设置失败') + '</div>';
    });
  }

  window.AdminModule = {
    render: render,
    _toggleSection: _toggleSection,
    _getAuthData: _getAuthData,
    _getAuthUrl: _getAuthUrl,
    _getReimburseInfo: _getReimburseInfo,
    _getPDF: _getPDF,
    _setBizAttr: _setBizAttr
  };
})();
