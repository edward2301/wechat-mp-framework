/* ============================================================
   一物一码管理模块
   后端 API：
     POST /wechat/marketcode/apply           - 申请二维码
     POST /wechat/marketcode/apply/query      - 查询申请单
     POST /wechat/marketcode/apply/download   - 下载二维码包
     POST /wechat/marketcode/active           - 激活二维码
     POST /wechat/marketcode/active/query     - 查询激活状态
     POST /wechat/marketcode/tickettocode     - TICKET 换 CODE
   ============================================================ */
(function() {
  'use strict';

  function render(container, route) {
    var isActive = route.hash === '#/wechat/marketcode/active';
    container.innerHTML =
      '<div class="page-header">' +
        '<div class="page-title">' + (isActive ? '✅ 码激活管理' : '📦 一物一码') + '</div>' +
        '<div class="page-desc">' + (isActive ? '激活二维码并查询激活状态' : '申请二维码、查询申请单、下载二维码包') + '</div>' +
      '</div>' +
      '<div id="mcContent"></div>';
    if (isActive) {
      renderActive();
    } else {
      renderApply();
    }
  }

  function renderApply() {
    var el = document.getElementById('mcContent');
    el.innerHTML = '';

    // 申请码
    el.innerHTML += buildSection('申请二维码', true,
      '<div class="form-inline" style="gap:12px;flex-wrap:wrap;">' +
        '<div class="form-group"><label>申请数量</label><input class="form-control" id="mcApplyCount" type="number" value="100" min="1"></div>' +
        '<div class="form-group"><label>备注</label><input class="form-control" id="mcApplyRemark" placeholder="可选备注"></div>' +
        '<button class="btn btn-primary" onclick="AdminModule._applyCode()" style="margin-top:24px;">提交申请</button>' +
      '</div>' +
      '<div id="mcApplyResult"></div>'
    );

    // 查询申请单
    el.innerHTML += buildSection('查询申请单', false,
      '<div class="form-inline" style="gap:12px;flex-wrap:wrap;">' +
        '<div class="form-group"><label>申请单号</label><input class="form-control" id="mcApplyQueryId" placeholder="输入申请单号"></div>' +
        '<button class="btn btn-primary" onclick="AdminModule._queryApply()" style="margin-top:24px;">查询</button>' +
      '</div>' +
      '<div id="mcApplyQueryResult"></div>'
    );

    // 下载二维码包
    el.innerHTML += buildSection('下载二维码包', false,
      '<div class="form-inline" style="gap:12px;flex-wrap:wrap;">' +
        '<div class="form-group"><label>申请单号</label><input class="form-control" id="mcDownloadId" placeholder="输入申请单号"></div>' +
        '<button class="btn btn-primary" onclick="AdminModule._downloadCode()" style="margin-top:24px;">下载</button>' +
      '</div>' +
      '<div id="mcDownloadResult"></div>'
    );

    // TICKET 换 CODE
    el.innerHTML += buildSection('TICKET 换 CODE', false,
      '<div class="form-inline" style="gap:12px;flex-wrap:wrap;">' +
        '<div class="form-group"><label>TICKET</label><input class="form-control" id="mcTicketInput" placeholder="输入 TICKET"></div>' +
        '<button class="btn btn-primary" onclick="AdminModule._ticketToCode()" style="margin-top:24px;">查询</button>' +
      '</div>' +
      '<div id="mcTicketResult"></div>'
    );
  }

  function renderActive() {
    var el = document.getElementById('mcContent');
    el.innerHTML = '';

    // 激活码
    el.innerHTML += buildSection('激活二维码', true,
      '<div class="form-inline" style="gap:12px;flex-wrap:wrap;">' +
        '<div class="form-group"><label>申请单号</label><input class="form-control" id="mcActiveApplyId" placeholder="输入申请单号"></div>' +
        '<button class="btn btn-primary" onclick="AdminModule._activateCode()" style="margin-top:24px;">激活</button>' +
      '</div>' +
      '<div id="mcActiveResult"></div>'
    );

    // 查询激活状态
    el.innerHTML += buildSection('查询激活状态', false,
      '<div class="form-inline" style="gap:12px;flex-wrap:wrap;">' +
        '<div class="form-group"><label>申请单号</label><input class="form-control" id="mcActiveQueryId" placeholder="输入申请单号"></div>' +
        '<button class="btn btn-primary" onclick="AdminModule._queryActive()" style="margin-top:24px;">查询</button>' +
      '</div>' +
      '<div id="mcActiveQueryResult"></div>'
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

  function _applyCode() {
    var count = parseInt(document.getElementById('mcApplyCount').value) || 100;
    var remark = (document.getElementById('mcApplyRemark').value || '').trim();
    var resultEl = document.getElementById('mcApplyResult');
    resultEl.innerHTML = '<div class="loading u-p-20"><div class="spinner"></div>提交中...</div>';
    api.post('/wechat/marketcode/apply', { count: count, remark: remark }).then(function(data) {
      resultEl.innerHTML = '<div class="loc-user-card"><div class="loc-card-header">申请成功</div>' +
        '<div class="detail-row"><span class="detail-label">申请单号</span><span class="detail-value"><code>' + Admin.escapeHtml(data.apply_id || data.id || '') + '</code></span></div>' +
        '<div class="detail-row"><span class="detail-label">状态</span><span class="detail-value">' + (data.status || '处理中') + '</span></div></div>';
      Admin.showToast('申请已提交', 'success');
    }).catch(function(err) {
      resultEl.innerHTML = '<div class="loc-error-result">' + Admin.escapeHtml(err.message || '申请失败') + '</div>';
    });
  }

  function _queryApply() {
    var id = (document.getElementById('mcApplyQueryId').value || '').trim();
    var resultEl = document.getElementById('mcApplyQueryResult');
    if (!id) { Admin.showToast('请输入申请单号', 'warning'); return; }
    resultEl.innerHTML = '<div class="loading u-p-20"><div class="spinner"></div>查询中...</div>';
    api.post('/wechat/marketcode/apply/query', { apply_id: id }).then(function(data) {
      resultEl.innerHTML = '<div class="loc-user-card"><div class="loc-card-header">申请单详情</div>' +
        '<div class="detail-row"><span class="detail-label">申请单号</span><span class="detail-value"><code>' + Admin.escapeHtml(id) + '</code></span></div>' +
        '<div class="detail-row"><span class="detail-label">状态</span><span class="detail-value">' + (data.status || '-') + '</span></div>' +
        '<div class="detail-row"><span class="detail-label">数量</span><span class="detail-value">' + (data.count || '-') + '</span></div></div>';
    }).catch(function(err) {
      resultEl.innerHTML = '<div class="loc-error-result">' + Admin.escapeHtml(err.message || '查询失败') + '</div>';
    });
  }

  function _downloadCode() {
    var id = (document.getElementById('mcDownloadId').value || '').trim();
    var resultEl = document.getElementById('mcDownloadResult');
    if (!id) { Admin.showToast('请输入申请单号', 'warning'); return; }
    resultEl.innerHTML = '<div class="loading u-p-20"><div class="spinner"></div>请求中...</div>';
    api.post('/wechat/marketcode/apply/download', { apply_id: id }).then(function(data) {
      resultEl.innerHTML = '<div class="text-success" style="padding:8px 0;">下载链接生成成功</div>';
    }).catch(function(err) {
      resultEl.innerHTML = '<div class="loc-error-result">' + Admin.escapeHtml(err.message || '下载失败') + '</div>';
    });
  }

  function _ticketToCode() {
    var ticket = (document.getElementById('mcTicketInput').value || '').trim();
    var resultEl = document.getElementById('mcTicketResult');
    if (!ticket) { Admin.showToast('请输入 TICKET', 'warning'); return; }
    resultEl.innerHTML = '<div class="loading u-p-20"><div class="spinner"></div>查询中...</div>';
    api.post('/wechat/marketcode/tickettocode', { ticket: ticket }).then(function(data) {
      resultEl.innerHTML = '<div class="loc-user-card"><div class="loc-card-header">查询结果</div>' +
        '<div class="detail-row"><span class="detail-label">CODE</span><span class="detail-value"><code>' + Admin.escapeHtml(data.code || '-') + '</code></span></div></div>';
    }).catch(function(err) {
      resultEl.innerHTML = '<div class="loc-error-result">' + Admin.escapeHtml(err.message || '查询失败') + '</div>';
    });
  }

  function _activateCode() {
    var id = (document.getElementById('mcActiveApplyId').value || '').trim();
    var resultEl = document.getElementById('mcActiveResult');
    if (!id) { Admin.showToast('请输入申请单号', 'warning'); return; }
    resultEl.innerHTML = '<div class="loading u-p-20"><div class="spinner"></div>激活中...</div>';
    api.post('/wechat/marketcode/active', { apply_id: id }).then(function(data) {
      resultEl.innerHTML = '<div class="text-success" style="padding:8px 0;">激活成功</div>';
      Admin.showToast('激活成功', 'success');
    }).catch(function(err) {
      resultEl.innerHTML = '<div class="loc-error-result">' + Admin.escapeHtml(err.message || '激活失败') + '</div>';
    });
  }

  function _queryActive() {
    var id = (document.getElementById('mcActiveQueryId').value || '').trim();
    var resultEl = document.getElementById('mcActiveQueryResult');
    if (!id) { Admin.showToast('请输入申请单号', 'warning'); return; }
    resultEl.innerHTML = '<div class="loading u-p-20"><div class="spinner"></div>查询中...</div>';
    api.post('/wechat/marketcode/active/query', { apply_id: id }).then(function(data) {
      resultEl.innerHTML = '<div class="loc-user-card"><div class="loc-card-header">激活状态</div>' +
        '<div class="detail-row"><span class="detail-label">申请单号</span><span class="detail-value"><code>' + Admin.escapeHtml(id) + '</code></span></div>' +
        '<div class="detail-row"><span class="detail-label">状态</span><span class="detail-value">' + (data.status || '-') + '</span></div></div>';
    }).catch(function(err) {
      resultEl.innerHTML = '<div class="loc-error-result">' + Admin.escapeHtml(err.message || '查询失败') + '</div>';
    });
  }

  window.AdminModule = {
    render: render,
    _toggleSection: _toggleSection,
    _applyCode: _applyCode,
    _queryApply: _queryApply,
    _downloadCode: _downloadCode,
    _ticketToCode: _ticketToCode,
    _activateCode: _activateCode,
    _queryActive: _queryActive
  };
})();
