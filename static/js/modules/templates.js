/* ============================================================
   模板消息管理模块
   ============================================================ */

(function() {

  var currentPage = 1;
  var localTemplates = [];
  var templateFields = [];

  // ============================================================
  // 渲染入口
  // ============================================================
  function render(container) {
    container.innerHTML = [
      '<div class="page-header">',
      '  <h2 class="page-title">模板消息</h2>',
      '</div>',

      // ============ 统计看板 ============
      '<div class="stats-row" style="display:grid;grid-template-columns:repeat(4,1fr);gap:12px;margin-bottom:16px;">',
      '  <div class="stat-card" style="background:#f0fdf4;border:1px solid #bbf7d0;border-radius:8px;padding:14px 16px;">',
      '    <div style="font-size:12px;color:#16a34a;">本地模板</div>',
      '    <div style="font-size:24px;font-weight:700;color:#15803d;margin-top:2px;" id="tmplStatLocal">-</div>',
      '  </div>',
      '  <div class="stat-card" style="background:#eff6ff;border:1px solid #bfdbfe;border-radius:8px;padding:14px 16px;">',
      '    <div style="font-size:12px;color:#2563eb;">微信模板</div>',
      '    <div style="font-size:24px;font-weight:700;color:#1d4ed8;margin-top:2px;" id="tmplStatWechat">-</div>',
      '  </div>',
      '  <div class="stat-card" style="background:#fffbeb;border:1px solid #fde68a;border-radius:8px;padding:14px 16px;">',
      '    <div style="font-size:12px;color:#d97706;">发送记录</div>',
      '    <div style="font-size:24px;font-weight:700;color:#b45309;margin-top:2px;" id="tmplStatSent">-</div>',
      '  </div>',
      '  <div class="stat-card" style="background:#f5f3ff;border:1px solid #ddd6fe;border-radius:8px;padding:14px 16px;cursor:pointer;" id="industryCard" title="点击修改行业">',
      '    <div style="font-size:12px;color:#7c3aed;">所属行业</div>',
      '    <div style="font-size:13px;font-weight:600;color:#6d28d9;margin-top:4px;" id="tmplStatIndustry">加载中...</div>',
      '  </div>',
      '</div>',

      // ============ 模板管理 ============
      '<div class="card u-mb-16">',
      '  <div class="table-toolbar">',
      '    <div class="search-box">',
      '      <input type="text" id="templateShortId" placeholder="模板短ID (如 TM00015)" class="form-control u-w-200">',
      '      <button class="btn btn-primary" id="templateAddBtn">添加模板</button>',
      '      <button class="btn btn-outline" id="templateSyncBtn">同步到本地</button>',
      '    </div>',
      '    <div class="u-flex-8">',
      '      <button class="btn btn-outline btn-sm" id="templateTabLocal">本地模板</button>',
      '      <button class="btn btn-outline btn-sm active" id="templateTabWechat">微信模板</button>',
      '      <button class="btn btn-outline btn-sm" id="templateTabAvailable">可用模板</button>',
      '    </div>',
      '  </div>',
      '  <div id="templateListContainer"><div class="loading"><div class="spinner"></div>加载中...</div></div>',
      '</div>',

      // ============ 发送模板消息 ============
      '<div class="menu-toolbar">',
      '  <h3 class="section-title-compact">发送模板消息</h3>',
      '</div>',
      '<div class="card">',
      '  <div class="form-row">',
      '    <div class="form-group">',
      '      <label class="form-label">接收者 OpenID</label>',
      '      <input type="text" class="form-control" id="sendTouser" placeholder="用户 OpenID">',
      '    </div>',
      '    <div class="form-group">',
      '      <label class="form-label">模板 ID</label>',
      '      <select class="form-control" id="sendTemplateId">',
      '        <option value="">请先加载本地模板</option>',
      '      </select>',
      '    </div>',
      '  </div>',
      '  <div class="form-group">',
      '    <label class="form-label">跳转URL（可选）</label>',
      '    <input type="text" class="form-control" id="sendUrl" placeholder="https://...">',
      '  </div>',
      '  <div class="form-row">',
      '    <div class="form-group">',
      '      <label class="form-label">小程序 AppID（可选）</label>',
      '      <input type="text" class="form-control" id="sendMiniAppid" placeholder="跳转小程序的 AppID">',
      '    </div>',
      '    <div class="form-group">',
      '      <label class="form-label">小程序页面路径（可选）</label>',
      '      <input type="text" class="form-control" id="sendMiniPagepath" placeholder="跳转小程序的页面路径">',
      '    </div>',
      '  </div>',
      '  <div class="form-group">',
      '    <label class="form-label">模板数据</label>',
      '    <div id="templateDataFields" class="template-fields">',
      '      <div class="template-field-row">',
      '        <input type="text" class="field-key" placeholder="字段名 (如 keyword1)">',
      '        <input type="text" class="field-value" placeholder="字段值">',
      '        <input type="text" class="field-color field-color-input" placeholder="颜色 (可选)">',
      '        <button class="btn btn-text btn-sm remove-field">✕</button>',
      '      </div>',
      '    </div>',
      '    <button class="btn btn-outline btn-sm" id="addFieldBtn">+ 添加字段</button>',
      '  </div>',
      '  <div class="u-flex-8 u-mt-12">',
      '    <button class="btn btn-primary" id="sendTemplateBtn">发送</button>',
      '    <button class="btn btn-outline" id="batchSendBtn" style="margin-left:8px;">批量发送</button>',
      '  </div>',
      '  <div id="sendResult" class="u-mt-12"></div>',
      '</div>',

      // ============ 发送历史 ============
      '<div class="menu-toolbar u-mt-24">',
      '  <h3 class="section-title-compact">发送历史</h3>',
      '</div>',
      '<div class="card">',
      '  <div id="historyContainer"><div class="loading"><div class="spinner"></div>加载中...</div></div>',
      '  <div class="pagination" id="historyPagination"></div>',
      '</div>'
    ].join('\n');

    // 初始化事件
    document.getElementById('templateAddBtn').addEventListener('click', addTemplate);
    document.getElementById('templateSyncBtn').addEventListener('click', syncTemplates);
    document.getElementById('templateTabLocal').addEventListener('click', function() {
      this.classList.add('active');
      document.getElementById('templateTabWechat').classList.remove('active');
      document.getElementById('templateTabAvailable').classList.remove('active');
      loadTemplateList('local');
    });
    document.getElementById('templateTabWechat').addEventListener('click', function() {
      this.classList.add('active');
      document.getElementById('templateTabLocal').classList.remove('active');
      document.getElementById('templateTabAvailable').classList.remove('active');
      loadTemplateList('wechat');
    });
    document.getElementById('templateTabAvailable').addEventListener('click', function() {
      this.classList.add('active');
      document.getElementById('templateTabLocal').classList.remove('active');
      document.getElementById('templateTabWechat').classList.remove('active');
      loadTemplateList('available');
    });
    document.getElementById('addFieldBtn').addEventListener('click', addFieldRow);
    document.getElementById('sendTemplateBtn').addEventListener('click', sendTemplate);
    document.getElementById('batchSendBtn').addEventListener('click', showBatchSendModal);
    document.getElementById('industryCard').addEventListener('click', showIndustryModal);

    // 移除初始行的删除按钮
    var firstRemove = document.querySelector('#templateDataFields .remove-field');
    if (firstRemove) firstRemove.addEventListener('click', function() { this.closest('.template-field-row').remove(); });

    // 加载数据
    loadIndustry();
    loadTemplateList('wechat');
    loadLocalTemplatesForSelect();
    loadHistory();
  }

  // ============================================================
  // 统计看板
  // ============================================================
  function updateStats() {
    // 本地模板数
    document.getElementById('tmplStatLocal').textContent = localTemplates.length;

    // 发送记录数（在 loadHistory 中更新）
  }

  // ============================================================
  // 行业管理（统计看板点击触发）
  // ============================================================
  function loadIndustry() {
    api.get('/wechat/template/industry').then(function(data) {
      var display = '';
      if (data && data.primary_industry) {
        display = (data.primary_industry.first_class || '') + ' / ' + (data.primary_industry.second_class || '');
        if (data.secondary_industry) {
          display += ' | ' + (data.secondary_industry.first_class || '') + ' / ' + (data.secondary_industry.second_class || '');
        }
        document.getElementById('tmplStatIndustry').textContent = display;
        document.getElementById('tmplStatIndustry').title = display;
      } else {
        document.getElementById('tmplStatIndustry').textContent = '未设置，点击设置';
      }
    }).catch(function() {
      document.getElementById('tmplStatIndustry').textContent = '未设置，点击设置';
    });
  }

  function showIndustryModal() {
    Admin.showModal({
      title: '设置所属行业',
      body: '<div class="form-group">' +
        '<label class="form-label">主行业 ID</label>' +
        '<input type="text" class="form-control" id="industryId1" placeholder="如 1">' +
        '</div>' +
        '<div class="form-group" style="margin-top:8px;">' +
        '<label class="form-label">副行业 ID</label>' +
        '<input type="text" class="form-control" id="industryId2" placeholder="如 4">' +
        '</div>' +
        '<div style="font-size:12px;color:#999;margin-top:8px;">' +
        '行业编码参考：<a href="https://developers.weixin.qq.com/doc/offiaccount/Message_Management/Template_Message_Interface.html#%E9%99%84%E5%BD%951%EF%BC%9A%E8%A1%8C%E4%B8%9A%E5%88%86%E7%B1%BB%E7%A0%81" target="_blank">微信行业分类文档</a>' +
        '</div>',
      confirmText: '保存',
      onConfirm: function() {
        var id1 = document.getElementById('industryId1').value.trim();
        var id2 = document.getElementById('industryId2').value.trim();
        if (!id1 || !id2) {
          Admin.showToast('请输入行业ID', 'warning');
          return;
        }
        api.post('/wechat/template/industry', { industry_id1: id1, industry_id2: id2 }).then(function() {
          Admin.showToast('行业设置成功');
          Admin.closeModal();
          loadIndustry();
        }).catch(function(err) {
          Admin.showToast(err && err.message ? err.message : '设置失败', 'error');
        });
      }
    });
  }

  // ============================================================
  // 加载模板列表
  // ============================================================
  function loadTemplateList(source) {
    var container = document.getElementById('templateListContainer');
    container.innerHTML = '<div class="loading"><div class="spinner"></div>加载中...</div>';

    var url = source === 'local' ? '/wechat/templates/local'
      : source === 'available' ? '/wechat/templates/available'
      : '/wechat/templates';

    api.get(url).then(function(data) {
      var list = [];
      if (source === 'local' && Array.isArray(data)) {
        list = data;
        localTemplates = data;
        document.getElementById('tmplStatLocal').textContent = list.length;
      } else if (source === 'wechat' && data && data.template_list) {
        list = data.template_list;
        document.getElementById('tmplStatWechat').textContent = list.length;
      } else if (source === 'available' && Array.isArray(data)) {
        list = data;
      } else if (Array.isArray(data)) {
        list = data;
      }
      renderTemplateList(container, list, source);
    }).catch(function() {
      container.innerHTML = '<div class="empty-state"><div class="empty-icon">❌</div><div class="empty-text">加载失败</div></div>';
    });
  }

  function renderTemplateList(container, list, source) {
    if (!list || list.length === 0) {
      container.innerHTML = '<div class="empty-state"><div class="empty-icon">📭</div><div class="empty-text">暂无模板</div></div>';
      return;
    }

    var columns = [
      { label: '模板ID', field: 'template_id' },
      { label: '标题', field: 'title' },
      { label: '行业', render: function(r) {
        return Admin.escapeHtml((r.primary_industry || '') + ' / ' + (r.deputy_industry || ''));
      }},
      { label: '操作', render: function(r) {
        var html = '<div class="table-actions">';
        if (source === 'local') {
          html += '<button class="btn btn-text btn-sm tmpl-use" data-id="' + Admin.escapeHtml(r.template_id) + '">使用</button>';
        }
        html += '<button class="btn btn-text btn-sm danger tmpl-delete" data-id="' + Admin.escapeHtml(r.template_id) + '" data-title="' + Admin.escapeHtml(r.title || r.template_id) + '">删除</button>';
        html += '</div>';
        return html;
      }}
    ];

    // 可用模板额外显示模板字段
    if (source === 'available') {
      columns.splice(3, 0, { label: '模板字段', render: function(r) {
        var content = r.content || '';
        return '<span style="font-size:12px;color:#666;white-space:pre-wrap;">' + Admin.escapeHtml(content.substring(0, 120) + (content.length > 120 ? '...' : '')) + '</span>';
      }});
    }

    Admin.renderTable(container, columns, list);

    container.querySelectorAll('.tmpl-use').forEach(function(el) {
      el.addEventListener('click', function() {
        var tid = this.dataset.id;
        document.getElementById('sendTemplateId').value = tid;
        document.getElementById('sendTemplateId').dispatchEvent(new Event('change'));
        Admin.showToast('已选择模板: ' + tid);
      });
    });
    container.querySelectorAll('.tmpl-delete').forEach(function(el) {
      el.addEventListener('click', function() {
        var tid = this.dataset.id;
        var title = this.dataset.title;
        deleteTemplate(tid, title);
      });
    });
  }

  // ============================================================
  // 加载本地模板到发送下拉框
  // ============================================================
  function loadLocalTemplatesForSelect() {
    api.get('/wechat/templates/local').then(function(list) {
      localTemplates = Array.isArray(list) ? list : [];
      var sel = document.getElementById('sendTemplateId');
      sel.innerHTML = '<option value="">选择模板...</option>';
      (Array.isArray(list) ? list : []).forEach(function(t) {
        sel.innerHTML += '<option value="' + Admin.escapeHtml(t.template_id) + '">' + Admin.escapeHtml(t.title || t.template_id) + '</option>';
      });
      document.getElementById('tmplStatLocal').textContent = localTemplates.length;
    }).catch(function() {});
  }

  // ============================================================
  // 添加模板
  // ============================================================
  function addTemplate() {
    var shortId = document.getElementById('templateShortId').value.trim();
    if (!shortId) {
      Admin.showToast('请输入模板短ID', 'warning');
      return;
    }
    api.post('/wechat/templates', { short_id: shortId }).then(function() {
      Admin.showToast('模板添加成功');
      document.getElementById('templateShortId').value = '';
      loadTemplateList('local');
      loadLocalTemplatesForSelect();
    }).catch(function(err) {
      Admin.showToast(err && err.message ? err.message : '添加失败', 'error');
    });
  }

  // ============================================================
  // 同步模板
  // ============================================================
  function syncTemplates() {
    Admin.confirm({
      text: '从微信同步模板到本地数据库？',
      confirmText: '同步',
      onOk: function() {
        api.post('/wechat/templates/sync').then(function(resp) {
          var synced = resp && resp.synced ? resp.synced : 0;
          Admin.showToast('同步完成，共 ' + synced + ' 个模板');
          loadTemplateList('local');
          loadLocalTemplatesForSelect();
        }).catch(function(err) {
          Admin.showToast(err && err.message ? err.message : '同步失败', 'error');
        });
      }
    });
  }

  // ============================================================
  // 删除模板
  // ============================================================
  function deleteTemplate(templateId, title) {
    Admin.confirm({
      text: '确定要删除模板「' + Admin.escapeHtml(title) + '」吗？',
      confirmText: '删除',
      danger: true,
      onOk: function() {
        api.del('/wechat/templates/' + templateId).then(function() {
          Admin.showToast('模板已删除');
          loadTemplateList('local');
          loadLocalTemplatesForSelect();
        }).catch(function(err) {
          Admin.showToast(err && err.message ? err.message : '删除失败', 'error');
        });
      }
    });
  }

  // ============================================================
  // 模板数据字段行
  // ============================================================
  function addFieldRow() {
    var container = document.getElementById('templateDataFields');
    var row = document.createElement('div');
    row.className = 'template-field-row';
    row.innerHTML = [
      '<input type="text" class="field-key" placeholder="字段名 (如 keyword1)">',
      '<input type="text" class="field-value" placeholder="字段值">',
      '<input type="text" class="field-color field-color-input" placeholder="颜色 (可选)">',
      '<button class="btn btn-text btn-sm remove-field">✕</button>'
    ].join('\n');
    row.querySelector('.remove-field').addEventListener('click', function() {
      row.remove();
    });
    container.appendChild(row);
  }

  function removeField(btn) {
    var row = btn.closest('.template-field-row');
    if (row) row.remove();
  }

  // ============================================================
  // 收集模板数据字段
  // ============================================================
  function collectTemplateData() {
    var data = {};
    var rows = document.querySelectorAll('#templateDataFields .template-field-row');
    var hasData = false;
    rows.forEach(function(row) {
      var key = row.querySelector('.field-key').value.trim();
      var value = row.querySelector('.field-value').value.trim();
      var color = row.querySelector('.field-color').value.trim();
      if (key && value) {
        data[key] = { value: value };
        if (color) data[key].color = color;
        hasData = true;
      }
    });
    return hasData ? data : {};
  }

  // ============================================================
  // 发送模板消息
  // ============================================================
  function sendTemplate() {
    var touser = document.getElementById('sendTouser').value.trim();
    var templateId = document.getElementById('sendTemplateId').value;
    var url = document.getElementById('sendUrl').value.trim();
    var miniAppid = document.getElementById('sendMiniAppid').value.trim();
    var miniPagepath = document.getElementById('sendMiniPagepath').value.trim();

    if (!touser) {
      Admin.showToast('请输入接收者 OpenID', 'warning');
      return;
    }
    if (!templateId) {
      Admin.showToast('请选择模板', 'warning');
      return;
    }

    var data = collectTemplateData();

    var payload = {
      touser: touser,
      template_id: templateId,
      url: url || undefined,
      data: data
    };

    if (miniAppid) {
      payload.miniprogram = { appid: miniAppid, pagepath: miniPagepath || undefined };
    }

    api.post('/wechat/template/send', payload).then(function(resp) {
      var resultEl = document.getElementById('sendResult');
      var msgId = String(resp || '');
      resultEl.innerHTML = '<div class="test-result-box"><div class="result-label">✅ 发送成功</div><div class="result-value">消息ID: ' + Admin.escapeHtml(msgId) + '</div></div>';
      Admin.showToast('模板消息已发送');
      loadHistory();
    }).catch(function(err) {
      document.getElementById('sendResult').innerHTML = '<div class="test-result-box"><div class="result-label">❌ 发送失败</div><div class="result-value">' + Admin.escapeHtml(err && err.message || '未知错误') + '</div></div>';
      Admin.showToast('发送失败', 'error');
    });
  }

  // ============================================================
  // 批量发送弹窗
  // ============================================================
  function showBatchSendModal() {
    Admin.showModal({
      title: '批量发送模板消息',
      body: '<div class="form-group">' +
        '<label class="form-label">模板 ID</label>' +
        '<select class="form-control" id="batchTemplateId">' +
        '  <option value="">选择模板...</option>' +
        (localTemplates.map(function(t) {
          return '<option value="' + Admin.escapeHtml(t.template_id) + '">' + Admin.escapeHtml(t.title || t.template_id) + '</option>';
        }).join('')) +
        '</select>' +
        '</div>' +
        '<div class="form-group" style="margin-top:8px;">' +
        '<label class="form-label">用户 OpenID 列表</label>' +
        '<textarea class="form-control" id="batchTousers" rows="5" placeholder="每行一个 OpenID，最多1000个"></textarea>' +
        '</div>' +
        '<div class="form-group" style="margin-top:8px;">' +
        '<label class="form-label">跳转URL（可选）</label>' +
        '<input type="text" class="form-control" id="batchUrl" placeholder="https://...">' +
        '</div>' +
        '<div style="font-size:12px;color:#999;margin-top:4px;">' +
        '批量发送使用 MQ 异步发送，发送后可在下方查看实时进度。' +
        '</div>' +
        '<div id="batchProgress" class="u-mt-12" style="display:none;"></div>',
      confirmText: '开始发送',
      onConfirm: function() {
        doBatchSend();
      }
    });
  }

  function doBatchSend() {
    var templateId = document.getElementById('batchTemplateId').value;
    var tousersText = document.getElementById('batchTousers').value.trim();
    var url = document.getElementById('batchUrl').value.trim();

    if (!templateId) {
      Admin.showToast('请选择模板', 'warning');
      return;
    }
    if (!tousersText) {
      Admin.showToast('请输入用户 OpenID 列表', 'warning');
      return;
    }

    var tousers = tousersText.split('\n').map(function(s) { return s.trim(); }).filter(function(s) { return s; });
    if (tousers.length === 0) {
      Admin.showToast('请输入有效的 OpenID', 'warning');
      return;
    }
    if (tousers.length > 1000) {
      Admin.showToast('最多支持1000个用户', 'warning');
      return;
    }

    var payload = {
      tousers: tousers,
      template_id: templateId,
      url: url || undefined,
      data: {}
    };

    api.post('/wechat/template/send/batch', payload).then(function(resp) {
      Admin.closeModal();
      var batchId = resp && resp.batch_id || '';
      Admin.showToast('已投递 ' + (resp && resp.published || 0) + '/' + tousers.length + ' 条消息到队列');
      showBatchProgress(batchId, resp);
    }).catch(function(err) {
      Admin.showToast(err && err.message ? err.message : '批量发送失败', 'error');
    });
  }

  // ============================================================
  // 批量发送进度展示
  // ============================================================
  var batchProgressTimer = null;

  function showBatchProgress(batchId, initialResp) {
    var html = '<div class="card u-mt-12" style="padding:16px;">' +
      '<div style="font-weight:600;margin-bottom:8px;">📨 批量发送进度</div>' +
      '<div class="u-flex-8 u-mb-8">' +
      '  <span style="font-size:13px;">批次: ' + Admin.escapeHtml(batchId) + '</span>' +
      '</div>' +
      '  <div class="progress-bar-container" style="height:20px;background:#eee;border-radius:10px;overflow:hidden;margin-bottom:8px;">' +
      '    <div class="progress-bar-fill" id="batchProgressFill" style="height:100%;width:0%;background:linear-gradient(90deg,#4CAF50,#8BC34A);border-radius:10px;transition:width 0.5s;"></div>' +
      '  </div>' +
      '  <div class="u-flex-8" style="font-size:13px;color:#666;">' +
      '    <span id="batchProgressText">准备中...</span>' +
      '  </div>' +
      '</div>';

    var resultEl = document.getElementById('sendResult');
    resultEl.innerHTML = html;

    if (batchProgressTimer) clearInterval(batchProgressTimer);
    batchProgressTimer = setInterval(function() {
      api.get('/wechat/template/send/batch/' + batchId + '/progress').then(function(progress) {
        if (!progress) {
          clearInterval(batchProgressTimer);
          batchProgressTimer = null;
          return;
        }
        updateProgressUI(progress);
        if (progress.status === 'completed' || progress.pending <= 0) {
          clearInterval(batchProgressTimer);
          batchProgressTimer = null;
          loadHistory();
        }
      }).catch(function() {
        clearInterval(batchProgressTimer);
        batchProgressTimer = null;
      });
    }, 2000);
  }

  function updateProgressUI(progress) {
    var fill = document.getElementById('batchProgressFill');
    var text = document.getElementById('batchProgressText');
    if (!fill || !text) return;

    var total = progress.total || 0;
    var sent = progress.sent || 0;
    var failed = progress.failed || 0;
    var pending = progress.pending || 0;
    var pct = total > 0 ? Math.round((sent + failed) / total * 100) : 0;

    fill.style.width = pct + '%';
    text.innerHTML = '已发送: ' + sent + ' | 失败: ' + failed + ' | 等待: ' + pending + ' | 总数: ' + total +
      ' <span style="margin-left:8px;color:' + (progress.status === 'completed' ? '#4CAF50' : '#2196F3') + ';">' +
      (progress.status === 'completed' ? '✅ 已完成' : '⏳ 处理中') + '</span>';
  }

  // ============================================================
  // 加载发送历史 + 更新统计
  // ============================================================
  function loadHistory() {
    var container = document.getElementById('historyContainer');
    container.innerHTML = '<div class="loading"><div class="spinner"></div>加载中...</div>';

    api.get('/wechat/template/messages', { page: currentPage, page_size: 20 }).then(function(data) {
      var list = data && data.list ? data.list : (Array.isArray(data) ? data : []);
      var total = data && data.total ? data.total : (Array.isArray(data) ? data.length : 0);

      // 更新发送记录统计
      document.getElementById('tmplStatSent').textContent = total;

      var columns = [
        { label: 'OpenID', render: function(r) { return Admin.escapeHtml((r.openid || '').substring(0, 20) + '...'); }},
        { label: '模板ID', render: function(r) { return Admin.escapeHtml((r.template_id || '').substring(0, 15) + '...'); }},
        { label: '消息ID', render: function(r) { return Admin.escapeHtml((r.template_msg_id || '-').substring(0, 15)); }},
        { label: '状态', render: function(r) {
          var map = {0:'待发送',1:'已发送',2:'已失败'};
          var cls = ['badge-info','badge-success','badge-danger'][r.status] || '';
          return '<span class="badge ' + cls + '">' + (map[r.status] || '未知') + '</span>';
        }},
        { label: '错误', render: function(r) {
          return r.errcode ? Admin.escapeHtml(r.errmsg || '') : '-';
        }},
        { label: '发送时间', render: function(r) { return Admin.formatTime(r.send_time) || '-'; }}
      ];
      Admin.renderTable(container, columns, list);

      var pages = Math.ceil(total / 20) || 1;
      Admin.renderPagination(document.getElementById('historyPagination'), currentPage, pages, total, function(page) {
        currentPage = page;
        loadHistory();
      });
    }).catch(function() {
      container.innerHTML = '<div class="empty-state"><div class="empty-icon">❌</div><div class="empty-text">加载失败</div></div>';
    });
  }

  // ============================================================
  // 注册模块
  // ============================================================
  window.AdminModule = {
    render: render,
    _removeField: removeField,
    cleanup: function() {
      if (batchProgressTimer) {
        clearInterval(batchProgressTimer);
        batchProgressTimer = null;
      }
    }
  };
})();
