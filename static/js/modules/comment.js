/* ============================================================
   留言管理模块
   后端 API：
     POST /wechat/comment/open              - 打开留言
     POST /wechat/comment/close             - 关闭留言
     GET  /wechat/comment/list              - 获取留言列表
     POST /wechat/comment/markelect          - 精选留言
     POST /wechat/comment/unmarkelect        - 取消精选
     POST /wechat/comment/delete             - 删除留言
     POST /wechat/comment/reply/add          - 添加回复
     POST /wechat/comment/reply/delete       - 删除回复
   ============================================================ */
(function() {
  'use strict';

  var currentPage = 1;

  function render(container) {
    container.innerHTML =
      '<div class="page-header">' +
        '<div class="page-title">💭 留言管理</div>' +
        '<div class="page-desc">管理文章评论的精选、回复和删除</div>' +
      '</div>' +
      '<div id="cmtContent">' +
        '<div id="cmtActions" style="margin-bottom:16px;display:flex;gap:8px;flex-wrap:wrap;">' +
          '<input class="form-control" id="cmtMsgId" placeholder="文章 msg_data_id" style="width:280px;">' +
          '<input class="form-control" id="cmtIndex" placeholder="文章索引(可选)" style="width:120px;">' +
          '<button class="btn btn-outline" onclick="AdminModule._openComment()">打开留言</button>' +
          '<button class="btn btn-outline" onclick="AdminModule._closeComment()">关闭留言</button>' +
          '<button class="btn btn-primary" onclick="AdminModule._loadList()">查询留言</button>' +
        '</div>' +
        '<div class="card"><div id="cmtListResult"><div class="text-muted u-p-20">请输入文章 msg_data_id 后点击查询</div></div></div>' +
        '<div class="pagination" id="cmtPagination"></div>' +
      '</div>';
  }

  function _getParams() {
    var msgid = (document.getElementById('cmtMsgId').value || '').trim();
    var index = parseInt(document.getElementById('cmtIndex').value) || 0;
    return { msg_data_id: msgid, index: index };
  }

  function _openComment() {
    var p = _getParams();
    if (!p.msg_data_id) { Admin.showToast('请输入文章 msg_data_id', 'warning'); return; }
    api.post('/wechat/comment/open', p).then(function() {
      Admin.showToast('留言已开启', 'success');
    }).catch(function(err) {
      Admin.showToast(err.message || '操作失败', 'error');
    });
  }

  function _closeComment() {
    var p = _getParams();
    if (!p.msg_data_id) { Admin.showToast('请输入文章 msg_data_id', 'warning'); return; }
    api.post('/wechat/comment/close', p).then(function() {
      Admin.showToast('留言已关闭', 'success');
    }).catch(function(err) {
      Admin.showToast(err.message || '操作失败', 'error');
    });
  }

  function _loadList() {
    currentPage = 1;
    _fetchList();
  }

  function _fetchList() {
    var p = _getParams();
    if (!p.msg_data_id) { Admin.showToast('请输入文章 msg_data_id', 'warning'); return; }
    p.page = currentPage;
    p.page_size = 20;
    var resultEl = document.getElementById('cmtListResult');
    resultEl.innerHTML = '<div class="loading"><div class="spinner"></div>加载中...</div>';

    api.get('/wechat/comment/list', p).then(function(resp) {
      var list = resp && resp.comment ? resp.comment : (resp && resp.list ? resp.list : []);
      var total = resp && resp.total !== undefined ? resp.total : list.length;
      if (list.length === 0) {
        resultEl.innerHTML = '<div class="empty-state"><div class="empty-icon">📭</div><div class="empty-text">暂无留言</div></div>';
        document.getElementById('cmtPagination').innerHTML = '';
        return;
      }
      var html = '<table class="data-table"><thead><tr><th>用户</th><th>内容</th><th>时间</th><th>状态</th><th>操作</th></tr></thead><tbody>';
      list.forEach(function(c) {
        var status = c.elected === 1 ? '<span class="badge badge-success">已精选</span>' : '<span class="badge badge-secondary">未精选</span>';
        html += '<tr><td><code>' + Admin.escapeHtml(c.openid || '-') + '</code></td>' +
          '<td>' + Admin.escapeHtml((c.content || '').substring(0, 80)) + '</td>' +
          '<td>' + Admin.formatTime(c.create_time) + '</td>' +
          '<td>' + status + '</td>' +
          '<td><div class="table-actions">' +
            (c.elected !== 1 ? '<button class="btn btn-text btn-sm" onclick="AdminModule._markElect(\'' + c.user_comment_id + '\')">精选</button>' : '') +
            (c.reply && c.reply.content ? '' : '<button class="btn btn-text btn-sm" onclick="AdminModule._showReply(\'' + c.user_comment_id + '\')">回复</button>') +
            '<button class="btn btn-text btn-sm danger" onclick="AdminModule._delete(\'' + c.user_comment_id + '\')">删除</button>' +
          '</div></td></tr>';
      });
      html += '</tbody></table>';
      resultEl.innerHTML = html;
      var pages = Math.ceil(total / 20) || 1;
      Admin.renderPagination(document.getElementById('cmtPagination'), currentPage, pages, total, function(page) {
        currentPage = page;
        _fetchList();
      });
    }).catch(function(err) {
      resultEl.innerHTML = '<div class="empty-state"><div class="empty-icon">❌</div><div class="empty-text">' + Admin.escapeHtml(err.message || '加载失败') + '</div></div>';
    });
  }

  function _markElect(commentId) {
    var p = _getParams();
    p.user_comment_id = commentId;
    api.post('/wechat/comment/markelect', p).then(function() {
      Admin.showToast('已精选', 'success');
      _fetchList();
    }).catch(function(err) {
      Admin.showToast(err.message || '操作失败', 'error');
    });
  }

  function _delete(commentId) {
    Admin.confirm({ text: '确定删除该留言？', confirmText: '删除', danger: true, onOk: function() {
      var p = _getParams();
      p.user_comment_id = commentId;
      api.post('/wechat/comment/delete', p).then(function() {
        Admin.showToast('已删除', 'success');
        _fetchList();
      }).catch(function(err) {
        Admin.showToast(err.message || '删除失败', 'error');
      });
    }});
  }

  function _showReply(commentId) {
    Admin.showModal({
      title: '回复留言',
      body: '<div class="form-group"><label>回复内容</label><textarea class="form-control" id="replyContent" rows="4" placeholder="输入回复内容"></textarea></div>' +
        '<input type="hidden" id="replyCommentId" value="' + commentId + '">',
      confirmText: '提交回复',
      onConfirm: function() {
        var content = (document.getElementById('replyContent').value || '').trim();
        if (!content) { Admin.showToast('请输入回复内容', 'warning'); return; }
        var p = _getParams();
        p.user_comment_id = commentId;
        p.content = content;
        api.post('/wechat/comment/reply/add', p).then(function() {
          Admin.closeModal();
          Admin.showToast('回复成功', 'success');
          _fetchList();
        }).catch(function(err) {
          Admin.showToast(err.message || '回复失败', 'error');
        });
      }
    });
  }

  window.AdminModule = {
    render: render,
    _openComment: _openComment,
    _closeComment: _closeComment,
    _loadList: _loadList,
    _markElect: _markElect,
    _delete: _delete,
    _showReply: _showReply
  };
})();
