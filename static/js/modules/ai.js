/* ============================================================
   AI 开放接口模块
   后端 API：
     POST /wechat/ai/translate         - 翻译
     POST /wechat/ai/voice/reco        - 提交语音识别
     POST /wechat/ai/voice/result      - 查询语音识别结果
   ============================================================ */
(function() {
  'use strict';

  function render(container) {
    container.innerHTML =
      '<div class="page-header">' +
        '<div class="page-title">🤖 AI 接口</div>' +
        '<div class="page-desc">微信 AI 开放能力：翻译与语音识别</div>' +
      '</div>' +
      '<div id="aiContent"></div>';
    renderContent();
  }

  function renderContent() {
    var el = document.getElementById('aiContent');
    el.innerHTML = '';

    // 翻译
    el.innerHTML += buildSection('翻译', true,
      '<div class="form-group"><label>待翻译文本</label><textarea class="form-control" id="aiTranslateText" rows="3" placeholder="输入需要翻译的文本"></textarea></div>' +
      '<div class="form-inline" style="gap:12px;">' +
        '<div class="form-group"><label>源语言</label><input class="form-control" id="aiSrcLang" placeholder="如 zh_CN" value="zh_CN"></div>' +
        '<div class="form-group"><label>目标语言</label><input class="form-control" id="aiDstLang" placeholder="如 en_US" value="en_US"></div>' +
      '</div>' +
      '<button class="btn btn-primary" onclick="AdminModule._translate()">翻译</button>' +
      '<div id="aiTranslateResult" class="u-mt-12"></div>'
    );

    // 语音识别
    el.innerHTML += buildSection('语音识别', false,
      '<div class="form-group"><label>语音文件 ID（media_id）</label><input class="form-control" id="aiVoiceId" placeholder="素材管理中的 media_id"></div>' +
      '<div class="form-group"><label>语音格式</label>' +
        '<select class="form-control" id="aiVoiceFormat"><option value="amr">AMR</option><option value="speex">Speex</option><option value="mp3">MP3</option><option value="wma">WMA</option></select></div>' +
      '<button class="btn btn-primary" onclick="AdminModule._submitVoice()">提交识别</button>' +
      '<div id="aiVoiceResult" class="u-mt-12"></div>'
    );

    // 查询识别结果
    el.innerHTML += buildSection('查询识别结果', false,
      '<div class="form-group"><label>识别 ID</label><input class="form-control" id="aiVoiceQueryId" placeholder="语音识别返回的 ID"></div>' +
      '<button class="btn btn-primary" onclick="AdminModule._queryVoice()">查询</button>' +
      '<div id="aiVoiceQueryResult" class="u-mt-12"></div>'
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

  function _translate() {
    var text = (document.getElementById('aiTranslateText').value || '').trim();
    var srcLang = (document.getElementById('aiSrcLang').value || '').trim() || 'zh_CN';
    var dstLang = (document.getElementById('aiDstLang').value || '').trim() || 'en_US';
    var resultEl = document.getElementById('aiTranslateResult');
    if (!text) { Admin.showToast('请输入待翻译文本', 'warning'); return; }
    resultEl.innerHTML = '<div class="loading u-p-20"><div class="spinner"></div>翻译中...</div>';
    api.post('/wechat/ai/translate', { lfrom: srcLang, lto: dstLang, content: text }).then(function(data) {
      resultEl.innerHTML = '<div class="loc-user-card"><div class="loc-card-header">翻译结果</div>' +
        '<div class="detail-row"><span class="detail-label">原文</span><span class="detail-value">' + Admin.escapeHtml(text) + '</span></div>' +
        '<div class="detail-row"><span class="detail-label">译文</span><span class="detail-value">' + Admin.escapeHtml(data.content || '-') + '</span></div></div>';
    }).catch(function(err) {
      resultEl.innerHTML = '<div class="loc-error-result">' + Admin.escapeHtml(err.message || '翻译失败') + '</div>';
    });
  }

  function _submitVoice() {
    var mediaId = (document.getElementById('aiVoiceId').value || '').trim();
    var format = document.getElementById('aiVoiceFormat').value;
    var resultEl = document.getElementById('aiVoiceResult');
    if (!mediaId) { Admin.showToast('请输入语音 media_id', 'warning'); return; }
    resultEl.innerHTML = '<div class="loading u-p-20"><div class="spinner"></div>提交中...</div>';
    api.post('/wechat/ai/voice/reco', { media_id: mediaId, format: format }).then(function(data) {
      resultEl.innerHTML = '<div class="loc-user-card"><div class="loc-card-header">提交成功</div>' +
        '<div class="detail-row"><span class="detail-label">识别 ID</span><span class="detail-value"><code>' + Admin.escapeHtml(data.reco_id || '-') + '</code></span></div></div>';
      Admin.showToast('已提交语音识别', 'success');
    }).catch(function(err) {
      resultEl.innerHTML = '<div class="loc-error-result">' + Admin.escapeHtml(err.message || '提交失败') + '</div>';
    });
  }

  function _queryVoice() {
    var recoId = (document.getElementById('aiVoiceQueryId').value || '').trim();
    var resultEl = document.getElementById('aiVoiceQueryResult');
    if (!recoId) { Admin.showToast('请输入识别 ID', 'warning'); return; }
    resultEl.innerHTML = '<div class="loading u-p-20"><div class="spinner"></div>查询中...</div>';
    api.post('/wechat/ai/voice/result', { reco_id: recoId }).then(function(data) {
      resultEl.innerHTML = '<div class="loc-user-card"><div class="loc-card-header">识别结果</div>' +
        '<div class="detail-row"><span class="detail-label">识别文本</span><span class="detail-value">' + Admin.escapeHtml(data.result || data.text || '-') + '</span></div></div>';
    }).catch(function(err) {
      resultEl.innerHTML = '<div class="loc-error-result">' + Admin.escapeHtml(err.message || '查询失败') + '</div>';
    });
  }

  window.AdminModule = {
    render: render,
    _toggleSection: _toggleSection,
    _translate: _translate,
    _submitVoice: _submitVoice,
    _queryVoice: _queryVoice
  };
})();
