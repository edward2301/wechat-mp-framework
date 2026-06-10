/* ============================================================
   门店小程序管理模块
   后端 API：
     GET  /wechat/store                        - 门店列表
     POST /wechat/store                        - 添加门店
     GET  /wechat/store/:id                    - 门店详情
     PUT  /wechat/store/:id                    - 更新门店
     DEL  /wechat/store/:id                    - 删除门店
     GET  /wechat/store/merchant/category      - 商户类目
     POST /wechat/store/merchant/apply         - 申请商户
     GET  /wechat/store/merchant/audit         - 审核信息
     POST /wechat/store/merchant/modify        - 修改商户
     GET  /wechat/store/district               - 行政区划
     POST /wechat/store/poi/search             - 搜索POI
     POST /wechat/store/poi/create             - 创建POI
   ============================================================ */
(function() {
  'use strict';
  var currentPage = 1;

  function render(container) {
    container.innerHTML =
      '<div class="page-header">' +
        '<div class="page-title">🏪 门店小程序</div>' +
        '<div class="page-desc">管理门店小程序信息</div>' +
      '</div>' +
      '<div id="storeContent"></div>';
    renderContent();
  }

  function renderContent() {
    var el = document.getElementById('storeContent');
    el.innerHTML = '';

    // 门店列表
    el.innerHTML += buildSection('门店列表', true,
      '<div class="menu-toolbar" style="margin-bottom:12px;">' +
        '<div class="menu-toolbar-left">' +
          '<button class="btn btn-primary" onclick="AdminModule._loadStoreList()">刷新列表</button>' +
        '</div>' +
      '</div>' +
      '<div id="storeListResult"><div class="loading"><div class="spinner"></div>加载中...</div></div>' +
      '<div class="pagination" id="storePagination"></div>'
    );

    // 添加门店
    el.innerHTML += buildSection('添加门店', false,
      '<div class="form-group"><label>门店名称</label><input class="form-control" id="storeName" placeholder="门店名称"></div>' +
      '<div class="form-group"><label>门店地址</label><input class="form-control" id="storeAddr" placeholder="详细地址"></div>' +
      '<div class="form-group"><label>联系电话</label><input class="form-control" id="storePhone" placeholder="联系电话"></div>' +
      '<div class="form-inline" style="gap:12px;"><div class="form-group"><label>经度</label><input class="form-control" id="storeLng" placeholder="经度"></div>' +
        '<div class="form-group"><label>纬度</label><input class="form-control" id="storeLat" placeholder="纬度"></div></div>' +
      '<button class="btn btn-primary" onclick="AdminModule._addStore()">添加</button>' +
      '<div id="storeAddResult" class="u-mt-12"></div>'
    );

    // 商户管理
    el.innerHTML += buildSection('商户管理', false,
      '<button class="btn btn-outline" onclick="AdminModule._loadCategories()">获取商户类目</button>' +
      '<div id="storeCategoryResult" class="u-mt-12"></div>' +
      '<hr class="u-my-12">' +
      '<button class="btn btn-outline" onclick="AdminModule._loadAuditInfo()">获取审核信息</button>' +
      '<div id="storeAuditResult" class="u-mt-12"></div>'
    );

    _loadStoreList();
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

  function _loadStoreList() {
    var resultEl = document.getElementById('storeListResult');
    resultEl.innerHTML = '<div class="loading"><div class="spinner"></div>加载中...</div>';
    api.get('/wechat/store', { page: currentPage, page_size: 10 }).then(function(resp) {
      var list = Array.isArray(resp) ? resp : (resp && resp.list ? resp.list : []);
      var total = resp && resp.total !== undefined ? resp.total : list.length;
      if (list.length === 0) {
        resultEl.innerHTML = '<div class="empty-state"><div class="empty-icon">🏪</div><div class="empty-text">暂无门店</div></div>';
        document.getElementById('storePagination').innerHTML = '';
        return;
      }
      var html = '<table class="table"><thead><tr><th>ID</th><th>名称</th><th>地址</th><th>电话</th><th>操作</th></tr></thead><tbody>';
      list.forEach(function(s) {
        html += '<tr><td>' + (s.id || '-') + '</td>' +
          '<td>' + Admin.escapeHtml(s.business_name || s.store_name || '-') + '</td>' +
          '<td>' + Admin.escapeHtml(s.address || '-') + '</td>' +
          '<td>' + Admin.escapeHtml(s.telephone || s.phone || '-') + '</td>' +
          '<td><div class="table-actions">' +
            '<button class="btn btn-text btn-sm danger" onclick="AdminModule._delStore(\'' + s.id + '\')">删除</button></div></td></tr>';
      });
      html += '</tbody></table>';
      resultEl.innerHTML = html;
      var pages = Math.ceil(total / 10) || 1;
      Admin.renderPagination(document.getElementById('storePagination'), currentPage, pages, total, function(page) {
        currentPage = page;
        _loadStoreList();
      });
    }).catch(function(err) {
      resultEl.innerHTML = '<div class="loc-error-result">' + Admin.escapeHtml(err.message || '加载失败') + '</div>';
    });
  }

  function _addStore() {
    var data = {
      business_name: (document.getElementById('storeName').value || '').trim(),
      address: (document.getElementById('storeAddr').value || '').trim(),
      telephone: (document.getElementById('storePhone').value || '').trim(),
      longitude: parseFloat(document.getElementById('storeLng').value) || 0,
      latitude: parseFloat(document.getElementById('storeLat').value) || 0
    };
    var resultEl = document.getElementById('storeAddResult');
    if (!data.business_name) { Admin.showToast('请输入门店名称', 'warning'); return; }
    resultEl.innerHTML = '<div class="loading u-p-20"><div class="spinner"></div>添加中...</div>';
    api.post('/wechat/store', data).then(function() {
      resultEl.innerHTML = '<div class="text-success" style="padding:8px 0;">添加成功</div>';
      Admin.showToast('添加成功', 'success');
      _loadStoreList();
    }).catch(function(err) {
      resultEl.innerHTML = '<div class="loc-error-result">' + Admin.escapeHtml(err.message || '添加失败') + '</div>';
    });
  }

  function _delStore(id) {
    Admin.confirm({ text: '确定删除该门店？', confirmText: '删除', danger: true, onOk: function() {
      api.del('/wechat/store/' + id).then(function() {
        Admin.showToast('已删除', 'success');
        _loadStoreList();
      }).catch(function(err) { Admin.showToast(err.message || '删除失败', 'error'); });
    }});
  }

  function _loadCategories() {
    var resultEl = document.getElementById('storeCategoryResult');
    resultEl.innerHTML = '<div class="loading u-p-20"><div class="spinner"></div>加载中...</div>';
    api.get('/wechat/store/merchant/category').then(function(data) {
      var list = Array.isArray(data) ? data : (data && data.category_list ? data.category_list : []);
      if (list.length === 0) {
        resultEl.innerHTML = '<div class="empty-state"><div class="empty-icon">📭</div><div class="empty-text">暂无类目数据</div></div>';
        return;
      }
      var html = '<table class="table"><thead><tr><th>ID</th><th>名称</th><th>等级</th></tr></thead><tbody>';
      list.forEach(function(c) {
        html += '<tr><td>' + (c.id || c.category_id || '-') + '</td><td>' + Admin.escapeHtml(c.name || c.category_name || '-') + '</td><td>' + (c.level || '-') + '</td></tr>';
      });
      html += '</tbody></table>';
      resultEl.innerHTML = html;
    }).catch(function(err) {
      resultEl.innerHTML = '<div class="loc-error-result">' + Admin.escapeHtml(err.message || '加载失败') + '</div>';
    });
  }

  function _loadAuditInfo() {
    var resultEl = document.getElementById('storeAuditResult');
    resultEl.innerHTML = '<div class="loading u-p-20"><div class="spinner"></div>加载中...</div>';
    api.get('/wechat/store/merchant/audit').then(function(data) {
      resultEl.innerHTML = '<div class="loc-user-card"><div class="loc-card-header">审核信息</div>' +
        '<div class="detail-row"><span class="detail-label">状态</span><span class="detail-value">' + (data.status || '-') + '</span></div>' +
        '<div class="detail-row"><span class="detail-label">审核结果</span><span class="detail-value">' + (data.result || '-') + '</span></div></div>';
    }).catch(function(err) {
      resultEl.innerHTML = '<div class="loc-error-result">' + Admin.escapeHtml(err.message || '获取失败') + '</div>';
    });
  }

  window.AdminModule = {
    render: render,
    _toggleSection: _toggleSection,
    _loadStoreList: _loadStoreList,
    _addStore: _addStore,
    _delStore: _delStore,
    _loadCategories: _loadCategories,
    _loadAuditInfo: _loadAuditInfo
  };
})();
