/* ============================================================
   仪表盘 — 大气布局设计
   ============================================================ */
(function() {
  'use strict';

  var sparklineOff = null;      // WSShared 取消订阅函数（cleanup 时调用）
  var cancelled = false;        // 取消标志：用户导航离开时设为 true，阻止已发起的异步请求覆写 DOM

  // 为 Promise 添加超时控制（仪表盘 4 个 API 任一挂起将导致永久 loading）
  var TIMEOUT_MARKER = '__dashboard_timeout__';
  function fetchWithTimeout(promise, ms) {
    return Promise.race([
      promise,
      new Promise(function(_, reject) {
        setTimeout(function() { reject(new Error(TIMEOUT_MARKER)); }, ms);
      })
    ]).catch(function(err) {
      var isTimeout = err && err.message === TIMEOUT_MARKER;
      console.warn('[Dashboard] 请求' + (isTimeout ? '超时' : '失败') + ':', isTimeout ? ms + 'ms' : (err && err.message || err));
      return null; // 超时/失败均返回 null，由上层根据 null 值展示 '-' 占位
    });
  }

  // 局部重试函数（闭包持有当前 container，避免依赖全局 AdminModule）
  function retryRender(container) {
    if (!cancelled) render(container);
  }

  async function render(container) {
    // 重置取消标志（新渲染开始）
    cancelled = false;

    // 骨架屏
    container.innerHTML = buildSkeleton();

    try {
      const today = new Date();
      // 使用本地日期构造替代 toISOString()，避免 UTC 时区偏移
      // toISOString() 返回 UTC 时间，当本地时区领先 UTC（如 UTC+8）且处于 00:00-07:59 时，
      // split('T')[0] 会返回昨天的日期，导致 "今日新增" 向后偏移一天
      const year = today.getFullYear();
      const month = String(today.getMonth() + 1).padStart(2, '0');
      const day = String(today.getDate()).padStart(2, '0');
      const todayStr = year + '-' + month + '-' + day;

      const [stats, todayStats, health, sparkline] = await Promise.all([
        fetchWithTimeout(api.get('/wechat/statistics/overview'), 10000),
        fetchWithTimeout(api.get('/wechat/statistics/users?start_date=' + todayStr + '&end_date=' + todayStr), 10000),
        fetchWithTimeout(api.get('/wechat/health'), 10000),
        fetchWithTimeout(api.get('/wechat/statistics/sparkline'), 10000)
      ]);

      // 异步请求完成后检查取消标志，避免覆写已导航离开的页面内容
      // 场景：用户快速从仪表盘切换到其他模块，而 await Promise.all 仍在等待
      if (cancelled) return;

      // 提取公众号类型
      var accountType = 'unknown';
      if (health && health.wechat_account) {
        accountType = health.wechat_account.account_type || 'unknown';
      }

      let html = '<div class="dash-container">';
      html += '<div class="dash-layout">';

      // ===== 左栏·主体内容 =====
      html += '<div class="dash-main">';

      // ===== 1. 欢迎横幅 =====
      html += buildWelcomeBanner();

      // ===== 2. 数据统计卡片 (加大、5列) =====
      if (stats && typeof stats === 'object') {
        html += renderStatCards(stats, todayStats);
      } else {
        // 不依赖 Components.emptyState 全局重试按钮（AdminModule.render 可能指向错误模块）
        // 使用闭包持有当前 container 的局部 retryRender
        html += '<div class="dash-empty">' +
          '<div class="dash-empty-icon">📊</div>' +
          '<div class="dash-empty-text">无法获取统计数据</div>' +
          '<button class="btn btn-primary" id="dash-retry-btn">重试</button>' +
          '</div>';
      }

      // ===== 3. 快捷入口 =====
      html += renderQuickActions();

      html += '</div>'; // .dash-main

      // ===== 4. 右栏·运行概况（置顶） =====
      html += '<div class="dash-sidebar">';
      html += renderSystemInfo(accountType, health, sparkline);
      html += '</div>'; // .dash-sidebar

      html += '</div>'; // .dash-layout
      html += '</div>'; // .dash-container

      container.innerHTML = html;

      // 绑定重试按钮（在空状态时）
      var retryBtn = container.querySelector('#dash-retry-btn');
      if (retryBtn) {
        retryBtn.addEventListener('click', function() { retryRender(container); });
      }

      // 绑定快捷入口点击
      container.querySelectorAll('.dash-quick-action').forEach(function(el) {
        el.addEventListener('click', function() {
          Admin.navigate(this.dataset.hash);
        });
      });

      // WebSocket 实时推送 sparkline 折线图数据
      startSparklineWS();

    } catch (err) {
      if (cancelled) return;
      container.innerHTML = '<div class="dash-empty">' +
        '<div class="dash-empty-icon">⚠️</div>' +
        '<div class="dash-empty-text">加载仪表盘数据失败：' + Admin.escapeHtml(err.message) + '</div>' +
        '<button class="btn btn-primary" id="dash-retry-btn">重试</button>' +
        '</div>';
      var retryBtnErr = container.querySelector('#dash-retry-btn');
      if (retryBtnErr) {
        retryBtnErr.addEventListener('click', function() { retryRender(container); });
      }
    }
  }

  // ============================================================
  //  组件构建
  // ============================================================

  function buildSkeleton() {
    return '' +
      '<div class="dash-layout">' +
        '<div class="dash-main">' +
          '<div class="dash-skeleton welcome"></div>' +
          '<div class="dash-stats-grid">' +
            '<div class="dash-skeleton"></div>' +
            '<div class="dash-skeleton"></div>' +
            '<div class="dash-skeleton"></div>' +
            '<div class="dash-skeleton"></div>' +
            '<div class="dash-skeleton"></div>' +
          '</div>' +
          '<div class="dash-skeleton dash-chart-area"></div>' +
        '</div>' +
        '<div class="dash-sidebar">' +
          '<div class="dash-skeleton dash-chart-large"></div>' +
        '</div>' +
      '</div>';
  }

  function buildWelcomeBanner() {
    var now = new Date();
    var hour = now.getHours();
    var greeting;
    if (hour < 6) greeting = '夜深了，注意休息';
    else if (hour < 12) greeting = '早上好';
    else if (hour < 14) greeting = '中午好';
    else if (hour < 18) greeting = '下午好';
    else if (hour < 22) greeting = '晚上好';
    else greeting = '夜深了，注意休息';

    var weekdays = ['日','一','二','三','四','五','六'];
    var day = now.getDate();

    return '' +
      '<div class="dash-welcome">' +
        '<div class="dash-welcome-stripes"></div>' +
        '<div class="dash-welcome-inner">' +
          '<div class="dash-welcome-text">' +
            '<div class="dash-welcome-greeting">' + Admin.escapeHtml(greeting) + '</div>' +
            '<div class="dash-welcome-title">微信公众号管理系统</div>' +
            '<div class="dash-welcome-sub">实时数据监控 · 全面掌握公众号运营动态</div>' +
          '</div>' +
          '<div class="dash-welcome-date">' +
            '<div class="date-day">' + day + '</div>' +
            '<div class="date-weekday">' +
              now.getFullYear() + '年' + (now.getMonth()+1) + '月 · 星期' + weekdays[now.getDay()] +
            '</div>' +
          '</div>' +
        '</div>' +
      '</div>';
  }

  function renderStatCards(stats, todayStats) {
    var userStats = stats.user_stats || {};
    var msgStats = stats.message_stats || {};
    var keywordStats = stats.keyword_stats || {};

    // 当 todayStats 获取失败时不应回退到 userStats.new_users
    // userStats.new_users 是统计区间总新增（默认30天），并非今日新增，回退会导致严重失真的数据
    var todayNewUsers = (todayStats && todayStats.new_users !== undefined)
      ? todayStats.new_users
      : null;

    var html = '<div class="dash-stats-grid">';

    html += buildStatCard({
      icon: '👥', label: '总用户数',
      value: fmtNum(userStats.total_users),
      accent: 'blue',
      footer: '所有已关注用户'
    });

    html += buildStatCard({
      icon: '🟢', label: '活跃用户',
      value: fmtNum(userStats.active_users),
      accent: 'green',
      footer: '近 30 天有互动行为的用户'
    });

    html += buildStatCard({
      icon: '✨', label: '今日新增',
      value: fmtNum(todayNewUsers),
      accent: 'orange',
      trend: (todayNewUsers !== null && todayNewUsers > 0) ? { direction: 'up', text: '持续增长' } : null,
      footer: '今日新关注用户'
    });

    html += buildStatCard({
      icon: '💬', label: '今日消息',
      // 后端 API 始终返回 snake_case 的 today_messages（且 Go int64 零值=0，永不为 undefined），
      // 原 ?? msgStats.todayMessages（camelCase）是死代码，已移除，避免误导后续维护
      value: fmtNum(msgStats.today_messages),
      accent: 'purple',
      footer: '今日收发消息总数'
    });

    html += buildStatCard({
      icon: '🔑', label: '关键词回复',
      value: fmtNum(keywordStats.total_rules),
      accent: 'teal',
      footer: '已配置的自动回复规则'
    });

    html += '</div>';
    return html;
  }

  function renderQuickActions() {
    var html = '<div class="dash-section u-mb-0">';
    html += '<div class="dash-section-header">';
    html += '<h2 class="dash-section-title"><span class="title-icon">⚡</span>快捷入口</h2>';
    html += '</div>';
    html += '<div class="dash-quick-actions">';

    var quickLinks = [
      { icon: '👤', label: '系统用户', hint: '后台账号管理', hash: '#/system/users' },
      { icon: '👥', label: '微信用户', hint: '粉丝管理与标签', hash: '#/wechat/users' },
      { icon: '📱', label: '自定义菜单', hint: '公众号菜单配置', hash: '#/wechat/menu' },
      { icon: '🔑', label: '关键词回复', hint: '自动回复规则', hash: '#/wechat/keywords' },
      { icon: '📈', label: '数据统计', hint: '数据分析报表', hash: '#/statistics/overview' },
      { icon: '🖼️', label: '素材', hint: '图文素材库', hash: '#/wechat/media' },
    ];

    quickLinks.forEach(function(link) {
      html += '' +
        '<div class="dash-quick-action" data-hash="' + link.hash + '">' +
          '<div class="qa-icon-wrap">' + link.icon + '</div>' +
          '<div class="qa-label">' + Admin.escapeHtml(link.label) + '</div>' +
          '<div class="qa-hint">' + Admin.escapeHtml(link.hint) + '</div>' +
        '</div>';
    });

    html += '</div></div>';
    return html;
  }

  function renderSystemInfo(accountType, health, sparkline) {
    var html = '<div class="dash-section u-mb-0">';
    html += '<div class="dash-section-header">';
    html += '<h2 class="dash-section-title"><span class="title-icon">ℹ️</span>运行概况</h2>';
    html += '</div>';
    html += '<div class="dash-info-card">';
    html += '<div class="dash-info-list">';

    // 提取各类别的 sparkline 数据
    var sp = unpackSparkline(sparkline);

    // 公众号类型 — 无 sparkline
    var typeLabel = accountType === 'service' ? '服务号' : (accountType === 'subscribe' ? '订阅号' : '未知');
    html += buildInfoItem('📡', '公众号类型', typeLabel);

    // 微信 API — spark:wxapi
    // /wechat/health 不包含微信 API 实时连通性检查
    // 改用 wechat_account 是否存在来判断配置状态（"已配置" 而非具误导性的 "已连接"）
    var wechatConfigOK = health && health.wechat_account;
    var wxStatusHtml = wechatConfigOK
      ? '<span class="info-status online"><span class="info-status-dot online"></span>已配置</span>'
      : '<span class="info-status"><span class="info-status-dot warning"></span>未配置</span>';
    html += buildInfoItem('🔗', '微信 API',
      wxStatusHtml,
      makeSparklineFromData(sp.wxapi.values, sp.wxapi.max, wechatConfigOK), 'wxapi');

    // Redis 缓存 — spark:redis
    var redisOK = health && health.redis && health.redis.connected;
    html += buildInfoItem('⚡', 'Redis 缓存', buildStatusHtml(redisOK),
      makeSparklineFromData(sp.redis.values, sp.redis.max, redisOK), 'redis');

    // 数据库 — spark:db
    var dbOK = health && health.database && health.database.connected;
    html += buildInfoItem('🗄️', '数据库', buildStatusHtml(dbOK),
      makeSparklineFromData(sp.db.values, sp.db.max, dbOK), 'db');

    // MinIO 对象存储 — spark:storage
    var storageOK = health && health.storage && health.storage.connected;
    html += buildInfoItem('💾', 'MinIO 存储', buildStatusHtml(storageOK),
      makeSparklineFromData(sp.storage.values, sp.storage.max, storageOK), 'storage');

    // MQ 消息队列 — spark:mq
    var mqOK = health && health.mq && health.mq.connected;
    html += buildInfoItem('📨', '消息队列', buildStatusHtml(mqOK),
      makeSparklineFromData(sp.mq.values, sp.mq.max, mqOK), 'mq');

    html += '</div></div></div>';
    return html;
  }

  // 解析多类别 sparkline 响应为易用的短键
  function unpackSparkline(sparkline) {
    function pick(shortKey) {
      var d = (sparkline && sparkline['spark:' + shortKey]) ? sparkline['spark:' + shortKey] : null;
      return { values: (d && d.values) ? d.values : [], max: (d && d.max) ? d.max : 1 };
    }
    return {
      msg:     pick('msg'),
      wxapi:   pick('wxapi'),
      redis:   pick('redis'),
      db:      pick('db'),
      storage: pick('storage'),
      mq:      pick('mq')
    };
  }

  function buildStatusHtml(ok) {
    return '<span class="info-status ' + (ok ? 'online' : '') + '">' +
      '<span class="info-status-dot ' + (ok ? 'online' : 'warning') + '"></span>' +
      (ok ? '正常' : '离线') +
      '</span>';
  }

  function buildInfoItem(icon, label, value, sparkline, sparkType) {
    var sparkHtml = '';
    if (sparkline) {
      sparkHtml = '<div class="info-sparkline" data-type="' + (sparkType || '') + '">' + sparkline + '</div>';
    }
    // 安全渲染 value — 只有以 '<' 开头（HTML 片段，如 buildStatusHtml 输出）才不经转义直接使用；
    // 否则必须经过 escapeHtml 转义，防止未来 typeLabel 等变为用户可控时引入 XSS
    var valueHtml;
    if (typeof value === 'string' && value.length > 0 && value.charAt(0) === '<') {
      valueHtml = value; // 安全 HTML 片段（由 buildStatusHtml 生成）
    } else {
      valueHtml = Admin.escapeHtml(String(value));
    }
    return '' +
      '<div class="dash-info-item">' +
        '<div class="info-icon">' + icon + '</div>' +
        '<div class="info-content">' +
          '<div class="info-label">' + Admin.escapeHtml(label) + '</div>' +
          '<div class="info-value">' + valueHtml + '</div>' +
        '</div>' +
        sparkHtml +
      '</div>';
  }

  // 用真实 24 小时数据生成 SVG 折线图 + 数量标签
  // viewBox: 0 0 240 50 — 240px 宽给 24 个点各留 10px，50px 高含顶部标签空间
  function makeSparklineFromData(values, maxVal, isOnline) {
    var W = 240, H = 50;
    var chartTop = 10;     // 顶部留白：给最大值标签
    var chartBottom = 42;  // 折线底部（留少量余量避免触碰 SVG 底边）
    var chartH = chartBottom - chartTop;

    var lineColor = isOnline ? '#4caf50' : '#f57c00';
    var fillColor = isOnline ? 'rgba(76,175,80,0.12)' : 'rgba(245,124,0,0.12)';
    var areaColor = isOnline ? 'rgba(76,175,80,0.04)' : 'rgba(245,124,0,0.04)';

    // ----- 构建坐标点 -----
    var points = []; // [{x, y, val}]
    var maxIdx = 0;
    for (var i = 0; i < 24; i++) {
      var val = values && i < values.length ? values[i] : 0;
      var ratio = maxVal > 0 ? val / maxVal : 0;
      var x = Math.round((i / 23) * W);
      var y = chartBottom - Math.round(ratio * chartH);
      points.push({ x: x, y: y, val: val });
      if (val > (points[maxIdx] && points[maxIdx].val || 0)) maxIdx = i;
    }

    // ----- 多段折线（polyline points 字符串）-----
    var polyPoints = '';
    for (i = 0; i < points.length; i++) {
      polyPoints += points[i].x + ',' + points[i].y + ' ';
    }

    // ----- 面积填充多边形 -----
    var areaPoints = '0,' + chartBottom + ' ' + polyPoints + ' ' + points[23].x + ',' + chartBottom;

    var svg = '<svg class="sparkline-svg" viewBox="0 0 ' + W + ' ' + H + '" preserveAspectRatio="none">';

    // 底部浅色填充
    svg += '<polygon points="' + areaPoints + '" fill="' + areaColor + '"/>';

    // 折线
    svg += '<polyline points="' + polyPoints + '" fill="none" stroke="' + lineColor + '" stroke-width="1.5" stroke-linejoin="round" stroke-linecap="round"/>';

    // 每个数据点的圆点
    for (i = 0; i < points.length; i++) {
      svg += '<circle cx="' + points[i].x + '" cy="' + points[i].y + '" r="1.2" fill="' + lineColor + '"/>';
    }

    // ----- 最大值标签（显示在峰值正上方）-----
    var pMax = points[maxIdx];
    svg += '<text x="' + pMax.x + '" y="' + (pMax.y - 3) + '" text-anchor="middle" font-size="8" fill="' + lineColor + '" font-weight="500">' + pMax.val + '</text>';

    // ----- 当前值标签（显示在最后一个点右侧）-----
    var pLast = points[23];
    svg += '<text x="' + (pLast.x + 3) + '" y="' + (pLast.y + 3) + '" text-anchor="start" font-size="8" fill="' + lineColor + '" font-weight="500">' + pLast.val + '</text>';

    // ----- 底部时间刻度（0h / 12h / 23h）-----
    svg += '<text x="2" y="49" text-anchor="start" font-size="7" fill="#999">0h</text>';
    svg += '<text x="' + (W / 2) + '" y="49" text-anchor="middle" font-size="7" fill="#999">12h</text>';
    svg += '<text x="' + (W - 2) + '" y="49" text-anchor="end" font-size="7" fill="#999">23h</text>';

    svg += '</svg>';
    return svg;
  }

  function buildStatCard(opts) {
    var trendHtml = '';
    if (opts.trend) {
      trendHtml = '' +
        '<span class="dash-stat-trend ' + opts.trend.direction + '">' +
          (opts.trend.direction === 'up' ? '↑ ' : '↓ ') + Admin.escapeHtml(opts.trend.text) +
        '</span>';
    }

    return '' +
      '<div class="dash-stat-card accent-' + opts.accent + '">' +
        '<div class="dash-stat-header">' +
          '<div class="dash-stat-icon">' + opts.icon + '</div>' +
          '<div class="dash-stat-label">' + Admin.escapeHtml(opts.label) + '</div>' +
        '</div>' +
        '<div class="dash-stat-value">' + Admin.escapeHtml(String(opts.value)) + '</div>' +
        '<div class="dash-stat-footer">' +
          (trendHtml || '<span>' + Admin.escapeHtml(opts.footer || '') + '</span>') +
        '</div>' +
      '</div>';
  }

  function fmtNum(val) {
    // 统一转换为数字，安全处理 NaN/Infinity/非数字类型
    // 问题：原实现直接 typeof val === 'number' 检查，
    //   NaN / Infinity 也会通过，导致显示 "NaN" / "Infinityw"
    //   非数字类型 return val 再由 String() 转出 "false" / "[object Object]"
    if (val === null || val === undefined) return '-';
    var n = Number(val);
    if (isNaN(n) || !isFinite(n)) return '-';
    // toLocaleString() 不指定 locale 在不同浏览器语言下会输出不一致的千位分隔符
    // 如 en-US → "1,000"、de-DE → "1.000"、fr-FR → "1 000"，管理面板应保持统一格式
    var fmt = n.toLocaleString('en-US');
    if (n >= 10000) {
      return (n / 10000).toFixed(1).replace(/\.0$/, '') + 'w';
    }
    return fmt;
  }

  // WebSocket 实时推送 sparkline 折线图（共享连接，仅订阅 sparkline_data）
  function startSparklineWS() {
    stopSparklineWS();
    sparklineOff = WSShared.on('sparkline_data', function(data) {
      if (!cancelled) updateSparklines(data);
    });
  }

  function stopSparklineWS() {
    if (sparklineOff) { sparklineOff(); sparklineOff = null; }
  }

  function cleanup() {
    // 设置取消标志，阻止已发起的异步请求完成后覆写新模块的 DOM
    cancelled = true;
    stopSparklineWS();
  }

  function updateSparklines(data) {
    // 检查取消标志，避免在用户离开仪表盘后仍操作 DOM
    // 场景：cleanup() 调用 stopSparklineWS() 期间，WebSocket close() 为异步操作，
    // 服务端仍可能在关闭前发送 sparkline_data 消息，导致 updateSparklines 在错误的页面上执行
    if (cancelled) return;
    document.querySelectorAll('.info-sparkline[data-type]').forEach(function(el) {
      var type = el.dataset.type;
      if (!type) return;
      var d = data['spark:' + type];
      if (!d || !d.values) return;
      var values = d.values;
      var maxVal = d.max || 1;
      var item = el.closest('.dash-info-item');
      var dot = item ? item.querySelector('.info-status-dot') : null;
      var isOnline = dot ? dot.classList.contains('online') : true;
      el.innerHTML = makeSparklineFromData(values, maxVal, isOnline);
    });
  }

  // 暴露模块（router 通过 cleanup 释放 WebSocket 等长连接资源）
  window.AdminModule = { render: render, cleanup: cleanup };
})();
