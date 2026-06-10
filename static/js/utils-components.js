/* ============================================================
   组件模板工具 - 可复用的HTML渲染函数
   ============================================================ */

const Components = (function() {
  const escapeHtml = Utils.escapeHtml;

  // ============================================================
  // 通用组件
  // ============================================================

  // 空状态
  function emptyState(message, icon, showRetry) {
    const iconMap = icon || '📭';
    return `
      <div class="empty-state">
        <div class="empty-icon">${iconMap}</div>
        <div class="empty-text">${escapeHtml(message)}</div>
        ${showRetry ? '<button class="btn btn-primary" onclick="AdminModule.render(document.getElementById(\'pageContent\'))">重试</button>' : ''}
      </div>
    `;
  }

  // 加载状态
  function loading(message) {
    return `
      <div class="loading">
        <div class="spinner"></div>
        <p>${escapeHtml(message || '加载中...')}</p>
      </div>
    `;
  }

  // 开发中状态
  function developing(label) {
    return `
      <div class="empty-state">
        <div class="empty-icon">🚧</div>
        <div class="empty-text">「${escapeHtml(label)}」页面正在开发中...</div>
      </div>
    `;
  }

  // ============================================================
  // 表格组件
  // ============================================================

  // 用户表格行
  function userTableRow(user) {
    const statusHtml = user.status === 'active' || user.status === 1
      ? '<span class="badge badge-success">启用</span>'
      : '<span class="badge badge-danger">禁用</span>';

    // 超级管理员特殊标识
    const isSuperAdmin = user.username === 'admin';
    const usernameHtml = isSuperAdmin
      ? '<strong>' + escapeHtml(user.username) + '</strong> <span class="badge badge-warning">超级管理员</span>'
      : '<strong>' + escapeHtml(user.username) + '</strong>';

    let actionsHtml;
    if (isSuperAdmin) {
      // 超级管理员：只能修改密码
      actionsHtml = `
        <button class="btn btn-text btn-sm" onclick="window.AdminModule._showEdit('${user.id}')">编辑</button>
        <button class="btn btn-text btn-sm" onclick="window.AdminModule._showPassword('${user.id}')">密码</button>
        <span class="text-muted btn-sm disabled-text">角色</span>
        <span class="text-muted btn-sm disabled-text">删除</span>
      `;
    } else {
      actionsHtml = `
        <button class="btn btn-text btn-sm" onclick="window.AdminModule._showEdit('${user.id}')">编辑</button>
        <button class="btn btn-text btn-sm" onclick="window.AdminModule._showPassword('${user.id}')">密码</button>
        <button class="btn btn-text btn-sm" onclick="window.AdminModule._showRole('${user.id}')">角色</button>
        <button class="btn btn-text danger btn-sm" onclick="window.AdminModule._deleteUser('${user.id}','${escapeHtml(user.username)}')">删除</button>
      `;
    }

    return `
      <tr>
        <td>${escapeHtml(user.id)}</td>
        <td>${usernameHtml}</td>
        <td>${escapeHtml(user.nickname || '-')}</td>
        <td>${escapeHtml(user.email || '-')}</td>
        <td>${user.role ? '<span class="badge badge-info">' + escapeHtml(user.role) + '</span>' : '<span class="text-muted">-</span>'}</td>
        <td>${statusHtml}</td>
        <td>${Admin.formatTime(user.created_at || user.createdAt)}</td>
        <td>
          <div class="table-actions">
            ${actionsHtml}
          </div>
        </td>
      </tr>
    `;
  }

  // 素材网格卡片
  function mediaCard(item) {
    const typeIcons = { image: '🖼', voice: '🎵', video: '🎬', thumb: '📌', news: '📰' };
    const typeLabels = { image: '图片', voice: '语音', video: '视频', thumb: '缩略图', news: '图文' };

    const previewHtml = getMediaPreview(item);
    const typeLabel = typeLabels[item.media_type] || item.media_type;
    const sizeStr = item.file_size ? Admin.formatSize(item.file_size) : '';

    // 统一走后端代理接口（后端负责：MinIO 预签名重定向 / 微信 API 实时拉取）
    var previewUrl = '/wechat/media/download/' + (item.media_id || '');

    // 临时素材过期标记
    var tempBadge = '';
    if (item.is_temporary && item.expires_at) {
      var expDate = new Date(item.expires_at);
      var now = new Date();
      var remainHours = Math.max(0, Math.round((expDate - now) / 3600000));
      var badgeColor = remainHours <= 6 ? '#dc3545' : remainHours <= 24 ? '#fd7e14' : '#198754';
      var badgeText = remainHours <= 0 ? '已过期' : '剩余 ' + remainHours + 'h';
      tempBadge = '<span class="media-temp-badge" style="position:absolute;top:6px;right:6px;background:' + badgeColor + ';color:#fff;font-size:11px;padding:2px 6px;border-radius:4px;z-index:2;">' + badgeText + '</span>';
    }

    return `
      <div class="media-card" data-id="${item.id}" data-type="${escapeHtml(item.media_type || '')}" data-url="${escapeHtml(previewUrl)}" data-name="${escapeHtml(item.name || '')}">
        ${tempBadge}
        <div class="media-actions">
          <button class="btn btn-text btn-sm" onclick="event.stopPropagation(); AdminModule._deleteMedia('${item.id}')" title="删除">🗑️</button>
        </div>
        ${previewHtml}
        <div class="media-info">
          <div class="media-name" title="${escapeHtml(item.name || '')}">${escapeHtml(item.name || '未命名')}</div>
          <div class="media-meta"><span>${typeLabel}</span><span>${sizeStr}</span></div>
        </div>
      </div>
    `;
  }

  // 素材预览（优先走代理接口/MinIO，加载失败时回退到微信 CDN 直链）
  function getMediaPreview(item) {
    var proxyUrl = '/wechat/media/download/' + (item.media_id || '');
    var fallbackUrl = item.thumb_url || '';

    if (item.media_type === 'image' || item.media_type === 'thumb') {
      if (item.media_id) {
        return `<div class="media-preview">
          <img src="${escapeHtml(proxyUrl)}" alt="${escapeHtml(item.name || '')}" loading="lazy"
               data-fallback-url="${escapeHtml(fallbackUrl)}"
               onerror="Components.mediaImgFallback(this)">
          <div class="media-fallback">🖼</div>
        </div>`;
      }
    }
    if (item.media_type === 'video' && item.media_id) {
      var videoTitle = item.title || item.name || '未命名视频';
      return `<div class="media-preview media-video-placeholder">
        <div class="media-play-overlay">▶</div>
        <div class="media-video-title">${escapeHtml(videoTitle)}</div>
      </div>`;
    }
    if (item.media_type === 'voice' && item.media_id) {
      return `<div class="media-preview">
        <div class="media-icon">🎵</div>
        <div class="media-play-overlay">▶</div>
      </div>`;
    }
    const icons = { voice: '🎵', video: '🎬', thumb: '📌', news: '📰' };
    const icon = icons[item.media_type] || '📄';
    return `<div class="media-preview"><div class="media-icon">${icon}</div></div>`;
  }

  // 素材缩略图加载失败时的降级处理
  // 优先级：代理 URL（MinIO）→ data-fallback-url（微信 CDN）→ 🖼 图标
  function mediaImgFallback(el) {
    var fbUrl = el.getAttribute('data-fallback-url');
    // 首次失败：用微信 CDN 直链回退
    if (fbUrl && el.src !== fbUrl) {
      el.setAttribute('data-retrying', '1');
      el.src = fbUrl;
      return;
    }
    // 二次失败或没有 CDN 回退：显示 fallback 图标
    el.removeAttribute('data-retrying');
    el.setAttribute('data-failed', '1');
    var fb = el.parentElement.querySelector('.media-fallback');
    if (fb) fb.textContent = '🖼';
  }

  // 标签项
  function tagItem(tag) {
    return `
      <div class="tag-item" data-id="${tag.id}">
        <span>${escapeHtml(tag.name)}</span>
        <span class="tag-remove" onclick="window.AdminModule._deleteTag('${tag.id}','${escapeHtml(tag.name)}')">×</span>
      </div>
    `;
  }

  // 统计卡片
  function statCard(label, value, colorClass) {
    return `
      <div class="stat-card">
        <div class="stat-label">${escapeHtml(label)}</div>
        <div class="stat-value${colorClass ? ' ' + colorClass : ''}">${escapeHtml(String(value))}</div>
      </div>
    `;
  }

  // 菜单树节点
  function menuTreeNode(item, menuTypes, totalFirstLevel) {
    var hasChildren = item.children && item.children.length > 0;
    var subCount = hasChildren ? item.children.length : 0;
    var hasType = item.menu_type && item.menu_type !== '';
    var typeLabel = getTypeLabel(item.menu_type, menuTypes);
    var icon = getMenuTypeIcon(item.menu_type);
    var canAddChild = !hasType && subCount < 5;
    var subLimitLabel = subCount >= 5 ? ' — 子菜单已满(' + subCount + '/5)' : '';

    var html = '<div class="menu-tree-node">';
    html += '<div class="menu-tree-node-header">';
    // 展开图标（有子菜单时可点击，无子菜单时隐藏）
    if (hasChildren) {
      html += '<span class="expand-icon expanded" data-node-id="' + item.id + '" title="折叠/展开">▶</span>';
    } else {
      html += '<span class="expand-icon expand-icon-hidden">▶</span>';
    }
    html += '<span class="node-icon">' + icon + '</span>';
    html += '<span class="node-name">' + escapeHtml(item.menu_name) + '</span>';
    // 类型标签
    if (typeLabel) {
      html += '<span class="node-type-badge">' + escapeHtml(typeLabel) + '</span>';
    } else {
      html += '<span class="node-type-badge node-type-badge--folder">📁 父级菜单</span>';
    }
    // 子菜单计数
    if (hasChildren) {
      html += '<span class="node-sub-count" title="子菜单数量">子: ' + subCount + '/5</span>';
    }
    html += '<div class="node-actions">';
    // "+ 子菜单"按钮：仅当父菜单无具体类型且子菜单未满时才显示
    if (canAddChild) {
      html += '<button class="btn btn-text btn-sm" data-menu-action="addchild" data-id="' + item.id + '" title="添加子菜单">+ 子菜单</button>';
    } else if (hasType) {
      html += '<button class="btn btn-text btn-sm u-opacity-30 u-cursor-not-allowed" disabled title="已设置独立按钮类型，无法添加子菜单">+ 子菜单</button>';
    }
    html += '<button class="btn btn-text btn-sm" data-menu-action="edit" data-id="' + item.id + '" title="编辑">✏️</button>';
    html += '<button class="btn btn-text btn-sm danger" data-menu-action="delete" data-id="' + item.id + '" data-name="' + escapeHtml(item.menu_name) + '" title="删除">🗑️</button>';
    html += '</div></div>';

    if (hasChildren) {
      html += '<div class="menu-tree-children">';
      html += '<div class="menu-sub-header">' + escapeHtml(item.menu_name) + ' 的子菜单 (' + subCount + '/5)' + subLimitLabel + '</div>';
      item.children.forEach(function(child) {
        html += menuChildItem(child, menuTypes);
      });
      html += '</div>';
    }

    html += '</div>';
    return html;
  }

  // 菜单子项
  function menuChildItem(child, menuTypes) {
    let keyDisplay = '';
    if (child.menu_key) keyDisplay = child.menu_key;
    else if (child.menu_url) keyDisplay = child.menu_url;
    else if (child.media_id) keyDisplay = child.media_id;

    const typeLabel = getTypeLabel(child.menu_type, menuTypes) || child.menu_type;
    const icon = getMenuTypeIcon(child.menu_type);

    return `
      <div class="menu-tree-child-item">
        <span class="child-type">${icon} ${typeLabel}</span>
        <span class="child-name">${escapeHtml(child.menu_name)}</span>
        ${keyDisplay ? `<span class="child-key" title="${escapeHtml(keyDisplay)}">${escapeHtml(keyDisplay)}</span>` : ''}
        <div class="child-actions">
          <button class="btn btn-text btn-sm" data-menu-action="edit" data-id="${child.id}">✏️</button>
          <button class="btn btn-text btn-sm danger" data-menu-action="delete" data-id="${child.id}" data-name="${escapeHtml(child.menu_name)}">🗑️</button>
        </div>
      </div>
    `;
  }

  // 获取类型标签
  function getTypeLabel(type, menuTypes) {
    if (!type || !menuTypes) return '';
    const found = menuTypes.find(t => t.type === type);
    return found ? found.name : type;
  }

  // 菜单类型图标映射（参考微信公众号官方后台图标）
  var MENU_TYPE_ICONS = {
    'click':              '👆',
    'view':               '🌐',
    'miniprogram':        '📱',
    'media_id':           '📎',
    'view_limited':       '📰',
    'scancode_push':      '📷',
    'scancode_waitmsg':   '💬',
    'pic_sysphoto':       '📸',
    'pic_photo_or_album': '🖼️',
    'pic_weixin':         '🖼️',
    'location_select':    '📍'
  };

  function getMenuTypeIcon(type) {
    if (!type) return '📁';
    return MENU_TYPE_ICONS[type] || '🔗';
  }

  // ============================================================
  // 表单组件
  // ============================================================

  // 表单行（输入框）
  function formFieldText(name, label, value, placeholder, required) {
    const requiredClass = required ? ' required' : '';
    return `
      <div class="form-group">
        <label${requiredClass}>${escapeHtml(label)}</label>
        <input class="form-control" type="text" name="${name}" id="field_${name}" value="${escapeHtml(value || '')}" placeholder="${escapeHtml(placeholder || '')}">
      </div>
    `;
  }

  // 表单行（密码框）
  function formFieldPassword(name, label, placeholder, required) {
    const requiredClass = required ? ' required' : '';
    return `
      <div class="form-group">
        <label${requiredClass}>${escapeHtml(label)}</label>
        <input class="form-control" type="password" name="${name}" id="field_${name}" placeholder="${escapeHtml(placeholder || '')}">
      </div>
    `;
  }

  // 表单行（下拉框）
  function formFieldSelect(name, label, options, value, required) {
    const requiredClass = required ? ' required' : '';
    const optionsHtml = options.map(opt =>
      `<option value="${opt.value}"${String(value) === String(opt.value) ? ' selected' : ''}>${escapeHtml(opt.label)}</option>`
    ).join('');

    return `
      <div class="form-group">
        <label${requiredClass}>${escapeHtml(label)}</label>
        <select class="form-control" name="${name}" id="field_${name}">
          ${optionsHtml}
        </select>
      </div>
    `;
  }

  // 表单行（文本域）
  function formFieldTextarea(name, label, value, placeholder) {
    return `
      <div class="form-group">
        <label>${escapeHtml(label)}</label>
        <textarea class="form-control" name="${name}" id="field_${name}" placeholder="${escapeHtml(placeholder || '')}">${escapeHtml(value || '')}</textarea>
      </div>
    `;
  }

  // ============================================================
  // 详情行
  // ============================================================
  function detailRow(label, value) {
    return `
      <div class="detail-row">
        <span class="detail-label">${escapeHtml(label)}</span>
        <span class="detail-value">${escapeHtml(value || '-')}</span>
      </div>
    `;
  }

  // ============================================================
  // 导出 API
  // ============================================================
  return {
    emptyState,
    loading,
    developing,
    userTableRow,
    mediaCard,
    getMediaPreview,
    mediaImgFallback,
    tagItem,
    statCard,
    menuTreeNode,
    menuChildItem,
    getTypeLabel,
    getMenuTypeIcon,
    formFieldText,
    formFieldPassword,
    formFieldSelect,
    formFieldTextarea,
    detailRow,
    escapeHtml
  };
})();
