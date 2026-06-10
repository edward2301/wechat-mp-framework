/* ============================================================
   二维码跳转小程序管理模块
   后端 API：
     GET    /wechat/qrcodejump          - 获取规则列表
     POST   /wechat/qrcodejump          - 添加规则
     DELETE /wechat/qrcodejump          - 删除规则
     POST   /wechat/qrcodejump/publish  - 发布规则
   ============================================================ */
(function() {
  'use strict';

  function render(container) {
    container.innerHTML =
      '<div class="page-header">' +
        '<div class="page-title">↗️ 二维码跳转小程序</div>' +
        '<div class="page-desc">管理扫描二维码跳转到小程序的规则</div>' +
      '</div>' +
      '<div id="qjContent"></div>';
    renderContent();
  }

  function renderContent() {
    var el = document.getElementById('qjContent');
    el.innerHTML = '';

    el.innerHTML += buildSection('规则列表', true,
      '<div class="menu-toolbar" style="margin-bottom:12px;">' +
        '<div class="menu-toolbar-left">' +
          '<button class="btn btn-primary" onclick="AdminModule._loadRules()">刷新规则</button>' +
          '<button class="btn btn-outline" onclick="AdminModule._showAddRule()">添加规则</button>' +
          '<button class="btn btn-outline" onclick="AdminModule._publishRules()">发布</button>' +
        '</div>' +
      '</div>' +
      '<div id="qjRuleList"><div class="loading"><div class="spinner"></div>加载中...</div></div>'
    );

    _loadRules();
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

  function _loadRules() {
    var el = document.getElementById('qjRuleList');
    el.innerHTML = '<div class="loading"><div class="spinner"></div>加载中...</div>';
    api.get('/wechat/qrcodejump').then(function(data) {
      var list = Array.isArray(data) ? data : (data && data.list ? data.list : []);
      if (list.length === 0) {
        el.innerHTML = '<div class="empty-state"><div class="empty-icon">📭</div><div class="empty-text">暂无二维码规则</div></div>';
        return;
      }
      var html = '<table class="table"><thead><tr><th>规则ID</th><th>前缀</th><th>小程序AppID</th><th>路径</th><th>状态</th><th>操作</th></tr></thead><tbody>';
      list.forEach(function(r) {
        var status = r.status === 1 ? '<span class="badge badge-success">已发布</span>' : '<span class="badge badge-secondary">未发布</span>';
        html += '<tr><td>' + (r.id || '-') + '</td>' +
          '<td><code>' + Admin.escapeHtml(r.prefix || '-') + '</code></td>' +
          '<td>' + Admin.escapeHtml(r.appid || '-') + '</td>' +
          '<td>' + Admin.escapeHtml(r.path || '-') + '</td>' +
          '<td>' + status + '</td>' +
          '<td><button class="btn btn-text btn-sm danger" onclick="AdminModule._deleteRule(' + (r.id || 0) + ')">删除</button></td></tr>';
      });
      html += '</tbody></table>';
      el.innerHTML = html;
    }).catch(function(err) {
      el.innerHTML = '<div class="loc-error-result">' + Admin.escapeHtml(err.message || '加载失败') + '</div>';
    });
  }

  function _showAddRule() {
    Admin.showModal({
      title: '添加二维码规则',
      body: '<div class="form-group"><label>二维码前缀</label><input class="form-control" id="qjPrefix" placeholder="如 http://weixin.qq.com/r/"></div>' +
        '<div class="form-group"><label>小程序 AppID</label><input class="form-control" id="qjAppid" placeholder="小程序的 AppID"></div>' +
        '<div class="form-group"><label>小程序路径</label><input class="form-control" id="qjPath" placeholder="如 pages/index/index"></div>',
      confirmText: '添加',
      onConfirm: function() {
        var data = {
          prefix: (document.getElementById('qjPrefix').value || '').trim(),
          appid: (document.getElementById('qjAppid').value || '').trim(),
          path: (document.getElementById('qjPath').value || '').trim()
        };
        if (!data.prefix || !data.appid) { Admin.showToast('请填写必要字段', 'warning'); return; }
        api.post('/wechat/qrcodejump', data).then(function() {
          Admin.closeModal();
          Admin.showToast('添加成功', 'success');
          _loadRules();
        }).catch(function(err) { Admin.showToast(err.message || '添加失败', 'error'); });
      }
    });
  }

  function _deleteRule(id) {
    Admin.confirm({ text: '确定删除该规则？', confirmText: '删除', danger: true, onOk: function() {
      api.del('/wechat/qrcodejump', { id: id }).then(function() {
        Admin.showToast('已删除', 'success');
        _loadRules();
      }).catch(function(err) { Admin.showToast(err.message || '删除失败', 'error'); });
    }});
  }

  function _publishRules() {
    Admin.confirm({ text: '确定将所有规则发布上线？', confirmText: '发布', onOk: function() {
      api.post('/wechat/qrcodejump/publish', {}).then(function() {
        Admin.showToast('发布成功', 'success');
        _loadRules();
      }).catch(function(err) { Admin.showToast(err.message || '发布失败', 'error'); });
    }});
  }

  window.AdminModule = {
    render: render,
    _toggleSection: _toggleSection,
    _loadRules: _loadRules,
    _showAddRule: _showAddRule,
    _deleteRule: _deleteRule,
    _publishRules: _publishRules
  };
})();
