/* ============================================================
   菜单管理模块 - 使用组件模板
   ============================================================ */

(function() {

  var menuTypes = [];
  var accountType = '';
  var isAdvanced = false;
  var treeData = [];
  // 保存展开/折叠状态（key: node id, value: true=展开）
  var expandState = {};

  // 素材选择器状态
  var mediaPickerSelectedId = '';
  var mediaPickerSelectedName = '';

  var escapeHtml = Components.escapeHtml;

  // ============================================================
  // 菜单类型 → 字段标签映射（符合微信官方规范）
  // ============================================================
  var TYPE_FIELD_LABELS = {
    'menu_key': '菜单KEY值',
    'menu_url': '跳转URL',
    'appid': '小程序AppID',
    'pagepath': '小程序页面路径',
    'media_id': '素材'
  };

  // 各类型专属字段的 placeholder 提示
  var TYPE_FIELD_PLACEHOLDERS = {
    'click':              { menu_key: '事件KEY值，用于消息推送识别' },
    'view':               { menu_url: 'https://...' },
    'miniprogram':        { menu_url: '备用网页URL（不支持小程序时打开）', appid: '小程序AppID', pagepath: 'pages/index/index' },
    'media_id':           { media_id: '请点击右侧按钮选择素材' },
    'view_limited':       { media_id: '请点击右侧按钮选择素材' },
    'scancode_push':      { menu_key: '扫码事件KEY值' },
    'scancode_waitmsg':   { menu_key: '扫码事件KEY值' },
    'pic_sysphoto':       { menu_key: '拍照事件KEY值' },
    'pic_photo_or_album': { menu_key: '拍照事件KEY值' },
    'pic_weixin':         { menu_key: '拍照事件KEY值' },
    'location_select':    { menu_key: '位置事件KEY值' }
  };

  // ============================================================
  // 菜单类型联动 —— 根据微信公众号官方规范切换必填/禁用字段
  // ============================================================
  function toggleMenuTypeFields(typeValue) {
    var toggleFields = ['menu_key', 'menu_url', 'appid', 'pagepath', 'media_id'];

    // 从后端 menuTypes 中获取当前类型需要的字段
    var requiredFields = [];
    for (var i = 0; i < menuTypes.length; i++) {
      if (menuTypes[i].type === typeValue) {
        requiredFields = menuTypes[i].key ? menuTypes[i].key.split(',') : [];
        break;
      }
    }

    // 获取当前类型的专属 placeholder
    var placeholders = TYPE_FIELD_PLACEHOLDERS[typeValue] || {};

    toggleFields.forEach(function(fieldName) {
      var fieldEl = document.getElementById('field_' + fieldName);
      if (!fieldEl) return;
      var formGroup = fieldEl.closest('.form-group');
      var labelEl = formGroup ? formGroup.querySelector('label') : null;

      var isRequired = requiredFields.indexOf(fieldName) >= 0;
      fieldEl.disabled = !isRequired;

      if (!isRequired) {
        fieldEl.value = '';
      }

      // 动态更新标签：必填字段在其后加 *(必填)
      if (labelEl) {
        var baseLabel = TYPE_FIELD_LABELS[fieldName] || fieldName;
        if (isRequired) {
          labelEl.innerHTML = baseLabel + ' <span class="label-required">(必填)</span>';
        } else {
          labelEl.innerHTML = baseLabel + ' <span class="label-optional">(可选)</span>';
        }
      }

      // 动态更新 placeholder
      if (isRequired && placeholders[fieldName]) {
        fieldEl.placeholder = placeholders[fieldName];
      }

      if (formGroup) {
        formGroup.classList.toggle('u-opacity-30', !isRequired);
      }

      // 素材字段特殊处理：同步清空名称显示框
      if (fieldName === 'media_id') {
        var nameEl = document.getElementById('field_media_name');
        if (nameEl) {
          nameEl.disabled = !isRequired;
          if (!isRequired) nameEl.value = '';
        }
      }
    });

    // 更新父级菜单提示
    updateParentHint(typeValue);
  }

  // 更新"无（父级菜单）"提示
  function updateParentHint(typeValue) {
    var hintEl = document.getElementById('menuTypeHint');
    if (!hintEl) return;
    if (!typeValue) {
      hintEl.innerHTML = '💡 父级菜单作为容器，无需配置类型参数。请为其添加子菜单。';
      hintEl.classList.remove('u-hidden');
    } else {
      hintEl.classList.add('u-hidden');
    }
  }

  // 更新 clear_type 警告提示
  function updateClearTypeWarning(typeValue, hasChildren) {
    var warnEl = document.getElementById('clearTypeWarning');
    if (!warnEl) return;
    if (hasChildren && typeValue !== '') {
      warnEl.innerHTML = '⚠️ 该菜单已有子菜单，无法设置具体操作类型。请先删除所有子菜单。';
      warnEl.classList.remove('u-hidden');
    } else if (!typeValue && hasChildren) {
      warnEl.classList.add('u-hidden');
    } else {
      warnEl.classList.add('u-hidden');
    }
  }

  function setupMenuTypeToggle() {
    var typeSelect = document.getElementById('field_menu_type');
    if (!typeSelect) return;
    typeSelect.addEventListener('change', function() {
      toggleMenuTypeFields(this.value);
      // 编辑模式下检查子菜单冲突
      var warnEl = document.getElementById('clearTypeWarning');
      if (warnEl) {
        warnEl.classList.add('u-hidden');
      }
    });
    // 初始状态联动
    if (typeSelect.value !== undefined) {
      toggleMenuTypeFields(typeSelect.value);
    }
  }

  // ============================================================
  // 渲染入口
  // ============================================================
  function render(container) {
    container.innerHTML = `
      <div class="page-header">
        <h2 class="page-title">自定义菜单</h2>
      </div>
      <div class="menu-toolbar">
        <div class="menu-toolbar-left">
          <button class="btn btn-primary" id="menuCreateTopBtn">+ 创建一级菜单</button>
          <span class="menu-count-badge" id="menuCountBadge"></span>
        </div>
        <div class="menu-toolbar-right">
          <button class="btn btn-outline" id="menuPullBtn">从微信拉取</button>
        </div>
      </div>
      <div class="menu-layout">
        <div class="menu-tree-panel" id="menuTreeContainer">${Components.loading('加载中...')}</div>
        <div class="menu-phone-panel" id="menuPhonePreview"></div>
      </div>

      <!-- 素材选择器弹窗 -->
      <div class="modal-overlay u-hidden" id="menuMediaPickerModal">
        <div class="modal modal-thumb-picker">
          <div class="modal-header">
            <h3>📎 选择素材</h3>
            <button class="modal-close" id="menuMediaPickerClose">×</button>
          </div>
          <div class="modal-body">
            <div class="thumb-picker-search" style="margin-bottom:12px;display:flex;gap:8px;">
              <input type="text" id="menuMediaSearchInput" class="form-control" placeholder="搜索素材名称..." style="flex:1;">
              <button class="btn btn-sm btn-outline" id="menuMediaSearchBtn">搜索</button>
            </div>
            <div class="thumb-picker-grid" id="menuMediaPickerGrid">
              <p class="u-text-muted u-text-13" style="grid-column:1/-1;text-align:center;padding:24px 0;">输入素材名称后点击搜索</p>
            </div>

          </div>
          <div class="modal-footer">
            <span class="thumb-picker-selected-hint" id="menuMediaPickerHint" style="font-size:12px;color:var(--text-tertiary);flex:1;"></span>
            <button class="btn btn-outline" id="menuMediaPickerCancel">取消</button>
            <button class="btn btn-primary" id="menuMediaPickerConfirm" disabled>确认选择</button>
          </div>
        </div>
      </div>
    `;

    document.getElementById('menuCreateTopBtn').addEventListener('click', function() {
      if (treeData.length >= 3) {
        Admin.showToast('一级菜单已达上限（3个）', 'warning');
        return;
      }
      showCreateModal(0);
    });
    document.getElementById('menuPullBtn').addEventListener('click', pullFromWechat);

    // 素材选择器弹窗事件
    document.getElementById('menuMediaPickerClose').addEventListener('click', closeMenuMediaPicker);
    document.getElementById('menuMediaPickerCancel').addEventListener('click', closeMenuMediaPicker);
    document.getElementById('menuMediaPickerConfirm').addEventListener('click', confirmMenuMediaSelect);
    document.getElementById('menuMediaPickerModal').addEventListener('click', function(e) {
      if (e.target === this) closeMenuMediaPicker();
    });
    document.getElementById('menuMediaSearchBtn').addEventListener('click', function() { loadMenuMediaList(); });
    document.getElementById('menuMediaSearchInput').addEventListener('keydown', function(e) {
      if (e.key === 'Enter') { e.preventDefault(); loadMenuMediaList(); }
    });

    loadMenuTypes().then(function() {
      loadTree();
    }).catch(function(err) {
      document.getElementById('menuTreeContainer').innerHTML =
        Components.emptyState('加载失败：' + (err && err.message || '未知错误'), '❌', false);
    });
  }

  // ============================================================
  // 更新工具栏状态
  // ============================================================
  function updateToolbar() {
    var btn = document.getElementById('menuCreateTopBtn');
    var badge = document.getElementById('menuCountBadge');
    if (!btn || !badge) return;

    var count = treeData.length;
    badge.textContent = '一级菜单: ' + count + '/3';

    if (count >= 3) {
      btn.disabled = true;
      btn.classList.add('u-opacity-30');
      btn.title = '一级菜单已达上限（最多3个）';
      badge.style.color = 'var(--color-danger)';
    } else {
      btn.disabled = false;
      btn.classList.remove('u-opacity-30');
      btn.title = '';
      badge.style.color = '';
    }
  }

  // ============================================================
  // 加载菜单类型
  // ============================================================
  function loadMenuTypes() {
      return api.get('/wechat/menu/types').then(function(d) {
        if (d && typeof d === 'object') {
          accountType = d.account_type || d.accountType || 'service';
          isAdvanced = d.is_advanced || d.isAdvanced || false;
          menuTypes = d.menu_types || d.menuTypes || [];
        }
      }).catch(function(err) {
        console.error('加载菜单类型失败：' + (err && err.message || '未知错误'));
        menuTypes = [];
      });
  }

  // ============================================================
  // 加载树
  // ============================================================
  function loadTree() {
    var container = document.getElementById('menuTreeContainer');
    container.innerHTML = Components.loading('加载中...');

    api.get('/wechat/menu/tree').then(function(data) {
      treeData = Array.isArray(data) ? data : [];
      renderTree(container);
      updateToolbar();
      updatePhonePreview();
    }).catch(function(err) {
      container.innerHTML = Components.emptyState('加载菜单失败：' + (err && err.message || '未知错误'), '❌', false);
    });
  }

  // ============================================================
  // 渲染树形结构
  // ============================================================
  function renderTree(container) {
    if (!treeData || treeData.length === 0) {
      container.innerHTML = Components.emptyState('暂无菜单，点击上方按钮创建', '📋', false);
      return;
    }

    var html = '<div class="menu-tree">';
    treeData.forEach(function(item) {
      html += Components.menuTreeNode(item, menuTypes, treeData.length);
    });
    html += '</div>';
    container.innerHTML = html;

    // 恢复展开/折叠状态
    container.querySelectorAll('.menu-tree-node').forEach(function(node) {
      var expandIcon = node.querySelector('.expand-icon');
      var children = node.querySelector('.menu-tree-children');
      if (!expandIcon || !children) return;

      var nodeId = expandIcon.dataset.nodeId;
      var wasExpanded = expandState[nodeId] !== false; // 默认展开

      if (nodeId && !wasExpanded) {
        children.classList.add('u-hidden');
        expandIcon.classList.remove('expanded');
      }
    });

    // 展开/折叠事件
    container.querySelectorAll('.expand-icon').forEach(function(el) {
      el.addEventListener('click', function(e) {
        e.stopPropagation();
        var children = this.closest('.menu-tree-node').querySelector('.menu-tree-children');
        var nodeId = this.dataset.nodeId;
        if (children) {
          var isHidden = children.classList.contains('u-hidden');
          children.classList.toggle('u-hidden');
          this.classList.toggle('expanded', isHidden);
          // 保存展开状态
          if (nodeId) {
            expandState[nodeId] = isHidden;
          }
        }
      });
    });

    // 节点操作事件
    container.querySelectorAll('[data-menu-action]').forEach(function(el) {
      el.addEventListener('click', function(e) {
        e.stopPropagation();
        var action = this.dataset.menuAction;
        var id = parseInt(this.dataset.id);
        var name = this.dataset.name || '';
        if (action === 'edit') showEditModal(id);
        else if (action === 'delete') deleteMenu(id, name);
        else if (action === 'addchild') {
          // 双击防护
          if (treeData.length >= 3 && this.dataset.isTop !== 'true') return;
          showCreateModal(id);
        }
      });
    });
  }

  // ============================================================
  // 创建菜单
  // ============================================================
  function showCreateModal(parentId) {
    var isTop = parentId === 0;
    var title = isTop ? '创建一级菜单' : '创建子菜单';

    var fields = [
      { name: 'menu_name', label: '菜单名称', type: 'text', required: true, placeholder: isTop ? '最多4个字符' : '最多8个字符' }
    ];

    // 菜单类型
    var typeOptions = menuTypes.map(function(t) {
          return { value: t.type, label: t.name + ' (' + t.type + ')' };
        });
    if (isTop) {
      typeOptions = [{ value: '', label: '无（作为父级菜单）' }].concat(typeOptions);
    }
    fields.push({
      name: 'menu_type', label: '菜单类型', type: 'select',
      required: !isTop,
      options: typeOptions
    });

    // 类型相关字段 —— 统一使用清晰的独立标签
    fields.push({ name: 'menu_key', label: '菜单KEY值', type: 'text', placeholder: '事件KEY值，用于消息推送识别' });
    fields.push({ name: 'menu_url', label: '跳转URL', type: 'text', placeholder: 'https://...' });
    fields.push({ name: 'appid', label: '小程序AppID', type: 'text', placeholder: '关联的小程序AppID' });
    fields.push({ name: 'pagepath', label: '小程序页面路径', type: 'text', placeholder: 'pages/index/index' });
    fields.push({ name: 'media_id', label: '素材', type: 'text', placeholder: '请点击右侧按钮选择素材' });

    fields.push({ name: 'sort_order', label: '排序号', type: 'number', placeholder: '留空自动分配，数字越小越靠前' });

    Admin.showModal({
      title: title,
      body: Admin.buildForm(fields, { parent_id: parentId }) + buildSortOrderHint(parentId, 0) + '<div id="menuTypeHint" class="menu-type-hint"></div>',
      confirmText: '创建',
      onOpen: function() {
        setupMenuTypeToggle();
        injectMediaPickerButton();
      },
      onConfirm: function() {
        var data = Admin.getFormValues(fields);
        data.parent_id = parentId;
        data.status = 1;
        data.sort_order = parseInt(data.sort_order, 10) || 0;

        if (!isTop && !data.menu_type) {
          Admin.showToast('请选择菜单类型', 'warning');
          return;
        }

        var btn = document.getElementById('modalConfirmBtn');
        btn.disabled = true;
        btn.textContent = '创建中...';

        api.post('/wechat/menu', data).then(function() {
          Admin.showToast('菜单创建成功');
          Admin.closeModal();
          loadTree();
        }).catch(function(err) {
          Admin.showToast(err && err.message || '创建失败，请重试', 'error');
        }).finally(function() {
          var restore = document.getElementById('modalConfirmBtn');
          if (restore) {
            restore.disabled = false;
            restore.textContent = '创建';
          }
        });
      }
    });
  }

  // ============================================================
  // 编辑菜单
  // ============================================================
  function showEditModal(id) {
    var item = findMenuItem(id, treeData);
    if (!item) {
      Admin.showToast('未找到菜单数据', 'error');
      return;
    }

    // 判断层级和子菜单数量
    var isTopMenu = !item.parent_id || item.parent_id === 0;
    var subCount = (item.children && item.children.length) || 0;
    var hasChildren = subCount > 0;
    var levelLabel = isTopMenu ? '一级菜单' : '子菜单';
    var parentName = '';
    if (!isTopMenu) {
      // 查找父菜单名称
      var parent = findParentMenu(item.parent_id, treeData);
      parentName = parent ? ' (父: ' + parent.menu_name + ')' : '';
    }

    // 构建类型选项（有子菜单的一级菜单只能选"无"）
    var typeOptions;
    if (isTopMenu && hasChildren) {
      // 已有子菜单 → 只允许"无"选项
      typeOptions = [{ value: '', label: '无（父级菜单）— 已有' + subCount + '个子菜单' }];
    } else {
      typeOptions = menuTypes.map(function(t) {
        return { value: t.type, label: t.name + ' (' + t.type + ')' };
      });
      if (isTopMenu) {
        typeOptions = [{ value: '', label: '无（父级菜单）' }].concat(typeOptions);
      }
    }

    var fields = [
      { name: 'menu_name', label: '菜单名称 (' + levelLabel + ')', type: 'text', required: true, placeholder: isTopMenu ? '最多4个字符' : '最多8个字符' },
      {
        name: 'menu_type', label: '菜单类型', type: 'select',
        required: !isTopMenu,
        options: typeOptions
      },
      { name: 'menu_key', label: '菜单KEY值', type: 'text', placeholder: '事件KEY值' },
      { name: 'menu_url', label: '跳转URL', type: 'text', placeholder: 'https://...' },
      { name: 'appid', label: '小程序AppID', type: 'text', placeholder: '小程序AppID' },
      { name: 'pagepath', label: '小程序页面路径', type: 'text', placeholder: 'pages/index/index' },
      { name: 'media_id', label: '素材', type: 'text', placeholder: '请点击右侧按钮选择素材' },
      { name: 'sort_order', label: '排序号', type: 'number', default: '1' },
      {
        name: 'status', label: '状态', type: 'select',
        options: [
          { value: '1', label: '启用' },
          { value: '0', label: '禁用' }
        ]
      }
    ];

    // 子菜单计数信息
    var extInfo = '';
    if (isTopMenu && hasChildren) {
      extInfo += '<div id="clearTypeWarning" class="menu-type-warning">⚠️ 该菜单已有 ' + subCount + ' 个子菜单，无法修改操作类型。</div>';
    }

    Admin.showModal({
      title: '编辑' + levelLabel + ' - ' + item.menu_name + parentName,
      body: Admin.buildForm(fields, item) + extInfo + buildSortOrderHint(item.parent_id || 0, item.id) + '<div id="menuTypeHint" class="menu-type-hint"></div>',
      confirmText: '保存',
      onOpen: function() {
        setupMenuTypeToggle();
        injectMediaPickerButton();
        // 回显素材名称
        var nameInput = document.getElementById('field_media_name');
        if (nameInput) {
          if (item.media_name) {
            nameInput.value = item.media_name;
          } else if (item.media_id) {
            nameInput.value = '(未知素材: ' + item.media_id.substring(0, 12) + '...)';
          }
        }
      },
      onConfirm: function() {
        var data = Admin.getFormValues(fields);
        data.sort_order = parseInt(data.sort_order, 10) || 0;
        data.status = parseInt(data.status, 10) || 0;

        // 子菜单不允许清空类型
        if (!isTopMenu && !data.menu_type) {
          Admin.showToast('子菜单必须选择具体类型', 'warning');
          return;
        }

        // 有子菜单的一级菜单不允许设置具体类型
        if (isTopMenu && hasChildren && data.menu_type !== '') {
          Admin.showToast('该菜单已有子菜单，无法设置具体操作类型。请先删除所有子菜单。', 'warning');
          return;
        }

        // 选择「无（父级菜单）」时，显式通知后端清除类型及关联字段
        if (!data.menu_type) {
          data.clear_type = true;
        }

        var btn = document.getElementById('modalConfirmBtn');
        btn.disabled = true;
        btn.textContent = '保存中...';

        api.put('/wechat/menu/' + id, data).then(function() {
          Admin.showToast('菜单已更新');
          Admin.closeModal();
          loadTree();
        }).catch(function(err) {
          Admin.showToast(err && err.message || '更新失败，请重试', 'error');
        }).finally(function() {
          var restore = document.getElementById('modalConfirmBtn');
          if (restore) {
            restore.disabled = false;
            restore.textContent = '保存';
          }
        });
      }
    });
  }

  // ============================================================
  // 删除菜单
  // ============================================================
  function deleteMenu(id, name) {
    var item = findMenuItem(id, treeData);
    var hasChildren = item && item.children && item.children.length > 0;
    var confirmText;

    if (hasChildren) {
      confirmText = '确定要删除「' + name + '」吗？<br><small>⚠️ 该菜单下有 ' + item.children.length + ' 个子菜单，请先删除所有子菜单后再删除此菜单。</small>';
    } else {
      var itemPathParent = item && item.parent_id && item.parent_id !== 0;
      confirmText = '确定要删除' + (itemPathParent ? '子菜单' : '一级菜单') + '「' + name + '」吗？';
    }

    Admin.confirm({
      text: confirmText,
      icon: '⚠️',
      confirmText: hasChildren ? '知道了' : '删除',
      danger: true,
      onOk: function() {
        if (hasChildren) {
          Admin.showToast('请先删除所有子菜单', 'warning');
          return;
        }
        api.del('/wechat/menu/' + id).then(function() {
          Admin.showToast('菜单已删除');
          loadTree();
        }).catch(function(err) {
          Admin.showToast(err && err.message || '删除失败，请重试', 'error');
        });
      }
    });
  }

  // ============================================================
  // 从微信拉取
  // ============================================================
  function pullFromWechat() {
    Admin.confirm({
      text: '从微信服务器拉取菜单会覆盖本地数据，是否继续？<br><small>建议先截图保存当前本地菜单配置</small>',
      icon: '📥',
      confirmText: '拉取',
      onOk: function() {
        api.get('/wechat/menu/wechat').then(function(menuData) {
          if (menuData && menuData.menu) {
            Admin.showToast('拉取成功，菜单已更新');
          } else {
            Admin.showToast('微信端暂无菜单', 'info');
          }
          loadTree();
        }).catch(function(err) {
          Admin.showToast(err && err.message || '拉取失败，请重试', 'error');
        });
      }
    });
  }

  // ============================================================
  // 手机预览模拟器
  // ============================================================
  function updatePhonePreview() {
    var panel = document.getElementById('menuPhonePreview');
    if (!panel) return;

    if (!treeData || treeData.length === 0) {
      panel.innerHTML = '<div class="phone-preview-empty">暂无菜单可预览</div>';
      return;
    }

    // 构建底部菜单栏 HTML
    var menuBarHtml = '';
    treeData.forEach(function(item, idx) {
      var subMenus = item.children || [];
      // 一级菜单名称
      var name = item.menu_name || '';
      // 如果名称过长，截断显示
      var displayName = name.length > 4 ? name.substring(0, 3) + '…' : name;

      if (subMenus.length > 0 && !item.menu_type) {
        // 有子菜单的父级菜单：显示子菜单列表
        var subHtml = subMenus.map(function(sub) {
          var subName = (sub.menu_name || '');
          subName = subName.length > 7 ? subName.substring(0, 6) + '…' : subName;
          return '<div class="phone-sub-item"><span class="phone-sub-icon">' + getPreviewIcon(sub.menu_type) + '</span>' + escapeHtml(subName) + '</div>';
        }).join('');
        var subListHtml = '<div class="phone-submenu-list u-hidden" id="phoneSubmenu' + idx + '">' + subHtml + '</div>';
        menuBarHtml += '<div class="phone-menu-item" data-phone-idx="' + idx + '">' + escapeHtml(displayName) + subListHtml + '</div>';
      } else {
        // 独立按钮（有具体类型的一级菜单）
        menuBarHtml += '<div class="phone-menu-item phone-menu-item--btn">' + escapeHtml(displayName) + '</div>';
      }
    });

    panel.innerHTML = ''
      + '<div class="phone-frame">'
      + '<div class="phone-title-bar"><span class="phone-time">21:30</span><span class="phone-title-text">微信</span></div>'
      + '<div class="phone-screen">'
      + '<div class="phone-chat-area">'
      + '<div class="phone-chat-msg phone-chat-msg--left"><div class="phone-chat-avatar">📋</div><div class="phone-chat-bubble">自定义菜单预览效果</div></div>'
      + '</div>'
      + '<div class="u-flex-1"></div>'
      + '<div class="phone-menu-bar">'
      + menuBarHtml
      + '</div>'
      + '<div class="phone-menu-bar-footer"><span class="phone-footer-icon">⌂</span></div>'
      + '</div>'
      + '</div>';

    // 手机菜单项点击展开/折叠
    panel.querySelectorAll('.phone-menu-item[data-phone-idx]').forEach(function(el) {
      el.addEventListener('click', function() {
        var submenu = this.querySelector('.phone-submenu-list');
        if (submenu) {
          submenu.classList.toggle('u-hidden');
        }
      });
    });

    // 如果有展开的子菜单（第一个父级菜单默认展开）
    var firstSubmenu = panel.querySelector('.phone-submenu-list');
    if (firstSubmenu) {
      firstSubmenu.classList.remove('u-hidden');
    }
  }

  // 获取预览小图标
  function getPreviewIcon(type) {
    var icons = {
      'click': '🔘', 'view': '🔗', 'miniprogram': '📱',
      'media_id': '📎', 'view_limited': '📰',
      'scancode_push': '📷', 'scancode_waitmsg': '💬',
      'pic_sysphoto': '📸', 'pic_photo_or_album': '🖼️',
      'pic_weixin': '🖼️', 'location_select': '📍'
    };
    return icons[type] || '▶';
  }

  // ============================================================
  // 获取同级菜单的已占用排序号
  // ============================================================
  function getSiblingSortOrders(parentId, excludeId) {
    var orders = [];
    treeData.forEach(function(item) {
      if (parentId === 0) {
        // 一级菜单同级
        if (item.id !== excludeId) orders.push(item.sort_order);
      } else if (item.id === parentId && item.children) {
        // 子菜单同级
        item.children.forEach(function(child) {
          if (child.id !== excludeId) orders.push(child.sort_order);
        });
      }
    });
    orders.sort(function(a, b) { return a - b; });
    return orders;
  }

  // 构建排序号提示 HTML
  function buildSortOrderHint(parentId, excludeId) {
    var taken = getSiblingSortOrders(parentId, excludeId);
    if (taken.length === 0) return '<div class="sort-order-hint">💡 同级暂无已占用排序号</div>';
    var list = taken.join(', ');
    return '<div class="sort-order-hint">💡 同级已占用排序号: <strong>' + list + '</strong>，请避免重复</div>';
  }

  // ============================================================
  // 工具：在树中查找菜单项
  // ============================================================
  function findMenuItem(id, items) {
    for (var i = 0; i < items.length; i++) {
      if (items[i].id === id) return items[i];
      if (items[i].children && items[i].children.length > 0) {
        for (var j = 0; j < items[i].children.length; j++) {
          if (items[i].children[j].id === id) return items[i].children[j];
        }
      }
    }
    return null;
  }

  // 工具：查找父菜单
  function findParentMenu(parentId, items) {
    for (var i = 0; i < items.length; i++) {
      if (items[i].id === parentId) return items[i];
    }
    return null;
  }

  // ============================================================
  // 素材选择器：实时模糊搜索下拉
  // ============================================================
  var mediaSearchTimer = null;

  function injectMediaPickerButton() {
    var input = document.getElementById('field_media_id');
    if (!input || document.getElementById('btnPickMenuMedia')) return;
    var formGroup = input.closest('.form-group');
    if (!formGroup) return;

    // 修改 label
    var label = formGroup.querySelector('label');
    if (label) label.textContent = '素材';

    // 把 field_media_id 改为 hidden
    var wrapper = document.createElement('div');
    wrapper.style.cssText = 'position:relative;display:flex;gap:8px;';
    input.parentNode.insertBefore(wrapper, input);
    wrapper.appendChild(input);
    input.type = 'hidden';
    input.removeAttribute('placeholder');

    // 可输入显示框
    var displayInput = document.createElement('input');
    displayInput.type = 'text';
    displayInput.className = 'form-control';
    displayInput.id = 'field_media_name';
    displayInput.placeholder = '输入素材名称搜索…';
    displayInput.style.flex = '1';
    displayInput.autocomplete = 'off';
    wrapper.insertBefore(displayInput, input);

    // 搜索结果下拉
    var dropdown = document.createElement('div');
    dropdown.id = 'mediaAutocompleteDropdown';
    dropdown.style.cssText = 'display:none;position:absolute;top:100%;left:0;right:42px;z-index:9999;max-height:240px;overflow-y:auto;background:var(--bg-primary);border:1px solid var(--border-color);border-top:none;border-radius:0 0 6px 6px;box-shadow:0 8px 24px rgba(0,0,0,0.15);';
    wrapper.appendChild(dropdown);

    // 输入即搜（300ms 防抖）
    displayInput.addEventListener('input', function() {
      clearTimeout(mediaSearchTimer);
      var kw = displayInput.value.trim();
      if (!kw) { dropdown.style.display = 'none'; return; }
      dropdown.innerHTML = '<div style="padding:12px;color:var(--text-tertiary);font-size:13px;text-align:center;">搜索中…</div>';
      dropdown.style.display = 'block';
      mediaSearchTimer = setTimeout(function() {
        doMediaSearch(kw, dropdown);
      }, 300);
    });

    // 下方向键聚焦下拉
    displayInput.addEventListener('keydown', function(e) {
      if (e.key === 'ArrowDown' && dropdown.style.display !== 'none') {
        e.preventDefault();
        var first = dropdown.querySelector('.media-dd-item');
        if (first) first.focus();
      }
    });

    // 选中素材的回调
    function selectMedia(id, name) {
      document.getElementById('field_media_id').value = id;
      displayInput.value = name;
      dropdown.style.display = 'none';
    }

    // 点击外部关闭下拉
    document.addEventListener('click', function closeDropdown(e) {
      if (!wrapper.contains(e.target)) {
        dropdown.style.display = 'none';
      }
    });

    // 下拉里选中后填充
    dropdown.addEventListener('click', function(e) {
      var item = e.target.closest('.media-dd-item');
      if (item) selectMedia(item.dataset.id, item.dataset.name);
    });
    dropdown.addEventListener('keydown', function(e) {
      var items = dropdown.querySelectorAll('.media-dd-item');
      if (!items.length) return;
      var cur = dropdown.querySelector('.media-dd-item:focus');
      var idx = Array.from(items).indexOf(cur);
      if (e.key === 'ArrowDown') { e.preventDefault(); items[Math.min(idx + 1, items.length - 1)].focus(); }
      if (e.key === 'ArrowUp') { e.preventDefault(); items[Math.max(idx - 1, 0)].focus(); }
      if (e.key === 'Enter' && cur) { e.preventDefault(); selectMedia(cur.dataset.id, cur.dataset.name); }
    });

    // 保留"选择素材"按钮，打开完整弹窗作为后备
    var btn = document.createElement('button');
    btn.type = 'button';
    btn.className = 'btn btn-outline btn-sm';
    btn.id = 'btnPickMenuMedia';
    btn.textContent = '浏览…';
    btn.style.whiteSpace = 'nowrap';
    btn.addEventListener('click', function() { openMenuMediaPicker(); });
    wrapper.appendChild(btn);
  }

  function doMediaSearch(keyword, dropdown) {
    api.get('/wechat/media/search?keyword=' + encodeURIComponent(keyword) + '&type=news').then(function(res) {
      var items = (res && res.list) || [];
      if (!items.length) {
        dropdown.innerHTML = '<div style="padding:12px;color:var(--text-tertiary);font-size:13px;text-align:center;">无匹配素材</div>';
        return;
      }
      var html = '';
      items.forEach(function(item) {
        var name = item.name || item.title || '未命名';
        html += '<div class="media-dd-item" tabindex="0" data-id="' + (item.media_id || '') + '" data-name="' + name.replace(/"/g, '&quot;') + '"' +
                ' style="padding:8px 12px;cursor:pointer;font-size:13px;border-bottom:1px solid var(--border-subtle);outline:none;"' +
                ' onmouseenter="this.style.background=\'var(--bg-secondary)\'" onmouseleave="this.style.background=\'\'">' +
                '📄 ' + name + '</div>';
      });
      dropdown.innerHTML = html;
    }).catch(function() {
      dropdown.innerHTML = '<div style="padding:12px;color:var(--color-danger);font-size:13px;text-align:center;">搜索失败</div>';
    });
  }

  function openMenuMediaPicker(searchKeyword) {
    mediaPickerSelectedId = document.getElementById('field_media_id').value || '';
    mediaPickerSelectedName = '';
    var modal = document.getElementById('menuMediaPickerModal');
    if (!modal) return;
    modal.classList.remove('u-hidden');
    var searchInput = document.getElementById('menuMediaSearchInput');
    if (!searchInput) return;
    searchInput.value = searchKeyword || '';
    // 不预加载列表，等用户输入关键词主动搜索
    var grid = document.getElementById('menuMediaPickerGrid');
    grid.innerHTML = '<p class="u-text-muted u-text-13" style="grid-column:1/-1;text-align:center;padding:24px 0;">输入素材名称后点击搜索</p>';
    if (searchKeyword) loadMenuMediaList();
    setTimeout(function() { searchInput.focus(); }, 150);
  }

  function closeMenuMediaPicker() {
    document.getElementById('menuMediaPickerModal').classList.add('u-hidden');
  }

  function loadMenuMediaList() {
    var grid = document.getElementById('menuMediaPickerGrid');
    var keyword = document.getElementById('menuMediaSearchInput').value.trim();
    if (!keyword) {
      grid.innerHTML = '<p class="u-text-muted u-text-13" style="grid-column:1/-1;text-align:center;padding:24px 0;">输入素材名称后点击搜索</p>';
      return;
    }
    grid.innerHTML = '<p class="u-text-muted u-text-13" style="grid-column:1/-1;text-align:center;padding:24px 0;">搜索中…</p>';

    var url = '/wechat/media/search?keyword=' + encodeURIComponent(keyword) + '&page_size=50&type=news';

    api.get(url).then(function(res) {
      var items = (res && res.list) || [];

      if (!items.length) {
        grid.innerHTML = '<p class="u-text-muted u-text-13" style="grid-column:1/-1;text-align:center;padding:24px 0;">无匹配素材</p>';
        return;
      }

      var html = '';
      items.forEach(function(item) {
        var isSelected = item.media_id === mediaPickerSelectedId;
        html += '<div class="thumb-picker-item' + (isSelected ? ' selected' : '') +
                '" data-id="' + (item.media_id || '') + '" data-name="' + (item.name || item.title || '') + '">' +
                '<div class="thumb-picker-img" style="display:flex;align-items:center;justify-content:center;font-size:28px;background:var(--bg-tertiary);">📰</div>' +
                '<div class="thumb-picker-name" title="' + (item.name || item.title || '') + '">' + (item.name || item.title || '未命名') + '</div>' +
                (isSelected ? '<div class="thumb-picker-check">✓</div>' : '') +
                '</div>';
      });
      grid.innerHTML = html;

      grid.querySelectorAll('.thumb-picker-item').forEach(function(el) {
        el.addEventListener('click', function() {
          grid.querySelectorAll('.thumb-picker-item').forEach(function(i) { i.classList.remove('selected'); var c = i.querySelector('.thumb-picker-check'); if (c) c.remove(); });
          this.classList.add('selected');
          if (!this.querySelector('.thumb-picker-check')) {
            var check = document.createElement('div'); check.className = 'thumb-picker-check'; check.textContent = '✓'; this.appendChild(check);
          }
          mediaPickerSelectedId = this.dataset.id;
          mediaPickerSelectedName = this.dataset.name || '';
          document.getElementById('menuMediaPickerConfirm').disabled = false;
          document.getElementById('menuMediaPickerHint').textContent = '已选: ' + mediaPickerSelectedName;
        });
      });
    }).catch(function() {
      grid.innerHTML = '<p class="u-text-muted u-text-13" style="grid-column:1/-1;text-align:center;padding:24px 0;color:var(--color-danger);">搜索失败，请重试</p>';
    });
  }

  function confirmMenuMediaSelect() {
    if (!mediaPickerSelectedId) return;
    document.getElementById('field_media_id').value = mediaPickerSelectedId;
    var nameInput = document.getElementById('field_media_name');
    if (nameInput) nameInput.value = mediaPickerSelectedName || mediaPickerSelectedId;
    closeMenuMediaPicker();
    Admin.showToast('已选择素材: ' + mediaPickerSelectedName, 'info');
  }

  // 注册模块
  window.AdminModule = { render: render };
})();
