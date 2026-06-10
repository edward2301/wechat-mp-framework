/* ============================================================
   公共工具模块
   ============================================================ */

const Utils = (function() {

  // ============================================================
  // 加载状态
  // ============================================================
  function showLoading(container, message) {
    message = message || '加载中...';
    container.innerHTML = `<div class="loading"><div class="spinner"></div>${message}</div>`;
  }

  // ============================================================
  // 错误状态
  // ============================================================
  function showError(container, message, onRetry) {
    const retryBtn = onRetry
      ? `<button class="btn btn-primary" onclick="Utils.retry()">重试</button>`
      : '';
    container.innerHTML = `
      <div class="empty-state">
        <div class="empty-icon">⚠️</div>
        <div class="empty-text">${escapeHtml(message)}</div>
        ${retryBtn}
      </div>
    `;
    if (onRetry) {
      window._retryCallback = onRetry;
    }
  }

  function retry() {
    if (typeof window._retryCallback === 'function') {
      window._retryCallback();
    }
  }

  // ============================================================
  // 空状态
  // ============================================================
  function showEmpty(container, message, icon) {
    icon = icon || '📭';
    message = message || '暂无数据';
    container.innerHTML = `
      <div class="empty-state">
        <div class="empty-icon">${icon}</div>
        <div class="empty-text">${message}</div>
      </div>
    `;
  }

  // ============================================================
  // 工具函数
  // ============================================================
  function escapeHtml(str) {
    if (str === null || str === undefined) return '';
    const div = document.createElement('div');
    div.textContent = String(str);
    return div.innerHTML;
  }

  function formatSize(bytes) {
    if (!bytes) return '-';
    if (bytes < 1024) return bytes + 'B';
    if (bytes < 1024 * 1024) return (bytes / 1024).toFixed(1) + 'KB';
    return (bytes / (1024 * 1024)).toFixed(1) + 'MB';
  }

  function buildQueryString(params) {
    if (!params) return '';
    const parts = [];
    Object.keys(params).forEach(key => {
      const val = params[key];
      if (val !== undefined && val !== null && val !== '') {
        parts.push(encodeURIComponent(key) + '=' + encodeURIComponent(val));
      }
    });
    return parts.length > 0 ? '?' + parts.join('&') : '';
  }

  // ============================================================
  // 带加载状态的 API 请求包装器
  // ============================================================
  async function requestWithLoading(container, apiFn, options) {
    options = options || {};
    showLoading(container, options.loadingMessage);
    try {
      const data = await apiFn();
      return data;
    } catch (err) {
      showError(container, err.message, options.onRetry);
      throw err;
    }
  }

  // ============================================================
  // 分页工具
  // ============================================================
  function parsePageResult(result) {
    // 兼容多种后端返回格式
    return {
      list: result.data || result.list || result.rows || result.items || [],
      total: result.total || result.count || 0,
      pageSize: result.page_size || 20,
      page: result.page || 1
    };
  }

  // ============================================================
  // 表单操作封装（带加载状态）
  // ============================================================
  function submitForm(btnId, apiFn, onSuccess, onError) {
    const btn = document.getElementById(btnId);
    if (!btn) return;

    const originalText = btn.textContent;
    btn.disabled = true;
    btn.textContent = '处理中...';

    apiFn()
      .then(data => {
        btn.disabled = false;
        btn.textContent = originalText;
        if (onSuccess) onSuccess(data);
      })
      .catch(err => {
        btn.disabled = false;
        btn.textContent = originalText;
        if (onError) onError(err);
      });
  }

  // ============================================================
  // 确认删除（快捷方法）
  // ============================================================
  function confirmDelete(message, onConfirm) {
    if (typeof Admin !== 'undefined' && Admin.confirm) {
      Admin.confirm({
        text: message || '确定要删除吗？此操作不可恢复。',
        confirmText: '删除',
        danger: true,
        onOk: onConfirm
      });
    }
  }

  // ============================================================
  // 公开 API
  // ============================================================
  return {
    showLoading,
    showError,
    showEmpty,
    escapeHtml,
    formatSize,
    buildQueryString,
    requestWithLoading,
    parsePageResult,
    submitForm,
    confirmDelete,
    retry
  };
})();
