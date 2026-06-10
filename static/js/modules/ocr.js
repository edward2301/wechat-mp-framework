/* ============================================================
   OCR 识别管理模块
   后端 API：
     POST /wechat/ocr/common            - 通用 OCR
     POST /wechat/ocr/idcard            - 身份证 OCR
     POST /wechat/ocr/bankcard          - 银行卡 OCR
     POST /wechat/ocr/driving           - 驾驶证 OCR
     POST /wechat/ocr/drivinglicense    - 行驶证 OCR
     POST /wechat/ocr/bizlicense        - 营业执照 OCR
     POST /wechat/ocr/menu              - 菜单 OCR
   ============================================================ */
(function() {
  'use strict';

  function render(container) {
    container.innerHTML =
      '<div class="page-header">' +
        '<div class="page-title">📄 OCR 识别</div>' +
        '<div class="page-desc">通过微信 OCR 识别各类证件和文档</div>' +
      '</div>' +
      '<div id="ocrContent"></div>';
    renderContent();
  }

  var ocrTypes = [
    { id: 'idcard',        label: '身份证',      api: '/wechat/ocr/idcard' },
    { id: 'bankcard',      label: '银行卡',      api: '/wechat/ocr/bankcard' },
    { id: 'driving',       label: '驾驶证',      api: '/wechat/ocr/driving' },
    { id: 'drivinglicense', label: '行驶证',    api: '/wechat/ocr/drivinglicense' },
    { id: 'bizlicense',    label: '营业执照',    api: '/wechat/ocr/bizlicense' },
    { id: 'common',        label: '通用',        api: '/wechat/ocr/common' },
    { id: 'menu',          label: '菜单',        api: '/wechat/ocr/menu' }
  ];

  function renderContent() {
    var el = document.getElementById('ocrContent');
    el.innerHTML = '';

    var typeOptions = ocrTypes.map(function(t) {
      return '<option value="' + t.id + '">' + t.label + '</option>';
    }).join('');

    el.innerHTML += buildSection('OCR 识别', true,
      '<div class="form-inline" style="gap:12px;flex-wrap:wrap;">' +
        '<div class="form-group"><label>识别类型</label><select class="form-control" id="ocrType">' + typeOptions + '</select></div>' +
        '<div class="form-group" style="flex:2;"><label>图片 URL / media_id</label><input class="form-control" id="ocrImgUrl" placeholder="输入图片链接(img_url) 或素材 media_id"></div>' +
      '</div>' +
      '<button class="btn btn-primary" onclick="AdminModule._doOcr()">识别</button>' +
      '<div id="ocrResult" class="u-mt-12"></div>'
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

  function _doOcr() {
    var type = document.getElementById('ocrType').value;
    var imgUrl = (document.getElementById('ocrImgUrl').value || '').trim();
    var resultEl = document.getElementById('ocrResult');
    if (!imgUrl) { Admin.showToast('请输入图片 URL 或 media_id', 'warning'); return; }

    var typeInfo = ocrTypes.find(function(t) { return t.id === type; });
    var apiUrl = typeInfo ? typeInfo.api : '/wechat/ocr/common';
    var paramName = (type === 'common' || type === 'menu') ? 'img_url' : 'img_url';

    resultEl.innerHTML = '<div class="loading u-p-20"><div class="spinner"></div>识别中...</div>';
    var params = {};
    params[paramName] = imgUrl;
    api.post(apiUrl, params).then(function(data) {
      resultEl.innerHTML = '<div class="loc-user-card"><div class="loc-card-header">' + (typeInfo ? typeInfo.label : 'OCR') + ' 识别结果</div>' +
        '<pre style="white-space:pre-wrap;font-size:12px;">' + Admin.escapeHtml(JSON.stringify(data, null, 2)) + '</pre></div>';
      Admin.showToast('识别完成', 'success');
    }).catch(function(err) {
      resultEl.innerHTML = '<div class="loc-error-result">' + Admin.escapeHtml(err.message || '识别失败') + '</div>';
    });
  }

  window.AdminModule = { render: render, _toggleSection: _toggleSection, _doOcr: _doOcr };
})();
