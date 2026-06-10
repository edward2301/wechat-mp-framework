/* ============================================================
   API 请求封装
   ============================================================ */

const api = (function() {

  // 自动使用当前页面的 origin，避免硬编码 localhost
  const BASE = window.location.origin;

  function getToken() {
    return localStorage.getItem('admin_token') || '';
  }

  function getHeaders() {
    const headers = { 'Content-Type': 'application/json' };
    const token = getToken();
    if (token) {
      headers['Authorization'] = 'Bearer ' + token;
    }
    return headers;
  }

  async function request(method, url, data) {
    const opts = {
      method: method,
      headers: getHeaders(),
      cache: 'no-cache',
    };
    if (data !== undefined && method !== 'GET') {
      opts.body = JSON.stringify(data);
    }
    // build query string for GET
    let fullUrl = BASE + url;
    if (method === 'GET' && data) {
      const params = new URLSearchParams();
      Object.keys(data).forEach(k => {
        if (data[k] !== undefined && data[k] !== null && data[k] !== '') {
          params.append(k, data[k]);
        }
      });
      const qs = params.toString();
      if (qs) fullUrl += '?' + qs;
    }

    let resp;
    try {
      resp = await fetch(fullUrl, opts);
    } catch (e) {
      // 网络层错误：后端未启动/连接被拒绝/网络断开
      const err = new Error('网络连接失败，请检查服务是否正常运行');
      err.code = -1;
      err.raw = e;
      throw err;
    }

    // 尝试解析 JSON
    let body = null;
    const ct = resp.headers.get('content-type') || '';
    if (ct.includes('application/json')) {
      body = await resp.json();
    } else {
      const text = await resp.text();
      body = { code: resp.ok ? 0 : -1, msg: text };
    }

    if (!resp.ok) {
      // 401 -> 先隐藏管理后台防止模块渲染报错内容，再跳转登录页
      if (resp.status === 401) {
        localStorage.removeItem('admin_token');
        localStorage.removeItem('admin_user');
        // 立即隐藏管理后台布局，阻止模块后续渲染报错内容闪现
        var appEl = document.getElementById('app');
        if (appEl) appEl.style.display = 'none';
        window.location.href = '/admin?expired=1';
        return;
      }
      const err = new Error(body.msg || body.message || '请求失败');
      err.code = body.code || resp.status;
      err.data = body;
      throw err;
    }

    // 兼容不同响应格式：{code:0, data:...} 或直接返回数据
    if (body && typeof body === 'object' && 'code' in body) {
      if (body.code !== 0) {
        const err = new Error(body.msg || body.message || '业务错误');
        err.code = body.code;
        err.data = body;
        throw err;
      }
      return body.data !== undefined ? body.data : body;
    }
    return body;
  }

  return {
    get(url, params) {
      return request('GET', url, params);
    },
    post(url, data) {
      return request('POST', url, data);
    },
    put(url, data) {
      return request('PUT', url, data);
    },
    del(url, data) {
      return request('DELETE', url, data);
    },
    async upload(url, formData) {
      const token = getToken();
      const headers = {};
      if (token) {
        headers['Authorization'] = 'Bearer ' + token;
      }
      let resp;
      try {
        resp = await fetch(BASE + url, {
          method: 'POST',
          headers: headers,
          body: formData
        });
      } catch (e) {
        const err = new Error('网络连接失败，请检查服务是否正常运行');
        err.code = -1;
        err.raw = e;
        throw err;
      }
      const ct = resp.headers.get('content-type') || '';
      let body = null;
      if (ct.includes('application/json')) {
        body = await resp.json();
      } else {
        const text = await resp.text();
        body = { code: resp.ok ? 0 : -1, msg: text };
      }
      if (!resp.ok) {
        const err = new Error(body.msg || body.message || '上传失败');
        err.code = body.code || resp.status;
        throw err;
      }
      if (body && typeof body === 'object' && 'code' in body) {
        if (body.code !== 0) {
          const err = new Error(body.msg || body.message || '业务错误');
          err.code = body.code;
          throw err;
        }
        return body.data !== undefined ? body.data : body;
      }
      return body;
    }
  };
})();
