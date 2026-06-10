/* ============================================================
   基础设置管理模块
   后端 API：
     GET  /wechat/settings/token              - 获取接口调用凭据
     GET  /wechat/settings/token/stable       - 获取稳定版 token
     GET  /wechat/settings/api/ip             - API服务器 IP
     GET  /wechat/settings/callback/ip        - 推送服务器 IP
     POST /wechat/settings/callback/check     - 网络通信检测
     POST /wechat/settings/quota/clear        - 重置 API 调用次数
     POST /wechat/settings/quota/get          - 查询 API 调用额度
     POST /wechat/settings/rid                - 查询 rid 信息
     POST /wechat/settings/quota/clear/v2     - 重置调用次数(v2)
     POST /wechat/settings/quota/clear/api    - 重置指定 API 调用次数
   ============================================================ */
(function() {
  'use strict';

  function render(container) {
    container.innerHTML =
      '<div class="page-header">' +
        '<div class="page-title">⚙️ 基础设置</div>' +
        '<div class="page-desc">查看和配置微信公众号基础参数</div>' +
      '</div>' +
      '<div id="stgContent"></div>';
    renderContent();
  }

  function renderContent() {
    var el = document.getElementById('stgContent');
    el.innerHTML = '';

    // Token
    el.innerHTML += buildSection('接口凭据', true,
      '<div class="menu-toolbar" style="margin-bottom:8px;">' +
        '<button class="btn btn-primary" onclick="AdminModule._getToken()">获取 Token</button>' +
        '<button class="btn btn-outline" onclick="AdminModule._getStableToken()">获取稳定版 Token</button>' +
      '</div>' +
      '<div id="stgTokenResult"></div>'
    );

    // IP 查询
    el.innerHTML += buildSection('服务器 IP', false,
      '<div class="menu-toolbar" style="margin-bottom:8px;">' +
        '<button class="btn btn-outline" onclick="AdminModule._getApiIp()">API 服务器 IP</button>' +
        '<button class="btn btn-outline" onclick="AdminModule._getCallbackIp()">推送服务器 IP</button>' +
      '</div>' +
      '<div id="stgIpResult"></div>'
    );

    // 配额
    el.innerHTML += buildSection('API 配额管理', false,
      '<div class="form-inline" style="gap:12px;flex-wrap:wrap;">' +
        '<div class="form-group"><label>AppID（可选）</label><input class="form-control" id="stgAppid" placeholder="公众号 AppID"></div>' +
        '<button class="btn btn-outline" onclick="AdminModule._getQuota()">查询配额</button>' +
        '<button class="btn btn-outline" onclick="AdminModule._clearQuota()">重置调用次数</button>' +
      '</div>' +
      '<div id="stgQuotaResult"></div>'
    );

    // Rid 查询
    el.innerHTML += buildSection('Rid 查询', false,
      '<div class="form-inline" style="gap:12px;flex-wrap:wrap;">' +
        '<div class="form-group"><label>Rid</label><input class="form-control" id="stgRid" placeholder="微信返回的 rid"></div>' +
        '<button class="btn btn-primary" onclick="AdminModule._getRid()">查询</button>' +
      '</div>' +
      '<div id="stgRidResult"></div>'
    );

    // 回调检测
    el.innerHTML += buildSection('网络通信检测', false,
      '<div class="form-group"><label>回调 URL</label><input class="form-control" id="stgCallbackUrl" placeholder="需要检测的 URL"></div>' +
      '<button class="btn btn-outline" onclick="AdminModule._checkCallback()">检测</button>' +
      '<div id="stgCallbackResult"></div>'
    );

    _getToken();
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

  function _getToken() {
    var el = document.getElementById('stgTokenResult');
    el.innerHTML = '<div class="loading u-p-20"><div class="spinner"></div>获取中...</div>';
    api.get('/wechat/settings/token').then(function(data) {
      el.innerHTML = '<div class="loc-user-card"><div class="loc-card-header">Access Token</div>' +
        '<div class="detail-row"><span class="detail-label">Token</span><span class="detail-value"><code>' + Admin.escapeHtml((data.access_token || '').substring(0, 30) + '...') + '</code></span></div>' +
        '<div class="detail-row"><span class="detail-label">过期时间</span><span class="detail-value">' + (data.expires_in ? (data.expires_in + ' 秒') : '-') + '</span></div></div>';
    }).catch(function(err) {
      el.innerHTML = '<div class="loc-error-result">' + Admin.escapeHtml(err.message || '获取失败') + '</div>';
    });
  }

  function _getStableToken() {
    var el = document.getElementById('stgTokenResult');
    el.innerHTML = '<div class="loading u-p-20"><div class="spinner"></div>获取中...</div>';
    api.get('/wechat/settings/token/stable').then(function(data) {
      el.innerHTML = '<div class="loc-user-card"><div class="loc-card-header">稳定版 Token</div>' +
        '<div class="detail-row"><span class="detail-label">Token</span><span class="detail-value"><code>' + Admin.escapeHtml((data.access_token || '').substring(0, 30) + '...') + '</code></span></div></div>';
    }).catch(function(err) {
      el.innerHTML = '<div class="loc-error-result">' + Admin.escapeHtml(err.message || '获取失败') + '</div>';
    });
  }

  function _getApiIp() {
    var el = document.getElementById('stgIpResult');
    el.innerHTML = '<div class="loading u-p-20"><div class="spinner"></div>获取中...</div>';
    api.get('/wechat/settings/api/ip').then(function(data) {
      var list = data && data.ip_list ? data.ip_list : (Array.isArray(data) ? data : []);
      var html = '<table class="table"><thead><tr><th>API 服务器 IP</th></tr></thead><tbody>';
      list.forEach(function(ip) { html += '<tr><td><code>' + Admin.escapeHtml(ip) + '</code></td></tr>'; });
      html += '</tbody></table>';
      el.innerHTML = html;
    }).catch(function(err) {
      el.innerHTML = '<div class="loc-error-result">' + Admin.escapeHtml(err.message || '获取失败') + '</div>';
    });
  }

  function _getCallbackIp() {
    var el = document.getElementById('stgIpResult');
    el.innerHTML = '<div class="loading u-p-20"><div class="spinner"></div>获取中...</div>';
    api.get('/wechat/settings/callback/ip').then(function(data) {
      var list = data && data.ip_list ? data.ip_list : (Array.isArray(data) ? data : []);
      var html = '<table class="table"><thead><tr><th>回调服务器 IP</th></tr></thead><tbody>';
      list.forEach(function(ip) { html += '<tr><td><code>' + Admin.escapeHtml(ip) + '</code></td></tr>'; });
      html += '</tbody></table>';
      el.innerHTML = html;
    }).catch(function(err) {
      el.innerHTML = '<div class="loc-error-result">' + Admin.escapeHtml(err.message || '获取失败') + '</div>';
    });
  }

  function _getQuota() {
    var appid = (document.getElementById('stgAppid').value || '').trim();
    var el = document.getElementById('stgQuotaResult');
    el.innerHTML = '<div class="loading u-p-20"><div class="spinner"></div>查询中...</div>';
    api.post('/wechat/settings/quota/get', { appid: appid }).then(function(data) {
      el.innerHTML = '<div class="loc-user-card"><div class="loc-card-header">API 调用额度</div><pre style="white-space:pre-wrap;font-size:12px;">' + Admin.escapeHtml(JSON.stringify(data, null, 2)) + '</pre></div>';
    }).catch(function(err) {
      el.innerHTML = '<div class="loc-error-result">' + Admin.escapeHtml(err.message || '查询失败') + '</div>';
    });
  }

  function _clearQuota() {
    Admin.confirm({ text: '确定重置 API 调用次数？', confirmText: '重置', danger: true, onOk: function() {
      var el = document.getElementById('stgQuotaResult');
      el.innerHTML = '<div class="loading u-p-20"><div class="spinner"></div>重置中...</div>';
      api.post('/wechat/settings/quota/clear', {}).then(function() {
        el.innerHTML = '<div class="text-success" style="padding:8px 0;">重置成功</div>';
        Admin.showToast('配额已重置', 'success');
      }).catch(function(err) { el.innerHTML = '<div class="loc-error-result">' + Admin.escapeHtml(err.message || '重置失败') + '</div>'; });
    }});
  }

  function _getRid() {
    var rid = (document.getElementById('stgRid').value || '').trim();
    var el = document.getElementById('stgRidResult');
    if (!rid) { Admin.showToast('请输入 rid', 'warning'); return; }
    el.innerHTML = '<div class="loading u-p-20"><div class="spinner"></div>查询中...</div>';
    api.post('/wechat/settings/rid', { rid: rid }).then(function(data) {
      el.innerHTML = '<div class="loc-user-card"><div class="loc-card-header">Rid 信息</div><pre style="white-space:pre-wrap;font-size:12px;">' + Admin.escapeHtml(JSON.stringify(data, null, 2)) + '</pre></div>';
    }).catch(function(err) {
      el.innerHTML = '<div class="loc-error-result">' + Admin.escapeHtml(err.message || '查询失败') + '</div>';
    });
  }

  function _checkCallback() {
    var url = (document.getElementById('stgCallbackUrl').value || '').trim();
    var el = document.getElementById('stgCallbackResult');
    if (!url) { Admin.showToast('请输入检测 URL', 'warning'); return; }
    el.innerHTML = '<div class="loading u-p-20"><div class="spinner"></div>检测中...</div>';
    api.post('/wechat/settings/callback/check', { url: url }).then(function(data) {
      el.innerHTML = '<div class="loc-user-card"><div class="loc-card-header">检测结果</div><pre style="white-space:pre-wrap;font-size:12px;">' + Admin.escapeHtml(JSON.stringify(data, null, 2)) + '</pre></div>';
    }).catch(function(err) {
      el.innerHTML = '<div class="loc-error-result">' + Admin.escapeHtml(err.message || '检测失败') + '</div>';
    });
  }

  window.AdminModule = {
    render: render,
    _toggleSection: _toggleSection,
    _getToken: _getToken,
    _getStableToken: _getStableToken,
    _getApiIp: _getApiIp,
    _getCallbackIp: _getCallbackIp,
    _getQuota: _getQuota,
    _clearQuota: _clearQuota,
    _getRid: _getRid,
    _checkCallback: _checkCallback
  };
})();
