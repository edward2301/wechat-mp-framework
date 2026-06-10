/* ============================================================
   非税票据管理模块
   后端 API：
     POST /wechat/nontax/bill/authurl          - 获取票据授权URL
     POST /wechat/nontax/bill/card             - 创建票据卡券
     POST /wechat/nontax/bill/insert           - 插入票据
     POST /wechat/nontax/authdata              - 获取授权数据
     POST /wechat/nontax/reject                - 拒绝插入
     POST /wechat/nontax/seturl                - 设置URL
     GET  /wechat/nontax/platform/pdf          - 获取PDF
     POST /wechat/nontax/platform/pdf          - 上传PDF
     POST /wechat/nontax/platform/status       - 更新状态
     POST /wechat/nontax/queryfee              - 查询缴费
     POST /wechat/nontax/unifiedorder          - 统一下单
     POST /wechat/nontax/downloadbill          - 下载对账单
     POST /wechat/nontax/notifyinconsistent    - 通知不一致
     POST /wechat/nontax/mocknotification      - 模拟通知
     POST /wechat/nontax/mockqueryfee          - 模拟查询缴费
     POST /wechat/nontax/micropay              - 付款码支付
     POST /wechat/nontax/order/list            - 获取订单列表
     POST /wechat/nontax/refund                - 退款
     POST /wechat/nontax/order                 - 获取订单详情
   ============================================================ */
(function() {
  'use strict';

  function render(container) {
    container.innerHTML =
      '<div class="page-header">' +
        '<div class="page-title">📋 非税票据</div>' +
        '<div class="page-desc">管理非税缴费票据业务</div>' +
      '</div>' +
      '<div id="ntContent"></div>';
    renderContent();
  }

  function renderContent() {
    var el = document.getElementById('ntContent');
    el.innerHTML = '';

    // 缴费订单查询
    el.innerHTML += buildSection('缴费订单管理', true,
      '<div class="form-inline" style="gap:12px;flex-wrap:wrap;">' +
        '<button class="btn btn-primary" onclick="AdminModule._queryFee()">查询缴费单</button>' +
      '</div>' +
      '<div id="ntFeeResult" class="u-mt-12"></div>'
    );

    // 订单管理
    el.innerHTML += buildSection('订单管理', false,
      '<div class="menu-toolbar" style="margin-bottom:12px;">' +
        '<button class="btn btn-outline" onclick="AdminModule._getOrderList()">获取订单列表</button>' +
      '</div>' +
      '<div id="ntOrderListResult"></div>'
    );

    // 票据卡券
    el.innerHTML += buildSection('票据卡券', false,
      '<div class="form-inline" style="gap:12px;flex-wrap:wrap;">' +
        '<div class="form-group"><label>用户 OpenID</label><input class="form-control" id="ntOpenid" placeholder="用户 OpenID"></div>' +
        '<button class="btn btn-outline" onclick="AdminModule._getBillAuthUrl()">获取授权URL</button>' +
        '<button class="btn btn-outline" onclick="AdminModule._getAuthData()">获取授权数据</button>' +
      '</div>' +
      '<div id="ntBillResult" class="u-mt-12"></div>'
    );

    // 退款
    el.innerHTML += buildSection('退款操作', false,
      '<div class="form-inline" style="gap:12px;flex-wrap:wrap;">' +
        '<div class="form-group"><label>订单号</label><input class="form-control" id="ntRefundOrderNo" placeholder="商户订单号"></div>' +
        '<button class="btn btn-outline" onclick="AdminModule._refund()">退款</button>' +
      '</div>' +
      '<div id="ntRefundResult" class="u-mt-12"></div>'
    );

    // PDF 操作
    el.innerHTML += buildSection('PDF 操作', false,
      '<div class="form-inline" style="gap:12px;flex-wrap:wrap;">' +
        '<button class="btn btn-outline" onclick="AdminModule._getPDF()">获取PDF</button>' +
        '<button class="btn btn-outline" onclick="AdminModule._downloadBill()">下载对账单</button>' +
      '</div>' +
      '<div id="ntPdfResult" class="u-mt-12"></div>'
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

  function _queryFee() {
    var resultEl = document.getElementById('ntFeeResult');
    resultEl.innerHTML = '<div class="loading u-p-20"><div class="spinner"></div>查询中...</div>';
    api.post('/wechat/nontax/queryfee', {}).then(function(data) {
      resultEl.innerHTML = '<div class="loc-user-card"><div class="loc-card-header">缴费单信息</div><pre style="white-space:pre-wrap;font-size:12px;">' + Admin.escapeHtml(JSON.stringify(data, null, 2)) + '</pre></div>';
    }).catch(function(err) {
      resultEl.innerHTML = '<div class="loc-error-result">' + Admin.escapeHtml(err.message || '查询失败') + '</div>';
    });
  }

  function _getOrderList() {
    var resultEl = document.getElementById('ntOrderListResult');
    resultEl.innerHTML = '<div class="loading u-p-20"><div class="spinner"></div>获取中...</div>';
    api.post('/wechat/nontax/order/list', {}).then(function(data) {
      var list = Array.isArray(data) ? data : (data && data.order_list ? data.order_list : []);
      if (list.length === 0) {
        resultEl.innerHTML = '<div class="empty-state"><div class="empty-icon">📭</div><div class="empty-text">暂无订单</div></div>';
        return;
      }
      var html = '<table class="table"><thead><tr><th>订单号</th><th>金额</th><th>状态</th><th>时间</th></tr></thead><tbody>';
      list.forEach(function(o) {
        html += '<tr><td><code>' + Admin.escapeHtml(o.order_no || o.out_trade_no || '-') + '</code></td>' +
          '<td>' + (o.total_fee || o.amount || '-') + '</td>' +
          '<td>' + (o.status || '-') + '</td>' +
          '<td>' + Admin.formatTime(o.create_time || o.time) + '</td></tr>';
      });
      html += '</tbody></table>';
      resultEl.innerHTML = html;
    }).catch(function(err) {
      resultEl.innerHTML = '<div class="loc-error-result">' + Admin.escapeHtml(err.message || '获取失败') + '</div>';
    });
  }

  function _getBillAuthUrl() {
    var openid = (document.getElementById('ntOpenid').value || '').trim();
    var resultEl = document.getElementById('ntBillResult');
    if (!openid) { Admin.showToast('请输入 OpenID', 'warning'); return; }
    resultEl.innerHTML = '<div class="loading u-p-20"><div class="spinner"></div>获取中...</div>';
    api.post('/wechat/nontax/bill/authurl', { openid: openid }).then(function(data) {
      resultEl.innerHTML = '<div class="loc-user-card"><div class="loc-card-header">授权URL</div>' +
        '<div class="detail-row"><span class="detail-label">URL</span><span class="detail-value" style="word-break:break-all;">' + Admin.escapeHtml(data.auth_url || '-') + '</span></div></div>';
    }).catch(function(err) {
      resultEl.innerHTML = '<div class="loc-error-result">' + Admin.escapeHtml(err.message || '获取失败') + '</div>';
    });
  }

  function _getAuthData() {
    var resultEl = document.getElementById('ntBillResult');
    resultEl.innerHTML = '<div class="loading u-p-20"><div class="spinner"></div>获取中...</div>';
    api.post('/wechat/nontax/authdata', {}).then(function(data) {
      resultEl.innerHTML = '<div class="loc-user-card"><div class="loc-card-header">授权数据</div><pre style="white-space:pre-wrap;font-size:12px;">' + Admin.escapeHtml(JSON.stringify(data, null, 2)) + '</pre></div>';
    }).catch(function(err) {
      resultEl.innerHTML = '<div class="loc-error-result">' + Admin.escapeHtml(err.message || '获取失败') + '</div>';
    });
  }

  function _refund() {
    var orderNo = (document.getElementById('ntRefundOrderNo').value || '').trim();
    var resultEl = document.getElementById('ntRefundResult');
    if (!orderNo) { Admin.showToast('请输入订单号', 'warning'); return; }
    resultEl.innerHTML = '<div class="loading u-p-20"><div class="spinner"></div>退款中...</div>';
    api.post('/wechat/nontax/refund', { order_no: orderNo }).then(function() {
      resultEl.innerHTML = '<div class="text-success" style="padding:8px 0;">退款成功</div>';
      Admin.showToast('退款成功', 'success');
    }).catch(function(err) {
      resultEl.innerHTML = '<div class="loc-error-result">' + Admin.escapeHtml(err.message || '退款失败') + '</div>';
    });
  }

  function _getPDF() {
    var resultEl = document.getElementById('ntPdfResult');
    resultEl.innerHTML = '<div class="loading u-p-20"><div class="spinner"></div>获取中...</div>';
    api.get('/wechat/nontax/platform/pdf').then(function(data) {
      resultEl.innerHTML = '<div class="text-success" style="padding:8px 0;">PDF 信息获取成功</div>';
    }).catch(function(err) {
      resultEl.innerHTML = '<div class="loc-error-result">' + Admin.escapeHtml(err.message || '获取失败') + '</div>';
    });
  }

  function _downloadBill() {
    var resultEl = document.getElementById('ntPdfResult');
    resultEl.innerHTML = '<div class="loading u-p-20"><div class="spinner"></div>下载中...</div>';
    api.post('/wechat/nontax/downloadbill', {}).then(function(data) {
      resultEl.innerHTML = '<div class="text-success" style="padding:8px 0;">对账单下载成功</div>';
    }).catch(function(err) {
      resultEl.innerHTML = '<div class="loc-error-result">' + Admin.escapeHtml(err.message || '下载失败') + '</div>';
    });
  }

  window.AdminModule = {
    render: render,
    _toggleSection: _toggleSection,
    _queryFee: _queryFee,
    _getOrderList: _getOrderList,
    _getBillAuthUrl: _getBillAuthUrl,
    _getAuthData: _getAuthData,
    _refund: _refund,
    _getPDF: _getPDF,
    _downloadBill: _downloadBill
  };
})();
