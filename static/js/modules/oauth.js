/* ============================================================
   OAuth 授权管理模块（v2）
   - 统计卡片展示活跃/过期/今日数据
   - 一键复制 URL & Token
   - 授权 URL 展示 QR Code
   - 引导式完整授权流程
   ============================================================ */
(function() {
  'use strict';

  // ============================================================
  // 状态
  // ============================================================
  var statesPage = 1;
  var statesPageSize = 20;

  // ============================================================
  // 工具函数
  // ============================================================
  function copyToClipboard(text, label) {
    if (!navigator.clipboard) {
      var ta = document.createElement('textarea');
      ta.value = text;
      ta.style.position = 'fixed';
      ta.style.left = '-9999px';
      document.body.appendChild(ta);
      ta.select();
      try { document.execCommand('copy'); Admin.showToast((label || '内容') + ' 已复制'); }
      catch (e) { Admin.showToast('复制失败，请手动选择', 'error'); }
      document.body.removeChild(ta);
      return;
    }
    navigator.clipboard.writeText(text).then(function() {
      Admin.showToast((label || '内容') + ' 已复制');
    }).catch(function() { Admin.showToast('复制失败', 'error'); });
  }

  function qrCodeHtml(url, size) {
    size = size || 180;
    var encoded = encodeURIComponent(url);
    return '<img src="https://api.qrserver.com/v1/create-qr-code/?size=' + size + 'x' + size + '&data=' + encoded +
      '" alt="QR" class="oauth-qr-img" style="width:' + size + 'px;height:' + size + 'px;border-radius:8px;">';
  }

  // ============================================================
  // 主渲染入口
  // ============================================================
  function render(container, route) {
    container.innerHTML =
      '<div class="page-header">' +
        '<div class="page-title">OAuth 授权</div>' +
        '<div class="page-desc">微信公众号网页授权管理 — OAuth 2.0</div>' +
      '</div>' +
      '<div class="stats-grid" id="oauthStats"></div>' +
      '<div id="oauthContent"></div>';

    refreshStats();
    renderContent();
  }

  // ============================================================
  // 统计卡片（计算活跃/过期/今日）
  // ============================================================
  function refreshStats() {
    var el = document.getElementById('oauthStats');
    if (!el) return;
    el.innerHTML = '<div class="loading"><div class="spinner"></div>加载中...</div>';

    api.get('/wechat/oauth/states', { page: 1, page_size: 1000 }).then(function(data) {
      var list = data.list || [];
      var total = data.total || 0;
      var now = new Date();
      var todayStart = new Date(now.getFullYear(), now.getMonth(), now.getDate());
      var active = 0, expired = 0, today = 0;

      list.forEach(function(item) {
        if (item.expires_at) {
          (new Date(item.expires_at) < now ? expired++ : active++);
        }
        if (item.created_at && new Date(item.created_at) >= todayStart) today++;
      });

      el.innerHTML =
        '<div class="stats-item">' +
          '<div class="stats-num primary">' + total + '</div>' +
          '<div class="stats-label">授权状态总计</div>' +
        '</div>' +
        '<div class="stats-item">' +
          '<div class="stats-num success">' + active + '</div>' +
          '<div class="stats-label">活跃授权</div>' +
        '</div>' +
        '<div class="stats-item">' +
          '<div class="stats-num warning">' + expired + '</div>' +
          '<div class="stats-label">已过期</div>' +
        '</div>' +
        '<div class="stats-item">' +
          '<div class="stats-num info">' + today + '</div>' +
          '<div class="stats-label">今日授权</div>' +
        '</div>';
    }).catch(function() {
      el.innerHTML = '<div class="empty-state"><div class="empty-icon">⚠️</div><div class="empty-text">统计数据加载失败</div></div>';
    });
  }

  // ============================================================
  // 渲染内容区域（折叠面板）
  // ============================================================
  function renderContent() {
    var el = document.getElementById('oauthContent');
    if (!el) return;
    el.innerHTML = '';

    // 面板 1：授权状态列表（默认展开）
    el.innerHTML += buildSectionHtml('授权状态列表', true,
      '<div class="pay-query-row u-mb-12">' +
        '<input class="form-control u-maxw-260" id="oauthStateSearch" placeholder="输入 State 值查询">' +
        '<button class="btn btn-primary" id="btnStateSearch">查询</button>' +
      '</div>' +
      '<div id="oauthStateDetailResult"></div>' +
      '<div id="oauthStatesTable" class="u-mt-12"></div>' +
      '<div class="pagination" id="oauthStatesPagination"></div>'
    );

    // 面板 2：清理过期状态
    el.innerHTML += buildSectionHtml('清理过期状态', false,
      '<div class="pay-query-row">' +
        '<button class="btn btn-danger" id="btnCleanupStates">清理过期授权状态</button>' +
      '</div>' +
      '<div id="oauthCleanupResult" class="u-mt-12"></div>'
    );

    // 面板 3：生成授权 URL
    el.innerHTML += buildSectionHtml('生成授权 URL', false,
      '<div class="form-row">' +
        '<div class="form-group"><label>Redirect URI</label><input class="form-control" id="oauthUrlRedirect" placeholder="请填写回调地址"></div>' +
        '<div class="form-group"><label>Scope</label><select class="form-control" id="oauthUrlScope">' +
          '<option value="snsapi_userinfo">snsapi_userinfo（用户信息授权）</option>' +
          '<option value="snsapi_base">snsapi_base（静默授权）</option>' +
        '</select></div>' +
      '</div>' +
      '<div class="form-group"><label>State（留空自动生成）</label><input class="form-control" id="oauthUrlState" placeholder="自定义 state，用于防止 CSRF"></div>' +
      '<button class="btn btn-primary" id="btnGenerateAuthUrl">生成授权 URL</button>' +
      '<div id="oauthUrlResult" class="u-mt-12"></div>'
    );

    // 面板 4：生成 PC 登录 URL
    el.innerHTML += buildSectionHtml('生成 PC 登录 URL', false,
      '<div class="form-group"><label>Redirect URI</label><input class="form-control" id="oauthPcRedirect" placeholder="请填写扫码后回调地址"></div>' +
      '<button class="btn btn-primary" id="btnGeneratePCLoginUrl">生成 PC 登录 URL</button>' +
      '<div id="oauthPcResult" class="u-mt-12"></div>'
    );

    // 面板 5：Token 操作
    el.innerHTML += buildSectionHtml('Token 操作', false,
      '<div class="u-mb-16"><strong>① 获取 Access Token</strong></div>' +
      '<div class="pay-query-row u-mb-12">' +
        '<input class="form-control u-maxw-320" id="oauthTokenCode" placeholder="输入授权 code">' +
        '<button class="btn btn-primary" id="btnGetAccessToken">获取</button>' +
      '</div>' +
      '<div id="oauthTokenResult" class="u-mb-16"></div>' +

      '<hr class="divider">' +
      '<div class="u-mb-16"><strong>② 刷新 Token</strong></div>' +
      '<div class="pay-query-row u-mb-12">' +
        '<input class="form-control u-maxw-320" id="oauthRefreshToken" placeholder="输入 refresh_token">' +
        '<button class="btn btn-primary" id="btnRefreshToken">刷新</button>' +
      '</div>' +
      '<div id="oauthRefreshResult" class="u-mb-16"></div>' +

      '<hr class="divider">' +
      '<div class="u-mb-16"><strong>③ 校验 Token</strong></div>' +
      '<div class="form-row u-mb-12">' +
        '<input class="form-control" id="oauthCheckToken" placeholder="输入 access_token">' +
        '<input class="form-control" id="oauthCheckOpenid" placeholder="输入 openid">' +
      '</div>' +
      '<button class="btn btn-primary" id="btnCheckToken">校验</button>' +
      '<div id="oauthCheckResult" class="u-mt-12"></div>'
    );

    // 面板 6：获取用户信息
    el.innerHTML += buildSectionHtml('获取用户信息', false,
      '<div class="form-row u-mb-12">' +
        '<input class="form-control" id="oauthUserInfoToken" placeholder="输入 access_token">' +
        '<input class="form-control" id="oauthUserInfoOpenid" placeholder="输入 openid">' +
      '</div>' +
      '<button class="btn btn-primary" id="btnGetUserInfo">获取用户信息</button>' +
      '<div id="oauthUserInfoResult" class="u-mt-12"></div>'
    );

    // 面板 7：完整授权流程（引导式）
    el.innerHTML += buildSectionHtml('完整授权流程（引导式）', false,
      '<div class="oauth-flow-steps">' +
        '<div class="oauth-flow-step">' +
          '<div class="oauth-flow-step-num">1</div>' +
          '<div class="oauth-flow-step-body">' +
            '<div class="oauth-flow-step-title">生成授权 URL</div>' +
            '<div class="form-row u-mb-8">' +
              '<input class="form-control u-maxw-260" id="oauthFlowRedirect" placeholder="输入回调地址（可选）">' +
            '</div>' +
            '<button class="btn btn-primary btn-sm" id="btnFlowStep1">生成 URL</button>' +
            '<div id="oauthFlowStep1Result"></div>' +
          '</div>' +
        '</div>' +
        '<div class="oauth-flow-step">' +
          '<div class="oauth-flow-step-num">2</div>' +
          '<div class="oauth-flow-step-body">' +
            '<div class="oauth-flow-step-title">用户授权</div>' +
            '<p class="text-muted">用户浏览器访问上方 URL，授权后跳转至回调地址并携带 code 参数</p>' +
            '<div id="oauthFlowStep2Result"></div>' +
          '</div>' +
        '</div>' +
        '<div class="oauth-flow-step">' +
          '<div class="oauth-flow-step-num">3</div>' +
          '<div class="oauth-flow-step-body">' +
            '<div class="oauth-flow-step-title">获取 Token</div>' +
            '<div class="form-row u-mb-8">' +
              '<input class="form-control u-maxw-260" id="oauthFlowCode" placeholder="输入回调中的 code">' +
            '</div>' +
            '<button class="btn btn-primary btn-sm" id="btnFlowStep3">获取 Token</button>' +
            '<div id="oauthFlowStep3Result"></div>' +
          '</div>' +
        '</div>' +
      '</div>'
    );

    // 绑定事件 + 加载状态列表
    bindEvents();
    loadStates(1);
  }

  // ============================================================
  // 折叠面板构建
  // ============================================================
  function buildSectionHtml(title, open, bodyHtml) {
    return '<div class="pay-section">' +
      '<div class="pay-section-title" data-section="' + title + '">' +
      '<span>' + title + '</span>' +
      '<span class="pay-section-arrow' + (open ? ' open' : '') + '">\u25B6</span></div>' +
      '<div class="pay-section-body' + (open ? ' open' : '') + '">' + bodyHtml + '</div></div>';
  }

  // ============================================================
  // 折叠面板切换
  // ============================================================
  function _toggleSection(titleEl) {
    var body = titleEl.nextElementSibling;
    var arrow = titleEl.querySelector('.pay-section-arrow');
    if (body) {
      body.classList.toggle('open');
      if (arrow) arrow.classList.toggle('open');
    }
  }

  // ============================================================
  // 结果显示辅助
  // ============================================================
  function resultBoxHtml(label, detailHtml) {
    return '<div class="pay-result-box u-mt-8">' +
      '<div class="result-label">' + Admin.escapeHtml(label) + '</div>' +
      detailHtml + '</div>';
  }

  function detailRowHtml(label, value) {
    return '<div class="detail-row"><span class="detail-label">' + Admin.escapeHtml(label) + '</span>' +
      '<span class="detail-value">' + value + '</span></div>';
  }

  function copyBtnHtml(text, label) {
    return '<button class="btn btn-text btn-sm oauth-copy-btn" data-copy="' + encodeURIComponent(text) +
      '" data-label="' + encodeURIComponent(label || '内容') + '" title="复制">📋</button>';
  }

  function bindCopyButtons(container) {
    if (!container) return;
    container.querySelectorAll('.oauth-copy-btn').forEach(function(btn) {
      btn.addEventListener('click', function() {
        copyToClipboard(decodeURIComponent(this.dataset.copy || ''),
          decodeURIComponent(this.dataset.label || '内容'));
      });
    });
  }

  // ============================================================
  // 事件绑定（替代内联 onclick）
  // ============================================================
  function bindEvents() {
    document.getElementById('btnStateSearch')?.addEventListener('click', _getStateDetail);
    document.getElementById('btnCleanupStates')?.addEventListener('click', _doCleanupStates);
    document.getElementById('btnGenerateAuthUrl')?.addEventListener('click', _generateAuthUrl);
    document.getElementById('btnGeneratePCLoginUrl')?.addEventListener('click', _generatePCLoginUrl);
    document.getElementById('btnGetAccessToken')?.addEventListener('click', _getAccessToken);
    document.getElementById('btnRefreshToken')?.addEventListener('click', _refreshToken);
    document.getElementById('btnCheckToken')?.addEventListener('click', _checkToken);
    document.getElementById('btnGetUserInfo')?.addEventListener('click', _getUserInfo);
    document.getElementById('btnFlowStep1')?.addEventListener('click', _flowStep1);
    document.getElementById('btnFlowStep3')?.addEventListener('click', _flowStep3);

    // 折叠面板标题
    document.querySelectorAll('.pay-section-title').forEach(function(el) {
      el.addEventListener('click', function() { _toggleSection(this); });
    });

    // 键盘事件（Enter 触发）
    document.getElementById('oauthStateSearch')?.addEventListener('keydown', function(e) {
      if (e.key === 'Enter') _getStateDetail();
    });
    document.getElementById('oauthTokenCode')?.addEventListener('keydown', function(e) {
      if (e.key === 'Enter') _getAccessToken();
    });
    document.getElementById('oauthRefreshToken')?.addEventListener('keydown', function(e) {
      if (e.key === 'Enter') _refreshToken();
    });
    document.getElementById('oauthCheckToken')?.addEventListener('keydown', function(e) {
      if (e.key === 'Enter') _checkToken();
    });
    document.getElementById('oauthCheckOpenid')?.addEventListener('keydown', function(e) {
      if (e.key === 'Enter') _checkToken();
    });
    document.getElementById('oauthUserInfoToken')?.addEventListener('keydown', function(e) {
      if (e.key === 'Enter') _getUserInfo();
    });
    document.getElementById('oauthUserInfoOpenid')?.addEventListener('keydown', function(e) {
      if (e.key === 'Enter') _getUserInfo();
    });
  }

  // ============================================================
  // 授权状态列表（分页表格）
  // ============================================================
  function loadStates(page) {
    statesPage = page;
    var el = document.getElementById('oauthStatesTable');
    var paginationEl = document.getElementById('oauthStatesPagination');
    if (!el) return;
    el.innerHTML = '<div class="loading"><div class="spinner"></div>加载中...</div>';
    if (paginationEl) paginationEl.innerHTML = '';

    api.get('/wechat/oauth/states', { page: page, page_size: statesPageSize }).then(function(data) {
      var list = data.list || [];
      var total = data.total || 0;

      renderStatesTable(el, list);

      if (paginationEl) {
        var totalPages = Math.ceil(total / statesPageSize) || 1;
        Admin.renderPagination(paginationEl, page, totalPages, total, function(p) {
          loadStates(p);
        });
      }
    }).catch(function(err) {
      el.innerHTML = '<div class="empty-state"><div class="empty-icon">⚠️</div><div class="empty-text">' + Admin.escapeHtml(err.message || '加载失败') + '</div></div>';
      if (paginationEl) paginationEl.innerHTML = '';
    });
  }

  function renderStatesTable(el, list) {
    if (!list || list.length === 0) {
      el.innerHTML = '<div class="empty-state"><div class="empty-icon">📭</div><div class="empty-text">暂无授权状态记录</div></div>';
      return;
    }

    var html =
      '<table class="data-table">' +
        '<thead><tr>' +
          '<th>ID</th>' +
          '<th>State</th>' +
          '<th>Redirect URI</th>' +
          '<th>Scope</th>' +
          '<th>Code</th>' +
          '<th>OpenID</th>' +
          '<th>是否使用</th>' +
          '<th>过期时间</th>' +
          '<th>创建时间</th>' +
          '<th>操作</th>' +
        '</tr></thead><tbody>';

    list.forEach(function(item) {
      var codeStr = item.code ? item.code.substring(0, 8) + '...' : '-';
      var openidStr = item.openid ? item.openid.substring(0, 10) + '...' : '-';

      html += '<tr>' +
        '<td>' + item.id + '</td>' +
        '<td><code class="oauth-cell-code">' + Admin.escapeHtml(item.state || '-') + '</code></td>' +
        '<td class="oauth-cell-text" title="' + Admin.escapeHtml(item.redirect_uri || '') + '">' + Admin.escapeHtml(item.redirect_uri || '-') + '</td>' +
        '<td><span class="badge badge-info">' + Admin.escapeHtml(item.scope || '-') + '</span></td>' +
        '<td><code class="code-inline">' + Admin.escapeHtml(codeStr) + '</code></td>' +
        '<td><code class="code-inline">' + Admin.escapeHtml(openidStr) + '</code></td>' +
        '<td>' + (item.is_used ? '<span class="badge badge-success">已使用</span>' : '<span class="badge badge-warning">未使用</span>') + '</td>' +
        '<td class="oauth-cell-time">' + (item.expires_at ? Admin.formatTime(item.expires_at) : '-') + '</td>' +
        '<td class="oauth-cell-time">' + (item.created_at ? Admin.formatTime(item.created_at) : '-') + '</td>' +
        '<td>' +
          '<button class="btn btn-text btn-sm oauth-detail-btn" data-state="' + Admin.escapeHtml(item.state) + '">详情</button>' +
        '</td>' +
      '</tr>';
    });

    html += '</tbody></table>';
    el.innerHTML = html;

    // 绑定详情按钮事件
    el.querySelectorAll('.oauth-detail-btn').forEach(function(btn) {
      btn.addEventListener('click', function() {
        _getSingleState(this.dataset.state);
      });
    });
  }

  // ============================================================
  // 单个授权状态查询
  // ============================================================
  function _getStateDetail() {
    var input = document.getElementById('oauthStateSearch');
    var resultEl = document.getElementById('oauthStateDetailResult');
    if (!input || !resultEl) return;
    var state = input.value.trim();
    if (!state) {
      Admin.showToast('请输入 State 值', 'warning');
      return;
    }
    getSingleStateAndRender(state, resultEl);
  }

  function _getSingleState(state) {
    var resultEl = document.getElementById('oauthStateDetailResult');
    if (!resultEl) return;
    getSingleStateAndRender(state, resultEl);
  }

  function getSingleStateAndRender(state, resultEl) {
    resultEl.innerHTML = '<div class="loading u-p-12"><div class="spinner"></div>查询中...</div>';

    api.get('/wechat/oauth/state/' + encodeURIComponent(state)).then(function(data) {
      if (!data) {
        resultEl.innerHTML = '<div class="result-text">未找到该授权状态</div>';
        return;
      }
      renderStateDetail(resultEl, data);
    }).catch(function(err) {
      resultEl.innerHTML = '<div class="result-error">' + Admin.escapeHtml(err.message || '查询失败') + '</div>';
    });
  }

  function renderStateDetail(el, data) {
    el.innerHTML = resultBoxHtml('授权状态详情',
      detailRowHtml('ID', String(data.id)) +
      detailRowHtml('State', '<code>' + Admin.escapeHtml(data.state || '-') + '</code>') +
      detailRowHtml('Redirect URI', Admin.escapeHtml(data.redirect_uri || '-')) +
      detailRowHtml('Scope', '<span class="badge badge-info">' + Admin.escapeHtml(data.scope || '-') + '</span>') +
      detailRowHtml('Code', '<code>' + Admin.escapeHtml(data.code || '-') + '</code>') +
      detailRowHtml('OpenID', '<code>' + Admin.escapeHtml(data.openid || '-') + '</code>') +
      detailRowHtml('是否使用', data.is_used ? '<span class="badge badge-success">已使用</span>' : '<span class="badge badge-warning">未使用</span>') +
      detailRowHtml('过期时间', data.expires_at ? Admin.formatTime(data.expires_at) : '-') +
      detailRowHtml('创建时间', data.created_at ? Admin.formatTime(data.created_at) : '-')
    );
  }

  // ============================================================
  // 清理过期状态
  // ============================================================
  function _doCleanupStates() {
    Admin.confirm({
      text: '确定清理所有过期的 OAuth 授权状态吗？此操作不可撤销。',
      confirmText: '确认清理',
      danger: true,
      onOk: function() {
        var resultEl = document.getElementById('oauthCleanupResult');
        if (resultEl) {
          resultEl.innerHTML = '<div class="inline-loading"><div class="spinner"></div>清理中...</div>';
        }

        api.del('/wechat/oauth/cleanup').then(function(data) {
          var count = data.deleted_count || 0;
          if (resultEl) {
            resultEl.innerHTML = '<div class="pay-result-box oauth-result-warning">已清理 <strong>' + count + '</strong> 条过期授权状态</div>';
          }
          Admin.showToast('清理完成，共删除 ' + count + ' 条记录');
          loadStates(statesPage);
          refreshStats();
        }).catch(function(err) {
          if (resultEl) {
            resultEl.innerHTML = '<div class="empty-state u-p-12"><div class="result-error">' + Admin.escapeHtml(err.message || '清理失败') + '</div></div>';
          }
          Admin.showToast(err.message || '清理失败', 'error');
        });
      }
    });
  }

  // ============================================================
  // 生成授权 URL
  // ============================================================
  function _generateAuthUrl() {
    var redirectEl = document.getElementById('oauthUrlRedirect');
    var scopeEl = document.getElementById('oauthUrlScope');
    var stateEl = document.getElementById('oauthUrlState');
    var resultEl = document.getElementById('oauthUrlResult');
    if (!resultEl) return;

    var redirectUri = redirectEl ? redirectEl.value.trim() : '';
    if (!redirectUri) {
      Admin.showToast('请输入 Redirect URI', 'warning');
      return;
    }
    var scope = scopeEl ? scopeEl.value : 'snsapi_userinfo';
    var state = stateEl ? stateEl.value.trim() : '';

    resultEl.innerHTML = '<div class="inline-loading"><div class="spinner"></div>生成中...</div>';

    var params = { redirect_uri: redirectUri, scope: scope };
    if (state) params.state = state;

    api.get('/wechat/oauth/url', params).then(function(data) {
      if (!data || !data.url) {
        resultEl.innerHTML = '<div class="result-text">生成失败，请检查参数</div>';
        return;
      }

      var authUrl = data.full_url || data.url;
      resultEl.innerHTML =
        '<div class="oauth-url-result-card">' +
          '<div class="oauth-url-result-left">' +
            resultBoxHtml('授权 URL',
              detailRowHtml('授权 URL', '<div class="oauth-url-line"><a href="' + Admin.escapeHtml(data.url) + '" target="_blank" class="u-break-all">' + Admin.escapeHtml(data.url) + '</a>' +
                copyBtnHtml(data.url, '授权 URL') + '</div>') +
              detailRowHtml('State', '<code>' + Admin.escapeHtml(data.state || '-') + '</code>' +
                (data.state ? copyBtnHtml(data.state, 'State') : '')) +
              (authUrl ? detailRowHtml('完整 URL', '<div class="oauth-url-line"><a href="' + Admin.escapeHtml(authUrl) + '" target="_blank" class="u-break-all">' + Admin.escapeHtml(authUrl) + '</a>' +
                copyBtnHtml(authUrl, '完整 URL') + '</div>') : '')
            ) +
          '</div>' +
          '<div class="oauth-url-result-right">' +
            '<div class="oauth-qr-wrapper">' +
              qrCodeHtml(authUrl, 160) +
              '<div class="oauth-qr-label">手机扫码测试</div>' +
            '</div>' +
          '</div>' +
        '</div>';

      bindCopyButtons(resultEl);
      loadStates(1);
      refreshStats();
    }).catch(function(err) {
      resultEl.innerHTML = '<div class="empty-state u-p-12"><div class="empty-icon">⚠️</div><div class="empty-text">' + Admin.escapeHtml(err.message || '生成失败') + '</div></div>';
    });
  }

  // ============================================================
  // 生成 PC 登录 URL
  // ============================================================
  function _generatePCLoginUrl() {
    var redirectEl = document.getElementById('oauthPcRedirect');
    var resultEl = document.getElementById('oauthPcResult');
    if (!resultEl) return;

    var redirectUri = redirectEl ? redirectEl.value.trim() : '';
    if (!redirectUri) {
      Admin.showToast('请输入 Redirect URI', 'warning');
      return;
    }

    resultEl.innerHTML = '<div class="inline-loading"><div class="spinner"></div>生成中...</div>';

    api.get('/wechat/oauth/pc/url', { redirect_uri: redirectUri }).then(function(data) {
      if (!data || !data.url) {
        resultEl.innerHTML = '<div class="result-text">生成失败</div>';
        return;
      }
      resultEl.innerHTML =
        '<div class="oauth-url-result-card">' +
          '<div class="oauth-url-result-left">' +
            resultBoxHtml('PC 登录 URL',
              detailRowHtml('登录 URL', '<div class="oauth-url-line"><a href="' + Admin.escapeHtml(data.url) + '" target="_blank" class="u-break-all">' + Admin.escapeHtml(data.url) + '</a>' +
                copyBtnHtml(data.url, '登录 URL') + '</div>')
            ) +
          '</div>' +
          '<div class="oauth-url-result-right">' +
            '<div class="oauth-qr-wrapper">' +
              qrCodeHtml(data.url, 160) +
              '<div class="oauth-qr-label">扫码登录</div>' +
            '</div>' +
          '</div>' +
        '</div>';
      bindCopyButtons(resultEl);
    }).catch(function(err) {
      resultEl.innerHTML = '<div class="empty-state u-p-12"><div class="empty-icon">⚠️</div><div class="empty-text">' + Admin.escapeHtml(err.message || '生成失败') + '</div></div>';
    });
  }

  // ============================================================
  // 获取 Access Token
  // ============================================================
  function _getAccessToken() {
    var codeEl = document.getElementById('oauthTokenCode');
    var resultEl = document.getElementById('oauthTokenResult');
    if (!resultEl) return;
    var code = codeEl ? codeEl.value.trim() : '';
    if (!code) {
      Admin.showToast('请输入授权 code', 'warning');
      return;
    }

    resultEl.innerHTML = '<div class="inline-loading"><div class="spinner"></div>请求中...</div>';

    api.get('/wechat/oauth/token', { code: code }).then(function(data) {
      if (!data || !data.access_token) {
        resultEl.innerHTML = '<div class="result-text">获取失败</div>';
        return;
      }
      resultEl.innerHTML = resultBoxHtml('Access Token',
        detailRowHtml('Access Token', '<code class="oauth-token-value">' + Admin.escapeHtml(data.access_token) + '</code>' +
          copyBtnHtml(data.access_token, 'Access Token')) +
        detailRowHtml('Expires In', data.expires_in + ' 秒（约 ' + Math.round(data.expires_in / 3600) + ' 小时）') +
        detailRowHtml('Refresh Token', '<code class="oauth-token-value">' + Admin.escapeHtml(data.refresh_token || '-') + '</code>' +
          (data.refresh_token ? copyBtnHtml(data.refresh_token, 'Refresh Token') : '')) +
        detailRowHtml('OpenID', '<code>' + Admin.escapeHtml(data.openid || '-') + '</code>' +
          copyBtnHtml(data.openid, 'OpenID')) +
        detailRowHtml('Scope', '<span class="badge badge-info">' + Admin.escapeHtml(data.scope || '-') + '</span>')
      );
      bindCopyButtons(resultEl);
    }).catch(function(err) {
      resultEl.innerHTML = '<div class="empty-state u-p-12"><div class="empty-icon">⚠️</div><div class="empty-text">' + Admin.escapeHtml(err.message || '获取失败') + '</div></div>';
    });
  }

  // ============================================================
  // 刷新 Token
  // ============================================================
  function _refreshToken() {
    var refreshEl = document.getElementById('oauthRefreshToken');
    var resultEl = document.getElementById('oauthRefreshResult');
    if (!resultEl) return;
    var refreshToken = refreshEl ? refreshEl.value.trim() : '';
    if (!refreshToken) {
      Admin.showToast('请输入 refresh_token', 'warning');
      return;
    }

    resultEl.innerHTML = '<div class="inline-loading"><div class="spinner"></div>刷新中...</div>';

    api.get('/wechat/oauth/refresh', { refresh_token: refreshToken }).then(function(data) {
      if (!data || !data.access_token) {
        resultEl.innerHTML = '<div class="result-text">刷新失败</div>';
        return;
      }
      resultEl.innerHTML = resultBoxHtml('刷新结果',
        detailRowHtml('Access Token', '<code class="oauth-token-value">' + Admin.escapeHtml(data.access_token) + '</code>' +
          copyBtnHtml(data.access_token, 'Access Token')) +
        detailRowHtml('Expires In', data.expires_in + ' 秒（约 ' + Math.round(data.expires_in / 3600) + ' 小时）') +
        detailRowHtml('Refresh Token', '<code class="oauth-token-value">' + Admin.escapeHtml(data.refresh_token || '-') + '</code>' +
          (data.refresh_token ? copyBtnHtml(data.refresh_token, 'Refresh Token') : '')) +
        detailRowHtml('OpenID', '<code>' + Admin.escapeHtml(data.openid || '-') + '</code>' +
          copyBtnHtml(data.openid, 'OpenID')) +
        detailRowHtml('Scope', '<span class="badge badge-info">' + Admin.escapeHtml(data.scope || '-') + '</span>')
      );
      bindCopyButtons(resultEl);
    }).catch(function(err) {
      resultEl.innerHTML = '<div class="empty-state u-p-12"><div class="empty-icon">⚠️</div><div class="empty-text">' + Admin.escapeHtml(err.message || '刷新失败') + '</div></div>';
    });
  }

  // ============================================================
  // 校验 Token
  // ============================================================
  function _checkToken() {
    var tokenEl = document.getElementById('oauthCheckToken');
    var openidEl = document.getElementById('oauthCheckOpenid');
    var resultEl = document.getElementById('oauthCheckResult');
    if (!resultEl) return;

    var accessToken = tokenEl ? tokenEl.value.trim() : '';
    var openid = openidEl ? openidEl.value.trim() : '';
    if (!accessToken || !openid) {
      Admin.showToast('请输入 access_token 和 openid', 'warning');
      return;
    }

    resultEl.innerHTML = '<div class="inline-loading"><div class="spinner"></div>校验中...</div>';

    api.get('/wechat/oauth/check', { access_token: accessToken, openid: openid }).then(function(data) {
      var valid = data && data.valid;
      resultEl.innerHTML = resultBoxHtml('校验结果',
        detailRowHtml('有效性', valid ? '<span class="badge badge-success">有效 ✓</span>' : '<span class="badge badge-danger">无效 ✗</span>')
      );
    }).catch(function(err) {
      resultEl.innerHTML = '<div class="empty-state u-p-12"><div class="empty-icon">⚠️</div><div class="empty-text">' + Admin.escapeHtml(err.message || '校验失败') + '</div></div>';
    });
  }

  // ============================================================
  // 获取用户信息
  // ============================================================
  function _getUserInfo() {
    var tokenEl = document.getElementById('oauthUserInfoToken');
    var openidEl = document.getElementById('oauthUserInfoOpenid');
    var resultEl = document.getElementById('oauthUserInfoResult');
    if (!resultEl) return;

    var accessToken = tokenEl ? tokenEl.value.trim() : '';
    var openid = openidEl ? openidEl.value.trim() : '';
    if (!accessToken || !openid) {
      Admin.showToast('请输入 access_token 和 openid', 'warning');
      return;
    }

    resultEl.innerHTML = '<div class="inline-loading"><div class="spinner"></div>获取中...</div>';

    api.get('/wechat/oauth/userinfo', { access_token: accessToken, openid: openid }).then(function(data) {
      if (!data || !data.openid) {
        resultEl.innerHTML = '<div class="result-text">获取用户信息失败</div>';
        return;
      }
      // ⚠ 自 2021-12-27 起微信 /sns/userinfo 不再返回昵称/性别/地区/头像
      var html = resultBoxHtml('用户信息',
        detailRowHtml('OpenID', '<code>' + Admin.escapeHtml(data.openid) + '</code>') +
        detailRowHtml('UnionID', Admin.escapeHtml(data.unionid || '-'))
      );
      if (data.privilege && data.privilege.length > 0) {
        html += resultBoxHtml('权限列表', '<div class="u-text-12 u-p-6-0">' + data.privilege.join(', ') + '</div>');
      }
      resultEl.innerHTML = html;
    }).catch(function(err) {
      resultEl.innerHTML = '<div class="empty-state u-p-12"><div class="empty-icon">⚠️</div><div class="empty-text">' + Admin.escapeHtml(err.message || '获取失败') + '</div></div>';
    });
  }

  // ============================================================
  // 引导流程 - 步骤 1：生成 URL
  // ============================================================
  function _flowStep1() {
    var redirectEl = document.getElementById('oauthFlowRedirect');
    var resultEl = document.getElementById('oauthFlowStep1Result');
    var step2El = document.getElementById('oauthFlowStep2Result');
    var step3El = document.getElementById('oauthFlowStep3Result');
    if (!resultEl) return;

    var redirectUri = redirectEl ? redirectEl.value.trim() : '';

    resultEl.innerHTML = '<div class="inline-loading"><div class="spinner"></div>生成中...</div>';
    if (step2El) step2El.innerHTML = '';
    if (step3El) step3El.innerHTML = '';

    var params = { redirect_uri: redirectUri || window.location.origin + '/oauth/callback', scope: 'snsapi_userinfo' };

    api.get('/wechat/oauth/url', params).then(function(data) {
      if (!data || !data.url) {
        resultEl.innerHTML = '<div class="result-text">生成失败</div>';
        return;
      }

      var authUrl = data.full_url || data.url;
      resultEl.innerHTML =
        '<div class="oauth-url-result-card">' +
          '<div class="oauth-url-result-left">' +
            resultBoxHtml('授权 URL',
              detailRowHtml('URL', '<div class="oauth-url-line"><a href="' + Admin.escapeHtml(authUrl) + '" target="_blank" class="u-break-all">' + Admin.escapeHtml(authUrl) + '</a>' +
                copyBtnHtml(authUrl, '授权 URL') + '</div>') +
              detailRowHtml('State', '<code>' + Admin.escapeHtml(data.state || '-') + '</code>')
            ) +
          '</div>' +
          '<div class="oauth-url-result-right">' +
            '<div class="oauth-qr-wrapper">' +
              qrCodeHtml(authUrl, 140) +
              '<div class="oauth-qr-label">扫码测试</div>' +
            '</div>' +
          '</div>' +
        '</div>';
      bindCopyButtons(resultEl);

      if (step2El) {
        step2El.innerHTML = resultBoxHtml('下一步',
          '<p>请使用手机微信扫描二维码或访问上方 URL，授权后回调地址会携带 <code>code</code> 参数。</p>' +
          '<p class="text-muted">将回调地址中的 code 复制到下方步骤 3 中继续。</p>');
      }
    }).catch(function(err) {
      resultEl.innerHTML = '<div class="empty-state u-p-12"><div class="empty-icon">⚠️</div><div class="empty-text">' + Admin.escapeHtml(err.message || '生成失败') + '</div></div>';
    });
  }

  // ============================================================
  // 引导流程 - 步骤 3：获取 Token
  // ============================================================
  function _flowStep3() {
    var codeEl = document.getElementById('oauthFlowCode');
    var resultEl = document.getElementById('oauthFlowStep3Result');
    if (!resultEl) return;
    var code = codeEl ? codeEl.value.trim() : '';
    if (!code) {
      Admin.showToast('请输入授权 code', 'warning');
      return;
    }

    resultEl.innerHTML = '<div class="inline-loading"><div class="spinner"></div>请求中...</div>';

    api.get('/wechat/oauth/token', { code: code }).then(function(data) {
      if (!data || !data.access_token) {
        resultEl.innerHTML = '<div class="result-text">获取失败</div>';
        return;
      }
      resultEl.innerHTML = resultBoxHtml('✅ 授权成功',
        detailRowHtml('Access Token', '<code class="oauth-token-value">' + Admin.escapeHtml(data.access_token) + '</code>' +
          copyBtnHtml(data.access_token, 'Access Token')) +
        detailRowHtml('Expires In', data.expires_in + ' 秒（约 ' + Math.round(data.expires_in / 3600) + ' 小时）') +
        detailRowHtml('Refresh Token', '<code class="oauth-token-value">' + Admin.escapeHtml(data.refresh_token || '-') + '</code>' +
          (data.refresh_token ? copyBtnHtml(data.refresh_token, 'Refresh Token') : '')) +
        detailRowHtml('OpenID', '<code>' + Admin.escapeHtml(data.openid || '-') + '</code>' +
          copyBtnHtml(data.openid, 'OpenID')) +
        detailRowHtml('Scope', '<span class="badge badge-info">' + Admin.escapeHtml(data.scope || '-') + '</span>')
      );
      bindCopyButtons(resultEl);
    }).catch(function(err) {
      resultEl.innerHTML = '<div class="empty-state u-p-12"><div class="empty-icon">⚠️</div><div class="empty-text">' + Admin.escapeHtml(err.message || '失败') + '</div></div>';
    });
  }

  // ============================================================
  // 公开 API
  // ============================================================
  window.AdminModule = {
    render: render,
    _toggleSection: _toggleSection,
    _getStateDetail: _getStateDetail,
    _getSingleState: _getSingleState,
    _doCleanupStates: _doCleanupStates,
    _generateAuthUrl: _generateAuthUrl,
    _generatePCLoginUrl: _generatePCLoginUrl,
    _getAccessToken: _getAccessToken,
    _refreshToken: _refreshToken,
    _checkToken: _checkToken,
    _getUserInfo: _getUserInfo,
    _flowStep1: _flowStep1,
    _flowStep3: _flowStep3
  };
})();
