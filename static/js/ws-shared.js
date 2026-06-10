/* ============================================================
   共享 WebSocket 管理器 — 单连接多订阅模式
   替代各模块各自建立 WebSocket 连接，所有模块共享一条连接
   ============================================================ */
(function() {
  'use strict';

  var conn = null;
  var pingTimer = null;
  var reconnectTimer = null;
  var intentionalClose = false;
  var listeners = {};  // { type: [callback, ...] }
  var statusCallbacks = [];
  var RECONNECT_BASE = 2000;     // 首次重连延迟 (2s)
  var RECONNECT_MAX = 60000;     // 最大延迟 (60s)
  var RECONNECT_MULTIPLIER = 1.5; // 指数增长因子
  var reconnectDelay = RECONNECT_BASE;
  var PING_INTERVAL = 50000;

  // ============================================================
  // 连接管理
  // ============================================================

  function connect() {
    if (conn && (conn.readyState === WebSocket.OPEN || conn.readyState === WebSocket.CONNECTING)) {
      return;
    }

    disconnect();
    intentionalClose = false;

    var protocol = window.location.protocol === 'https:' ? 'wss:' : 'ws:';
    var url = protocol + '//' + window.location.host + '/ws/console';

    try {
      conn = new WebSocket(url);
    } catch (e) {
      console.warn('[WSShared] Connection failed:', e);
      scheduleReconnect();
      return;
    }

    conn.onopen = function() {
      console.log('[WSShared] Connected (' + totalListeners() + ' handlers registered)');
      reconnectDelay = RECONNECT_BASE;  // 连接成功后重置退避
      notifyStatus(true);
      startPing();
    };

    conn.onmessage = function(event) {
      try {
        var msg = JSON.parse(event.data);
        dispatch(msg.type, msg.data, msg);
      } catch (e) {
        // 忽略非 JSON 消息（如二进制帧）
      }
    };

    conn.onclose = function() {
      console.log('[WSShared] Disconnected');
      notifyStatus(false);
      stopPing();
      conn = null;
      if (!intentionalClose) scheduleReconnect();
    };

    conn.onerror = function() {
      // 错误交由 onclose 统一处理（连接关闭时会触发 onclose）
    };
  }

  function disconnect() {
    intentionalClose = true;
    stopPing();
    cancelReconnect();
    reconnectDelay = RECONNECT_BASE;  // 主动断开时重置退避
    if (conn) {
      conn.onclose = null;
      conn.onmessage = null;
      conn.onerror = null;
      try { conn.close(); } catch (e) { /* 极端状态下 close() 可能抛异常 */ }
      conn = null;
    }
  }

  function scheduleReconnect() {
    if (reconnectTimer) return;
    var delay = reconnectDelay;
    console.log('[WSShared] Reconnecting in ' + (delay / 1000).toFixed(1) + 's...');
    reconnectTimer = setTimeout(function() {
      reconnectTimer = null;
      // 指数退避：每次失败增长延迟，降级到长轮询模式减少无效连接
      reconnectDelay = Math.min(reconnectDelay * RECONNECT_MULTIPLIER, RECONNECT_MAX);
      connect();
    }, delay);
  }

  function cancelReconnect() {
    if (reconnectTimer) { clearTimeout(reconnectTimer); reconnectTimer = null; }
  }

  // ============================================================
  // 心跳（防服务端 60s ReadDeadline 超时断连）
  // ============================================================

  function startPing() {
    stopPing();
    pingTimer = setInterval(function() {
      if (conn && conn.readyState === WebSocket.OPEN) {
        conn.send(JSON.stringify({ type: 'ping' }));
      }
    }, PING_INTERVAL);
  }

  function stopPing() {
    if (pingTimer) { clearInterval(pingTimer); pingTimer = null; }
  }

  // ============================================================
  // 消息分发
  // ============================================================

  function dispatch(type, data, raw) {
    // 精确类型匹配
    var cbs = listeners[type];
    if (cbs) {
      for (var i = 0; i < cbs.length; i++) {
        try { cbs[i](data, raw); } catch (e) { /* 隔离单个回调异常 */ }
      }
    }
    // 通配符 '*' 监听所有消息（用于调试/全局处理）
    var wildcards = listeners['*'];
    if (wildcards) {
      for (var j = 0; j < wildcards.length; j++) {
        try { wildcards[j](type, data, raw); } catch (e) {}
      }
    }
  }

  function notifyStatus(connected) {
    for (var i = 0; i < statusCallbacks.length; i++) {
      try { statusCallbacks[i](connected); } catch (e) {}
    }
  }

  function totalListeners() {
    var n = 0;
    for (var k in listeners) {
      if (listeners.hasOwnProperty(k)) n += listeners[k].length;
    }
    return n;
  }

  // ============================================================
  // 公共 API
  // ============================================================

  window.WSShared = {
    /**
     * 建立/恢复 WebSocket 连接
     * 幂等：已连接时直接返回
     */
    connect: connect,

    /**
     * 断开连接并阻止自动重连
     */
    disconnect: disconnect,

    /**
     * 订阅消息类型
     * @param {string} type - 消息类型（如 'sparkline_data', 'health_alert'）
     * @param {function} callback - 回调函数 (data, rawMsg)
     * @returns {function} 取消订阅函数，调用即可移除该监听
     */
    on: function(type, callback) {
      if (!listeners[type]) listeners[type] = [];
      listeners[type].push(callback);
      // 首次注册时自动连接
      connect();
      // 返回取消订阅函数，方便模块 cleanup 时调用
      var self = this;
      return function() { self.off(type, callback); };
    },

    /**
     * 取消订阅（模块 cleanup 时调用）
     * @param {string} type - 消息类型
     * @param {function} callback - 必须传入与 on() 注册时相同的回调引用
     *   注意：不传 callback 将删除该类型下所有订阅（危险操作，仅供内部使用）
     *   推荐使用 on() 返回的取消函数，而非直接调用此方法
     */
    off: function(type, callback) {
      if (!type) return;
      if (!listeners[type]) return;
      if (callback) {
        listeners[type] = listeners[type].filter(function(cb) { return cb !== callback; });
        if (listeners[type].length === 0) delete listeners[type];
      } else {
        delete listeners[type];
      }
    },

    /**
     * 连接是否打开
     */
    isConnected: function() {
      return !!(conn && conn.readyState === WebSocket.OPEN);
    }
  };

})();
