/* ============================================================
   图像处理模块
   后端 API：
     POST /wechat/image/aicrop    - AI 裁剪图片
     POST /wechat/image/qrcode    - 识别图片中的二维码
   ============================================================ */
(function() {
  'use strict';

  function render(container) {
    container.innerHTML =
      '<div class="page-header">' +
        '<div class="page-title">🖼️ 图像处理</div>' +
        '<div class="page-desc">微信图像智能处理：AI 裁剪和二维码识别</div>' +
      '</div>' +
      '<div id="imgContent"></div>';
    renderContent();
  }

  function renderContent() {
    var el = document.getElementById('imgContent');
    el.innerHTML = '';

    // AI 裁剪
    el.innerHTML += buildSection('AI 智能裁剪', true,
      '<div class="form-group"><label>图片 media_id / URL</label><input class="form-control" id="aiImgUrl" placeholder="输入素材 media_id 或图片链接"></div>' +
      '<div class="form-group"><label>裁剪比例</label>' +
        '<select class="form-control" id="aiRatio"><option value="1:1">1:1 正方形</option><option value="5:4">5:4</option><option value="4:3">4:3</option><option value="3:2">3:2</option><option value="16:9">16:9</option></select></div>' +
      '<button class="btn btn-primary" onclick="AdminModule._aiCrop()">开始裁剪</button>' +
      '<div id="aiCropResult" class="u-mt-12"></div>'
    );

    // 二维码识别
    el.innerHTML += buildSection('二维码识别', false,
      '<div class="form-group"><label>图片 media_id / URL</label><input class="form-control" id="qrImgUrl" placeholder="输入素材 media_id 或图片链接"></div>' +
      '<button class="btn btn-primary" onclick="AdminModule._qrDecode()">识别二维码</button>' +
      '<div id="qrDecodeResult" class="u-mt-12"></div>'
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

  function _aiCrop() {
    var imgUrl = (document.getElementById('aiImgUrl').value || '').trim();
    var ratio = document.getElementById('aiRatio').value;
    var resultEl = document.getElementById('aiCropResult');
    if (!imgUrl) { Admin.showToast('请输入图片信息', 'warning'); return; }
    resultEl.innerHTML = '<div class="loading u-p-20"><div class="spinner"></div>处理中...</div>';
    api.post('/wechat/image/aicrop', { img_url: imgUrl, ratio: ratio }).then(function(data) {
      resultEl.innerHTML = '<div class="loc-user-card"><div class="loc-card-header">裁剪成功</div>' +
        '<div class="detail-row"><span class="detail-label">裁剪结果</span><span class="detail-value" style="word-break:break-all;">' + Admin.escapeHtml(data.url || data.image_url || '-') + '</span></div></div>';
      Admin.showToast('裁剪完成', 'success');
    }).catch(function(err) {
      resultEl.innerHTML = '<div class="loc-error-result">' + Admin.escapeHtml(err.message || '裁剪失败') + '</div>';
    });
  }

  function _qrDecode() {
    var imgUrl = (document.getElementById('qrImgUrl').value || '').trim();
    var resultEl = document.getElementById('qrDecodeResult');
    if (!imgUrl) { Admin.showToast('请输入图片信息', 'warning'); return; }
    resultEl.innerHTML = '<div class="loading u-p-20"><div class="spinner"></div>识别中...</div>';
    api.post('/wechat/image/qrcode', { img_url: imgUrl }).then(function(data) {
      resultEl.innerHTML = '<div class="loc-user-card"><div class="loc-card-header">二维码识别结果</div>' +
        '<div class="detail-row"><span class="detail-label">内容</span><span class="detail-value" style="word-break:break-all;">' + Admin.escapeHtml(data.qr_code || data.content || '-') + '</span></div></div>';
      Admin.showToast('识别完成', 'success');
    }).catch(function(err) {
      resultEl.innerHTML = '<div class="loc-error-result">' + Admin.escapeHtml(err.message || '识别失败') + '</div>';
    });
  }

  window.AdminModule = { render: render, _toggleSection: _toggleSection, _aiCrop: _aiCrop, _qrDecode: _qrDecode };
})();
