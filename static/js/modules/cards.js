/* ============================================================
   卡券管理模块
   ============================================================ */

(function() {

  var cardTypes = [
    { value: 'GROUPON', label: '团购券', icon: '🎫', desc: '适用于团购场景' },
    { value: 'DISCOUNT', label: '折扣券', icon: '🏷️', desc: '享受指定折扣' },
    { value: 'GIFT', label: '礼品券', icon: '🎁', desc: '赠送好友使用' },
    { value: 'CASH', label: '代金券', icon: '💰', desc: '抵扣指定金额' },
    { value: 'GENERAL_COUPON', label: '通用券', icon: '📄', desc: '通用优惠券' }
  ];

  var cardCache = [];

  // ============================================================
  // 渲染入口
  // ============================================================
  function render(container) {
    container.innerHTML = [
      '<div class="page-header">',
      '  <h2 class="page-title">卡券管理</h2>',
      '</div>',
      '<div class="menu-toolbar">',
      '  <div class="menu-toolbar-left">',
      '    <button class="btn btn-primary" id="cardCreateBtn">+ 创建卡券</button>',
      '  </div>',
      '  <div class="menu-toolbar-right">',
      '    <button class="btn btn-outline btn-sm" id="cardConsumeBtn">核销卡券</button>',
      '  </div>',
      '</div>',
      '<div class="card u-mb-16">',
      '  <div id="cardUserListSection" class="card-user-section">',
      '    <div class="card-user-search">',
      '      <input type="text" id="cardUserOpenid" class="form-control u-maxw-280" placeholder="输入用户 OpenID">',
      '      <button class="btn btn-outline btn-sm" id="cardQueryUserBtn">查询用户卡券</button>',
      '    </div>',
      '    <div id="cardUserListResult"></div>',
      '  </div>',
      '</div>',
      '<div class="card">',
      '  <div id="cardTableContainer"><div class="loading"><div class="spinner"></div>加载中...</div></div>',
      '</div>'
    ].join('\n');

    document.getElementById('cardCreateBtn').addEventListener('click', showCreateForm);
    document.getElementById('cardConsumeBtn').addEventListener('click', showConsumeForm);
    document.getElementById('cardQueryUserBtn').addEventListener('click', queryUserCards);

    loadCardList();
  }

  // ============================================================
  // 加载卡券列表（从本地 DB）
  // ============================================================
  function loadCardList() {
    if (cardCache.length > 0) {
      renderCardTable(cardCache);
      return;
    }
    // The card module doesn't have a list endpoint exposing all cards.
    // We show the create/info section since WeChat's card API is card_id-based.
    var container = document.getElementById('cardTableContainer');
    container.innerHTML = [
      '<div class="empty-state">',
      '  <div class="empty-icon">🎫</div>',
      '  <div class="empty-text">卡券通过微信 API 管理，请创建卡券后使用 CardID 查询</div>',
      '</div>'
    ].join('\n');
  }

  function renderCardTable(data) {
    var container = document.getElementById('cardTableContainer');
    if (!data || data.length === 0) {
      container.innerHTML = '<div class="empty-state"><div class="empty-icon">🎫</div><div class="empty-text">暂无本地卡券记录</div></div>';
      return;
    }
    var columns = [
      { label: 'ID', field: 'id' },
      { label: 'CardID', render: function(r) { return '<code class="code-inline">' + Admin.escapeHtml(r.card_id || '-') + '</code>'; }},
      { label: '类型', render: function(r) {
        var icons = {GROUPON:'🎫',DISCOUNT:'🏷️',GIFT:'🎁',CASH:'💰',GENERAL_COUPON:'📄'};
        return (icons[r.card_type] || '🎫') + ' ' + Admin.escapeHtml(r.card_type || '-');
      }},
      { label: '状态', render: function(r) {
        var m = {'CARD_STATUS_NOT_VERIFY':'待审核','CARD_STATUS_VERIFY_OK':'已通过','CARD_STATUS_VERIFY_FAIL':'未通过','CARD_STATUS_DELETE':'已删除','CARD_STATUS_DISPATCH':'已投放'};
        return Admin.escapeHtml(m[r.status] || r.status || '-');
      }},
      { label: '创建时间', render: function(r) { return Admin.formatTime(r.created_at); }}
    ];
    Admin.renderTable(container, columns, data);
  }

  // ============================================================
  // 创建卡券
  // ============================================================
  function showCreateForm() {
    var html = '<div class="u-mb-16"><label class="section-subtitle">选择卡券类型</label></div>';
    html += '<div class="card-type-grid">';
    cardTypes.forEach(function(t) {
      html += '<div class="card-type-item" data-value="' + t.value + '">';
      html += '<div class="card-type-icon">' + t.icon + '</div>';
      html += '<div class="card-type-name">' + t.label + '</div>';
      html += '<div class="u-text-11 u-text-muted u-mt-4">' + t.desc + '</div>';
      html += '</div>';
    });
    html += '</div>';
    html += '<div id="cardCreateFields" class="u-hidden"></div>';

    Admin.showModal({
      title: '创建卡券',
      body: html,
      confirmText: '创建',
      onConfirm: function() {
        var selected = document.querySelector('.card-type-item.selected');
        if (!selected) {
          Admin.showToast('请选择卡券类型', 'warning');
          return;
        }
        var cardType = selected.dataset.value;
        var baseInfo = {};
        var fields = document.querySelectorAll('#cardCreateFields .form-group');
        fields.forEach(function(fg) {
          var input = fg.querySelector('input, textarea, select');
          if (input) {
            var name = input.name || input.id;
            if (name) baseInfo[name.replace('card_', '')] = input.value;
          }
        });
        baseInfo.base_info = {};

        // 基本必填字段
        var logoUrl = document.getElementById('card_logo_url');
        var title = document.getElementById('card_title');
        var color = document.getElementById('card_color');
        var notice = document.getElementById('card_notice');
        var description = document.getElementById('card_description');
        var skuQuantity = document.getElementById('card_sku_quantity');
        var dateInfoType = document.getElementById('card_date_info_type');
        var beginTimestamp = document.getElementById('card_begin_timestamp');
        var endTimestamp = document.getElementById('card_end_timestamp');
        var fixedTerm = document.getElementById('card_fixed_term');
        var fixedBeginTerm = document.getElementById('card_fixed_begin_term');

        if (!title || !title.value) {
          Admin.showToast('请填写卡券标题', 'warning');
          return;
        }

        var baseInfoObj = {
          logo_url: logoUrl ? logoUrl.value : '',
          title: title ? title.value : '',
          color: color ? color.value : 'Color010',
          notice: notice ? notice.value : '',
          description: description ? description.value : '',
          sku: { quantity: skuQuantity ? parseInt(skuQuantity.value) || 0 : 0 },
          date_info: {}
        };

        if (dateInfoType && dateInfoType.value === 'fixed') {
          baseInfoObj.date_info.type = 'DATE_TYPE_FIX_TIME_RANGE';
          baseInfoObj.date_info.begin_timestamp = beginTimestamp ? parseInt(beginTimestamp.value) || 0 : 0;
          baseInfoObj.date_info.end_timestamp = endTimestamp ? parseInt(endTimestamp.value) || 0 : 0;
        } else {
          baseInfoObj.date_info.type = 'DATE_TYPE_FIX_TERM';
          baseInfoObj.date_info.fixed_term = fixedTerm ? parseInt(fixedTerm.value) || 0 : 0;
          baseInfoObj.date_info.fixed_begin_term = fixedBeginTerm ? parseInt(fixedBeginTerm.value) || 0 : 0;
        }

        var cardInfo = {};
        if (cardType === 'GROUPON') {
          var dealDetail = document.getElementById('card_deal_detail');
          cardInfo.deal_detail = dealDetail ? dealDetail.value : '';
        } else if (cardType === 'DISCOUNT') {
          var discount = document.getElementById('card_discount');
          cardInfo.discount = discount ? parseInt(discount.value) || 0 : 0;
        } else if (cardType === 'CASH') {
          var reduceCost = document.getElementById('card_reduce_cost');
          var leastCost = document.getElementById('card_least_cost');
          cardInfo.reduce_cost = reduceCost ? parseInt(reduceCost.value) || 0 : 0;
          cardInfo.least_cost = leastCost ? parseInt(leastCost.value) || 0 : 0;
        } else if (cardType === 'GIFT') {
          var gift = document.getElementById('card_gift');
          cardInfo.gift = gift ? gift.value : '';
        }
        cardInfo.base_info = baseInfoObj;

        var payload = {
          card_type: cardType,
          card_info: cardInfo
        };

        api.post('/wechat/card/create', payload).then(function(data) {
          // api.post 已自动解包 body.data
          if (data && data.code === 0) {
            var cardId = data && data.card_id;
            Admin.showToast('卡券创建成功' + (cardId ? ': ' + cardId : ''));
            Admin.closeModal();
          } else {
            Admin.showToast(resp && resp.message || '创建失败', 'error');
          }
        }).catch(function() { Admin.showToast('创建失败', 'error'); });
      }
    });

    // 类型选择事件
    document.querySelectorAll('.card-type-item').forEach(function(el) {
      el.addEventListener('click', function() {
        document.querySelectorAll('.card-type-item').forEach(function(e) { e.classList.remove('selected'); });
        this.classList.add('selected');
        renderCardFields(this.dataset.value);
      });
    });
  }

  // ============================================================
  // 根据卡券类型渲染字段
  // ============================================================
  function renderCardFields(cardType) {
    var container = document.getElementById('cardCreateFields');
    container.classList.remove('u-hidden');

    var typeFields = '';
    if (cardType === 'GROUPON') {
      typeFields = '<div class="form-group"><label class="form-label">团购详情</label><textarea class="form-control" id="card_deal_detail" rows="3" placeholder="描述团购内容"></textarea></div>';
    } else if (cardType === 'DISCOUNT') {
      typeFields = '<div class="form-group"><label class="form-label">折扣（百分比如 80=8折）</label><input type="number" class="form-control" id="card_discount" value="80" min="1" max="100"></div>';
    } else if (cardType === 'CASH') {
      typeFields = '<div class="form-row"><div class="form-group"><label class="form-label">减免金额（分）</label><input type="number" class="form-control" id="card_reduce_cost" value="100" min="1"></div>';
      typeFields += '<div class="form-group"><label class="form-label">门槛金额（分）</label><input type="number" class="form-control" id="card_least_cost" value="0" min="0"></div></div>';
    } else if (cardType === 'GIFT') {
      typeFields = '<div class="form-group"><label class="form-label">礼品描述</label><input type="text" class="form-control" id="card_gift" placeholder="描述礼品内容"></div>';
    }

    container.innerHTML = [
      '<div class="card card-flat">',
      '  <div class="card-section-title">基础信息</div>',
      '  <div class="form-row">',
      '    <div class="form-group"><label class="form-label">Logo URL</label><input type="text" class="form-control" id="card_logo_url" placeholder="图片URL建议 300x300"></div>',
      '    <div class="form-group"><label class="form-label">卡券标题</label><input type="text" class="form-control" id="card_title" placeholder="卡券名称" required></div>',
      '  </div>',
      '  <div class="form-row">',
      '    <div class="form-group"><label class="form-label">颜色</label><select class="form-control" id="card_color"><option value="Color010">红色</option><option value="Color030">蓝色</option><option value="Color040">绿色</option><option value="Color080">橙色</option><option value="Color140">青色</option></select></div>',
      '    <div class="form-group"><label class="form-label">库存数量</label><input type="number" class="form-control" id="card_sku_quantity" value="100" min="0"></div>',
      '  </div>',
      '  <div class="form-group"><label class="form-label">使用须知</label><textarea class="form-control" id="card_notice" rows="2" placeholder="使用须知">请向店员出示此券</textarea></div>',
      '  <div class="form-group"><label class="form-label">卡券描述</label><textarea class="form-control" id="card_description" rows="2" placeholder="卡券描述"></textarea></div>',
      '  <div class="card-section-subtitle">有效期</div>',
      '  <div class="form-row">',
      '    <div class="form-group"><label class="form-label">类型</label><select class="form-control" id="card_date_info_type"><option value="fixed_range">固定时间段</option><option value="fixed_term">固定时长（N天有效）</option></select></div>',
      '  </div>',
      '  <div id="cardDateRange" class="form-row">',
      '    <div class="form-group"><label class="form-label">开始时间戳</label><input type="number" class="form-control" id="card_begin_timestamp" placeholder="Unix 时间戳"></div>',
      '    <div class="form-group"><label class="form-label">结束时间戳</label><input type="number" class="form-control" id="card_end_timestamp" placeholder="Unix 时间戳"></div>',
      '  </div>',
      '  <div id="cardDateTerm" class="form-row u-hidden">',
      '    <div class="form-group"><label class="form-label">有效期（天）</label><input type="number" class="form-control" id="card_fixed_term" value="30" min="1"></div>',
      '    <div class="form-group"><label class="form-label">领券后生效（天）</label><input type="number" class="form-control" id="card_fixed_begin_term" value="0" min="0"></div>',
      '  </div>',
      '  <div class="card-section-subtitle">类型特有字段</div>',
      typeFields,
      '</div>'
    ].join('\n');

    // 日期类型切换
    document.getElementById('card_date_info_type').addEventListener('change', function() {
      var isRange = this.value === 'fixed_range';
      document.getElementById('cardDateRange').classList.toggle('u-hidden', !isRange);
      document.getElementById('cardDateTerm').classList.toggle('u-hidden', isRange);
    });
  }

  // ============================================================
  // 核销卡券
  // ============================================================
  function showConsumeForm() {
    Admin.showModal({
      title: '核销卡券',
      body: [
        '<div class="form-group"><label class="form-label">核销码</label><input type="text" class="form-control" id="consumeCode" placeholder="卡券核销码" required></div>',
        '<div class="form-group"><label class="form-label">卡券ID（可选）</label><input type="text" class="form-control" id="consumeCardId" placeholder="CardID"></div>'
      ].join('\n'),
      confirmText: '核销',
      onConfirm: function() {
        var code = document.getElementById('consumeCode').value.trim();
        var cardId = document.getElementById('consumeCardId').value.trim();
        if (!code) { Admin.showToast('请输入核销码', 'warning'); return; }

        var payload = { code: code };
        if (cardId) payload.card_id = cardId;

        api.post('/wechat/card/consume', payload).then(function(data) {
          // api.post 已自动解包 body.data
          if (data && data.code === 0) {
            var openid = data && data.openid;
            Admin.showToast('核销成功' + (openid ? ' (用户: ' + openid + ')' : ''));
            Admin.closeModal();
          } else {
            Admin.showToast(resp && resp.message || '核销失败', 'error');
          }
        }).catch(function() { Admin.showToast('核销失败', 'error'); });
      }
    });
  }

  // ============================================================
  // 查询用户卡券
  // ============================================================
  function queryUserCards() {
    var openid = document.getElementById('cardUserOpenid').value.trim();
    if (!openid) { Admin.showToast('请输入用户 OpenID', 'warning'); return; }

    var resultEl = document.getElementById('cardUserListResult');
    resultEl.innerHTML = '<div class="inline-loading"><div class="spinner"></div>查询中...</div>';

    api.post('/wechat/card/user/list', { openid: openid }).then(function(data) {
      // api.post 已自动解包 body.data
      if (data && data.code === 0) {
        var list = data && data.card_list ? data.card_list : [];
        if (list.length === 0) {
          resultEl.innerHTML = '<div class="test-result-box"><div class="result-value">该用户暂无卡券</div></div>';
          return;
        }
        var html = '<table class="data-table"><thead><tr><th>#</th><th>Code</th><th>CardID</th></tr></thead><tbody>';
        list.forEach(function(item, idx) {
          html += '<tr><td>' + (idx + 1) + '</td><td><code>' + Admin.escapeHtml(item.code || '') + '</code></td><td><code class="code-inline">' + Admin.escapeHtml(item.card_id || '') + '</code></td></tr>';
        });
        html += '</tbody></table>';
        resultEl.innerHTML = html;
      } else {
        resultEl.innerHTML = '<div class="test-result-box"><div class="result-label">❌ 查询失败</div><div class="result-value">' + Admin.escapeHtml(resp && resp.message || '未知错误') + '</div></div>';
      }
    }).catch(function() {
      resultEl.innerHTML = '<div class="test-result-box"><div class="result-label">❌ 查询失败</div><div class="result-value">请求出错</div></div>';
    });
  }

  // 注册模块
  window.AdminModule = { render: render };
})();
