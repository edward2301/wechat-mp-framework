/* ============================================================
   订阅通知管理模块
   后端 API：
     GET  /wechat/subscribe/category               - 获取订阅类目
     GET  /wechat/subscribe/template/list           - 获取模板列表
     POST /wechat/subscribe/template/add            - 选用模板
     POST /wechat/subscribe/template/delete         - 删除模板
     POST /wechat/subscribe/template/keywords       - 获取模板关键词
     POST /wechat/subscribe/template/titles         - 获取公共模板标题
     POST /wechat/subscribe/bizsend                 - 发送订阅通知
     POST /wechat/subscribe/once                    - 发送一次性订阅消息
   ============================================================ */
(function() {
  'use strict';

  function render(container) {
    container.innerHTML =
      '<div class="page-header">' +
        '<div class="page-title">🔔 订阅通知</div>' +
        '<div class="page-desc">管理订阅通知模板并发送消息</div>' +
      '</div>' +
      '<div id="subContent"></div>';
    renderContent();
  }

  function renderContent() {
    var el = document.getElementById('subContent');
    el.innerHTML = '';

    // 模板列表
    el.innerHTML += buildSection('订阅模板列表', true,
      '<button class="btn btn-primary" onclick="AdminModule._loadTemplateList()">刷新模板列表</button>' +
      '<div id="subTemplateList" class="u-mt-12"></div>'
    );

    // 添加模板
    el.innerHTML += buildSection('选用模板', false,
      '<div class="form-group"><label>公共模板标题 ID</label><input class="form-control" id="subAddTid" placeholder="从公共模板列表获取的 tid"></div>' +
      '<div class="form-group"><label>选定关键词 (逗号分隔)</label><input class="form-control" id="subAddKeywords" placeholder="如 kid1,kid2,kid3"></div>' +
      '<div class="form-group"><label>场景描述</label><input class="form-control" id="subAddSceneDesc" placeholder="如 支付成功通知"></div>' +
      '<button class="btn btn-primary" onclick="AdminModule._addTemplate()">选用</button>' +
      '<div id="subAddResult" class="u-mt-12"></div>'
    );

    // 发送订阅通知
    el.innerHTML += buildSection('发送订阅通知', false,
      '<div class="form-group"><label>用户 OpenID</label><input class="form-control" id="subSendOpenid" placeholder="输入用户 OpenID"></div>' +
      '<div class="form-group"><label>模板 ID</label><input class="form-control" id="subSendTid" placeholder="模板 ID"></div>' +
      '<div class="form-group"><label>跳转页面</label><input class="form-control" id="subSendPage" placeholder="可选，小程序页面路径"></div>' +
      '<div class="form-group"><label>模板数据 (JSON)</label><textarea class="form-control" id="subSendData" rows="4" placeholder=\'{"thing1":{"value":"xxx"},"number2":{"value":"100"}}\'></textarea></div>' +
      '<button class="btn btn-primary" onclick="AdminModule._sendSubscribe()">发送</button>' +
      '<div id="subSendResult" class="u-mt-12"></div>'
    );

    // 发送一次性订阅
    el.innerHTML += buildSection('发送一次性订阅消息', false,
      '<div class="form-group"><label>用户 OpenID</label><input class="form-control" id="subOnceOpenid" placeholder="输入用户 OpenID"></div>' +
      '<div class="form-group"><label>模板 ID</label><input class="form-control" id="subOnceTid" placeholder="模板 ID"></div>' +
      '<div class="form-group"><label>场景值</label><input class="form-control" id="subOnceScene" placeholder="场景值"></div>' +
      '<div class="form-group"><label>消息数据 (JSON)</label><textarea class="form-control" id="subOnceData" rows="4" placeholder=\'{"keyword1":{"value":"xxx"}}\'></textarea></div>' +
      '<button class="btn btn-primary" onclick="AdminModule._sendOnce()">发送</button>' +
      '<div id="subOnceResult" class="u-mt-12"></div>'
    );

    _loadTemplateList();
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

  function _loadTemplateList() {
    var el = document.getElementById('subTemplateList');
    el.innerHTML = '<div class="loading u-p-20"><div class="spinner"></div>加载中...</div>';
    api.get('/wechat/subscribe/template/list').then(function(data) {
      var list = Array.isArray(data) ? data : (data && data.list ? data.list : []);
      if (list.length === 0) {
        el.innerHTML = '<div class="empty-state"><div class="empty-icon">📭</div><div class="empty-text">暂无订阅模板</div></div>';
        return;
      }
      var html = '<table class="table"><thead><tr><th>模板ID</th><th>标题</th><th>类型</th><th>场景</th><th>操作</th></tr></thead><tbody>';
      list.forEach(function(t) {
        html += '<tr><td><code>' + Admin.escapeHtml(t.priTmplId || t.template_id || '-') + '</code></td>' +
          '<td>' + Admin.escapeHtml(t.title || '-') + '</td>' +
          '<td>' + (t.type === 1 ? '一次性' : '长期') + '</td>' +
          '<td>' + Admin.escapeHtml(t.scene || '-') + '</td>' +
          '<td><button class="btn btn-text btn-sm danger" onclick="AdminModule._delTemplate(\'' + (t.priTmplId || t.template_id) + '\')">删除</button></td></tr>';
      });
      html += '</tbody></table>';
      el.innerHTML = html;
    }).catch(function(err) {
      el.innerHTML = '<div class="loc-error-result">' + Admin.escapeHtml(err.message || '加载失败') + '</div>';
    });
  }

  function _delTemplate(tid) {
    Admin.confirm({ text: '确定删除模板？', confirmText: '删除', danger: true, onOk: function() {
      api.post('/wechat/subscribe/template/delete', { priTmplId: tid }).then(function() {
        Admin.showToast('已删除', 'success');
        _loadTemplateList();
      }).catch(function(err) { Admin.showToast(err.message || '删除失败', 'error'); });
    }});
  }

  function _addTemplate() {
    var tid = (document.getElementById('subAddTid').value || '').trim();
    var keywords = (document.getElementById('subAddKeywords').value || '').trim();
    var sceneDesc = (document.getElementById('subAddSceneDesc').value || '').trim();
    var resultEl = document.getElementById('subAddResult');
    if (!tid || !keywords) { Admin.showToast('请填写必要字段', 'warning'); return; }
    var kidList = keywords.split(',').map(function(s) { return parseInt(s.trim()); }).filter(function(n) { return !isNaN(n); });
    resultEl.innerHTML = '<div class="loading u-p-20"><div class="spinner"></div>添加中...</div>';
    api.post('/wechat/subscribe/template/add', { tid: tid, kidList: kidList, sceneDesc: sceneDesc }).then(function(data) {
      resultEl.innerHTML = '<div class="text-success" style="padding:8px 0;">选用成功，模板ID：' + Admin.escapeHtml(data.priTmplId || '') + '</div>';
      Admin.showToast('模板添加成功', 'success');
      _loadTemplateList();
    }).catch(function(err) {
      resultEl.innerHTML = '<div class="loc-error-result">' + Admin.escapeHtml(err.message || '添加失败') + '</div>';
    });
  }

  function _sendSubscribe() {
    var openid = (document.getElementById('subSendOpenid').value || '').trim();
    var tid = (document.getElementById('subSendTid').value || '').trim();
    var page = (document.getElementById('subSendPage').value || '').trim();
    var dataStr = (document.getElementById('subSendData').value || '').trim();
    var resultEl = document.getElementById('subSendResult');
    if (!openid || !tid) { Admin.showToast('请填写必要字段', 'warning'); return; }
    var data;
    try { data = JSON.parse(dataStr || '{}'); } catch(e) { data = {}; }
    resultEl.innerHTML = '<div class="loading u-p-20"><div class="spinner"></div>发送中...</div>';
    api.post('/wechat/subscribe/bizsend', { touser: openid, template_id: tid, page: page, data: data }).then(function() {
      resultEl.innerHTML = '<div class="text-success" style="padding:8px 0;">发送成功</div>';
      Admin.showToast('发送成功', 'success');
    }).catch(function(err) {
      resultEl.innerHTML = '<div class="loc-error-result">' + Admin.escapeHtml(err.message || '发送失败') + '</div>';
    });
  }

  function _sendOnce() {
    var openid = (document.getElementById('subOnceOpenid').value || '').trim();
    var tid = (document.getElementById('subOnceTid').value || '').trim();
    var scene = (document.getElementById('subOnceScene').value || '').trim();
    var dataStr = (document.getElementById('subOnceData').value || '').trim();
    var resultEl = document.getElementById('subOnceResult');
    if (!openid || !tid) { Admin.showToast('请填写必要字段', 'warning'); return; }
    var data;
    try { data = JSON.parse(dataStr || '{}'); } catch(e) { data = {}; }
    resultEl.innerHTML = '<div class="loading u-p-20"><div class="spinner"></div>发送中...</div>';
    api.post('/wechat/subscribe/once', { touser: openid, template_id: tid, scene: scene, data: data }).then(function() {
      resultEl.innerHTML = '<div class="text-success" style="padding:8px 0;">发送成功</div>';
      Admin.showToast('发送成功', 'success');
    }).catch(function(err) {
      resultEl.innerHTML = '<div class="loc-error-result">' + Admin.escapeHtml(err.message || '发送失败') + '</div>';
    });
  }

  window.AdminModule = {
    render: render,
    _toggleSection: _toggleSection,
    _loadTemplateList: _loadTemplateList,
    _delTemplate: _delTemplate,
    _addTemplate: _addTemplate,
    _sendSubscribe: _sendSubscribe,
    _sendOnce: _sendOnce
  };
})();
