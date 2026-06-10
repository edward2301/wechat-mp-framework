/* ============================================================
   增强模板引擎 - 支持 Mustache 风格语法
   ============================================================ */

const Templates = (function() {
  const cache = {};
  const basePath = '/static/templates/';

  // 解析 Mustache 风格模板
  function parseMustache(template, data) {
    if (!template) return '';

    let result = template;

    // 处理循环 {{#array}}...{{/array}}
    result = result.replace(/\{\{#(\w+)\}\}([\s\S]*?)\{\{\/\1\}\}/g, function(match, key, content) {
      const arr = getNestedValue(data, key);
      if (!Array.isArray(arr)) return '';
      return arr.map(item => {
        // 处理嵌套的循环项（如 {{name}} 在循环中直接引用）
        let itemStr = content;
        if (typeof item === 'object' && item !== null) {
          Object.keys(item).forEach(k => {
            const regex = new RegExp('\\{\\{' + k + '\\}\\}', 'g');
            itemStr = itemStr.replace(regex, item[k] !== undefined ? escapeHtml(String(item[k])) : '');
          });
        }
        // 处理子条件
        itemStr = processConditionals(itemStr, item);
        return itemStr;
      }).join('');
    });

    // 处理条件块 {{#condition}}...{{/condition}} 和 {{^condition}}...{{/condition}}
    result = processConditionals(result, data);

    // 处理普通变量 {{variable}}
    Object.keys(data).forEach(key => {
      if (key.startsWith('_')) return; // 跳过私有变量
      const regex = new RegExp('\\{\\{' + key + '\\}\\}', 'g');
      const value = getNestedValue(data, key);
      result = result.replace(regex, value !== undefined ? escapeHtml(String(value)) : '');
    });

    // 处理未匹配的 {{xxx}} 变量（移除或保留原样）
    result = result.replace(/\{\{[^}]+\}\}/g, function(match) {
      // 如果是 {{{html}}} 三括号，不转义
      if (match.startsWith('{{{') && match.endsWith('}}}')) {
        const key = match.slice(3, -3).trim();
        return getNestedValue(data, key) || '';
      }
      return match;
    });

    return result;
  }

  // 处理条件块
  function processConditionals(template, data) {
    // 处理 {{#key}}...{{/key}} (真值条件)
    template = template.replace(/\{\{#(\w+)\}\}([\s\S]*?)\{\{\/\1\}\}/g, function(match, key, content) {
      const value = getNestedValue(data, key);
      // 真值：非空对象/数组、非空字符串、非零数字、true
      const isTruthy = value && (typeof value === 'object' ? Object.keys(value).length > 0 : value !== '');
      return isTruthy ? content : '';
    });

    // 处理 {{^key}}...{{/key}} (假值条件)
    template = template.replace(/\{\{\^(\w+)\}\}([\s\S]*?)\{\{\/\1\}\}/g, function(match, key, content) {
      const value = getNestedValue(data, key);
      const isFalsy = !value || (typeof value === 'object' && Object.keys(value).length === 0) || value === '';
      return isFalsy ? content : '';
    });

    return template;
  }

  // 获取嵌套属性值 (支持 a.b.c 语法)
  function getNestedValue(obj, path) {
    if (!obj || typeof obj !== 'object') return undefined;
    return path.split('.').reduce((current, key) => current && current[key], obj);
  }

  // HTML 转义
  function escapeHtml(str) {
    if (str === null || str === undefined) return '';
    const div = document.createElement('div');
    div.textContent = String(str);
    return div.innerHTML;
  }

  // 加载模板
  async function load(name) {
    if (cache[name]) {
      return cache[name];
    }

    try {
      const response = await fetch(basePath + name + '.html');
      if (!response.ok) {
        throw new Error('模板加载失败: ' + name);
      }
      const html = await response.text();
      cache[name] = html;
      return html;
    } catch (err) {
      console.error('模板加载错误:', err);
      return '';
    }
  }

  // 渲染模板（支持数据和 Mustache 语法）
  function render(name, data) {
    if (!cache[name]) {
      console.warn('模板未加载:', name);
      return '';
    }
    return parseMustache(cache[name], data || {});
  }

  // 渲染模板并注入到容器
  function renderTo(name, container, data) {
    if (typeof container === 'string') {
      container = document.querySelector(container);
    }
    if (!container) return;

    const html = render(name, data);
    container.innerHTML = html;
  }

  // 预加载多个模板
  async function preload(names) {
    await Promise.all(names.map(name => load(name)));
  }

  // 清除缓存
  function clearCache() {
    Object.keys(cache).forEach(key => delete cache[key]);
  }

  // 注册内联模板（用于没有外部模板文件的情况）
  function register(name, template) {
    cache[name] = template;
  }

  return {
    load,
    render,
    renderTo,
    preload,
    clearCache,
    register,
    cache,
    parseMustache,
    escapeHtml
  };
})();

// 页面级模板预加载列表
Templates.pageTemplates = [
  'pages/empty-state',
  'pages/loading',
  'pages/module-developing',
  'pages/module-error'
];

// 组件模板预加载列表
Templates.componentTemplates = [
  'components/modal',
  'components/confirm',
  'components/drawer',
  'components/pagination',
  'components/stat-card'
];

// 初始化预加载（可选，按需加载）
Templates.init = function() {
  return Templates.preload([...Templates.pageTemplates, ...Templates.componentTemplates]);
};
