/**
 * 支付管理模块
 * 路由: #/pay/orders, #/pay/refunds, #/pay/transfers, #/pay/profitsharing
 */
(function() {
  'use strict';

  var currentTab = 'orders';

  // ============================================================
  // 主渲染入口
  // ============================================================
  function render(container, route) {
    var hash = window.location.hash || '#/pay/orders';
    var tabMap = {
      '#/pay/orders': 'orders',
      '#/pay/refunds': 'refunds',
      '#/pay/transfers': 'transfers',
      '#/pay/profitsharing': 'profitsharing'
    };
    currentTab = tabMap[hash] || 'orders';

    container.innerHTML = '';
    renderTabs(container);
  }

  // ============================================================
  // Tab 切换
  // ============================================================
  function renderTabs(container) {
    var tabs = [
      { key: 'orders', label: '💰 订单管理', hash: '#/pay/orders' },
      { key: 'refunds', label: '\u21A9\uFE0F 退款管理', hash: '#/pay/refunds' },
      { key: 'transfers', label: '\uD83D\uDCB8 转账记录', hash: '#/pay/transfers' },
      { key: 'profitsharing', label: '\uD83D\uDCCA 分账管理', hash: '#/pay/profitsharing' }
    ];

    var html = '<div class="pay-tabs">';
    tabs.forEach(function(tab) {
      var active = tab.key === currentTab ? ' active' : '';
      html += '<div class="pay-tab' + active + '" onclick="Admin.navigate(\'' + tab.hash + '\')">' + tab.label + '</div>';
    });
    html += '</div>';

    var titleMap = { orders: '订单管理', refunds: '退款管理', transfers: '转账管理', profitsharing: '分账管理' };
    html += '<div class="page-header"><div class="page-title">' + (titleMap[currentTab] || '支付管理') + '</div></div>';
    html += '<div id="payContent"></div>';

    container.innerHTML = html;

    var contentEl = document.getElementById('payContent');
    switch (currentTab) {
      case 'orders': renderOrdersTab(contentEl); break;
      case 'refunds': renderRefundsTab(contentEl); break;
      case 'transfers': renderTransfersTab(contentEl); break;
      case 'profitsharing': renderProfitSharingTab(contentEl); break;
    }
  }

  // ============================================================
  // 通用折叠面板
  // ============================================================
  function sectionHtml(title, bodyHtml, open) {
    return '<div class="pay-section">' +
      '<div class="pay-section-title" onclick="var arrow=this.querySelector(\'.pay-section-arrow\');this.nextElementSibling.classList.toggle(\'open\');arrow.classList.toggle(\'u-rotate-90\')">' +
      '<span>' + title + '</span>' +
      '<span class="pay-section-arrow' + (open ? ' u-rotate-90' : '') + '">\u25B6</span></div>' +
      '<div class="pay-section-body' + (open ? ' open' : '') + '">' + bodyHtml + '</div></div>';
  }

  function resultBoxHtml(label, detailHtml) {
    return '<div class="pay-result-box"><div class="result-label">' + label + '</div><div class="pay-result-detail">' + detailHtml + '</div></div>';
  }

  function detailRowHtml(label, value) {
    return '<div class="detail-row"><span class="detail-label">' + label + '</span><span class="detail-value">' + value + '</span></div>';
  }

  // ============================================================
  // 订单管理 Tab
  // ============================================================
  function renderOrdersTab(container) {
    var createForm =
      '<div class="form-row">' +
      '<div class="form-group"><label>商品描述</label><input class="form-control" id="order_body" placeholder="如: 测试商品"></div>' +
      '<div class="form-group"><label>商户订单号</label><input class="form-control" id="order_out_trade_no" placeholder="商户系统唯一订单号"></div>' +
      '</div>' +
      '<div class="form-row">' +
      '<div class="form-group"><label>金额（分）</label><input class="form-control" id="order_total_fee" type="number" placeholder="金额单位为分"></div>' +
      '<div class="form-group"><label>用户 OpenID</label><input class="form-control" id="order_openid" placeholder="用户的 OpenID"></div>' +
      '</div>' +
      '<div class="form-row">' +
      '<div class="form-group"><label>支付类型</label><select class="form-control" id="order_trade_type"><option value="JSAPI">JSAPI</option><option value="NATIVE">NATIVE</option></select></div>' +
      '<div class="form-group"><label>客户端 IP</label><input class="form-control" id="order_spbill_ip" placeholder="选填"></div>' +
      '</div>' +
      '<button class="btn btn-primary" onclick="window.AdminModule._doCreateOrder()">提交订单</button>';

    var queryForm =
      '<div class="pay-query-row">' +
      '<input class="form-control u-maxw-320" id="query_order_no" placeholder="输入商户订单号">' +
      '<button class="btn btn-primary" onclick="window.AdminModule._doQueryOrder()">查询</button>' +
      '<button class="btn btn-outline" onclick="document.getElementById(\'orderQueryResult\').innerHTML=\'\'">清空</button>' +
      '</div>' +
      '<div id="orderQueryResult"></div>';

    var closeForm =
      '<div class="pay-query-row">' +
      '<input class="form-control u-maxw-320" id="close_order_no" placeholder="输入商户订单号">' +
      '<button class="btn btn-danger" onclick="window.AdminModule._doCloseOrder()">关闭订单</button>' +
      '</div>';

    container.innerHTML = sectionHtml('📝 创建订单', createForm, true) +
      sectionHtml('🔍 查询订单', queryForm, true) +
      sectionHtml('❌ 关闭订单', closeForm, false);
  }

  function doCreateOrder() {
    var data = {
      body: document.getElementById('order_body').value.trim(),
      out_trade_no: document.getElementById('order_out_trade_no').value.trim(),
      total_fee: parseInt(document.getElementById('order_total_fee').value) || 0,
      openid: document.getElementById('order_openid').value.trim(),
      trade_type: document.getElementById('order_trade_type').value,
      spbill_ip: document.getElementById('order_spbill_ip').value.trim() || undefined
    };

    if (!data.body || !data.out_trade_no || !data.total_fee || !data.openid) {
      Admin.showToast('请填写必填字段（商品描述、订单号、金额、OpenID）', 'warning');
      return;
    }

    api.post('/wechat/pay/unifiedorder', data).then(function(data) {
      // api.post 已自动解包 body.data
      var d = data || {};
      var html = resultBoxHtml('下单成功',
        detailRowHtml('预支付 ID', Admin.escapeHtml(d.prepay_id || '-')) +
        detailRowHtml('支付类型', Admin.escapeHtml(d.trade_type || '-')) +
        (d.code_url ? detailRowHtml('二维码链接', '<code class="u-text-11 u-break-all">' + Admin.escapeHtml(d.code_url) + '</code>') : '')
      );
      Admin.showModal({ title: '创建订单结果', body: html, confirmText: '关闭', onConfirm: Admin.closeModal });
    }).catch(function(err) {
      Admin.showToast('下单失败: ' + (err.message || '未知错误'), 'error');
    });
  }

  function doQueryOrder() {
    var no = document.getElementById('query_order_no').value.trim();
    if (!no) { Admin.showToast('请输入商户订单号', 'warning'); return; }

    api.get('/wechat/pay/order/' + encodeURIComponent(no)).then(function(data) {
      // api.get 已自动解包 body.data
      var d = data || {};
      var statusBadge = d.trade_state === 'SUCCESS' ? '<span class="badge badge-success">支付成功</span>' :
        d.trade_state === 'NOTPAY' ? '<span class="badge badge-warning">未支付</span>' :
        d.trade_state === 'CLOSED' ? '<span class="badge badge-danger">已关闭</span>' :
        d.trade_state === 'REFUND' ? '<span class="badge badge-info">已退款</span>' :
        '<span class="badge">' + Admin.escapeHtml(d.trade_state || '未知') + '</span>';
      document.getElementById('orderQueryResult').innerHTML = resultBoxHtml('订单信息',
        detailRowHtml('订单状态', statusBadge) +
        detailRowHtml('状态说明', Admin.escapeHtml(d.trade_state_desc || '-')) +
        detailRowHtml('用户 OpenID', Admin.escapeHtml(d.openid || '-'))
      );
    }).catch(function(err) {
      Admin.showToast('查询失败: ' + (err.message || '未知错误'), 'error');
    });
  }

  function doCloseOrder() {
    var no = document.getElementById('close_order_no').value.trim();
    if (!no) { Admin.showToast('请输入商户订单号', 'warning'); return; }

    Admin.confirm({
      text: '确定关闭订单 ' + no + ' 吗？',
      confirmText: '关闭',
      onOk: function() {
        api.post('/wechat/pay/close', { out_trade_no: no }).then(function() {
          Admin.showToast('订单已关闭', 'success');
        }).catch(function(err) {
          Admin.showToast('关闭失败: ' + (err.message || '未知错误'), 'error');
        });
      }
    });
  }

  // ============================================================
  // 退款管理 Tab
  // ============================================================
  function renderRefundsTab(container) {
    var refundForm =
      '<div class="form-row">' +
      '<div class="form-group"><label>商户订单号</label><input class="form-control" id="refund_out_trade_no" placeholder="原支付订单号"></div>' +
      '<div class="form-group"><label>退款单号</label><input class="form-control" id="refund_out_refund_no" placeholder="商户退款单号"></div>' +
      '</div>' +
      '<div class="form-row">' +
      '<div class="form-group"><label>订单金额（分）</label><input class="form-control" id="refund_total_fee" type="number" placeholder="原订单金额"></div>' +
      '<div class="form-group"><label>退款金额（分）</label><input class="form-control" id="refund_refund_fee" type="number" placeholder="可小于原金额"></div>' +
      '</div>' +
      '<div class="form-group"><label>退款通知 URL</label><input class="form-control" id="refund_notify_url" placeholder="异步接收退款结果通知，选填"></div>' +
      '<button class="btn btn-primary" onclick="window.AdminModule._doRefund()">申请退款</button>';

    var queryForm =
      '<div class="pay-query-row">' +
      '<input class="form-control u-maxw-320" id="query_refund_no" placeholder="输入商户订单号查询退款">' +
      '<button class="btn btn-primary" onclick="window.AdminModule._doQueryRefund()">查询</button>' +
      '</div>' +
      '<div id="refundQueryResult"></div>';

    container.innerHTML = sectionHtml('↩️ 申请退款', refundForm, true) +
      sectionHtml('🔍 查询退款', queryForm, true);
  }

  function doRefund() {
    var data = {
      out_trade_no: document.getElementById('refund_out_trade_no').value.trim(),
      out_refund_no: document.getElementById('refund_out_refund_no').value.trim(),
      total_fee: parseInt(document.getElementById('refund_total_fee').value) || 0,
      refund_fee: parseInt(document.getElementById('refund_refund_fee').value) || 0,
      notify_url: document.getElementById('refund_notify_url').value.trim() || undefined
    };

    if (!data.out_trade_no || !data.out_refund_no || !data.total_fee || !data.refund_fee) {
      Admin.showToast('请填写必填字段', 'warning');
      return;
    }

    api.post('/wechat/pay/refund', data).then(function(data) {
      // api.post 已自动解包 body.data
      var d = data || {};
      var html = resultBoxHtml('退款申请成功',
        detailRowHtml('微信订单号', Admin.escapeHtml(d.transaction_id || '-')) +
        detailRowHtml('商户订单号', Admin.escapeHtml(d.out_trade_no || '-')) +
        detailRowHtml('退款单号', Admin.escapeHtml(d.out_refund_no || '-')) +
        detailRowHtml('退款 ID', Admin.escapeHtml(d.refund_id || '-')) +
        detailRowHtml('退款金额', (d.refund_fee || 0) + ' 分') +
        detailRowHtml('订单金额', (d.total_fee || 0) + ' 分')
      );
      Admin.showModal({ title: '退款结果', body: html, confirmText: '关闭', onConfirm: Admin.closeModal });
    }).catch(function(err) {
      Admin.showToast('退款失败: ' + (err.message || '未知错误'), 'error');
    });
  }

  function doQueryRefund() {
    var no = document.getElementById('query_refund_no').value.trim();
    if (!no) { Admin.showToast('请输入商户订单号', 'warning'); return; }

    api.post('/wechat/pay/refund/query', { out_trade_no: no }).then(function(data) {
      // api.post 已自动解包 body.data
      var d = data || {};
      var refsHtml = '';
      if (d.refunds && d.refunds.length > 0) {
        refsHtml = '<div class="u-mt-8 u-text-13 u-font-500">退款项:</div>';
        d.refunds.forEach(function(r, i) {
          var statusBadge = r.refund_status === 'SUCCESS' ? '<span class="badge badge-success">成功</span>' :
            r.refund_status === 'PROCESSING' ? '<span class="badge badge-warning">处理中</span>' :
            r.refund_status === 'CHANGE' ? '<span class="badge badge-info">转入代发</span>' :
            '<span class="badge">' + Admin.escapeHtml(r.refund_status || '-') + '</span>';
          refsHtml += '<div class="u-bg-code u-rounded-6 u-mt-4 u-text-12 u-p-12">' +
            '<div>退款单号: ' + Admin.escapeHtml(r.out_refund_no || '-') + '</div>' +
            '<div>退款 ID: ' + Admin.escapeHtml(r.refund_id || '-') + '</div>' +
            '<div>退款金额: ' + (r.refund_fee || 0) + ' 分 | 状态: ' + statusBadge + '</div>' +
            '</div>';
        });
      }
      document.getElementById('refundQueryResult').innerHTML = resultBoxHtml('退款查询结果',
        detailRowHtml('微信订单号', Admin.escapeHtml(d.transaction_id || '-')) +
        detailRowHtml('商户订单号', Admin.escapeHtml(d.out_trade_no || '-')) +
        detailRowHtml('退款笔数', (d.refund_count || 0) + ' 笔') +
        refsHtml
      );
    }).catch(function(err) {
      Admin.showToast('查询失败: ' + (err.message || '未知错误'), 'error');
    });
  }

  // ============================================================
  // 企业付款 Tab
  // ============================================================
  function renderTransfersTab(container) {
    var transferForm =
      '<div class="form-row">' +
      '<div class="form-group"><label>商户转账单号</label><input class="form-control" id="transfer_partner_trade_no" placeholder="商户系统唯一单号"></div>' +
      '<div class="form-group"><label>用户 OpenID</label><input class="form-control" id="transfer_openid" placeholder="收款用户 OpenID"></div>' +
      '</div>' +
      '<div class="form-row">' +
      '<div class="form-group"><label>金额（分）</label><input class="form-control" id="transfer_amount" type="number" placeholder="金额单位为分"></div>' +
      '<div class="form-group"><label>付款描述</label><input class="form-control" id="transfer_desc" placeholder="付款说明"></div>' +
      '</div>' +
      '<div class="form-row">' +
      '<div class="form-group"><label>校验方式</label><select class="form-control" id="transfer_check_name"><option value="NO_CHECK">不校验姓名</option><option value="FORCE_CHECK">强制校验姓名</option></select></div>' +
      '<div class="form-group"><label>收款用户姓名</label><input class="form-control" id="transfer_re_user_name" placeholder="校验姓名时必填"></div>' +
      '</div>' +
      '<button class="btn btn-primary" onclick="window.AdminModule._doTransfer()">企业付款</button>';

    var queryForm =
      '<div class="pay-query-row">' +
      '<input class="form-control u-maxw-320" id="query_transfer_no" placeholder="输入商户转账单号查询">' +
      '<button class="btn btn-primary" onclick="window.AdminModule._doQueryTransfer()">查询</button>' +
      '</div>' +
      '<div id="transferQueryResult"></div>';

    container.innerHTML = sectionHtml('💸 企业付款到零钱', transferForm, true) +
      sectionHtml('🔍 查询转账', queryForm, true);
  }

  function doTransfer() {
    var data = {
      partner_trade_no: document.getElementById('transfer_partner_trade_no').value.trim(),
      openid: document.getElementById('transfer_openid').value.trim(),
      amount: parseInt(document.getElementById('transfer_amount').value) || 0,
      desc: document.getElementById('transfer_desc').value.trim(),
      check_name: document.getElementById('transfer_check_name').value,
      re_user_name: document.getElementById('transfer_re_user_name').value.trim() || undefined
    };

    if (!data.partner_trade_no || !data.openid || !data.amount || !data.desc) {
      Admin.showToast('请填写必填字段', 'warning');
      return;
    }

    api.post('/wechat/pay/transfer', data).then(function(data) {
      // api.post 已自动解包 body.data
      var d = data || {};
      var html = resultBoxHtml('转账成功',
        detailRowHtml('商户单号', Admin.escapeHtml(d.partner_trade_no || '-')) +
        detailRowHtml('微信付款单号', Admin.escapeHtml(d.payment_no || '-')) +
        detailRowHtml('付款时间', Admin.escapeHtml(d.payment_time || '-'))
      );
      Admin.showModal({ title: '转账结果', body: html, confirmText: '关闭', onConfirm: Admin.closeModal });
    }).catch(function(err) {
      Admin.showToast('转账失败: ' + (err.message || '未知错误'), 'error');
    });
  }

  function doQueryTransfer() {
    var no = document.getElementById('query_transfer_no').value.trim();
    if (!no) { Admin.showToast('请输入商户转账单号', 'warning'); return; }

    api.post('/wechat/pay/transfer/query', { partner_trade_no: no }).then(function(data) {
      // api.post 已自动解包 body.data
      var d = data || {};
      var statusBadge = d.status === 'SUCCESS' ? '<span class="badge badge-success">成功</span>' :
        d.status === 'FAILED' ? '<span class="badge badge-danger">失败</span>' :
        d.status === 'SENDING' ? '<span class="badge badge-warning">发送中</span>' :
        '<span class="badge">' + Admin.escapeHtml(d.status || '-') + '</span>';
      document.getElementById('transferQueryResult').innerHTML = resultBoxHtml('转账查询结果',
        detailRowHtml('状态', statusBadge) +
        detailRowHtml('商户单号', Admin.escapeHtml(d.partner_trade_no || '-')) +
        detailRowHtml('微信付款单号', Admin.escapeHtml(d.payment_no || '-')) +
        detailRowHtml('用户 OpenID', Admin.escapeHtml(d.openid || '-')) +
        detailRowHtml('转账金额', (d.transfer_amount || 0) + ' 分') +
        detailRowHtml('转账时间', Admin.escapeHtml(d.transfer_time || '-')) +
        detailRowHtml('备注', Admin.escapeHtml(d.transfer_remark || '-'))
      );
    }).catch(function(err) {
      Admin.showToast('查询失败: ' + (err.message || '未知错误'), 'error');
    });
  }

  // ============================================================
  // 分账管理 Tab
  // ============================================================
  function renderProfitSharingTab(container) {
    var sharingForm =
      '<div class="form-row">' +
      '<div class="form-group"><label>微信订单号</label><input class="form-control" id="ps_transaction_id" placeholder="微信支付订单号"></div>' +
      '<div class="form-group"><label>商户分账单号</label><input class="form-control" id="ps_out_order_no" placeholder="商户系统分账单号"></div>' +
      '</div>' +
      '<div class="form-group"><label>分账接收方（JSON 数组）</label>' +
      '<textarea class="form-control" id="ps_receivers" rows="5" placeholder=\'[{"type":"MERCHANT_ID","account":"xxx","amount":100,"description":"分账描述"}]\'></textarea></div>' +
      '<button class="btn btn-primary" onclick="window.AdminModule._doProfitSharing()">发起分账</button>';

    var queryForm =
      '<div class="form-row">' +
      '<div class="form-group"><label>微信订单号</label><input class="form-control" id="qps_transaction_id" placeholder="微信支付订单号"></div>' +
      '<div class="form-group"><label>商户分账单号</label><input class="form-control" id="qps_out_order_no" placeholder="商户系统分账单号"></div>' +
      '</div>' +
      '<button class="btn btn-primary" onclick="window.AdminModule._doQueryProfitSharing()">查询分账</button>' +
      '<div id="psQueryResult" class="u-mt-12"></div>';

    var receiverForm =
      '<div class="form-row">' +
      '<div class="form-group"><label>接收方类型</label><select class="form-control" id="ps_receiver_type"><option value="MERCHANT_ID">商户 ID</option><option value="PERSONAL_OPENID">个人 OpenID</option></select></div>' +
      '<div class="form-group"><label>接收方账号</label><input class="form-control" id="ps_receiver_account" placeholder="商户ID 或 OpenID"></div>' +
      '</div>' +
      '<div class="form-row">' +
      '<div class="form-group"><label>姓名</label><input class="form-control" id="ps_receiver_name" placeholder="选填"></div>' +
      '<div class="form-group"><label>关系类型</label><select class="form-control" id="ps_receiver_relation"><option value="SERVICE_PROVIDER">服务商</option><option value="STORE">门店</option><option value="STAFF">员工</option><option value="STORE_OWNER">店主</option><option value="PARTNER">合作伙伴</option><option value="HEADQUARTER">总部</option><option value="BRAND">品牌方</option><option value="DISTRIBUTOR">分销商</option><option value="USER">用户</option><option value="SUPPLIER">供应商</option></select></div>' +
      '</div>' +
      '<div class="u-flex-8">' +
      '<button class="btn btn-primary" onclick="window.AdminModule._doAddReceiver()">添加接收方</button>' +
      '<button class="btn btn-danger" onclick="window.AdminModule._doRemoveReceiver()">删除接收方</button>' +
      '</div>' +
      '<div id="psReceiverResult" class="u-mt-12"></div>';

    var returnForm =
      '<div class="form-row">' +
      '<div class="form-group"><label>商户分账单号</label><input class="form-control" id="ps_return_out_order_no" placeholder="原分账单号"></div>' +
      '<div class="form-group"><label>回退单号</label><input class="form-control" id="ps_return_out_return_no" placeholder="商户回退单号"></div>' +
      '</div>' +
      '<div class="form-row">' +
      '<div class="form-group"><label>回退账户类型</label><select class="form-control" id="ps_return_account_type"><option value="MERCHANT_ID">商户 ID</option><option value="PERSONAL_OPENID">个人 OpenID</option></select></div>' +
      '<div class="form-group"><label>回退账户</label><input class="form-control" id="ps_return_account" placeholder="接收方账号"></div>' +
      '</div>' +
      '<div class="form-row">' +
      '<div class="form-group"><label>回退金额（分）</label><input class="form-control" id="ps_return_amount" type="number" placeholder="回退金额"></div>' +
      '<div class="form-group"><label>回退描述</label><input class="form-control" id="ps_return_desc" placeholder="回退原因说明"></div>' +
      '</div>' +
      '<button class="btn btn-primary" onclick="window.AdminModule._doReturnSharing()">分账回退</button>' +
      '<div id="psReturnResult" class="u-mt-12"></div>';

    container.innerHTML =
      sectionHtml('📤 发起分账', sharingForm, true) +
      sectionHtml('🔍 查询分账', queryForm, true) +
      sectionHtml('👥 接收方管理', receiverForm, false) +
      sectionHtml('↩️ 分账回退', returnForm, false);
  }

  function doProfitSharing() {
    var receiversRaw = document.getElementById('ps_receivers').value.trim();
    if (!receiversRaw) { Admin.showToast('请输入分账接收方 JSON', 'warning'); return; }

    var receivers;
    try { receivers = JSON.parse(receiversRaw); } catch(e) {
      Admin.showToast('JSON 格式错误', 'error');
      return;
    }

    var data = {
      transaction_id: document.getElementById('ps_transaction_id').value.trim(),
      out_order_no: document.getElementById('ps_out_order_no').value.trim(),
      receivers: receivers
    };

    if (!data.transaction_id || !data.out_order_no) {
      Admin.showToast('请填写微信订单号和分账单号', 'warning');
      return;
    }

    api.post('/wechat/pay/profitsharing', data).then(function(data) {
      // api.post 已自动解包 body.data
      var d = data || {};
      var html = resultBoxHtml('分账成功',
        detailRowHtml('微信订单号', Admin.escapeHtml(d.transaction_id || '-')) +
        detailRowHtml('分账单号', Admin.escapeHtml(d.out_order_no || '-')) +
        detailRowHtml('分账订单 ID', Admin.escapeHtml(d.order_id || '-'))
      );
      Admin.showModal({ title: '分账结果', body: html, confirmText: '关闭', onConfirm: Admin.closeModal });
    }).catch(function(err) {
      Admin.showToast('分账失败: ' + (err.message || '未知错误'), 'error');
    });
  }

  function doQueryProfitSharing() {
    var transactionId = document.getElementById('qps_transaction_id').value.trim();
    var outOrderNo = document.getElementById('qps_out_order_no').value.trim();
    if (!transactionId || !outOrderNo) { Admin.showToast('请填写订单号和分账单号', 'warning'); return; }

    api.post('/wechat/pay/profitsharing/query', { transaction_id: transactionId, out_order_no: outOrderNo }).then(function(data) {
      // api.post 已自动解包 body.data
      var d = data || {};
      var statusBadge = d.status === 'SUCCESS' ? '<span class="badge badge-success">分账成功</span>' :
        d.status === 'PROCESSING' ? '<span class="badge badge-warning">处理中</span>' :
        d.status === 'CLOSED' ? '<span class="badge badge-danger">已关闭</span>' :
        '<span class="badge">' + Admin.escapeHtml(d.status || '-') + '</span>';

      var receiversHtml = '';
      if (d.receivers && d.receivers.length > 0) {
        receiversHtml = '<div class="u-mt-8 u-text-13 u-font-500">接收方:</div>';
        d.receivers.forEach(function(r) {
          receiversHtml += '<div class="u-bg-code u-rounded-6 u-mt-4 u-text-12 u-p-12">' +
            '类型: ' + Admin.escapeHtml(r.type || '-') + ' | 账号: ' + Admin.escapeHtml(r.account || '-') +
            ' | 金额: ' + (r.amount || 0) + ' 分' +
            (r.description ? ' | ' + Admin.escapeHtml(r.description) : '') +
            '</div>';
        });
      }

      document.getElementById('psQueryResult').innerHTML = resultBoxHtml('分账查询结果',
        detailRowHtml('分账状态', statusBadge) +
        detailRowHtml('微信订单号', Admin.escapeHtml(d.transaction_id || '-')) +
        detailRowHtml('分账单号', Admin.escapeHtml(d.out_order_no || '-')) +
        detailRowHtml('分账订单 ID', Admin.escapeHtml(d.order_id || '-')) +
        (d.amount ? detailRowHtml('分账金额', d.amount + ' 分') : '') +
        (d.close_reason ? detailRowHtml('关闭原因', Admin.escapeHtml(d.close_reason)) : '') +
        receiversHtml
      );
    }).catch(function(err) {
      Admin.showToast('查询失败: ' + (err.message || '未知错误'), 'error');
    });
  }

  function doAddReceiver() {
    var data = {
      receiver: {
        type: document.getElementById('ps_receiver_type').value,
        account: document.getElementById('ps_receiver_account').value.trim(),
        name: document.getElementById('ps_receiver_name').value.trim() || undefined,
        relation_type: document.getElementById('ps_receiver_relation').value
      }
    };

    if (!data.receiver.account) { Admin.showToast('请输入接收方账号', 'warning'); return; }

    api.post('/wechat/pay/profitsharing/receiver/add', data).then(function(data) {
      // api.post 已自动解包 body.data
      var d = data && data.receiver ? data.receiver : {};
      document.getElementById('psReceiverResult').innerHTML = resultBoxHtml('添加成功',
        detailRowHtml('类型', Admin.escapeHtml(d.type || '-')) +
        detailRowHtml('账号', Admin.escapeHtml(d.account || '-')) +
        (d.name ? detailRowHtml('姓名', Admin.escapeHtml(d.name)) : '') +
        (d.relation_type ? detailRowHtml('关系', Admin.escapeHtml(d.relation_type)) : '')
      );
    }).catch(function(err) {
      Admin.showToast('添加失败: ' + (err.message || '未知错误'), 'error');
    });
  }

  function doRemoveReceiver() {
    var data = {
      receiver: {
        type: document.getElementById('ps_receiver_type').value,
        account: document.getElementById('ps_receiver_account').value.trim(),
        name: document.getElementById('ps_receiver_name').value.trim() || undefined,
        relation_type: document.getElementById('ps_receiver_relation').value
      }
    };

    if (!data.receiver.account) { Admin.showToast('请输入接收方账号', 'warning'); return; }

    Admin.confirm({
      text: '确定删除该分账接收方吗？',
      confirmText: '删除',
      onOk: function() {
        api.post('/wechat/pay/profitsharing/receiver/remove', data).then(function(res) {
          Admin.showToast('接收方已删除', 'success');
          document.getElementById('psReceiverResult').innerHTML = '<div class="pay-result-box u-border-danger">已成功删除接收方</div>';
        }).catch(function(err) {
          Admin.showToast('删除失败: ' + (err.message || '未知错误'), 'error');
        });
      }
    });
  }

  function doReturnSharing() {
    var data = {
      out_order_no: document.getElementById('ps_return_out_order_no').value.trim(),
      out_return_no: document.getElementById('ps_return_out_return_no').value.trim(),
      return_account_type: document.getElementById('ps_return_account_type').value,
      return_account: document.getElementById('ps_return_account').value.trim(),
      return_amount: parseInt(document.getElementById('ps_return_amount').value) || 0,
      description: document.getElementById('ps_return_desc').value.trim()
    };

    if (!data.out_order_no || !data.out_return_no || !data.return_account || !data.return_amount || !data.description) {
      Admin.showToast('请填写必填字段', 'warning');
      return;
    }

    api.post('/wechat/pay/profitsharing/return', data).then(function(data) {
      // api.post 已自动解包 body.data
      var d = data || {};
      var statusBadge = d.status === 'SUCCESS' ? '<span class="badge badge-success">成功</span>' :
        d.status === 'PROCESSING' ? '<span class="badge badge-warning">处理中</span>' :
        '<span class="badge">' + Admin.escapeHtml(d.status || '-') + '</span>';
      document.getElementById('psReturnResult').innerHTML = resultBoxHtml('分账回退结果',
        detailRowHtml('回退状态', statusBadge) +
        detailRowHtml('分账单号', Admin.escapeHtml(d.out_order_no || '-')) +
        detailRowHtml('回退单号', Admin.escapeHtml(d.out_return_no || '-')) +
        detailRowHtml('回退金额', (d.return_amount || 0) + ' 分') +
        detailRowHtml('回退账户', Admin.escapeHtml(d.return_account || '-'))
      );
    }).catch(function(err) {
      Admin.showToast('回退失败: ' + (err.message || '未知错误'), 'error');
    });
  }

  // ============================================================
  // 注册模块
  // ============================================================
  window.AdminModule = {
    render: render,
    _doCreateOrder: doCreateOrder,
    _doQueryOrder: doQueryOrder,
    _doCloseOrder: doCloseOrder,
    _doRefund: doRefund,
    _doQueryRefund: doQueryRefund,
    _doTransfer: doTransfer,
    _doQueryTransfer: doQueryTransfer,
    _doProfitSharing: doProfitSharing,
    _doQueryProfitSharing: doQueryProfitSharing,
    _doAddReceiver: doAddReceiver,
    _doRemoveReceiver: doRemoveReceiver,
    _doReturnSharing: doReturnSharing
  };

})();