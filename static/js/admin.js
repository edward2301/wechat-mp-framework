/* ============================================================
   微信管理后台 - 核心框架
   ============================================================ */

const Admin = (function() {

  // ============================================================
  // 菜单配置
  // ============================================================
  const menuGroups = [
    {
      title: '仪表盘',
      items: [
        { icon: '📊', label: '仪表盘', hash: '#/dashboard' }
      ]
    },
    {
      title: '系统管理',
      items: [
        { icon: '👤', label: '系统用户', hash: '#/system/users' },
        { icon: '🖥', label: '系统监控', hash: '#/system/monitor' },
        { icon: '💾', label: '存储管理', hash: '#/system/storage' }
      ],
      divider: true
    },
    {
      title: '微信管理',
      items: [
        { icon: '👥', label: '微信用户', hash: '#/wechat/users' },
        { icon: '🚫', label: '黑名单', hash: '#/wechat/blacklist' },
        { icon: '🏷', label: '用户标签', hash: '#/wechat/tags' },
        { icon: '📱', label: '自定义菜单', hash: '#/wechat/menu' },
        { icon: '🔑', label: '关键词回复', hash: '#/wechat/keywords' },
        { icon: '🖼', label: '素材', hash: '#/wechat/media' },
        { icon: '📲', label: '二维码', hash: '#/wechat/qrcode' },
        { icon: '↗️', label: '二维码跳转', hash: '#/wechat/qrcodejump' },
        { icon: '🔗', label: '短链接', hash: '#/wechat/shortlink' },
        { icon: '🪪', label: 'JS-SDK', hash: '#/wechat/jssdk' },
        { icon: '📍', label: '地理位置', hash: '#/wechat/location' },
        { icon: '🔐', label: 'OAuth 授权', hash: '#/wechat/oauth' },
        { icon: '⚙️', label: '基础设置', hash: '#/wechat/settings' },
        { icon: '🤖', label: '自动回复', hash: '#/wechat/autoreply' }
      ],
      divider: true
    },
    {
      title: '客服管理',
      items: [
        { icon: '💬', label: '会话管理', hash: '#/conversation/sessions' },
        { icon: '⚠️', label: '异常管理', hash: '#/conversation/exceptions' },
        { icon: '👩‍💼', label: '客服账号', hash: '#/wechat/customservice' },
        { icon: '💭', label: '留言管理', hash: '#/wechat/comment' }
      ],
      divider: true
    },
    {
      title: '内容运营',
      items: [
        { icon: '📨', label: '模板消息', hash: '#/wechat/templates' },
        { icon: '📝', label: '草稿管理', hash: '#/wechat/draft' },
        { icon: '📡', label: '发布管理', hash: '#/wechat/publish' },
        { icon: '📢', label: '群发消息', hash: '#/wechat/mass' },
        { icon: '💳', label: '卡券管理', hash: '#/wechat/cards' },
        { icon: '🔔', label: '订阅通知', hash: '#/wechat/subscribe' },
        { icon: '🃏', label: '商品卡片', hash: '#/wechat/productcard' }
      ],
      divider: true
    },
    {
      title: '一物一码',
      items: [
        { icon: '📦', label: '码申请', hash: '#/wechat/marketcode' },
        { icon: '✅', label: '码激活', hash: '#/wechat/marketcode/active' }
      ],
      divider: true
    },
    {
      title: '微信生态',
      items: [
        { icon: '🏪', label: '门店小程序', hash: '#/wechat/store' },
        { icon: '🏥', label: '就医助手', hash: '#/wechat/medical' },
        { icon: '🧾', label: '电子发票', hash: '#/wechat/invoice' },
        { icon: '📋', label: '非税票据', hash: '#/wechat/nontax' },
        { icon: '🤖', label: 'AI接口', hash: '#/wechat/ai' },
        { icon: '📄', label: 'OCR识别', hash: '#/wechat/ocr' },
        { icon: '🖼️', label: '图像处理', hash: '#/wechat/image' }
      ],
      divider: true
    },
    {
      title: '数据统计',
      items: [
        { icon: '📈', label: '概览报表', hash: '#/statistics/overview' },
        { icon: '👤', label: '用户统计', hash: '#/statistics/users' },
        { icon: '💬', label: '消息统计', hash: '#/statistics/messages' },
        { icon: '🔌', label: '接口统计', hash: '#/statistics/interfaces' }
      ],
      divider: true
    },
    {
      title: '支付管理',
      items: [
        { icon: '💰', label: '订单管理', hash: '#/pay/orders' },
        { icon: '↩', label: '退款管理', hash: '#/pay/refunds' },
        { icon: '💸', label: '转账记录', hash: '#/pay/transfers' },
        { icon: '📊', label: '分账管理', hash: '#/pay/profitsharing' }
      ]
    }
  ];

  // 菜单 hash -> 模块配置
  const routeMap = {
    '#/dashboard':                     { module: 'dashboard',         label: '仪表盘' },
    '#/system/users':                  { module: 'users',             label: '系统用户' },
    '#/system/monitor':                { module: 'system',            label: '系统监控' },
    '#/system/storage':                { module: 'storage-manager',   label: '存储管理' },
    '#/wechat/users':                  { module: 'wechat-users',      label: '微信用户' },
    '#/wechat/blacklist':              { module: 'wechat-blacklist',  label: '黑名单' },
    '#/wechat/tags':                   { module: 'tags',              label: '用户标签' },
    '#/wechat/menu':                   { module: 'menu',              label: '自定义菜单' },
    '#/wechat/keywords':               { module: 'keywords',          label: '关键词回复' },
    '#/wechat/media':                  { module: 'media',             label: '素材' },
    '#/wechat/qrcode':                 { module: 'qrcode',            label: '二维码' },
    '#/wechat/qrcodejump':             { module: 'qrcodejump',        label: '二维码跳转' },
    '#/wechat/shortlink':              { module: 'shortlink',         label: '短链接' },
    '#/wechat/jssdk':                  { module: 'jssdk',             label: 'JS-SDK' },
    '#/wechat/location':               { module: 'location',          label: '地理位置' },
    '#/wechat/oauth':                  { module: 'oauth',             label: 'OAuth 授权' },
    '#/wechat/settings':               { module: 'settings',          label: '基础设置' },
    '#/wechat/autoreply':              { module: 'autoreply',         label: '自动回复' },
    '#/conversation/sessions':          { module: 'conversation',      label: '会话管理' },
    '#/conversation/exceptions':        { module: 'conversation',      label: '异常管理' },
    '#/wechat/customservice':           { module: 'customservice',     label: '客服账号' },
    '#/wechat/comment':                 { module: 'comment',           label: '留言管理' },
    '#/wechat/templates':              { module: 'templates',         label: '模板消息' },
    '#/wechat/draft':                  { module: 'draft',             label: '草稿管理' },
    '#/wechat/publish':                { module: 'publish',           label: '发布管理' },
    '#/wechat/mass':                   { module: 'mass',              label: '群发消息' },
    '#/wechat/cards':                  { module: 'cards',             label: '卡券管理' },
    '#/wechat/subscribe':              { module: 'subscribe',         label: '订阅通知' },
    '#/wechat/productcard':            { module: 'productcard',       label: '商品卡片' },
    '#/wechat/marketcode':             { module: 'marketcode',        label: '码申请' },
    '#/wechat/marketcode/active':       { module: 'marketcode',        label: '码激活' },
    '#/wechat/store':                  { module: 'store',             label: '门店小程序' },
    '#/wechat/medical':                { module: 'medical',           label: '就医助手' },
    '#/wechat/invoice':                { module: 'invoice',           label: '电子发票' },
    '#/wechat/nontax':                 { module: 'nontax',            label: '非税票据' },
    '#/wechat/ai':                     { module: 'ai',                label: 'AI接口' },
    '#/wechat/ocr':                    { module: 'ocr',               label: 'OCR识别' },
    '#/wechat/image':                  { module: 'image',             label: '图像处理' },
    '#/statistics/overview':           { module: 'statistics',        label: '概览报表' },
    '#/statistics/users':              { module: 'statistics',        label: '用户统计' },
    '#/statistics/messages':           { module: 'statistics',        label: '消息统计' },
    '#/statistics/interfaces':         { module: 'statistics',        label: '接口统计' },
    '#/pay/orders':                    { module: 'pay',               label: '订单管理' },
    '#/pay/refunds':                   { module: 'pay',               label: '退款管理' },
    '#/pay/transfers':                 { module: 'pay',               label: '转账记录' },
    '#/pay/profitsharing':             { module: 'pay',               label: '分账管理' },
  };

  // ============================================================
  // 渲染布局
  // ============================================================
  function renderLayout() {
    const app = document.getElementById('app');

    // 优先使用模板加载布局，否则使用内联HTML
    if (Templates && Templates.cache['layout']) {
      app.innerHTML = Templates.render('layout');
    } else {
      app.innerHTML = `
        <div class="layout">
          <nav class="navbar">
            <button class="hamburger-btn" id="hamburgerBtn" aria-label="打开菜单">
              <svg width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round"><line x1="3" y1="6" x2="21" y2="6"/><line x1="3" y1="12" x2="21" y2="12"/><line x1="3" y1="18" x2="21" y2="18"/></svg>
            </button>
            <div class="navbar-logo">
              <img src="/static/img/logo.svg" alt="logo">
              <span class="navbar-title">微信公众号管理系统</span>
            </div>
            <div class="navbar-right">
              <span class="navbar-user" id="navbarUser"></span>
              <button class="btn-logout" onclick="Admin.logout()">退出登录</button>
            </div>
          </nav>
          <aside class="sidebar" id="sidebar"></aside>
          <main class="main" id="mainContent">
            <div class="breadcrumb" id="breadcrumb"></div>
            <div id="pageContent"></div>
          </main>
        </div>
        <div class="toast-container" id="toastContainer"></div>
      `;
    }

    renderSidebar();
    updateNavbarUser();

    // 监听 hash 变化
    window.addEventListener('hashchange', onHashChange);
    // 初始导航（直接调用 onHashChange，因为 hashchange 可能不会在同 hash 时触发）
    const hash = window.location.hash || '#/dashboard';
    onHashChange();
  }

  function renderSidebar() {
    const sidebar = document.getElementById('sidebar');
    let html = '';
    menuGroups.forEach((group, index) => {
      // 分组分割线
      if (index > 0 && group.divider) {
        html += `<div class="sidebar-divider"></div>`;
      }
      html += `<div class="sidebar-section">`;
      // 分组标题
      html += `<div class="sidebar-section-header" data-group="${index}">
        <span class="sidebar-section-title">${group.title}</span>
        <button class="sidebar-group-toggle" aria-label="展开/收起">
          <span class="group-toggle-icon">▾</span>
        </button>
      </div>`;
      // 菜单项
      html += `<div class="sidebar-items" id="group-items-${index}">`;
      group.items.forEach(item => {
        const active = window.location.hash === item.hash ? ' active' : '';
        html += `<div class="sidebar-item${active}" data-hash="${item.hash}" role="button" tabindex="0">
          <span class="icon">${item.icon}</span>
          <span class="item-text">${item.label}</span>
        </div>`;
      });
      html += `</div>`;
      html += `</div>`;
    });
    sidebar.innerHTML = html;

    // 侧边栏菜单项点击
    sidebar.querySelectorAll('.sidebar-item').forEach(el => {
      el.addEventListener('click', function() {
        const hash = this.dataset.hash;
        navigate(hash);
        closeMobileSidebar();
      });
      // 键盘支持
      el.addEventListener('keydown', function(e) {
        if (e.key === 'Enter' || e.key === ' ') {
          e.preventDefault();
          const hash = this.dataset.hash;
          navigate(hash);
          closeMobileSidebar();
        }
      });
    });

    // 一级菜单折叠/展开（点击整个标题行触发）
    sidebar.querySelectorAll('.sidebar-section-header').forEach(el => {
      el.addEventListener('click', function(e) {
        // 如果点击的是子菜单项链接，不触发折叠
        if (e.target.closest('.sidebar-item')) return;
        const idx = this.dataset.group;
        const items = document.getElementById('group-items-' + idx);
        if (!items) return;
        const isOpen = items.classList.contains('group-open');
        const icon = this.querySelector('.group-toggle-icon');
        if (isOpen) {
          items.classList.remove('group-open');
          if (icon) icon.textContent = '▾';
        } else {
          items.classList.add('group-open');
          if (icon) icon.textContent = '▴';
        }
      });
    });

    // 默认展开第一个分组
    const firstItems = document.getElementById('group-items-0');
    if (firstItems) {
      firstItems.classList.add('group-open');
      const firstToggle = sidebar.querySelector('.sidebar-section-header[data-group="0"] .group-toggle-icon');
      if (firstToggle) firstToggle.textContent = '▴';
    }

    initMobileSidebar();
  }

  function initMobileSidebar() {
    const hamburger = document.getElementById('hamburgerBtn');
    const sidebar = document.getElementById('sidebar');
    const overlay = document.getElementById('sidebarOverlay');

    if (!hamburger || !sidebar) return;

    // 汉堡按钮点击
    hamburger.addEventListener('click', function() {
      const isOpen = sidebar.classList.contains('mobile-open');
      if (isOpen) {
        closeMobileSidebar();
      } else {
        openMobileSidebar();
      }
    });

    // 遮罩点击关闭
    if (overlay) {
      overlay.addEventListener('click', closeMobileSidebar);
    }

    // ESC 键关闭
    document.addEventListener('keydown', function(e) {
      if (e.key === 'Escape') {
        closeMobileSidebar();
      }
    });

    // 窗口大小变化时自动关闭
    window.addEventListener('resize', function() {
      if (window.innerWidth > 1024) {
        closeMobileSidebar();
      }
    });
  }

  function openMobileSidebar() {
    const sidebar = document.getElementById('sidebar');
    const hamburger = document.getElementById('hamburgerBtn');
    const overlay = document.getElementById('sidebarOverlay');
    if (!sidebar) return;
    sidebar.classList.add('mobile-open');
    if (hamburger) hamburger.classList.add('active');
    if (overlay) {
      overlay.classList.add('active');
    }
    document.body.classList.add('body-lock');
  }

  function closeMobileSidebar() {
    const sidebar = document.getElementById('sidebar');
    const hamburger = document.getElementById('hamburgerBtn');
    const overlay = document.getElementById('sidebarOverlay');
    if (!sidebar) return;
    sidebar.classList.remove('mobile-open');
    if (hamburger) hamburger.classList.remove('active');
    if (overlay) overlay.classList.remove('active');
    document.body.classList.remove('body-lock');
  }

  function updateSidebarActive(hash) {
    document.querySelectorAll('.sidebar-item').forEach(el => {
      el.classList.toggle('active', el.dataset.hash === hash);
    });
  }

  function updateNavbarUser() {
    const user = JSON.parse(localStorage.getItem('admin_user') || '{}');
    const el = document.getElementById('navbarUser');
    if (user && user.username) {
      el.textContent = user.username + (user.role ? ' (' + user.role + ')' : '');
    } else {
      el.textContent = '未登录';
    }
  }

  function updateBreadcrumb(label) {
    const el = document.getElementById('breadcrumb');
    if (label) {
      el.innerHTML = `<span>首页</span><span class="sep">/</span><span>${label}</span>`;
    } else {
      el.innerHTML = '';
    }
  }

  // ============================================================
  // 路由导航
  // ============================================================
  function navigate(hash) {
    if (!hash || hash === '#/') hash = '#/dashboard';
    window.location.hash = hash;
    // 注意：hashchange 事件会触发 onHashChange，所以 navigate 只设置 hash
  }

  function onHashChange() {
    const hash = window.location.hash || '#/dashboard';
    updateSidebarActive(hash);

    const route = routeMap[hash];
    if (!route) {
      loadPage('#/dashboard');
      return;
    }

    updateBreadcrumb(route.label);

    // 更新页面标题为 "页面名称 - 系统名称"
    const systemTitle = window.SYSTEM_TITLE || '微信公众号管理系统';
    document.title = route.label + ' - ' + systemTitle;

    loadModule(route.module, route.label);
  }

  async function loadModule(moduleName, label) {
    const container = document.getElementById('pageContent');

    // 模块生命周期：离开当前模块前调用 cleanup 释放资源（WebSocket/定时器等）
    if (window.AdminModule && typeof window.AdminModule.cleanup === 'function') {
      try { window.AdminModule.cleanup(); } catch (e) { console.warn('Module cleanup error:', e); }
    }

    container.innerHTML = `<div class="loading"><div class="spinner"></div>加载中...</div>`;

    try {
      // 根据模块名称加载对应的 JS 文件（带时间戳破缓存）
      const mod = await loadScript('/static/js/modules/' + moduleName + '.js?_t=' + Date.now());
      if (mod && typeof mod.render === 'function') {
        mod.render(container, routeMap[window.location.hash] || {});
      } else {
        // 未实现的模块显示提示
        container.innerHTML = `
          <div class="empty-state">
            <div class="empty-icon">🚧</div>
            <div class="empty-text">「${label}」页面正在开发中...</div>
          </div>
        `;
      }
    } catch (err) {
      console.error('Module load error:', err);
      container.innerHTML = `
        <div class="empty-state">
          <div class="empty-icon">⚠️</div>
          <div class="empty-text">页面加载失败</div>
          <button class="btn btn-outline" onclick="location.reload()">刷新重试</button>
        </div>
      `;
    }
  }

  function loadPage(hash) {
    window.location.hash = hash;
  }

  // ============================================================
  // 模块缓存
  // ============================================================
  const moduleCache = {};

  // ============================================================
  // 动态加载脚本
  // ============================================================
  function loadScript(src) {
    return new Promise((resolve, reject) => {
      // 如果已有缓存，恢复全局引用后直接使用
      if (moduleCache[src]) {
        window.AdminModule = moduleCache[src];
        resolve(moduleCache[src]);
        return;
      }

      // 清空旧模块引用，防止加载失败时错误缓存上一个模块
      delete window.AdminModule;

      const script = document.createElement('script');
      script.src = src;
      script.onload = function() {
        const mod = window.AdminModule || null;
        if (mod && typeof mod.render === 'function') {
          moduleCache[src] = mod;
        }
        resolve(mod);
      };
      script.onerror = function() {
        document.head.removeChild(script);
        resolve(null);
      };
      document.head.appendChild(script);
    });
  }

  // ============================================================
  // 弹窗 (Modal)
  // ============================================================
  function showModal(options) {
    closeModal();
    const overlay = document.createElement('div');
    overlay.className = 'modal-overlay';
    overlay.id = 'modalOverlay';
    overlay.innerHTML = `
      <div class="modal">
        <div class="modal-header">
          <span class="modal-title">${options.title || ''}</span>
          <button class="modal-close" onclick="Admin.closeModal()">×</button>
        </div>
        <div class="modal-body" id="modalBody">${options.body || ''}</div>
        <div class="modal-footer" id="modalFooter">
          <button class="btn btn-outline" onclick="Admin.closeModal()">取消</button>
          <button class="btn btn-primary" id="modalConfirmBtn">${options.confirmText || '确定'}</button>
        </div>
      </div>
    `;
    document.body.appendChild(overlay);

    // 移除点击遮罩关闭的功能（用户要求不点击旁边就消失）

    if (options.onConfirm) {
      document.getElementById('modalConfirmBtn').addEventListener('click', options.onConfirm);
    }
    if (options.onOpen) {
      options.onOpen();
    }

    // 自动聚焦第一个 input
    setTimeout(() => {
      const firstInput = document.querySelector('#modalBody input, #modalBody select, #modalBody textarea');
      if (firstInput) firstInput.focus();
    }, 100);
  }

  function closeModal() {
    const overlay = document.getElementById('modalOverlay');
    if (overlay) {
      overlay.remove();
    }
  }

  // ============================================================
  // 确认弹窗
  // ============================================================
  function confirm(options) {
    const overlay = document.createElement('div');
    overlay.className = 'confirm-overlay';
    overlay.innerHTML = `
      <div class="confirm-box">
        <div class="confirm-icon">${options.icon || '⚠️'}</div>
        <div class="confirm-text">${options.text || '确定执行此操作吗？'}</div>
        <div class="confirm-actions">
          <button class="btn btn-outline" id="confirmCancelBtn">取消</button>
          <button class="btn ${options.danger ? 'btn-danger' : 'btn-primary'}" id="confirmOkBtn">${options.confirmText || '确定'}</button>
        </div>
      </div>
    `;
    document.body.appendChild(overlay);

    overlay.addEventListener('click', function(e) {
      if (e.target === this) overlay.remove();
    });

    document.getElementById('confirmCancelBtn').addEventListener('click', function() {
      overlay.remove();
      if (options.onCancel) options.onCancel();
    });

    document.getElementById('confirmOkBtn').addEventListener('click', function() {
      overlay.remove();
      if (options.onOk) options.onOk();
    });
  }

  // ============================================================
  // Toast 提示
  // ============================================================
  function showToast(message, type) {
    type = type || 'success';
    const container = document.getElementById('toastContainer');
    if (!container) return;

    const toast = document.createElement('div');
    toast.className = 'toast ' + type;
    toast.textContent = message;
    container.appendChild(toast);

    setTimeout(() => {
      toast.classList.add('toast-exit');
      setTimeout(() => toast.remove(), 300);
    }, 3000);
  }

  // ============================================================
  // 侧面板 (Drawer)
  // ============================================================
  function showDrawer(options) {
    closeDrawer();
    const overlay = document.createElement('div');
    overlay.className = 'drawer-overlay';
    overlay.id = 'drawerOverlay';
    overlay.addEventListener('click', function(e) {
      if (e.target === this) closeDrawer();
    });
    document.body.appendChild(overlay);

    const drawer = document.createElement('div');
    drawer.className = 'drawer';
    drawer.id = 'drawer';
    drawer.innerHTML = `
      <div class="drawer-header">
        <span class="drawer-title">${options.title || ''}</span>
        <button class="modal-close" onclick="Admin.closeDrawer()">×</button>
      </div>
      <div class="drawer-body" id="drawerBody">${options.body || ''}</div>
    `;
    document.body.appendChild(drawer);
    if (options.onOpen) options.onOpen();
  }

  function closeDrawer() {
    const overlay = document.getElementById('drawerOverlay');
    const drawer = document.getElementById('drawer');
    if (overlay) overlay.remove();
    if (drawer) drawer.remove();
  }

  // ============================================================
  // 分页渲染
  // ============================================================
  function renderPagination(container, current, total, totalCount, callback) {
    if (total <= 1 && totalCount <= 20) {
      container.classList.add('pagination-hide');
      return;
    }
    container.classList.remove('pagination-hide');

    let html = '';
    // 上一页
    html += `<button class="page-btn" data-page="${current - 1}" ${current <= 1 ? 'disabled' : ''}>上一页</button>`;

    // 页码
    const maxShow = 7;
    let start = Math.max(1, current - Math.floor(maxShow / 2));
    let end = Math.min(total, start + maxShow - 1);
    if (end - start < maxShow - 1) {
      start = Math.max(1, end - maxShow + 1);
    }

    if (start > 1) {
      html += `<button class="page-btn" data-page="1">1</button>`;
      if (start > 2) html += `<span class="page-btn pagination-ellipsis">…</span>`;
    }
    for (let i = start; i <= end; i++) {
      html += `<button class="page-btn ${i === current ? 'active' : ''}" data-page="${i}">${i}</button>`;
    }
    if (end < total) {
      if (end < total - 1) html += `<span class="page-btn pagination-ellipsis">…</span>`;
      html += `<button class="page-btn" data-page="${total}">${total}</button>`;
    }

    // 下一页
    html += `<button class="page-btn" data-page="${current + 1}" ${current >= total ? 'disabled' : ''}>下一页</button>`;

    container.innerHTML = html;

    // 事件绑定
    container.querySelectorAll('.page-btn[data-page]').forEach(btn => {
      btn.addEventListener('click', function() {
        const page = parseInt(this.dataset.page);
        if (page && page !== current) callback(page);
      });
    });
  }

  // ============================================================
  // 表格渲染
  // ============================================================
  function renderTable(container, columns, data) {
    if (!data || data.length === 0) {
      container.innerHTML = `
        <div class="empty-state">
          <div class="empty-icon">📭</div>
          <div class="empty-text">暂无数据</div>
        </div>
      `;
      return;
    }

    let html = `<table class="data-table"><thead><tr>`;
    columns.forEach(col => {
      html += `<th>${col.label}</th>`;
    });
    html += `</tr></thead><tbody>`;

    data.forEach((row, idx) => {
      html += `<tr>`;
      columns.forEach(col => {
        let val = '';
        if (typeof col.render === 'function') {
          val = col.render(row, idx);
        } else if (col.field) {
          val = row[col.field] !== undefined && row[col.field] !== null ? row[col.field] : '';
        }
        html += `<td>${val}</td>`;
      });
      html += `</tr>`;
    });

    html += `</tbody></table>`;
    container.innerHTML = html;
  }

  // ============================================================
  // 表单构建
  // ============================================================
  function buildForm(fields, data) {
    data = data || {};
    let html = '';
    fields.forEach(f => {
      const val = data[f.name] !== undefined ? data[f.name] : (f.default || '');
      const required = f.required ? ' required' : '';
      const type = f.type || 'text';
      const placeholder = f.placeholder || '';

      html += `<div class="form-group">`;
      html += `<label${required ? ' class="required"' : ''}>${f.label}</label>`;

      if (type === 'select') {
        html += `<select class="form-control" name="${f.name}" id="field_${f.name}">`;
        if (f.options) {
          f.options.forEach(opt => {
            const selected = String(val) === String(opt.value) ? ' selected' : '';
            html += `<option value="${opt.value}"${selected}>${opt.label}</option>`;
          });
        }
        html += `</select>`;
      } else if (type === 'textarea') {
        html += `<textarea class="form-control" name="${f.name}" id="field_${f.name}" placeholder="${placeholder}">${val}</textarea>`;
      } else {
        html += `<input class="form-control" type="${type}" name="${f.name}" id="field_${f.name}" value="${val}" placeholder="${placeholder}">`;
      }

      html += `</div>`;
    });
    return html;
  }

  function getFormValues(fields) {
    const data = {};
    fields.forEach(f => {
      const el = document.getElementById('field_' + f.name);
      if (el) {
        let val = el.value;
        // select 的 value 永远是字符串：数值选项转 number，文本选项保持字符串
        if (f.type === 'select' && !isNaN(val) && val !== '') {
          // 检查 options 中是否有对应的文本值（避免把 role 等字符串选项误转 number）
          const opt = f.options && f.options.find(o => String(o.value) === val);
          if (opt && typeof opt.value === 'number') {
            val = Number(val);
          }
        }
        data[f.name] = val;
      }
    });
    return data;
  }

  // ============================================================
  // 工具
  // ============================================================
  function formatTime(isoStr) {
    if (!isoStr) return '-';
    try {
      const d = new Date(isoStr);
      const pad = n => String(n).padStart(2, '0');
      return d.getFullYear() + '-' + pad(d.getMonth() + 1) + '-' + pad(d.getDate()) +
        ' ' + pad(d.getHours()) + ':' + pad(d.getMinutes());
    } catch (e) {
      return isoStr;
    }
  }

  // 使用 Utils 中的工具函数
  const escapeHtml = Utils.escapeHtml;
  const formatSize = Utils.formatSize;

  // ============================================================
  // 带加载状态的 API 请求（内部使用）
  // ============================================================
  async function requestWithLoading(container, apiFn, options) {
    options = options || {};
    Utils.showLoading(container, options.loadingMessage);
    try {
      return await apiFn();
    } catch (err) {
      Utils.showError(container, err.message, options.onRetry);
      throw err;
    }
  }

  // ============================================================
  // 登录 / 登出
  // ============================================================
  function logout() {
    localStorage.removeItem('admin_token');
    localStorage.removeItem('admin_user');
    showToast('已退出登录', 'info');
    setTimeout(() => {
      window.location.href = '/admin';
    }, 500);
  }

  // ============================================================
  // 初始化
  // ============================================================
  async function init() {
    // 如果存在登录框（登录页面），不初始化管理后台
    if (document.getElementById('loginBox') && document.getElementById('loginBox').style.display !== 'none') {
      return;
    }
    // 检查登录状态
    const token = localStorage.getItem('admin_token');
    if (!token) {
      return;
    }

    // 预验证 token 有效性（Redis 清除后 localStorage 中的 token 已失效）
    // 在渲染管理后台之前验证，避免无效 token 导致报错页面闪现
    try {
      var resp = await fetch('/auth/profile', {
        headers: { 'Authorization': 'Bearer ' + token }
      });
      if (!resp.ok) throw new Error('token invalid');
      var json = await resp.json();
      if (json.code !== 0) throw new Error('token invalid');
    } catch (err) {
      // Token 无效：清除本地状态，直接显示登录框
      localStorage.removeItem('admin_token');
      localStorage.removeItem('admin_user');
      document.getElementById('loginBox').style.display = 'flex';
      // 使用登录页面的 showToast 函数提示过期
      if (typeof showToast === 'function') {
        showToast('会话已过期，请重新登录', 'error');
      }
      return;
    }

    renderLayout();
  }

  // 公开 API
  return {
    init: init,
    navigate: navigate,
    showModal: showModal,
    closeModal: closeModal,
    confirm: confirm,
    showToast: showToast,
    showDrawer: showDrawer,
    closeDrawer: closeDrawer,
    renderPagination: renderPagination,
    renderTable: renderTable,
    buildForm: buildForm,
    getFormValues: getFormValues,
    formatTime: formatTime,
    escapeHtml: escapeHtml,
    formatSize: formatSize,
    logout: logout,
    loadPage: loadPage,
    routeMap: routeMap,
    requestWithLoading: requestWithLoading,
    showLoading: Utils.showLoading,
    showError: Utils.showError,
    showEmpty: Utils.showEmpty,
  };
})();

// DOM 加载完成后初始化
document.addEventListener('DOMContentLoaded', function() {
  Admin.init();
});
