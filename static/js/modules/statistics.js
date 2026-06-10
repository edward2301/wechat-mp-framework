/* ============================================================
   数据统计模块 (使用 ECharts) - 多子页支持
   路由: #/statistics/overview, #/statistics/users,
         #/statistics/messages, #/statistics/interfaces
   ============================================================ */

(function() {

  var echartsLoaded = false;
  var chartInstances = [];
  var today = new Date();
  var defaultStart = formatDate(new Date(today.getTime() - 30 * 24 * 60 * 60 * 1000));
  var defaultEnd = formatDate(today);
  var currentView = 'overview';

  // 子页路由映射
  var viewMap = {
    '#/statistics/overview':  { key: 'overview',  title: '概览报表' },
    '#/statistics/users':     { key: 'users',     title: '用户统计' },
    '#/statistics/messages':  { key: 'messages',  title: '消息统计' },
    '#/statistics/interfaces':{ key: 'interfaces',title: '接口统计' }
  };

  // 每个子页显示的图表
  var viewCharts = {
    overview: ['user_trend', 'message_trend', 'pie_gender', 'pie_msg_type'],
    users:    ['user_trend', 'pie_gender', 'pie_source'],
    messages: ['message_trend', 'pie_msg_type', 'heatmap'],
    interfaces: ['funnel']
  };

  // ============================================================
  // 加载 ECharts
  // ============================================================
  function loadECharts(callback) {
    if (typeof echarts !== 'undefined') {
      echartsLoaded = true;
      if (callback) callback();
      return;
    }
    var script = document.createElement('script');
    script.src = 'https://cdn.jsdelivr.net/npm/echarts@5/dist/echarts.min.js';
    script.onload = function() {
      echartsLoaded = true;
      if (callback) callback();
    };
    script.onerror = function() {
      Admin.showToast('ECharts 加载失败，请检查网络', 'error');
    };
    document.head.appendChild(script);
  }

  // ============================================================
  // 清理（AdminModule 卸载时调用）
  // ============================================================
  function cleanup() {
    chartInstances.forEach(function(chart) {
      if (chart && typeof chart.dispose === 'function') {
        chart.dispose();
      }
    });
    chartInstances = [];
    echartsLoaded = false;
  }

  // ============================================================
  // 日期校验
  // ============================================================
  function validateDates(startDate, endDate) {
    if (!startDate || !endDate) return true; // 使用默认值

    var start = new Date(startDate);
    var end = new Date(endDate);
    if (isNaN(start.getTime()) || isNaN(end.getTime())) {
      Admin.showToast('日期格式不正确', 'error');
      return false;
    }
    if (start > end) {
      Admin.showToast('开始日期不能晚于结束日期', 'error');
      return false;
    }

    var diffDays = (end - start) / (1000 * 60 * 60 * 24);
    if (diffDays > 365) {
      Admin.showToast('查询时间范围不能超过1年', 'error');
      return false;
    }
    return true;
  }

  // ============================================================
  // 渲染入口
  // ============================================================
  function render(container, route) {
    var hash = window.location.hash || '#/statistics/overview';
    var viewInfo = viewMap[hash] || viewMap['#/statistics/overview'];
    currentView = viewInfo.key;

    // 标签页定义
    var tabs = [
      { key: 'overview',  label: '📈 概览报表', hash: '#/statistics/overview' },
      { key: 'users',     label: '👤 用户统计', hash: '#/statistics/users' },
      { key: 'messages',  label: '💬 消息统计', hash: '#/statistics/messages' },
      { key: 'interfaces',label: '🔌 接口统计', hash: '#/statistics/interfaces' }
    ];

    // 构建子页切换栏
    var tabsHtml = '<div class="stats-tabs">';
    tabs.forEach(function(t) {
      var active = t.key === currentView ? ' active' : '';
      tabsHtml += '<span class="stats-tab' + active + '" data-hash="' + t.hash + '">' + t.label + '</span>';
    });
    tabsHtml += '</div>';

    // 图表容器 ID 定义
    var chartIds = [
      { id: 'chartUserTrend',   title: '用户趋势',      cols: 1 },
      { id: 'chartMsgTrend',    title: '消息趋势',      cols: 1 },
      { id: 'chartGender',      title: '性别分布',      cols: 2, sm: true },
      { id: 'chartMsgType',     title: '消息类型分布',  cols: 2, sm: true },
      { id: 'chartSource',      title: '来源分布',      cols: 2, sm: true },
      { id: 'chartHeatmap',     title: '消息热力图',    cols: 1 },
      { id: 'chartFunnel',      title: '用户漏斗',      cols: 1 }
    ];

    // 仅渲染当前视图需要的图表
    var activeCharts = viewCharts[currentView] || viewCharts.overview;
    var chartHtml = '';
    activeCharts.forEach(function(chartType) {
      var cfg = null;
      for (var i = 0; i < chartIds.length; i++) {
        if (chartIds[i].id === mapChartTypeToId(chartType)) {
          cfg = chartIds[i];
          break;
        }
      }
      if (!cfg) return;
      var containerClass = cfg.cols === 2 ? 'chart-grid-2col' : '';
      var boxClass = cfg.sm ? ' chart-box-sm' : '';
      chartHtml += '<div class="chart-container">' +
        '<div class="chart-header"><span class="chart-title">' + cfg.title + '</span></div>' +
        '<div id="' + cfg.id + '" class="chart-box' + boxClass + '"></div></div>';
    });

    container.innerHTML = [
      '<div class="page-header">',
      '  <h2 class="page-title">' + viewInfo.title + '</h2>',
      '</div>',
      tabsHtml,
      '<div class="stats-filter">',
      '  <label>日期范围：</label>',
      '  <input type="date" id="statsStartDate" value="' + defaultStart + '">',
      '  <span>至</span>',
      '  <input type="date" id="statsEndDate" value="' + defaultEnd + '">',
      '  <button class="btn btn-primary btn-sm" id="statsRefreshBtn">刷新</button>',
      '</div>',
      '<div id="statsLoading" class="loading-spinner" style="display:none;">',
      '  <span class="spinner"></span> 加载中...',
      '</div>',
      '<div id="statsOverview"></div>',
      chartHtml
    ].join('\n');

    // Tab 点击切换路由
    document.querySelectorAll('.stats-tab').forEach(function(tab) {
      tab.addEventListener('click', function() {
        Admin.loadPage(this.getAttribute('data-hash'));
      });
    });
    document.getElementById('statsRefreshBtn').addEventListener('click', refreshAll);

    loadECharts(function() {
      refreshAll();
    });
  }

  // chart_type 到 DOM id 的映射
  function mapChartTypeToId(chartType) {
    var map = {
      'user_trend': 'chartUserTrend',
      'message_trend': 'chartMsgTrend',
      'pie_gender': 'chartGender',
      'pie_msg_type': 'chartMsgType',
      'pie_source': 'chartSource',
      'heatmap': 'chartHeatmap',
      'funnel': 'chartFunnel'
    };
    return map[chartType] || 'chartUserTrend';
  }

  // ============================================================
  // 加载状态控制
  // ============================================================
  function showLoading() {
    var el = document.getElementById('statsLoading');
    if (el) el.style.display = 'block';
  }

  function hideLoading() {
    var el = document.getElementById('statsLoading');
    if (el) el.style.display = 'none';
  }

  // ============================================================
  // 刷新所有数据（按当前视图动态加载图表）
  // ============================================================
  function refreshAll() {
    var startDate = document.getElementById('statsStartDate').value || defaultStart;
    var endDate = document.getElementById('statsEndDate').value || defaultEnd;

    if (!validateDates(startDate, endDate)) return;

    var dateParam = '&start_date=' + startDate + '&end_date=' + endDate;

    showLoading();
    // 概览在所有视图中都加载
    var promises = [loadOverview(startDate, endDate)];

    // 按当前视图加载对应的图表
    var charts = viewCharts[currentView] || viewCharts.overview;
    charts.forEach(function(chartType) {
      var chartId = mapChartTypeToId(chartType);
      promises.push(loadChart(chartType, chartId, dateParam));
    });

    Promise.all(promises).then(function() {
      hideLoading();
    }).catch(function() {
      hideLoading();
    });
  }

  // ============================================================
  // 加载概览
  // ============================================================
  function loadOverview(startDate, endDate) {
    return api.get('/wechat/statistics/overview?start_date=' + startDate + '&end_date=' + endDate).then(function(data) {
      var us = data && data.user_stats ? data.user_stats : {};
      var ms = data && data.message_stats ? data.message_stats : {};
      var el = document.getElementById('statsOverview');

      // 使用组件模板构建统计卡片
      el.innerHTML = [
        '<div class="stats-grid">',
        Components.statCard('总用户', us.total_users || 0, 'primary'),
        Components.statCard('新增', us.new_users || 0, 'info'),
        Components.statCard('取消', us.unsubscribed || 0, 'warning'),
        Components.statCard('净增', us.net_growth || 0, ''),
        Components.statCard('总消息', ms.total_messages || 0, 'primary'),
        Components.statCard('日均', ms.avg_daily_messages || 0, 'info'),
        '</div>'
      ].join('\n');
    }).catch(function(err) {
      Admin.showToast('概览数据加载失败: ' + (err.message || '未知错误'), 'error');
    });
  }

  // ============================================================
  // 加载图表
  // ============================================================
  function loadChart(chartType, chartId, dateParam) {
    if (!echartsLoaded) return Promise.resolve();

    return api.get('/wechat/statistics/charts?chart_type=' + chartType + dateParam).then(function(chartData) {
      renderChart(chartId, chartData || {});
    }).catch(function(err) {
      var dom = document.getElementById(chartId);
      if (dom) {
        dom.innerHTML = '<div class="chart-error-state">图表加载失败</div>';
      }
    });
  }

  // ============================================================
  // 渲染图表
  // ============================================================
  function renderChart(containerId, chartData) {
    var dom = document.getElementById(containerId);
    if (!dom) return;

    // 清理旧的 chart 实例
    var oldChart = echarts.getInstanceByDom(dom);
    if (oldChart) {
      oldChart.dispose();
    }

    // 检查系列数据是否有效（非空且包含有效数据点）
    if (!chartData.series || !chartData.series.length || !hasValidData(chartData.series)) {
      dom.innerHTML = '<div class="chart-empty-state">暂无数据</div>';
      return;
    }

    var chart = echarts.init(dom);
    chartInstances.push(chart);

    var isPie = chartData.series[0].type === 'pie';
    var xData = (chartData.xaxis && chartData.xaxis.data) || [];

    // 当数据点较多时自动旋转 X 轴标签，避免重叠
    var labelRotate = 0;
    if (xData.length > 14) {
      labelRotate = 45;
    } else if (xData.length > 7) {
      labelRotate = 30;
    }

    var option = {
      tooltip: {
        trigger: isPie ? 'item' : 'axis',
        backgroundColor: 'rgba(255,255,255,0.95)',
        borderColor: '#e2e8f0',
        borderWidth: 1,
        textStyle: { color: '#334155', fontSize: 12 },
        formatter: isPie ? '{b}: {c} ({d}%)' : undefined
      }
    };

    if (!isPie) {
      option.legend = chartData.legend || { data: [] };
      option.grid = { left: '3%', right: '4%', bottom: '8%', containLabel: true };
      option.xAxis = {
        type: (chartData.xaxis && chartData.xaxis.type) || 'category',
        name: (chartData.xaxis && chartData.xaxis.name) || '',
        data: xData,
        axisLabel: {
          fontSize: 11,
          color: '#94a3b8',
          rotate: labelRotate,
          interval: 0,
          // 当旋转且数据过多时，跳过部分 label 避免拥挤
          hideOverlap: true
        },
        axisLine: { lineStyle: { color: '#e2e8f0' } }
      };

      var yAxisData = chartData.yaxis || [{ type: 'value', name: '' }];
      option.yAxis = yAxisData.map(function(ya) {
        return {
          type: ya.type || 'value',
          name: ya.name || '',
          min: ya.min !== undefined ? ya.min : null,
          max: ya.max !== undefined ? ya.max : null,
          axisLabel: { fontSize: 11, color: '#94a3b8' },
          splitLine: { lineStyle: { color: '#f1f5f9' } }
        };
      });
    }

    option.series = (chartData.series || []).map(function(s, idx) {
      // 根据系列名称语义分配颜色
      var semanticColor = assignSemanticColor(s);
      // 判断当前图是否为混合图（既有 bar 又有 line）
      var isMixed = chartData.series.some(function(other) {
        return other !== s && other.type !== s.type;
      });
      // 混合图中 line 禁用 smooth，避免平滑曲线导致顶点视觉偏移
      var isLine = s.type === 'line';
      var item = {
        name: s.name || '',
        type: s.type || 'line',
        data: s.data || [],
        smooth: isMixed && isLine ? false : (isLine ? true : false),
        connectNulls: false,
        symbol: 'circle',
        symbolSize: 6,
        barMaxWidth: 40,
        itemStyle: { color: semanticColor }
      };
      // 线系列额外单独配置颜色
      if (isLine) {
        item.lineStyle = { color: semanticColor, width: 2 };
        item.itemStyle.color = semanticColor;
      }
      if (s.area_style) {
        item.areaStyle = {
          color: {
            type: 'linear',
            x: 0, y: 0, x2: 0, y2: 1,
            colorStops: [
              { offset: 0, color: hexToRgba(semanticColor, 0.25) },
              { offset: 1, color: hexToRgba(semanticColor, 0.02) }
            ]
          }
        };
      }
      if (s.radius) item.radius = s.radius;
      if (s.center) item.center = s.center;
      return item;
    });
    chart.setOption(option, true);
    chart.resize();

    // 防抖处理 resize 事件，每次先移除旧监听器避免累积
    if (chart._resizeHandler) {
      window.removeEventListener('resize', chart._resizeHandler);
    }
    chart._resizeHandler = function() {
      clearTimeout(chart._resizeTimer);
      chart._resizeTimer = setTimeout(function() { chart.resize(); }, 200);
    };
    window.addEventListener('resize', chart._resizeHandler);
  }

  // ============================================================
  // 根据系列名称语义分配颜色
  // ============================================================
  function assignSemanticColor(series) {
    var name = (series.name || '').toLowerCase();
    // 负向指标 → 红色（取消关注、流失、取关）
    if (name.indexOf('取消') !== -1 || name.indexOf('流失') !== -1 || name.indexOf('取关') !== -1) {
      return '#ef4444';
    }
    // 正向指标 → 绿色（新增关注、关注总数）
    if (name.indexOf('新增') !== -1 || (name.indexOf('关注') !== -1 && name.indexOf('取消') === -1)) {
      return '#07c160';
    }
    // 净增长 → 蓝色（可正可负，中性追踪色）
    if (name.indexOf('净增') !== -1 || name === '净增长') {
      return '#3b82f6';
    }
    // 消息相关 → 用蓝色系
    if (name.indexOf('消息') !== -1 || name.indexOf('接口') !== -1) {
      return '#3b82f6';
    }
    // 其他 line 类型 → 蓝色
    if (series.type === 'line') {
      return '#3b82f6';
    }
    if (series.type === 'funnel') {
      return '#8b5cf6';
    }
    return '#07c160';
  }

  // ============================================================
  // 检查系列数据是否包含有效数据点
  // ============================================================
  function hasValidData(series) {
    return series.some(function(s) {
      var d = s.data;
      if (d === null || d === undefined) return false;
      // 数组格式
      if (Array.isArray(d)) return d.length > 0;
      // 对象格式（如 map[string]int64 反序列化的 JSON 对象）
      if (typeof d === 'object') return Object.keys(d).length > 0;
      // 数字格式
      return true;
    });
  }

  // ============================================================
  // 工具
  // ============================================================
  function formatDate(date) {
    var y = date.getFullYear();
    var m = String(date.getMonth() + 1).padStart(2, '0');
    var d = String(date.getDate()).padStart(2, '0');
    return y + '-' + m + '-' + d;
  }

  // 十六进制颜色转 rgba
  function hexToRgba(hex, alpha) {
    hex = hex.replace('#', '');
    if (hex.length === 3) {
      hex = hex[0] + hex[0] + hex[1] + hex[1] + hex[2] + hex[2];
    }
    var r = parseInt(hex.substring(0, 2), 16);
    var g = parseInt(hex.substring(2, 4), 16);
    var b = parseInt(hex.substring(4, 6), 16);
    return 'rgba(' + r + ',' + g + ',' + b + ',' + alpha + ')';
  }

  window.AdminModule = { render: render, cleanup: cleanup };
})();
