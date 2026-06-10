/**
 * 系统监控模块
 * 路由: #/system/monitor
 */
(function() {
  'use strict';

  // ============================================================
  // 实时监控状态
  // ============================================================
  var pollTimer = null;        // 轮询定时器
  var healthAlertOff = null;  // WSShared 取消订阅函数
  var lastStatus = {};        // 上次服务状态快照
  var currentContainer = null; // 当前容器引用

  // ============================================================
  // 主渲染入口
  // ============================================================
  function render(container, route) {
    // 停止上一个页面的定时器和 WebSocket
    stopPolling();
    stopWebSocket();
    currentContainer = container;

    var hash = window.location.hash || '#/system/monitor';
    if (hash === '#/system/monitor') {
      renderMonitor(container);
    }
  }

  // ============================================================
  // 系统监控
  // ============================================================
  function renderMonitor(container) {
    container.innerHTML = '';
    refreshSystemMonitor(container);
  }

  // 仅刷新定时任务表格
  function refreshCronTableOnly() {
    api.get('/system/cron').then(function(cronData) {
      cronData = cronData || {};
      var tbody = document.querySelector('#cronTable tbody');
      if (tbody) {
        tbody.innerHTML = renderCronRows(cronData.tasks || []);
      }
      // 更新任务数量
      var countSpan = document.querySelector('#cronCount');
      if (countSpan) {
        countSpan.textContent = '(' + (cronData.count || 0) + ' 个)';
      }
    }).catch(function() {
      // 静默失败
    });
  }

  function refreshSystemMonitor(container) {
    container.innerHTML = '<div class="loading"><div class="spinner"></div>加载中...</div>';

    Promise.all([
      api.get('/system/status'),
      api.get('/system/info'),
      api.get('/system/cron'),
      api.get('/wechat/health')
    ]).then(function(results) {
      // api.get 已返回 body.data，无需再次访问 .data
      var statusData = results[0] || {};
      var infoData = results[1] || {};
      var cronData = results[2] || {};
      var wechatHealth = results[3] || {};

      // 记录初始状态
      lastStatus = {
        redis: statusData.redis_connected,
        database: statusData.database_connected,
        storage: statusData.storage_connected,
        mq: statusData.mq_connected,
        cron: cronData.enabled || false,
        wechat: wechatHealth.status === 'healthy'
      };

      renderMonitorContent(container, statusData, infoData, cronData, wechatHealth);

      // 启动自动轮询 + WebSocket
      startPolling(container);
      startWebSocket();
    }).catch(function(err) {
      container.innerHTML = '<div class="empty-state"><div class="empty-icon">⚠️</div><div class="empty-text">加载系统信息失败</div><button class="btn btn-outline" onclick="Admin.loadPage(\'#/system/monitor\')">重试</button></div>';
    });
  }

  // ============================================================
  // 自动轮询
  // ============================================================
  function startPolling(container) {
    stopPolling();
    pollTimer = setInterval(function() {
      api.get('/system/status').then(function(statusData) {
        statusData = statusData || {};
        updateServiceCards(statusData);
      }).catch(function() {
        // 静默失败
      });
    }, 10000);
  }

  function stopPolling() {
    if (pollTimer) {
      clearInterval(pollTimer);
      pollTimer = null;
    }
  }

  // ============================================================
  // WebSocket 实时推送（共享连接，仅订阅 health_alert）
  // ============================================================
  function startWebSocket() {
    stopWebSocket();
    healthAlertOff = WSShared.on('health_alert', function(data) {
      handleHealthAlert(data);
    });
  }

  function stopWebSocket() {
    if (healthAlertOff) { healthAlertOff(); healthAlertOff = null; }
  }

  // ============================================================
  // 实时更新服务卡片 + 报警
  // ============================================================
  function updateServiceCards(statusData) {
    var services = [
      { id: 'redis', key: 'redis_connected', name: 'Redis 缓存' },
      { id: 'database', key: 'database_connected', name: 'PostgreSQL 数据库' },
      { id: 'storage', key: 'storage_connected', name: 'MinIO 存储' },
      { id: 'mq', key: 'mq_connected', name: '消息队列 MQ' }
    ];

    var changed = false;

    services.forEach(function(svc) {
      var newState = statusData[svc.key];
      var oldState = lastStatus[svc.id];
      var dotEl = document.getElementById('status-dot-' + svc.id);

      if (dotEl && newState !== undefined && newState !== oldState) {
        changed = true;

        // 更新圆点
        dotEl.className = 'status-dot ' + (newState === true ? 'online' : 'offline');

        // 更新标签
        var labelEl = document.getElementById('status-label-' + svc.id);
        if (labelEl) {
          labelEl.textContent = newState === true ? '已连接' : '连接失败';
        }

        // 记录状态
        lastStatus[svc.id] = newState;

        // 弹窗 + 警报条
        if (newState === false) {
          Admin.showToast(svc.name + ' 连接异常！', 'error');
          showAlertBar(svc.name + ' 连接异常', 'down');
        } else {
          Admin.showToast(svc.name + ' 已恢复', 'success');
          showAlertBar(svc.name + ' 已恢复', 'up');
        }
      }
    });

    // 检查 Cron 状态
    var cronDot = document.getElementById('status-dot-cron');
    if (cronDot && statusData.cron !== undefined && statusData.cron !== lastStatus.cron) {
      changed = true;
      var cronOK = statusData.cron;
      cronDot.className = 'status-dot ' + (cronOK ? 'online' : 'offline');
      lastStatus.cron = cronOK;

      if (!cronOK) {
        Admin.showToast('定时任务 Cron 异常！', 'error');
        showAlertBar('定时任务 Cron 异常', 'down');
      } else {
        Admin.showToast('定时任务 Cron 已恢复', 'success');
        showAlertBar('定时任务 Cron 已恢复', 'up');
      }
    }
  }

  function handleHealthAlert(data) {
    // WebSocket 推送的健康报警
    var serviceName = data.service || '';
    var displayNames = {
      redis: 'Redis 缓存',
      database: 'PostgreSQL 数据库',
      storage: 'MinIO 存储',
      mq: '消息队列 MQ',
      cron: '定时任务 Cron'
    };
    var name = displayNames[serviceName] || serviceName;

    if (data.new_state === 'down') {
      Admin.showToast(name + ' 连接异常！', 'error');
      showAlertBar(name + ' 连接异常', 'down');
    } else if (data.new_state === 'up') {
      Admin.showToast(name + ' 已恢复', 'success');
      showAlertBar(name + ' 已恢复', 'up');
    }
  }

  // ============================================================
  // 警报条
  // ============================================================
  function showAlertBar(message, state) {
    var container = document.getElementById('alertBarContainer');
    if (!container) return;

    if (state === 'up') {
      // 恢复时显示绿色提示，3秒后自动消失
      var bar = document.createElement('div');
      bar.className = 'alert-bar alert-bar-success';
      bar.textContent = '✅ ' + message;
      container.appendChild(bar);
      setTimeout(function() {
        if (bar.parentNode) bar.parentNode.removeChild(bar);
      }, 4000);
      return;
    }

    // 宕机时显示红色警报条，持久显示
    // 先清除同服务的旧警报
    var existing = container.querySelectorAll('.alert-bar-danger');
    for (var i = 0; i < existing.length; i++) {
      if (existing[i].textContent.indexOf(message.split(' ')[0]) > -1) {
        existing[i].parentNode.removeChild(existing[i]);
      }
    }

    var bar = document.createElement('div');
    bar.className = 'alert-bar alert-bar-danger';
    bar.textContent = '🔴 ' + message + ' — ' + new Date().toLocaleTimeString();
    container.appendChild(bar);

    // 30 分钟后自动消失
    setTimeout(function() {
      if (bar.parentNode) bar.parentNode.removeChild(bar);
    }, 1800000);
  }

  function renderMonitorContent(container, statusData, infoData, cronData, wechatHealth) {
    var html = '';

    // --- 警报条容器 ---
    html += '<div id="alertBarContainer" class="sys-sticky-header"></div>';

    // --- 服务状态 ---
    html += '<div class="page-header"><div class="page-title">系统监控</div><button class="btn btn-outline" onclick="window.AdminModule._refreshMonitor()"><span>🔄</span> 刷新</button></div>';

    html += '<h3 class="sys-section-title">服务状态 <span class="sys-section-subtitle">(自动刷新中...)</span></h3>';
    html += '<div class="card-grid sys-grid-auto">';
    html += renderServiceCard('redis', 'Redis 缓存', statusData.redis_connected, statusData.redis || false);
    html += renderServiceCard('database', 'PostgreSQL 数据库', statusData.database_connected, statusData.database || false);
    html += renderServiceCard('storage', 'MinIO 存储', statusData.storage_connected, statusData.storage || false);
    html += renderServiceCard('mq', '消息队列 MQ', statusData.mq_connected, statusData.mq || false);
    html += renderServiceCard('cron', '定时任务 Cron', null, cronData.enabled || false);
    html += renderServiceCard('websocket', 'WebSocket', null, true, '客户端: ' + (statusData.websocket_clients || 0));
    html += '<div class="status-card">';
    html += '<span class="status-dot ' + (wechatHealth.status === 'healthy' ? 'online' : 'offline') + '"></span>';
    html += '<div><div class="status-name">微信服务</div><div class="status-label">' + (wechatHealth.status || 'unknown') + ' | ' + (wechatHealth.service || '-') + '</div></div>';
    html += '</div>';
    html += '</div>';

    // --- 系统信息 ---
    html += '<h3 class="section-title">系统信息</h3>';
    html += '<div class="info-grid sys-grid-3">';
    html += renderInfoItem('Go 版本', infoData.go_version || '-');
    html += renderInfoItem('操作系统', (infoData.goos || '') + ' / ' + (infoData.arch || ''));
    html += renderInfoItem('CPU 核心', infoData.num_cpu || '-');
    html += renderInfoItem('Goroutines', infoData.num_goroutine || '-');
    html += renderInfoItem('当前堆内存', infoData.memory_alloc ? formatBytes(infoData.memory_alloc) : '-');
    html += renderInfoItem('Go 占用内存', infoData.memory_total ? formatBytes(infoData.memory_total) : '-');
    html += renderInfoItem('GC 次数', infoData.gc_count || '-');
    html += renderInfoItem('GC 暂停时间', infoData.gc_pause_total ? formatNs(infoData.gc_pause_total) : '-');
    html += renderInfoItem('运行时长', infoData.uptime ? formatUptime(infoData.uptime) : '-');
    html += '</div>';

    // --- Cron 任务 ---
    html += '<h3 class="section-title">定时任务 <span id="cronCount" class="sys-section-subtitle">(' + (cronData.count || 0) + ' 个)</span></h3>';
    html += '<div class="table-wrapper">';
    html += '<table class="data-table" id="cronTable"><thead><tr>';
    html += '<th>任务名称</th><th>调度表达式</th><th>描述</th><th>上次运行</th><th>状态</th><th>操作</th>';
    html += '</tr></thead><tbody>';
    html += renderCronRows(cronData.tasks || []);
    html += '</tbody></table>';
    html += '</div>';

    container.innerHTML = html;
  }

  function renderCronRows(tasks) {
    if (!tasks || tasks.length === 0) {
      return '<tr><td colspan="6" class="sys-empty-row">暂无定时任务</td></tr>';
    }
    var sorted = tasks.slice().sort(function(a, b) {
      return (a.name || '').localeCompare(b.name || '');
    });
    var html = '';
    sorted.forEach(function(task) {
      var paused = task.paused || false;
      var lastRun = task.last_run ? Admin.formatTime(task.last_run) : '-';
      var lastResult = task.last_result || '';
      var lastRunHtml = lastRun;
      if (lastResult && lastResult !== 'success') {
        lastRunHtml = '<span title="失败: ' + Admin.escapeHtml(lastResult) + '" class="u-text-danger">' + lastRun + '</span>';
      } else if (lastResult === 'success') {
        lastRunHtml = '<span title="成功">' + lastRun + '</span>';
      }
      html += '<tr>';
      html += '<td title="' + Admin.escapeHtml(task.desc || task.name) + '"><strong>' + Admin.escapeHtml(task.name) + '</strong></td>';
      html += '<td><code class="sys-badge" onclick="window.AdminModule._editSchedule(this,\'' + Admin.escapeHtml(task.name) + '\')" title="点击修改">' + Admin.escapeHtml(task.schedule || '') + '</code></td>';
      html += '<td class="sys-ellipsis" title="点击修改描述" onclick="window.AdminModule._editDesc(this,\'' + Admin.escapeHtml(task.name) + '\')">' + Admin.escapeHtml(task.desc || '-') + '</td>';
      html += '<td>' + lastRunHtml + '</td>';
      html += '<td>' + (paused ? '<span class="badge badge-warning">已暂停</span>' : '<span class="badge badge-success">运行中</span>') + '</td>';
      html += '<td><div class="table-actions">';
      if (!paused) {
        html += '<button class="btn btn-sm btn-outline" onclick="window.AdminModule._triggerCron(\'' + Admin.escapeHtml(task.name) + '\')">触发</button>';
      }
      if (paused) {
        html += '<button class="btn btn-sm btn-primary" onclick="window.AdminModule._resumeCron(\'' + Admin.escapeHtml(task.name) + '\')">恢复</button>';
      } else {
        html += '<button class="btn btn-sm btn-outline" onclick="window.AdminModule._pauseCron(\'' + Admin.escapeHtml(task.name) + '\')">暂停</button>';
      }
      html += '</div></td>';
      html += '</tr>';
    });
    return html;
  }

  function renderServiceCard(id, name, connected, enabled, extra) {
    var dotClass = 'offline';
    if (connected === true) dotClass = 'online';
    else if (connected === null && enabled) dotClass = 'online';
    else if (connected === null && !enabled) dotClass = 'offline';
    else if (connected === false) dotClass = 'offline';

    var label = '';
    if (connected === true) label = '已连接';
    else if (connected === false) label = '连接失败';
    else if (enabled) label = '已启用';
    else label = '未启用';

    return '<div class="status-card"><span class="status-dot ' + dotClass + '" id="status-dot-' + id + '"></span><div><div class="status-name">' + name + '</div><div class="status-label" id="status-label-' + id + '">' + label + (extra ? ' | ' + extra : '') + '</div></div></div>';
  }

  function renderInfoItem(label, value) {
    return '<div class="info-row"><div class="info-label">' + label + '</div><div class="info-value">' + value + '</div></div>';
  }

  // ============================================================
  // Cron 操作
  // ============================================================
  function triggerCron(name) {
    api.post('/system/cron/' + encodeURIComponent(name)).then(function(res) {
      Admin.showToast('任务 ' + name + ' 已触发', 'success');
      refreshCronTableOnly();
    }).catch(function(err) {
      Admin.showToast('触发失败: ' + (err.message || '未知错误'), 'error');
    });
  }

  function pauseCron(name) {
    Admin.confirm({
      text: '确定暂停定时任务「' + name + '」吗？',
      confirmText: '暂停',
      onOk: function() {
        api.post('/system/cron/' + encodeURIComponent(name) + '/pause').then(function() {
          Admin.showToast('任务已暂停', 'success');
          refreshCronTableOnly();
        }).catch(function(err) {
          Admin.showToast('暂停失败: ' + (err.message || '未知错误'), 'error');
        });
      }
    });
  }

  function resumeCron(name) {
    api.post('/system/cron/' + encodeURIComponent(name) + '/resume').then(function() {
      Admin.showToast('任务已恢复', 'success');
      refreshCronTableOnly();
    }).catch(function(err) {
      Admin.showToast('恢复失败: ' + (err.message || '未知错误'), 'error');
    });
  }

  function editSchedule(el, name) {
    // 避免重复创建编辑框
    if (el.querySelector('input')) return;

    var oldVal = el.textContent.trim();
    var input = document.createElement('input');
    input.type = 'text';
    input.value = oldVal;
    input.className = 'edit-inline-input';
    el.textContent = '';
    el.appendChild(input);
    input.focus();
    input.select();

    function save() {
      var newVal = input.value.trim();
      if (!newVal) newVal = oldVal; // 不允许空

      // 还原 code 元素
      el.textContent = newVal;
      el.className = 'sys-badge';

      if (newVal === oldVal) return;

      api.post('/system/cron/' + encodeURIComponent(name) + '/schedule', { schedule: newVal }).then(function() {
        Admin.showToast('调度表达式已更新', 'success');
        refreshCronTableOnly();
      }).catch(function(err) {
        el.textContent = oldVal;
        Admin.showToast('更新失败: ' + (err.message || '未知错误'), 'error');
      });
    }

    function cancel() {
      el.textContent = oldVal;
      el.className = 'sys-badge';
    }

    input.onblur = save;
    input.onkeydown = function(e) {
      if (e.key === 'Enter') { save(); }
      if (e.key === 'Escape') { cancel(); }
    };
  }

  function editDesc(el, name) {
    if (el.querySelector('input')) return;

    var oldVal = el.textContent.trim();
    if (oldVal === '-') oldVal = '';

    var input = document.createElement('input');
    input.type = 'text';
    input.value = oldVal;
    input.className = 'edit-inline-desc-input';
    el.textContent = '';
    el.appendChild(input);
    input.focus();
    input.select();

    function save() {
      var newVal = input.value.trim();

      el.textContent = newVal || '-';
      el.className = 'sys-ellipsis';

      if (newVal === oldVal) return;

      api.post('/system/cron/' + encodeURIComponent(name) + '/description', { description: newVal }).then(function() {
        Admin.showToast('描述已更新', 'success');
      }).catch(function(err) {
        el.textContent = oldVal || '-';
        Admin.showToast('更新失败: ' + (err.message || '未知错误'), 'error');
      });
    }

    function cancel() {
      el.textContent = oldVal || '-';
      el.className = 'sys-ellipsis';
    }

    input.onblur = save;
    input.onkeydown = function(e) {
      if (e.key === 'Enter') { save(); }
      if (e.key === 'Escape') { cancel(); }
    };
  }

  function refreshMonitor() {
    var container = document.getElementById('pageContent');
    if (container) refreshSystemMonitor(container);
  }

  // ============================================================
  // 工具函数
  // ============================================================
  function formatBytes(bytes) {
    if (!bytes || bytes === 0) return '0 B';
    var units = ['B', 'KB', 'MB', 'GB'];
    var i = 0;
    var size = bytes;
    while (size >= 1024 && i < units.length - 1) {
      size /= 1024;
      i++;
    }
    return size.toFixed(i > 0 ? 2 : 0) + ' ' + units[i];
  }

  function formatUptime(seconds) {
    if (!seconds) return '-';
    var d = Math.floor(seconds / 86400);
    var h = Math.floor((seconds % 86400) / 3600);
    var m = Math.floor((seconds % 3600) / 60);
    var s = Math.floor(seconds % 60);
    var parts = [];
    if (d > 0) parts.push(d + '天');
    if (h > 0) parts.push(h + '小时');
    if (m > 0) parts.push(m + '分');
    if (s > 0 || parts.length === 0) parts.push(s + '秒');
    return parts.join('');
  }

  function formatNs(ns) {
    if (!ns) return '0s';
    var us = ns / 1000;
    var ms = us / 1000;
    var s = ms / 1000;
    if (s >= 1) return s.toFixed(2) + 's';
    if (ms >= 1) return ms.toFixed(2) + 'ms';
    if (us >= 1) return us.toFixed(2) + 'µs';
    return ns + 'ns';
  }

  // ============================================================
  // 注册模块
  // ============================================================
  function cleanup() {
    stopPolling();
    stopWebSocket();
  }

  window.AdminModule = {
    render: render,
    cleanup: cleanup,
    _refreshMonitor: refreshMonitor,
    _triggerCron: triggerCron,
    _pauseCron: pauseCron,
    _resumeCron: resumeCron,
    _editSchedule: editSchedule,
    _editDesc: editDesc,
  };

})();
