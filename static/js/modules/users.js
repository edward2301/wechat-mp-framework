/* ============================================================
   系统用户管理 - 使用组件模板
   ============================================================ */
(function() {
  'use strict';

  let currentPage = 1;
  let currentKeyword = '';
  let currentStatus = '';

  async function render(container) {
    container.innerHTML = Components.loading('加载中...');
    await loadList(container, 1);
  }

  async function loadList(container, page) {
    currentPage = page;
    try {
      const params = { page: page, page_size: 20 };
      if (currentKeyword) params.keyword = currentKeyword;
      if (currentStatus) params.status = currentStatus;

      const result = await api.get('/admin/users', params);

      const list = result.data || result.list || result.rows || result.items || [];
      const total = result.total || 0;
      const pageSize = result.page_size || 20;
      const pages = Math.ceil(total / pageSize) || 1;

      let html = '';

      // 搜索栏 (MUI Card 风格)
      html += `
        <div class="page-header">
          <div class="page-title">系统用户</div>
          <button class="btn btn-primary" onclick="window.AdminModule._showCreate()">
            <svg width="18" height="18" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.5" stroke-linecap="round"><line x1="12" y1="5" x2="12" y2="19"/><line x1="5" y1="12" x2="19" y2="12"/></svg>
            新建用户
          </button>
        </div>
        <div class="search-card">
          <div class="search-card-inner">
            <div class="search-field">
              <div class="search-input-wrap">
                <svg class="search-icon" width="20" height="20" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round"><circle cx="11" cy="11" r="8"/><line x1="21" y1="21" x2="16.65" y2="16.65"/></svg>
                <input type="text" id="userSearchInput" class="search-input" placeholder="搜索用户名、昵称或邮箱..." value="${Components.escapeHtml(currentKeyword)}" autocomplete="off">
                ${currentKeyword ? '<button class="search-clear" id="userClearBtn" title="清除"><svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round"><line x1="18" y1="6" x2="6" y2="18"/><line x1="6" y1="6" x2="18" y2="18"/></svg></button>' : ''}
              </div>
              <select id="userStatusFilter" class="status-select">
                <option value="">全部状态</option>
                <option value="active" ${currentStatus === 'active' ? 'selected' : ''}>启用</option>
                <option value="disabled" ${currentStatus === 'disabled' ? 'selected' : ''}>禁用</option>
              </select>
              <button class="btn btn-primary" id="userSearchBtn">搜索</button>
            </div>
          </div>
        </div>
      `;

      // 表格卡片
      html += `<div class="table-card">`;

      // 表格
      html += `<table class="data-table"><thead><tr>`;
      html += `<th>ID</th><th>用户名</th><th>昵称</th><th>邮箱</th><th>角色</th><th>状态</th><th>创建时间</th><th>操作</th>`;
      html += `</tr></thead><tbody>`;

      if (list.length === 0) {
        html += `<tr><td colspan="8" class="table-empty-lg">
          <div class="empty-icon-lg">📭</div>
          <div>暂无数据</div>
          ${currentKeyword ? '<div class="empty-subtitle">试试调整搜索条件</div>' : ''}
        </td></tr>`;
      } else {
        list.forEach(user => {
          html += Components.userTableRow(user);
        });
      }

      html += `</tbody></table>`;
      html += `<div class="pagination-bar" id="userPagination">
        <span class="pagination-info">共 <strong>${total}</strong> 条记录</span>
        <div class="pagination" id="userPaginationBtns"></div>
      </div></div>`;

      container.innerHTML = html;

      // 分页渲染
      const paginationEl = document.getElementById('userPaginationBtns');
      if (paginationEl) {
        Admin.renderPagination(paginationEl, currentPage, pages, total, (p) => {
          loadList(container, p);
        });
      }

      // 搜索事件
      document.getElementById('userSearchBtn').addEventListener('click', function() {
        currentKeyword = document.getElementById('userSearchInput').value.trim();
        currentStatus = document.getElementById('userStatusFilter').value;
        loadList(container, 1);
      });
      document.getElementById('userSearchInput').addEventListener('keydown', function(e) {
        if (e.key === 'Enter') document.getElementById('userSearchBtn').click();
      });
      document.getElementById('userStatusFilter').addEventListener('change', function() {
        currentStatus = this.value;
        loadList(container, 1);
      });
      const clearBtn = document.getElementById('userClearBtn');
      if (clearBtn) {
        clearBtn.addEventListener('click', function() {
          currentKeyword = '';
          document.getElementById('userSearchInput').value = '';
          loadList(container, 1);
        });
      }

    } catch (err) {
      container.innerHTML = Components.emptyState('加载用户列表失败：' + err.message, '⚠️', true);
    }
  }

  // ============================================================
  // 创建用户
  // ============================================================
  function showCreate() {
    const fields = [
      { name: 'username', label: '用户名', type: 'text', required: true, placeholder: '3-50个字符' },
      { name: 'password', label: '密码', type: 'password', required: true, placeholder: '至少6个字符' },
      { name: 'nickname', label: '昵称', type: 'text', placeholder: '可选' },
      { name: 'email', label: '邮箱', type: 'text', placeholder: '可选' },
      { name: 'role', label: '角色', type: 'select', required: true,
        options: [
          { value: 'user', label: '普通用户' },
          { value: 'operator', label: '运营人员' },
          { value: 'admin', label: '管理员' },
        ]
      },
    ];

    Admin.showModal({
      title: '新建用户',
      body: Admin.buildForm(fields),
      confirmText: '创建',
      onConfirm: async function() {
        const btn = document.getElementById('modalConfirmBtn');
        const data = Admin.getFormValues(fields);

        if (!data.username || data.username.length < 3) {
          Admin.showToast('用户名至少3个字符', 'warning');
          return;
        }
        if (!data.password || data.password.length < 6) {
          Admin.showToast('密码至少6个字符', 'warning');
          return;
        }
        // 禁止创建超级管理员
        if (data.role === 'super_admin') {
          Admin.showToast('不可创建超级管理员角色', 'warning');
          return;
        }

        btn.disabled = true;
        btn.textContent = '创建中...';

        try {
          await api.post('/admin/users', data);
          Admin.closeModal();
          Admin.showToast('创建成功');
          loadList(document.getElementById('pageContent'), 1);
        } catch (err) {
          Admin.showToast(err.message || '创建失败', 'error');
        } finally {
          const btnRestore = document.getElementById('modalConfirmBtn');
          if (btnRestore) {
            btnRestore.disabled = false;
            btnRestore.textContent = '创建';
          }
        }
      }
    });
  }

  // ============================================================
  // 编辑用户
  // ============================================================
  async function showEdit(id) {
    try {
      const resp = await api.get('/admin/users/' + id);
      // 兼容旧接口（直接返回 user）和新接口（返回 {user, is_super_admin}）
      const user = resp.user || resp;
      const isSuperAdmin = resp.is_super_admin || user.username === 'admin';

      let fields;
      if (isSuperAdmin) {
        // 超级管理员：只允许修改邮箱和昵称
        fields = [
          { name: 'nickname', label: '昵称', type: 'text', placeholder: '可选' },
          { name: 'email', label: '邮箱', type: 'text', placeholder: '可选' },
        ];
      } else {
        fields = [
          { name: 'nickname', label: '昵称', type: 'text', placeholder: '可选' },
          { name: 'email', label: '邮箱', type: 'text', placeholder: '可选' },
          { name: 'status', label: '状态', type: 'select',
            options: [
              { value: 1, label: '启用' },
              { value: 0, label: '禁用' },
            ]
          },
        ];
      }

      const formData = {
        nickname: user.nickname || '',
        email: user.email || '',
      };
      if (!isSuperAdmin) {
        formData.status = user.status || 1;
      }
      const formBody = Admin.buildForm(fields, formData);

      Admin.showModal({
        title: '编辑用户 - ' + (user.username || user.Username || id) + (isSuperAdmin ? ' [超级管理员]' : ''),
        body: formBody,
        confirmText: '保存',
        onConfirm: async function() {
          const btn = document.getElementById('modalConfirmBtn');
          const data = Admin.getFormValues(fields);

          btn.disabled = true;
          btn.textContent = '保存中...';

          try {
            await api.put('/admin/users/' + id, data);
            Admin.closeModal();
            Admin.showToast('更新成功');
            loadList(document.getElementById('pageContent'), currentPage);
          } catch (err) {
            Admin.showToast(err.message || '更新失败', 'error');
          } finally {
            const btnRestore = document.getElementById('modalConfirmBtn');
            if (btnRestore) {
              btnRestore.disabled = false;
              btnRestore.textContent = '保存';
            }
          }
        }
      });
    } catch (err) {
      Admin.showToast('获取用户信息失败：' + err.message, 'error');
    }
  }

  // ============================================================
  // 修改密码
  // ============================================================
  function showPassword(id) {
    const fields = [
      { name: 'new_password', label: '新密码', type: 'password', required: true, placeholder: '至少6个字符' },
    ];

    Admin.showModal({
      title: '修改密码',
      body: Admin.buildForm(fields),
      confirmText: '修改',
      onConfirm: async function() {
        const btn = document.getElementById('modalConfirmBtn');
        const data = Admin.getFormValues(fields);

        if (!data.new_password || data.new_password.length < 6) {
          Admin.showToast('密码至少6个字符', 'warning');
          return;
        }

        btn.disabled = true;
        btn.textContent = '修改中...';

        try {
          await api.put('/admin/users/' + id + '/password', data);
          Admin.closeModal();
          Admin.showToast('密码修改成功');
        } catch (err) {
          Admin.showToast(err.message || '修改失败', 'error');
        } finally {
          const btnRestore = document.getElementById('modalConfirmBtn');
          if (btnRestore) {
            btnRestore.disabled = false;
            btnRestore.textContent = '修改';
          }
        }
      }
    });
  }

  // ============================================================
  // 分配角色
  // ============================================================
  async function showRole(id) {
    try {
      const resp = await api.get('/admin/users/' + id);
      const user = resp.user || resp;
      const isSuperAdmin = resp.is_super_admin || user.username === 'admin';

      if (isSuperAdmin) {
        Admin.showToast('超级管理员不可修改角色', 'warning');
        return;
      }

      const fields = [
        { name: 'role', label: '角色', type: 'select', required: true,
          options: [
            { value: 'user', label: '普通用户' },
            { value: 'operator', label: '运营人员' },
            { value: 'admin', label: '管理员' },
          ]
        },
      ];

      Admin.showModal({
        title: '分配角色 - ' + (user.username || user.Username || id),
        body: Admin.buildForm(fields, { role: user.role || '' }),
        confirmText: '保存',
        onConfirm: async function() {
          const btn = document.getElementById('modalConfirmBtn');
          const data = Admin.getFormValues(fields);

          // 禁止分配超级管理员角色
          if (data.role === 'super_admin') {
            Admin.showToast('不可分配超级管理员角色', 'warning');
            return;
          }

          btn.disabled = true;
          btn.textContent = '保存中...';

          try {
            await api.put('/admin/users/' + id + '/role', data);
            Admin.closeModal();
            Admin.showToast('角色分配成功');
            loadList(document.getElementById('pageContent'), currentPage);
          } catch (err) {
            Admin.showToast(err.message || '分配失败', 'error');
          } finally {
            const btnRestore = document.getElementById('modalConfirmBtn');
            if (btnRestore) {
              btnRestore.disabled = false;
              btnRestore.textContent = '保存';
            }
          }
        }
      });
    } catch (err) {
      Admin.showToast('获取用户信息失败：' + err.message, 'error');
    }
  }

  // ============================================================
  // 删除用户
  // ============================================================
  function deleteUser(id, username) {
    // 禁止删除超级管理员
    if (username === 'admin') {
      Admin.showToast('超级管理员不可删除', 'warning');
      return;
    }

    Admin.confirm({
      text: '确定要删除用户「' + username + '」吗？此操作不可恢复。',
      confirmText: '删除',
      danger: true,
      onOk: async function() {
        const okBtn = document.getElementById('confirmOkBtn');
        if (okBtn) {
          okBtn.disabled = true;
          okBtn.textContent = '删除中...';
        }

        try {
          await api.del('/admin/users/' + id);
          Admin.showToast('删除成功');
          loadList(document.getElementById('pageContent'), currentPage);
        } catch (err) {
          Admin.showToast(err.message || '删除失败', 'error');
          if (okBtn) {
            okBtn.disabled = false;
            okBtn.textContent = '删除';
          }
        }
      }
    });
  }

  // ============================================================
  // 暴露模块
  // ============================================================
  window.AdminModule = {
    render: render,
    _showCreate: showCreate,
    _showEdit: showEdit,
    _showPassword: showPassword,
    _showRole: showRole,
    _deleteUser: deleteUser,
  };
})();
