/* ============================================================
   地理位置管理模块
   后端 API 端点：
     GET  /wechat/location/:openid   - 查询用户最新位置
     GET  /wechat/location/stats     - 位置统计（Redis SCAN）
     DEL  /wechat/location/cleanup   - 清理
   ============================================================ */
(function() {
  'use strict';

  var typeMap = { 1: '用户上报', 2: '菜单触发', 3: '事件推送' };
  // IIFE 刚执行时 AdminModule 已被 loadScript delete，须用 window.AdminModule
  window.AdminModule = window.AdminModule || {};
  window.AdminModule._typeMap = typeMap;

  // ============================================================
  // 主渲染入口
  // ============================================================
  function render(container, route) {
    container.innerHTML =
      '<div class="page-header">' +
        '<div class="page-title">📍 地理位置管理</div>' +
        '<div class="page-desc">查询用户最新位置、统计与清理管理</div>' +
      '</div>' +
      '<div id="locContent"></div>';

    renderContent();
  }

  // ============================================================
  // 渲染内容区域（三个功能面板）
  // ============================================================
  function renderContent() {
    var el = document.getElementById('locContent');
    if (!el) return;
    el.innerHTML = '';

    // 面板 1：用户位置查询（输入 OpenID 自动查询）
    el.innerHTML += buildSectionHtml('用户位置查询', true,
      '<div class="loc-form-row">' +
        '<div class="form-group">' +
          '<label>用户 OpenID</label>' +
          '<input class="form-control" id="locSearchInput" placeholder="输入用户 OpenID，自动查询" oninput="AdminModule._searchUserLocation()">' +
        '</div>' +
        '<button class="btn btn-primary" onclick="AdminModule._searchUserLocation()">查询</button>' +
      '</div>' +
      '<div id="locUserResult"></div>'
    );

    // 面板 2：统计与清理
    el.innerHTML += buildSectionHtml('统计与清理', false,
      '<div class="loc-stats-row" id="locStatsArea">' +
        '<div class="loc-stat-card"><div class="stat-label">位置记录总数</div><div class="stat-value" id="locTotalCount">加载中...</div></div>' +
      '</div>' +
      '<div class="loc-form-row" style="margin-top:16px;">' +
        '<button class="btn btn-outline" onclick="AdminModule._loadStats()">刷新统计</button>' +
        '<button class="btn btn-danger-outline" onclick="AdminModule._cleanupLocation()">清理过期记录</button>' +
      '</div>' +
      '<div id="locCleanupResult"></div>'
    );

    // 面板 3：附近位置搜索（从 PostgreSQL 查询）
    el.innerHTML += buildSectionHtml('附近位置搜索', false,
      '<div class="loc-form-row">' +
        '<div class="form-group" style="width:140px;">' +
          '<label>纬度</label>' +
          '<input class="form-control" id="locNearbyLat" placeholder="如 23.1291">' +
        '</div>' +
        '<div class="form-group" style="width:140px;">' +
          '<label>经度</label>' +
          '<input class="form-control" id="locNearbyLng" placeholder="如 113.2644">' +
        '</div>' +
        '<div class="form-group" style="width:100px;">' +
          '<label>半径（米）</label>' +
          '<input class="form-control" id="locNearbyRadius" placeholder="默认 1000" value="1000">' +
        '</div>' +
        '<button class="btn btn-primary" style="margin-top:24px;" onclick="AdminModule._searchNearby()">搜索</button>' +
      '</div>' +
      '<div id="locNearbyResult"></div>'
    );

    // 面板 4：位置历史（从 PostgreSQL 持久化查询）
    el.innerHTML += buildSectionHtml('位置历史记录', false,
      '<div class="loc-form-row">' +
        '<div class="form-group">' +
          '<label>按 OpenID 筛选（可选）</label>' +
          '<input class="form-control" id="locHistoryFilter" placeholder="输入 OpenID 筛选，留空查全部">' +
        '</div>' +
        '<button class="btn btn-primary" onclick="AdminModule._loadHistory()">查询</button>' +
      '</div>' +
      '<div id="locHistoryResult"></div>' +
      '<div class="loc-form-row" style="margin-top:8px;" id="locHistoryPagination"></div>'
    );

    // 自动加载统计
    _loadStats();
  }

  function buildSectionHtml(title, open, bodyHtml) {
    return '<div class="pay-section">' +
      '<div class="pay-section-title" onclick="AdminModule._toggleSection(this)">' +
      '<span>' + title + '</span>' +
      '<span class="pay-section-arrow' + (open ? ' u-rotate-90' : '') + '">\u25B6</span></div>' +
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
      if (arrow) {
        arrow.classList.toggle('u-rotate-90', body.classList.contains('open'));
      }
    }
  }

  // ============================================================
  // 功能 1：用户位置查询（GET /wechat/location/:openid）
  // ============================================================
  var _searchTimer = null;

  function _searchUserLocation() {
    var input = document.getElementById('locSearchInput');
    var resultEl = document.getElementById('locUserResult');
    if (!input || !resultEl) return;

    // 清除之前的定时器（防抖）
    if (_searchTimer) {
      clearTimeout(_searchTimer);
    }

    _searchTimer = setTimeout(function() {
      var openid = input.value.trim();
      if (!openid) {
        resultEl.innerHTML = '';
        return;
      }

      resultEl.innerHTML = '<div class="loading u-p-20"><div class="spinner"></div>查询中...</div>';

      api.get('/wechat/location/' + encodeURIComponent(openid)).then(function(data) {
        if (!data || !data.openid) {
          resultEl.innerHTML = '<div class="loc-empty-result">该用户暂无位置记录</div>';
          return;
        }
        renderLocationCard(resultEl, data);
      }).catch(function(err) {
        resultEl.innerHTML = '<div class="loc-error-result">' + Admin.escapeHtml(err.message || '查询失败') + '</div>';
      });
    }, 300);
  }

  // ============================================================
  // 渲染位置卡片（展示 UserLocation 全部字段）
  // ============================================================
  function renderLocationCard(el, loc) {
    var timeStr = loc.report_time ? formatUnixTime(loc.report_time) : '-';
    var typeLabel = typeMap[loc.location_type] || '未知';
    var createStr = loc.created_at_str || '-';

    var rows = '';

    function addRow(label, value) {
      if (value !== undefined && value !== null && value !== '' && value !== '-') {
        rows += '<div class="detail-row"><span class="detail-label">' + label + '</span><span class="detail-value">' + value + '</span></div>';
      }
    }

    addRow('纬度', loc.latitude);
    addRow('经度', loc.longitude);
    addRow('精度', loc.precision);
    addRow('缩放', loc.scale);
    addRow('标签', Admin.escapeHtml(String(loc.label || '')));
    addRow('地址', Admin.escapeHtml(String(loc.address || '')));
    addRow('省份', Admin.escapeHtml(String(loc.province || '')));
    addRow('城市', Admin.escapeHtml(String(loc.city || '')));
    addRow('区县', Admin.escapeHtml(String(loc.district || '')));
    addRow('街道', Admin.escapeHtml(String(loc.street || '')));
    addRow('上报时间', timeStr);
    addRow('创建时间', createStr);

    el.innerHTML =
      '<div class="loc-user-card">' +
        '<div class="loc-card-header">' +
          '<code>' + Admin.escapeHtml(loc.openid) + '</code>' +
          '<span class="badge badge-info">' + typeLabel + '</span>' +
        '</div>' +
        rows +
      '</div>';
  }

  // ============================================================
  // 功能 2：加载统计（GET /wechat/location/stats）
  // ============================================================
  function _loadStats() {
    var totalEl = document.getElementById('locTotalCount');
    if (!totalEl) return;
    totalEl.textContent = '加载中...';

    api.get('/wechat/location/stats').then(function(data) {
      totalEl.textContent = (data && data.total_locations !== undefined) ? data.total_locations : '0';
    }).catch(function(err) {
      totalEl.textContent = '获取失败';
      Admin.showToast('统计加载失败：' + (err.message || '网络错误'), 'error');
    });
  }

  // ============================================================
  // 功能 3：清理过期记录（DELETE /wechat/location/cleanup）
  // ============================================================
  function _cleanupLocation() {
    if (!confirm('确认清理过期地理位置记录？（将删除 30 天前的所有位置数据）')) return;
    var resultEl = document.getElementById('locCleanupResult');
    if (!resultEl) return;

    Admin.showToast('清理中...', 'info');
    resultEl.innerHTML = '<div class="loc-loading"><div class="spinner"></div>正在扫描并清理...</div>';

    api.del('/wechat/location/cleanup?days=30').then(function(data) {
      var count = (data && data.deleted !== undefined) ? data.deleted : 0;
      var msg = '已清理 ' + count + ' 条过期记录';
      resultEl.innerHTML = '<div class="text-success" style="padding:8px 0;">' + msg + '</div>';
      Admin.showToast(msg, 'success');
      _loadStats();
    }).catch(function(err) {
      resultEl.innerHTML = '<div class="text-danger" style="padding:8px 0;">清理失败：' + Admin.escapeHtml(err.message || '') + '</div>';
      Admin.showToast('清理失败：' + (err.message || '未知错误'), 'error');
    });
  }

  // ============================================================
  // 功能 4：附近位置搜索（GET /wechat/location/nearby）
  // ============================================================
  function _searchNearby() {
    var latEl = document.getElementById('locNearbyLat');
    var lngEl = document.getElementById('locNearbyLng');
    var radiusEl = document.getElementById('locNearbyRadius');
    var resultEl = document.getElementById('locNearbyResult');
    if (!latEl || !lngEl || !resultEl) return;

    var lat = latEl.value.trim();
    var lng = lngEl.value.trim();
    if (!lat || !lng) {
      Admin.showToast('请输入纬度和经度', 'warning');
      return;
    }

    var radius = radiusEl ? parseInt(radiusEl.value) || 1000 : 1000;
    resultEl.innerHTML = '<div class="loading u-p-20"><div class="spinner"></div>搜索附近用户...</div>';

    api.get('/wechat/location/nearby', { lat: lat, lng: lng, radius: radius }).then(function(list) {
      if (!list || list.length === 0) {
        resultEl.innerHTML = '<div class="loc-empty-result">附近未找到位置记录</div>';
        return;
      }

      var html = '<div class="table-card"><table class="table"><thead><tr>' +
        '<th>OpenID</th><th>纬度</th><th>经度</th><th>类型</th><th>标签</th><th>地址</th><th>上报时间</th>' +
        '</tr></thead><tbody>';
      list.forEach(function(item) {
        var typeLabel = AdminModule._typeMap[item.location_type] || '未知';
        var timeStr = item.report_time ? formatUnixTime(item.report_time) : '-';
        html += '<tr>' +
          '<td><code>' + Admin.escapeHtml(item.openid || '') + '</code></td>' +
          '<td>' + (item.latitude !== undefined ? item.latitude.toFixed(6) : '-') + '</td>' +
          '<td>' + (item.longitude !== undefined ? item.longitude.toFixed(6) : '-') + '</td>' +
          '<td>' + typeLabel + '</td>' +
          '<td>' + Admin.escapeHtml(item.label || '') + '</td>' +
          '<td>' + Admin.escapeHtml(item.address || '') + '</td>' +
          '<td>' + timeStr + '</td>' +
          '</tr>';
      });
      html += '</tbody></table></div>' +
        '<div class="text-muted" style="padding:8px 0;">共找到 ' + list.length + ' 个用户</div>';
      resultEl.innerHTML = html;
    }).catch(function(err) {
      resultEl.innerHTML = '<div class="loc-error-result">搜索失败：' + Admin.escapeHtml(err.message || '') + '</div>';
    });
  }

  // ============================================================
  // 功能 5：位置历史（GET /wechat/location/history）
  // ============================================================
  var _historyPage = 1;
  var _historyPageSize = 20;
  var _historyTotal = 0;

  function _loadHistory() {
    _historyPage = 1;
    _fetchHistory();
  }

  function _fetchHistory() {
    var filterEl = document.getElementById('locHistoryFilter');
    var resultEl = document.getElementById('locHistoryResult');
    var paginationEl = document.getElementById('locHistoryPagination');
    if (!resultEl) return;

    var openid = filterEl ? filterEl.value.trim() : '';
    resultEl.innerHTML = '<div class="loading u-p-20"><div class="spinner"></div>加载历史记录...</div>';

    api.get('/wechat/location/history', {
      openid: openid,
      page: _historyPage,
      page_size: _historyPageSize
    }).then(function(resp) {
      var list = resp && resp.list ? resp.list : [];
      _historyTotal = resp && resp.total !== undefined ? resp.total : 0;

      if (list.length === 0) {
        resultEl.innerHTML = '<div class="loc-empty-result">暂无位置历史记录</div>';
        paginationEl.innerHTML = '';
        return;
      }

      var html = '<div class="table-card"><table class="table"><thead><tr>' +
        '<th>OpenID</th><th>纬度</th><th>经度</th><th>精度</th><th>类型</th><th>标签</th><th>上报时间</th>' +
        '</tr></thead><tbody>';
      var typeMap = { 1: '用户上报', 2: '菜单触发', 3: '事件推送' };
      list.forEach(function(item) {
        var typeLabel = typeMap[item.location_type] || '未知';
        var timeStr = item.report_time ? formatUnixTime(item.report_time) : '-';
        html += '<tr>' +
          '<td><code>' + Admin.escapeHtml(item.openid || '') + '</code></td>' +
          '<td>' + (item.latitude !== undefined ? item.latitude.toFixed(6) : '-') + '</td>' +
          '<td>' + (item.longitude !== undefined ? item.longitude.toFixed(6) : '-') + '</td>' +
          '<td>' + (item.precision !== undefined ? item.precision.toFixed(2) : '-') + '</td>' +
          '<td>' + typeLabel + '</td>' +
          '<td>' + Admin.escapeHtml(item.label || '') + '</td>' +
          '<td>' + timeStr + '</td>' +
          '</tr>';
      });
      html += '</tbody></table></div>';
      resultEl.innerHTML = html;

      // 分页控件
      renderPagination(paginationEl);
    }).catch(function(err) {
      resultEl.innerHTML = '<div class="loc-error-result">加载失败：' + Admin.escapeHtml(err.message || '') + '</div>';
      paginationEl.innerHTML = '';
    });
  }

  function renderPagination(el) {
    if (!el || _historyTotal <= 0) return;
    var totalPages = Math.ceil(_historyTotal / _historyPageSize);
    if (totalPages <= 1) {
      el.innerHTML = '<span class="text-muted">共 ' + _historyTotal + ' 条记录</span>';
      return;
    }

    var html = '<span class="text-muted" style="margin-right:12px;">共 ' + _historyTotal + ' 条，第 ' + _historyPage + '/' + totalPages + ' 页</span>';
    html += '<button class="btn btn-sm btn-outline" onclick="AdminModule._goHistoryPage(' + (_historyPage - 1) + ')" ' + (_historyPage <= 1 ? 'disabled' : '') + '>上一页</button>';
    html += '<button class="btn btn-sm btn-outline" style="margin-left:8px;" onclick="AdminModule._goHistoryPage(' + (_historyPage + 1) + ')" ' + (_historyPage >= totalPages ? 'disabled' : '') + '>下一页</button>';
    el.innerHTML = html;
  }

  function _goHistoryPage(page) {
    var totalPages = Math.ceil(_historyTotal / _historyPageSize);
    if (page < 1 || page > totalPages) return;
    _historyPage = page;
    _fetchHistory();
  }

  // ============================================================
  // 工具函数
  // ============================================================
  function formatUnixTime(ts) {
    if (!ts) return '-';
    try {
      var d = new Date(ts * 1000);
      var pad = function(n) { return String(n).padStart(2, '0'); };
      return d.getFullYear() + '-' + pad(d.getMonth() + 1) + '-' + pad(d.getDate()) +
        ' ' + pad(d.getHours()) + ':' + pad(d.getMinutes()) + ':' + pad(d.getSeconds());
    } catch (e) {
      return String(ts);
    }
  }

  // ============================================================
  // 公开 API
  // ============================================================
  window.AdminModule = {
    render: render,
    _toggleSection: _toggleSection,
    _searchUserLocation: _searchUserLocation,
    _loadStats: _loadStats,
    _cleanupLocation: _cleanupLocation,
    _searchNearby: _searchNearby,
    _loadHistory: _loadHistory,
    _goHistoryPage: _goHistoryPage
  };
})();
