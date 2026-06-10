/* ============================================================
   群发消息管理模块
   ============================================================ */

(function() {

  var currentPage = 1;
  var massTypes = [];
  var massStatuses = [];

  // ============================================================
  // 渲染入口
  // ============================================================
  function render(container) {
    container.innerHTML = [
      '<div class="page-header">',
      '  <h2 class="page-title">群发消息</h2>',
      '</div>',
      '<div id="massStatsBar"></div>',
      '<div class="menu-toolbar">',
      '  <div class="menu-toolbar-left">',
      '    <button class="btn btn-primary" id="massCreateBtn">+ 新建群发</button>',
      '  </div>',
      '  <div class="menu-toolbar-right">',
      '    <button class="btn btn-outline btn-sm" id="massSpeedBtn">⚡ 速度设置</button>',
      '  </div>',
      '</div>',
      '<div class="card">',
      '  <div id="massTableContainer"><div class="loading"><div class="spinner"></div>加载中...</div></div>',
      '  <div class="pagination" id="massPagination"></div>',
      '</div>'
    ].join('\n');

    document.getElementById('massCreateBtn').addEventListener('click', showCreateWizard);
    document.getElementById('massSpeedBtn').addEventListener('click', showSpeedSettings);

    loadTypes();
    loadStatuses();
    loadStats();
    loadList();
  }

  // ============================================================
  // 加载辅助数据
  // ============================================================
  function loadTypes() {
    api.get('/wechat/mass/types').then(function(data) {
      // api.get 已返回 body.data
      massTypes = Array.isArray(data) ? data : [];
    }).catch(function() {});
  }

  function loadStatuses() {
    api.get('/wechat/mass/statuses').then(function(data) {
      // api.get 已返回 body.data
      massStatuses = Array.isArray(data) ? data : [];
    }).catch(function() {});
  }

  function getStatusLabel(val) {
    var found = massStatuses.find(function(s) { return String(s.value) === String(val); });
    return found ? found.label : '未知';
  }

  function getStatusBadge(val) {
    var map = {0:'badge-info',1:'badge-warning',2:'badge-success',3:'badge-danger',4:'badge'};
    return '<span class="badge ' + (map[val] || '') + '">' + Admin.escapeHtml(getStatusLabel(val)) + '</span>';
  }

  // ============================================================
  // 加载统计
  // ============================================================
  function loadStats() {
    api.get('/wechat/mass/statistics').then(function(s) {
      // api.get 已返回 body.data
      var el = document.getElementById('massStatsBar');
      el.innerHTML = [
        '<div class="stats-grid">',
        '  <div class="stats-item"><div class="stats-num primary">' + (s && s.total_count ? s.total_count : 0) + '</div><div class="stats-label">总记录</div></div>',
        '  <div class="stats-item"><div class="stats-num info">' + (s && s.pending_count ? s.pending_count : 0) + '</div><div class="stats-label">待发送</div></div>',
        '  <div class="stats-item"><div class="stats-num">' + (s && s.sent_count ? s.sent_count : 0) + '</div><div class="stats-label">已发送</div></div>',
        '  <div class="stats-item"><div class="stats-num warning">' + (s && s.failed_count ? s.failed_count : 0) + '</div><div class="stats-label">已失败</div></div>',
        '  <div class="stats-item"><div class="stats-num">' + (s && s.total_send_count ? s.total_send_count : 0) + '</div><div class="stats-label">发送人次</div></div>',
        '</div>'
      ].join('\n');
    }).catch(function() {});
  }

  // ============================================================
  // 加载列表
  // ============================================================
  function loadList() {
    var container = document.getElementById('massTableContainer');
    container.innerHTML = '<div class="loading"><div class="spinner"></div>加载中...</div>';

    api.get('/wechat/mass?page=' + currentPage + '&page_size=20').then(function(data) {
      // api.get 已返回 body.data
      var list = data && data.records ? data.records : (Array.isArray(data) ? data : []);
      var total = data && data.total ? data.total : (Array.isArray(data) ? data.length : 0);
      renderTable(container, list);

      var pages = Math.ceil(total / 20) || 1;
      Admin.renderPagination(document.getElementById('massPagination'), currentPage, pages, total, function(page) {
        currentPage = page;
        loadList();
      });
    }).catch(function() {
      container.innerHTML = '<div class="empty-state"><div class="empty-icon">❌</div><div class="empty-text">加载失败</div></div>';
    });
  }

  // ============================================================
  // 渲染表格
  // ============================================================
  function renderTable(container, data) {
    if (!data || data.length === 0) {
      container.innerHTML = '<div class="empty-state"><div class="empty-icon">📭</div><div class="empty-text">暂无群发记录</div></div>';
      return;
    }

    var columns = [
      { label: 'ID', field: 'id' },
      { label: '类型', render: function(r) {
        var icons = {text:'📝', image:'🖼', voice:'🎵', video:'🎬', news:'📰'};
        return (icons[r.msg_type] || '📄') + ' ' + (r.msg_type || '-');
      }},
      { label: '内容', render: function(r) {
        return Admin.escapeHtml((r.content || r.title || '').substring(0, 40));
      }},
      { label: '范围', render: function(r) {
        return r.send_to_all ? '全部用户' : (r.filter_tag_name || '标签');
      }},
      { label: '状态', render: function(r) { return getStatusBadge(r.status); }},
      { label: '成功/目标', render: function(r) {
        return '<span class="u-font-600">' + (r.send_count || 0) + '</span>/' + (r.total_count || 0);
      }},
      { label: '发送时间', render: function(r) {
        return Admin.formatTime(r.sent_at) || Admin.formatTime(r.created_at) || '-';
      }},
      { label: '操作', render: function(r) {
        var html = '<div class="table-actions">';
        if (r.status === 2 && r.msg_id) {
          html += '<button class="btn btn-text btn-sm danger mass-recall" data-msg-id="' + Admin.escapeHtml(r.msg_id) + '">撤回</button>';
        }
        html += '<button class="btn btn-text btn-sm" onclick="AdminModule._viewMass(' + r.id + ')">详情</button>';
        html += '</div>';
        return html;
      }}
    ];

    Admin.renderTable(container, columns, data);

    container.querySelectorAll('.mass-recall').forEach(function(el) {
      el.addEventListener('click', function() {
        recallMass(this.dataset.msgId);
      });
    });
  }

  // ============================================================
  // 创建群发向导
  // ============================================================
  var wizardState = { step: 1, data: {} };

  function showCreateWizard() {
    wizardState = { step: 1, data: { msg_type: 'text', send_to_all: true, tag_id: 0 } };
    renderWizard();
  }

  function renderWizard() {
    var step = wizardState.step;
    var stepNames = ['选择类型', '填写内容', '确认发送'];
    var stepsHtml = '';
    for (var i = 0; i < 3; i++) {
      var cls = 'wizard-step';
      if (i + 1 === step) cls += ' active';
      else if (i + 1 < step) cls += ' completed';
      stepsHtml += '<div class="' + cls + '"><span class="step-num">' + (i + 1) + '</span>' + stepNames[i] + '</div>';
    }

    var contentHtml = '';
    if (step === 1) {
      contentHtml = renderStep1();
    } else if (step === 2) {
      contentHtml = renderStep2();
    } else {
      contentHtml = renderStep3();
    }

    Admin.showModal({
      title: '新建群发消息',
      body: '<div class="wizard-steps">' + stepsHtml + '</div><div class="wizard-step-content">' + contentHtml + '</div>',
      confirmText: step < 3 ? '下一步' : '发送',
      cancelText: '取消',
      onConfirm: function() {
        if (step === 1) {
          if (!wizardState.data.msg_type) {
            Admin.showToast('请选择消息类型', 'warning');
            return;
          }
          wizardState.step = 2;
          renderWizard();
        } else if (step === 2) {
          if (wizardState.data.msg_type === 'text' && !wizardState.data.content) {
            Admin.showToast('请输入文本内容', 'warning');
            return;
          }
          wizardState.step = 3;
          renderWizard();
        } else {
          doCreateMass();
        }
      },
      onCancel: function() {
        if (step > 1) {
          wizardState.step--;
          renderWizard();
          return 'keep'; // keep modal open
        }
      }
    });
  }

  function renderStep1() {
    var types = massTypes.length > 0 ? massTypes : [
      {value:'text',label:'文本消息'},{value:'image',label:'图片消息'},
      {value:'voice',label:'语音消息'},{value:'video',label:'视频消息'},{value:'news',label:'图文消息'}
    ];
    var html = '<div class="u-mb-16"><label class="inline-label">选择消息类型</label></div>';
    html += '<div class="card-type-grid">';
    var icons = {text:'📝', image:'🖼', voice:'🎵', video:'🎬', news:'📰'};
    types.forEach(function(t) {
      var selected = t.value === (wizardState.data.msg_type || 'text') ? ' selected' : '';
      html += '<div class="card-type-item' + selected + '" data-value="' + t.value + '">';
      html += '<div class="card-type-icon">' + (icons[t.value] || '📄') + '</div>';
      html += '<div class="card-type-name">' + t.label + '</div>';
      html += '</div>';
    });
    html += '</div>';

    html += '<div class="u-mb-16"><label class="inline-label">发送范围</label></div>';
    html += '<div class="form-row">';
    html += '<div class="form-group"><label class="form-label">标签ID</label><input type="number" class="form-control" id="wizTagId" value="' + (wizardState.data.tag_id || 0) + '" placeholder="0=全部用户"></div>';
    html += '<div class="form-group"><label class="form-label">&nbsp;</label><label class="form-check-row"><input type="checkbox" id="wizSendAll" ' + (wizardState.data.send_to_all !== false ? 'checked' : '') + '> 发送给全部用户</label></div>';
    html += '</div>';

    return html;
  }

  function renderStep2() {
    var mt = wizardState.data.msg_type || 'text';
    var html = '<div class="u-mb-12"><span class="u-text-13 u-text-muted">消息类型：</span><strong>' + mt + '</strong></div>';

    if (mt === 'text') {
      html += '<div class="form-group"><label class="form-label">文本内容</label><textarea class="form-control" id="wizContent" rows="4" placeholder="请输入群发文本内容...">' + Admin.escapeHtml(wizardState.data.content || '') + '</textarea></div>';
      html += '<div class="u-text-12 u-text-muted u-mt-4">订阅号每天1条，服务号每月4条</div>';
    } else {
      html += '<div class="form-group"><label class="form-label">素材MediaID</label><input type="text" class="form-control" id="wizMediaId" value="' + Admin.escapeHtml(wizardState.data.media_id || '') + '" placeholder="素材的 MediaID"></div>';
      html += '<div class="form-group"><label class="form-label">标题（可选）</label><input type="text" class="form-control" id="wizTitle" value="' + Admin.escapeHtml(wizardState.data.title || '') + '"></div>';
      html += '<div class="form-group"><label class="form-label">描述（可选）</label><textarea class="form-control" id="wizDescription" rows="2">' + Admin.escapeHtml(wizardState.data.description || '') + '</textarea></div>';
      if (mt === 'video') {
        html += '<div class="form-group"><label class="form-label">缩略图MediaID</label><input type="text" class="form-control" id="wizThumbMediaId" value="' + Admin.escapeHtml(wizardState.data.thumb_media_id || '') + '"></div>';
      }
    }

    return html;
  }

  function renderStep3() {
    var d = wizardState.data;
    var html = '<div class="detail-label">📋 确认群发信息</div>';
    html += '<div class="info-grid">';
    html += '<div class="info-row"><span class="info-label">消息类型</span><span class="info-value">' + Admin.escapeHtml(d.msg_type || 'text') + '</span></div>';
    html += '<div class="info-row"><span class="info-label">发送范围</span><span class="info-value">' + (d.send_to_all ? '全部用户' : '标签ID: ' + (d.tag_id || 0)) + '</span></div>';
    html += '<div class="info-row u-grid-col-full"><span class="info-label">内容</span><span class="info-value">' + Admin.escapeHtml((d.content || d.media_id || '-').substring(0, 100)) + '</span></div>';
    html += '</div>';
    return html;
  }

  // ============================================================
  // 执行创建群发
  // ============================================================
  function doCreateMass() {
    // 收集向导数据
    wizardState.data.msg_type = document.querySelector('.card-type-item.selected') ?
      document.querySelector('.card-type-item.selected').dataset.value : (wizardState.data.msg_type || 'text');

    var tagIdEl = document.getElementById('wizTagId');
    if (tagIdEl) wizardState.data.tag_id = parseInt(tagIdEl.value) || 0;
    var sendAllEl = document.getElementById('wizSendAll');
    if (sendAllEl) wizardState.data.send_to_all = sendAllEl.checked;

    var contentEl = document.getElementById('wizContent');
    if (contentEl) wizardState.data.content = contentEl.value;
    var mediaIdEl = document.getElementById('wizMediaId');
    if (mediaIdEl) wizardState.data.media_id = mediaIdEl.value;
    var titleEl = document.getElementById('wizTitle');
    if (titleEl) wizardState.data.title = titleEl.value;
    var descEl = document.getElementById('wizDescription');
    if (descEl) wizardState.data.description = descEl.value;
    var thumbEl = document.getElementById('wizThumbMediaId');
    if (thumbEl) wizardState.data.thumb_media_id = thumbEl.value;

    var payload = {
      msg_type: wizardState.data.msg_type,
      send_to_all: wizardState.data.send_to_all,
      tag_id: wizardState.data.tag_id
    };
    if (wizardState.data.content) payload.content = wizardState.data.content;
    if (wizardState.data.media_id) payload.media_id = wizardState.data.media_id;
    if (wizardState.data.title) payload.title = wizardState.data.title;
    if (wizardState.data.description) payload.description = wizardState.data.description;
    if (wizardState.data.thumb_media_id) payload.thumb_media_id = wizardState.data.thumb_media_id;

    Admin.showToast('正在发送...', 'info');
    api.post('/wechat/mass', payload).then(function(resp) {
      if (resp && resp.code === 0) {
        Admin.showToast('群发创建成功');
        Admin.closeModal();
        loadList();
        loadStats();
      } else {
        Admin.showToast(resp && resp.message || '发送失败', 'error');
      }
    }).catch(function() { Admin.showToast('发送失败', 'error'); });
  }

  // ============================================================
  // 撤回群发
  // ============================================================
  function recallMass(msgId) {
    Admin.confirm({
      text: '确定要撤回该群发消息吗？<br><small>只能撤回已发送的消息</small>',
      confirmText: '撤回', danger: true,
      onOk: function() {
        api.del('/wechat/mass', { msg_id: msgId }).then(function(resp) {
          if (resp && resp.code === 0) {
            Admin.showToast('已撤回');
            loadList();
          } else { Admin.showToast(resp && resp.message || '撤回失败', 'error'); }
        }).catch(function() { Admin.showToast('撤回失败', 'error'); });
      }
    });
  }

  // ============================================================
  // 查看详情
  // ============================================================
  function viewMass(id) {
    api.get('/wechat/mass/' + id).then(function(data) {
      // api.get 已自动解包 body.data
      var r = data || {};
      var html = '<div class="info-grid">';
      html += '<div class="info-row"><span class="info-label">类型</span><span class="info-value">' + Admin.escapeHtml(r.msg_type || '-') + '</span></div>';
      html += '<div class="info-row"><span class="info-label">状态</span><span class="info-value">' + getStatusBadge(r.status) + '</span></div>';
      html += '<div class="info-row"><span class="info-label">范围</span><span class="info-value">' + (r.send_to_all ? '全部用户' : (r.filter_tag_name || '-')) + '</span></div>';
      html += '<div class="info-row"><span class="info-label">成功</span><span class="info-value">' + (r.send_count || 0) + '/' + (r.total_count || 0) + '</span></div>';
      html += '<div class="info-row u-grid-col-full"><span class="info-label">内容</span><span class="info-value">' + Admin.escapeHtml(r.content || r.title || '-') + '</span></div>';
      html += '<div class="info-row"><span class="info-label">微信ID</span><span class="info-value u-text-11">' + Admin.escapeHtml(r.msg_id || '-') + '</span></div>';
      if (r.error_msg) {
        html += '<div class="info-row u-grid-col-full"><span class="info-label">错误</span><span class="info-value u-text-danger">' + Admin.escapeHtml(r.error_msg) + '</span></div>';
      }
      html += '</div>';

      Admin.showModal({ title: '群发详情', body: html, confirmText: '关闭' });
    }).catch(function() { Admin.showToast('获取详情失败', 'error'); });
  }

  // ============================================================
  // 速度设置
  // ============================================================
  function showSpeedSettings() {
    Admin.showModal({
      title: '群发速度设置',
      body: '<div class="loading"><div class="spinner"></div>加载中...</div>',
      confirmText: '设置',
      onConfirm: function() {
        var selected = document.querySelector('.speed-option.selected');
        if (!selected) { Admin.showToast('请选择速度', 'warning'); return; }
        var speed = parseInt(selected.dataset.value);
        api.post('/wechat/mass/speed', { speed: speed }).then(function(resp) {
          if (resp && resp.code === 0) {
            Admin.showToast('速度设置成功');
            Admin.closeModal();
          } else { Admin.showToast(resp && resp.message || '设置失败', 'error'); }
        }).catch(function() { Admin.showToast('设置失败', 'error'); });
      }
    });

    api.get('/wechat/mass/speed').then(function(data) {
      // api.get 已自动解包 body.data
      var currentSpeed = data && data.speed ? data.speed : 2;
      var modalBody = document.querySelector('.modal .wizard-step-content, .modal .wizard-step-content');
      var bodyEl = document.querySelector('#modalDefaultBody');
      if (bodyEl) {
        var labels = ['即时发送（无限制）', '高速（10000/分钟）', '正常（1000/分钟）', '慢速（500/分钟）'];
        var vals = ['0', '1', '2', '3'];
        var html = '<div class="u-mb-16 u-text-13 u-text-muted">当前速度：' + labels[currentSpeed] + '（每月限修改4次）</div>';
        html += '<div class="speed-options">';
        for (var i = 0; i < 4; i++) {
          var sel = i === currentSpeed ? ' selected' : '';
          html += '<div class="speed-option' + sel + '" data-value="' + vals[i] + '"><div class="speed-value">' + vals[i] + '</div><div class="speed-label">' + labels[i] + '</div></div>';
        }
        html += '</div>';
        bodyEl.innerHTML = html;

        document.querySelectorAll('.speed-option').forEach(function(el) {
          el.addEventListener('click', function() {
            document.querySelectorAll('.speed-option').forEach(function(e) { e.classList.remove('selected'); });
            this.classList.add('selected');
          });
        });
      }
    }).catch(function() {});
  }

  // 暴露内部方法
  window.AdminModule = {
    render: render,
    _viewMass: viewMass
  };
})();
