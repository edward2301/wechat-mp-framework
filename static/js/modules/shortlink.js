/* ============================================================
   短链管理模块
   后端 API：
     POST /wechat/shortlink/shorten  - 长链转短链
     POST /wechat/shortlink/fetch    - 短链还原长链
   ============================================================ */
(function() {
  'use strict';

  function render(container) {
    container.innerHTML =
      '<div class="page-header">' +
        '<div class="page-title">🔗 短链接</div>' +
        '<div class="page-desc">生成和管理微信短链接</div>' +
      '</div>' +
      '<div id="slContent"></div>';
    renderContent();
  }

  function renderContent() {
    var el = document.getElementById('slContent');
    el.innerHTML = '';

    el.innerHTML += buildSection('长链转短链', true,
      '<div class="form-group"><label>长链接 URL</label><input class="form-control" id="slLongUrl" placeholder="输入需要缩短的长链接"></div>' +
      '<div class="form-group"><label>过期时间（秒，可选）</label><input class="form-control" id="slExpire" type="number" placeholder="默认永久有效"></div>' +
      '<button class="btn btn-primary" onclick="AdminModule._shorten()">生成短链</button>' +
      '<div id="slShortenResult" class="u-mt-12"></div>'
    );

    el.innerHTML += buildSection('短链还原长链', false,
      '<div class="form-group"><label>短链接</label><input class="form-control" id="slShortUrl" placeholder="输入短链接"></div>' +
      '<button class="btn btn-primary" onclick="AdminModule._fetch()">还原</button>' +
      '<div id="slFetchResult" class="u-mt-12"></div>'
    );
  }

  function buildSection(title, open, bodyHtml) {
    return '<div class="pay-section">' +
      '<div class="pay-section-title" onclick="AdminModule._toggleSection(this)">' +
      '<span>' + title + '</span>' +
      '<span class="pay-section-arrow' + (open ? ' u-rotate-90' : '') + '">\u25B6</span></div>' +
      '<div class="pay-section-body' + (open ? ' open' : '') + '">' + bodyHtml + '</div></div>';
  }

  function _toggleSection(titleEl) {
    var body = titleEl.nextElementSibling;
    var arrow = titleEl.querySelector('.pay-section-arrow');
    if (body) { body.classList.toggle('open'); if (arrow) arrow.classList.toggle('u-rotate-90', body.classList.contains('open')); }
  }

  function _shorten() {
    var longUrl = (document.getElementById('slLongUrl').value || '').trim();
    var expireSeconds = parseInt(document.getElementById('slExpire').value) || 0;
    var resultEl = document.getElementById('slShortenResult');
    if (!longUrl) { Admin.showToast('请输入长链接', 'warning'); return; }
    var data = { long_url: longUrl };
    if (expireSeconds > 0) data.expire_seconds = expireSeconds;
    resultEl.innerHTML = '<div class="loading u-p-20"><div class="spinner"></div>生成中...</div>';
    api.post('/wechat/shortlink/shorten', data).then(function(data) {
      resultEl.innerHTML = '<div class="loc-user-card"><div class="loc-card-header">短链生成成功</div>' +
        '<div class="detail-row"><span class="detail-label">短链接</span><span class="detail-value"><code>' + Admin.escapeHtml(data.short_url || data.url || '-') + '</code></span></div></div>';
      Admin.showToast('短链生成成功', 'success');
    }).catch(function(err) {
      resultEl.innerHTML = '<div class="loc-error-result">' + Admin.escapeHtml(err.message || '生成失败') + '</div>';
    });
  }

  function _fetch() {
    var shortUrl = (document.getElementById('slShortUrl').value || '').trim();
    var resultEl = document.getElementById('slFetchResult');
    if (!shortUrl) { Admin.showToast('请输入短链接', 'warning'); return; }
    resultEl.innerHTML = '<div class="loading u-p-20"><div class="spinner"></div>查询中...</div>';
    api.post('/wechat/shortlink/fetch', { short_url: shortUrl }).then(function(data) {
      resultEl.innerHTML = '<div class="loc-user-card"><div class="loc-card-header">还原结果</div>' +
        '<div class="detail-row"><span class="detail-label">长链接</span><span class="detail-value" style="word-break:break-all;">' + Admin.escapeHtml(data.long_url || '-') + '</span></div></div>';
    }).catch(function(err) {
      resultEl.innerHTML = '<div class="loc-error-result">' + Admin.escapeHtml(err.message || '查询失败') + '</div>';
    });
  }

  window.AdminModule = { render: render, _toggleSection: _toggleSection, _shorten: _shorten, _fetch: _fetch };
})();
