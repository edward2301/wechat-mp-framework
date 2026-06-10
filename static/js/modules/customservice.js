/* ============================================================
   客服管理模块
   后端 API：
     客服账号: POST /wechat/customservice/kfaccount/{add,update,del,list,online,invite,uploadheadimg}
     会话控制: POST /wechat/customservice/kfsession/{create,close,get,sessionlist,waitcase}
     消息发送: POST /wechat/customservice/message/send, /message/typing
     消息记录: POST /wechat/customservice/msgrecord/list
   ============================================================ */
(function() {
  'use strict';

  function render(container) {
    container.innerHTML =
      '<div class="page-header">' +
        '<div class="page-title">👩‍💼 客服管理</div>' +
        '<div class="page-desc">管理客服账号、发送客服消息</div>' +
      '</div>' +
      '<div id="csContent"></div>';
    renderContent();
  }

  function renderContent() {
    var el = document.getElementById('csContent');
    el.innerHTML = '';

    // 客服消息发送（已实现）
    el.innerHTML += buildSection('发送客服消息', true,
      '<div class="form-group"><label>用户 OpenID</label><input class="form-control" id="csMsgOpenid" placeholder="输入用户 OpenID"></div>' +
      '<div class="form-group"><label>消息类型</label>' +
        '<select class="form-control" id="csMsgType"><option value="text">文本</option><option value="image">图片</option><option value="voice">语音</option><option value="video">视频</option><option value="news">图文</option></select></div>' +
      '<div class="form-group"><label>消息内容</label><textarea class="form-control" id="csMsgContent" rows="4" placeholder="文本消息直接输入内容，其他类型请输入 JSON 格式的 content"></textarea></div>' +
      '<button class="btn btn-primary" onclick="AdminModule._sendMsg()">发送</button>' +
      '<div id="csMsgResult" class="u-mt-12"></div>'
    );

    // 设置输入状态
    el.innerHTML += buildSection('设置输入状态', false,
      '<div class="form-group"><label>用户 OpenID</label><input class="form-control" id="csTypingOpenid" placeholder="输入用户 OpenID"></div>' +
      '<div class="form-group"><label>输入状态</label>' +
        '<select class="form-control" id="csTypingStatus"><option value="Typing">输入中...</option><option value="CancelTyping">取消输入</option></select></div>' +
      '<button class="btn btn-primary" onclick="AdminModule._setTyping()">设置</button>' +
      '<div id="csTypingResult" class="u-mt-12"></div>'
    );

    // 客服列表（说明）
    el.innerHTML += buildSection('客服账号列表', false,
      '<div class="u-mb-8"><button class="btn btn-outline" onclick="AdminModule._loadKfList()">刷新列表</button></div>' +
      '<div id="csKfListResult"><div class="text-muted">点击按钮加载客服列表</div></div>'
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

  function _sendMsg() {
    var openid = (document.getElementById('csMsgOpenid').value || '').trim();
    var msgType = document.getElementById('csMsgType').value;
    var content = (document.getElementById('csMsgContent').value || '').trim();
    var resultEl = document.getElementById('csMsgResult');
    if (!openid) { Admin.showToast('请输入 OpenID', 'warning'); return; }
    if (!content) { Admin.showToast('请输入消息内容', 'warning'); return; }
    var msg = (msgType === 'text') ? { content: content } : (function() { try { return JSON.parse(content); } catch(e) { return { content: content }; } })();
    resultEl.innerHTML = '<div class="loading u-p-20"><div class="spinner"></div>发送中...</div>';
    api.post('/wechat/customservice/message/send', { touser: openid, msgtype: msgType, text: msg }).then(function(data) {
      resultEl.innerHTML = '<div class="text-success" style="padding:8px 0;">消息发送成功</div>';
      Admin.showToast('发送成功', 'success');
    }).catch(function(err) {
      resultEl.innerHTML = '<div class="loc-error-result">' + Admin.escapeHtml(err.message || '发送失败') + '</div>';
    });
  }

  function _setTyping() {
    var openid = (document.getElementById('csTypingOpenid').value || '').trim();
    var status = document.getElementById('csTypingStatus').value;
    var resultEl = document.getElementById('csTypingResult');
    if (!openid) { Admin.showToast('请输入 OpenID', 'warning'); return; }
    resultEl.innerHTML = '<div class="loading u-p-20"><div class="spinner"></div>设置中...</div>';
    api.post('/wechat/customservice/message/typing', { touser: openid, command: status }).then(function() {
      resultEl.innerHTML = '<div class="text-success" style="padding:8px 0;">输入状态已设置</div>';
      Admin.showToast('设置成功', 'success');
    }).catch(function(err) {
      resultEl.innerHTML = '<div class="loc-error-result">' + Admin.escapeHtml(err.message || '设置失败') + '</div>';
    });
  }

  function _loadKfList() {
    var resultEl = document.getElementById('csKfListResult');
    resultEl.innerHTML = '<div class="loading u-p-20"><div class="spinner"></div>加载中...</div>';
    api.get('/wechat/customservice/kfaccount/list').then(function(data) {
      var list = Array.isArray(data) ? data : (data && data.kf_list ? data.kf_list : []);
      if (list.length === 0) {
        resultEl.innerHTML = '<div class="empty-state"><div class="empty-icon">📭</div><div class="empty-text">暂无客服账号</div></div>';
        return;
      }
      var html = '<div class="table-card"><table class="table"><thead><tr><th>客服账号</th><th>昵称</th><th>绑定微信号</th></tr></thead><tbody>';
      list.forEach(function(kf) {
        html += '<tr><td><code>' + Admin.escapeHtml(kf.kf_account || '-') + '</code></td>' +
          '<td>' + Admin.escapeHtml(kf.kf_nick || '-') + '</td>' +
          '<td>' + Admin.escapeHtml(kf.kf_wx || '-') + '</td></tr>';
      });
      html += '</tbody></table></div>';
      resultEl.innerHTML = html;
    }).catch(function(err) {
      resultEl.innerHTML = '<div class="loc-error-result">' + Admin.escapeHtml(err.message || '加载失败') + '</div>';
    });
  }

  window.AdminModule = {
    render: render,
    _toggleSection: _toggleSection,
    _sendMsg: _sendMsg,
    _setTyping: _setTyping,
    _loadKfList: _loadKfList
  };
})();
