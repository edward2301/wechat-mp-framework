/* ============================================================
   客服对话管理模块（完整版）
   ============================================================ */
(function(){
'use strict';

var cr={}, sp=1, ss='', sst='', ep=1, ef={}, vsid=null, msp=1, mskw='';

function render(c,r){cr=r;window.location.hash.indexOf('exceptions')>=0?renderExceptions(c):renderSessions(c);}

// ========= 会话列表 =========
function renderSessions(c){
 c.innerHTML=
  '<div class="page-header"><div class="page-title">会话管理</div><div class="header-actions">'+
   '<button class="btn btn-outline btn-sm" onclick="AdminModule._lookupByOpenID()">按OpenID查询</button>'+
   '<button class="btn btn-outline btn-sm" onclick="AdminModule._showOverview()">会话总览</button>'+
   '<button class="btn btn-primary" onclick="AdminModule._createSession()">+ 新建会话</button>'+
  '</div></div>'+
  '<div class="stats-grid" id="ssStats"></div>'+
  '<div class="table-wrapper"><div class="table-toolbar"><div class="search-box">'+
   '<input type="text" id="ssSInp" placeholder="搜索 openid..." value="'+Admin.escapeHtml(ss)+'">'+
   '<select id="ssStSel"><option value="">全部</option>'+
    '<option value="1"'+(sst==='1'?' selected':'')+'>进行中</option>'+
    '<option value="2"'+(sst==='2'?' selected':'')+'>等待中</option>'+
    '<option value="0"'+(sst==='0'?' selected':'')+'>已关闭</option>'+
   '</select>'+
   '<button class="btn btn-primary" onclick="AdminModule._searchSessions()">搜索</button>'+
  '</div></div><div id="ssTbl"></div><div class="pagination" id="ssPag"></div></div>';
 refreshStats(); refreshList();
}

function refreshStats(){
 var el=document.getElementById('ssStats');if(!el)return;
 el.innerHTML='<div class="loading"><div class="spinner"></div>加载中...</div>';
 api.get('/wechat/conversation/sessions/stats').then(function(d){
  d=d||{};
  el.innerHTML=
   '<div class="stat-card"><div class="stat-label">进行中</div><div class="stat-value">'+(d.active_sessions||0)+'</div></div>'+
   '<div class="stat-card"><div class="stat-label">等待中</div><div class="stat-value warning">'+(d.waiting_sessions||0)+'</div></div>'+
   '<div class="stat-card"><div class="stat-label">今日会话</div><div class="stat-value info">'+(d.today_sessions||0)+'</div></div>'+
   '<div class="stat-card"><div class="stat-label">已关闭</div><div class="stat-value u-text-muted">'+(d.closed_sessions||0)+'</div></div>';
 }).catch(function(){el.innerHTML='<div class="empty-state"><div class="empty-icon">⚠️</div><div class="empty-text">统计数据加载失败</div></div>';});
}

function refreshList(){
 var el=document.getElementById('ssTbl'),pag=document.getElementById('ssPag');if(!el)return;
 el.innerHTML='<div class="loading"><div class="spinner"></div>加载中...</div>';
 var p={page:sp,page_size:20};if(ss)p.openid=ss;if(sst!=='')p.status=sst;
 api.get('/wechat/conversation/sessions/active',p).then(function(d){
  var list=d.list||d.data||[],total=d.total||d.total_count||list.length;
  renderTbl(el,list);
  if(pag)Admin.renderPagination(pag,sp,Math.ceil(total/20)||1,total,function(pg){sp=pg;refreshList();});
 }).catch(function(){el.innerHTML='<div class="empty-state"><div class="empty-icon">⚠️</div><div class="empty-text">加载失败</div></div>';if(pag)pag.innerHTML='';});
}

function renderTbl(el,list){
 if(!list||!list.length){el.innerHTML='<div class="empty-state"><div class="empty-icon">📭</div><div class="empty-text">暂无会话数据</div></div>';return;}
 var h='<table class="data-table"><thead><tr><th>OpenID</th><th>状态</th><th>优先级</th><th>消息</th><th>未读</th><th>客服</th><th>来源/主题</th><th>创建时间</th><th>操作</th></tr></thead><tbody>';
 list.forEach(function(s){
  var uc=s.unread_count||0,uh=uc>0?'<span class="badge badge-danger">'+uc+'</span>':'<span class="u-text-muted">0</span>';
  var t=s.topic?Admin.escapeHtml(s.topic):'',st=t?(Admin.escapeHtml(s.source||'-')+' / '+t):Admin.escapeHtml(s.source||'-');
  h+='<tr><td><code class="u-text-12">'+Admin.escapeHtml(s.openid||'-')+'</code></td><td>'+sHTML(s.status)+'</td><td>'+pHTML(s.priority)+'</td><td>'+(s.message_count||0)+'</td><td>'+uh+'</td><td>'+(s.staff_id?Admin.escapeHtml(s.staff_id):'<span class="u-text-muted">未分配</span>')+'</td><td class="u-maxw-120 u-ellipsis">'+st+'</td><td class="u-nowrap">'+Admin.formatTime(s.created_at)+'</td><td><div class="table-actions"><button class="btn btn-sm btn-text" onclick="AdminModule._viewSession(\''+s.session_id+'\')">查看</button><button class="btn btn-sm btn-text" onclick="AdminModule._viewSummary(\''+s.session_id+'\')">摘要</button>'+(s.status!==0?'<button class="btn btn-sm btn-text" onclick="AdminModule._assignStaff(\''+s.session_id+'\')">分配</button>':'')+(s.status!==0?'<button class="btn btn-sm btn-text danger" onclick="AdminModule._closeSession(\''+s.session_id+'\')">关闭</button>':'')+'</div></td></tr>';
 });
 el.innerHTML=h+'</tbody></table>';
}
function sHTML(s){return s===1?'<span class="badge badge-success">进行中</span>':s===2?'<span class="badge badge-warning">等待中</span>':s===0?'<span class="badge u-bg-slate">已关闭</span>':'<span class="badge">未知</span>';}
function pHTML(p){return p===2?'<span class="conv-priority conv-priority-urgent">紧急</span>':p===1?'<span class="conv-priority conv-priority-high">高</span>':'<span class="conv-priority">普通</span>';}

// ========= 总览 =========
function _showOverview(){
 Admin.showDrawer({title:'对话总览',body:'<div id="ovC" class="loading"><div class="spinner"></div>加载中...</div>',onOpen:function(){
  api.get('/wechat/conversation/sessions/overview').then(function(d){
   var el=document.getElementById('ovC'),ss=(d&&d.session_stats)||{},es=(d&&d.exception_stats)||{};
   el.innerHTML='<div class="overview-section"><h3>📊 会话统计</h3><div class="stats-grid">'+
    '<div class="stat-card"><div class="stat-label">进行中</div><div class="stat-value">'+(ss.active_sessions||0)+'</div></div>'+
    '<div class="stat-card"><div class="stat-label">等待中</div><div class="stat-value warning">'+(ss.waiting_sessions||0)+'</div></div>'+
    '<div class="stat-card"><div class="stat-label">今日</div><div class="stat-value info">'+(ss.today_sessions||0)+'</div></div>'+
    '<div class="stat-card"><div class="stat-label">已关闭</div><div class="stat-value u-text-muted">'+(ss.closed_sessions||0)+'</div></div>'+
   '</div></div><div class="overview-section"><h3>⚠️ 异常统计</h3><div class="stats-grid">'+
    '<div class="stat-card"><div class="stat-label">待处理</div><div class="stat-value u-text-danger">'+(es.pending||0)+'</div></div>'+
    '<div class="stat-card"><div class="stat-label">高级别</div><div class="stat-value warning">'+(es.high_level||0)+'</div></div>'+
    '<div class="stat-card"><div class="stat-label">今日新增</div><div class="stat-value info">'+(es.today||0)+'</div></div>'+
   '</div></div><div class="u-mt-16 u-text-12 u-text-muted">'+Admin.escapeHtml(d&&d.timestamp||'-')+'</div>';
  }).catch(function(){var e=document.getElementById('ovC');if(e)e.innerHTML='<div class="empty-state"><div class="empty-icon">⚠️</div><div class="empty-text">加载失败</div></div>';});
 }});
}

function _lookupByOpenID(){
 Admin.showModal({title:'按 OpenID 查询',body:Admin.buildForm([{name:'oid',label:'OpenID',required:true,placeholder:'OpenID'}]),confirmText:'查询',onConfirm:function(){
  var d=Admin.getFormValues([{name:'oid'}]);if(!d.oid){Admin.showToast('请输入 OpenID','error');return;}
  Admin.closeModal();
  api.get('/wechat/conversation/session/openid/'+encodeURIComponent(d.oid)).then(function(s){if(!s){Admin.showToast('无会话','info');return;}AdminModule._viewSession(s.session_id);}).catch(function(){Admin.showToast('查询失败','error');});
 }});
}

function _createSession(){
 Admin.showModal({title:'新建会话',body:Admin.buildForm([{name:'oid',label:'OpenID',required:true,placeholder:'OpenID'},{name:'topic',label:'主题',placeholder:'选填'},{name:'source',label:'来源',placeholder:'选填'},{name:'priority',label:'优先级',type:'select',default:'0',options:[{value:'0',label:'普通'},{value:'1',label:'高'},{value:'2',label:'紧急'}]}]),confirmText:'创建',onConfirm:function(){
  var d=Admin.getFormValues([{name:'oid'},{name:'topic'},{name:'source'},{name:'priority',type:'select',options:[{value:'0'},{value:'1'},{value:'2'}]}]);
  if(!d.oid){Admin.showToast('请输入 OpenID','error');return;}Admin.closeModal();
  var b={openid:d.oid};if(d.topic)b.topic=d.topic;if(d.source)b.source=d.source;if(d.priority)b.priority=parseInt(d.priority);
  api.post('/wechat/conversation/sessions',b).then(function(){Admin.showToast('创建成功');refreshList();refreshStats();}).catch(function(e){Admin.showToast(e.message||'创建失败','error');});
 }});
}

// ========= 查看会话 =========
function _viewSession(sid){
 vsid=sid;msp=1;mskw='';
 Admin.showDrawer({title:'会话详情',body:
  '<div id="cdLd" class="loading"><div class="spinner"></div>加载中...</div>'+
  '<div id="cdDt" class="u-hidden"></div>'+
  '<div id="cdSrch" class="conv-search-bar u-hidden"><input type="text" id="cdSrchInp" class="form-control" placeholder="搜索消息..." style="flex:1;">'+
   '<button class="btn btn-sm btn-primary" onclick="AdminModule._searchInSession()">搜索</button>'+
   '<button class="btn btn-sm btn-outline" onclick="AdminModule._clearSearch()">清除</button></div>'+
  '<div id="cdMsgs" class="u-hidden"></div>'+
  '<div id="cdRpl" class="conv-reply-area u-hidden">'+
   '<textarea id="cdRplInp" class="form-control u-resize-none" placeholder="输入回复内容..." rows="2"></textarea>'+
   '<div class="u-flex-8 u-mt-8 conv-reply-actions">'+
    '<button class="btn btn-primary u-flex-1" onclick="AdminModule._sendReply()">发送回复</button>'+
    '<button class="btn btn-outline" onclick="AdminModule._markSessionRead(\''+sid+'\')">标记已读</button>'+
    '<button class="btn btn-outline" onclick="AdminModule._editSession(\''+sid+'\')">编辑会话</button>'+
    '<button class="btn btn-outline" onclick="AdminModule._exportMessages(\''+sid+'\')">导出消息</button>'+
    '<button class="btn btn-outline" onclick="AdminModule._closeSession(\''+sid+'\')">关闭</button>'+
   '</div></div>',
 onOpen:function(){loadDt(sid);loadMsgs(sid);}
 });
}

function loadDt(sid){
 api.get('/wechat/conversation/session/'+sid).then(function(s){
  if(!s)return;
  var t=document.querySelector('.drawer-title');if(t)t.textContent='会话 - '+(s.openid||'')+' ('+(s.status===1?'进行中':s.status===2?'等待中':'已关闭')+')';
  var el=document.getElementById('cdDt');if(!el)return;
  el.innerHTML='<div class="conv-detail-info">'+
   '<div class="detail-row"><span class="detail-label">Session</span><span class="detail-value"><code>'+Admin.escapeHtml(s.session_id||'-')+'</code></span></div>'+
   '<div class="detail-row"><span class="detail-label">OpenID</span><span class="detail-value"><code>'+Admin.escapeHtml(s.openid||'-')+'</code></span></div>'+
   '<div class="detail-row"><span class="detail-label">状态</span><span class="detail-value">'+sHTML(s.status)+' '+pHTML(s.priority)+'</span></div>'+
   (s.topic?'<div class="detail-row"><span class="detail-label">主题</span><span class="detail-value">'+Admin.escapeHtml(s.topic)+'</span></div>':'')+
   (s.source?'<div class="detail-row"><span class="detail-label">来源</span><span class="detail-value">'+Admin.escapeHtml(s.source)+'</span></div>':'')+
   (s.staff_id?'<div class="detail-row"><span class="detail-label">客服</span><span class="detail-value">'+Admin.escapeHtml(s.staff_id)+'</span></div>':'')+
   (s.tags?'<div class="detail-row"><span class="detail-label">标签</span><span class="detail-value">'+Admin.escapeHtml(s.tags)+'</span></div>':'')+
   (s.remark?'<div class="detail-row"><span class="detail-label">备注</span><span class="detail-value">'+Admin.escapeHtml(s.remark)+'</span></div>':'')+
   '<div class="detail-row"><span class="detail-label">消息数</span><span class="detail-value">'+(s.message_count||0)+'</span></div>'+
   '<div class="detail-row"><span class="detail-label">创建</span><span class="detail-value">'+Admin.formatTime(s.created_at)+'</span></div>'+
   (s.closed_at?'<div class="detail-row"><span class="detail-label">关闭</span><span class="detail-value">'+Admin.formatTime(s.closed_at)+'</span></div>':'')+
  '</div>';el.classList.remove('u-hidden');
 });
}

function loadMsgs(sid,kw){
 var ld=document.getElementById('cdLd'),sb=document.getElementById('cdSrch'),mc=document.getElementById('cdMsgs'),ra=document.getElementById('cdRpl');
 if(!mc)return;
 var url='/wechat/conversation/session/'+sid+'/messages',p={page:1,page_size:50};
 if(kw){url='/wechat/conversation/session/'+sid+'/search';p.keyword=kw;p.page=msp;}
 api.get(url,p).then(function(d){
  if(ld)ld.classList.add('u-hidden');if(mc)mc.classList.remove('u-hidden');
  var msgs=d&&d.list?d.list:(d&&d.data?d.data:(Array.isArray(d)?d:[]));
  renderMsgs(mc,msgs);if(sb)sb.classList.remove('u-hidden');
  if(ra)api.get('/wechat/conversation/session/'+sid).then(function(s){if(s&&s.status!==0)ra.classList.remove('u-hidden');});
  api.post('/wechat/conversation/session/'+sid+'/read',{}).catch(function(){});
 }).catch(function(){if(ld)ld.classList.add('u-hidden');if(mc){mc.classList.remove('u-hidden');mc.innerHTML='<div class="empty-state"><div class="empty-icon">⚠️</div><div class="empty-text">加载失败</div></div>';}});
}

function renderMsgs(c,msgs){
 if(!msgs||!msgs.length){c.innerHTML='<div class="empty-state"><div class="empty-icon">💬</div><div class="empty-text">暂无消息</div></div>';return;}
 var h='<div class="conv-message-list">';
 msgs.forEach(function(m){
  var st=m.sender_type===2,sy=m.sender_type===3;
  var t=Admin.formatTime(m.sent_at||m.created_at),ct=Admin.escapeHtml(m.content||''),lb=st?'客服':(sy?'系统':'用户');
  var rd=m.is_read?'<span class="conv-msg-read">✓已读</span>':'';
  h+='<div class="conv-message-item'+(st?' staff':'')+(sy?' system':'')+'"><div class="conv-msg-header"><span class="conv-msg-sender">'+lb+'</span><span class="conv-msg-type">'+(m.msg_type||'text')+'</span>'+rd+'<span class="conv-msg-time">'+t+'</span></div><div class="conv-msg-body">'+ct+'</div>';
  if(m.pic_url)h+='<div class="conv-msg-media"><img src="'+Admin.escapeHtml(m.pic_url)+'" alt="pic" class="u-maxw-200 u-rounded-4 conv-media-img"></div>';
  if(m.title){h+='<div class="conv-msg-link"><strong>'+Admin.escapeHtml(m.title)+'</strong>';if(m.description)h+='<br><span class="u-text-12 u-text-muted">'+Admin.escapeHtml(m.description)+'</span>';if(m.url)h+='<br><a href="'+Admin.escapeHtml(m.url)+'" target="_blank" class="u-text-12">查看链接</a>';h+='</div>';}
  if(m.location_x&&m.location_y)h+='<div class="conv-msg-media">📍 '+Admin.escapeHtml(m.label||'')+' ('+m.location_x+', '+m.location_y+')</div>';
  if(!m.is_read&&m.id&&!st)h+='<div class="conv-msg-actions"><button class="btn btn-xs btn-outline" onclick="AdminModule._markMsgRead('+m.id+',this)">标记已读</button></div>';
  h+='</div>';
 });
 c.innerHTML=h+'</div>';c.scrollTop=c.scrollHeight;
}

function _searchInSession(){var inp=document.getElementById('cdSrchInp');if(!inp||!vsid)return;var kw=inp.value.trim();if(!kw){Admin.showToast('请输入关键词','warning');return;}msp=1;mskw=kw;var mc=document.getElementById('cdMsgs');if(mc)mc.innerHTML='<div class="loading"><div class="spinner"></div>搜索中...</div>';loadMsgs(vsid,kw);}
function _clearSearch(){var inp=document.getElementById('cdSrchInp');if(inp)inp.value='';mskw='';msp=1;if(vsid){var mc=document.getElementById('cdMsgs');if(mc)mc.innerHTML='<div class="loading"><div class="spinner"></div>加载中...</div>';loadMsgs(vsid);}}
function _sendReply(){var inp=document.getElementById('cdRplInp');if(!inp||!vsid)return;var ct=inp.value.trim();if(!ct){Admin.showToast('请输入回复内容','warning');return;}var btn=document.querySelector('.conv-reply-area .btn-primary');if(btn)btn.disabled=true;api.post('/wechat/conversation/message',{session_id:vsid,msg_type:'text',content:ct}).then(function(){inp.value='';Admin.showToast('发送成功');loadMsgs(vsid);}).catch(function(e){Admin.showToast(e.message||'发送失败','error');}).then(function(){if(btn)btn.disabled=false;});}
function _markMsgRead(id,btn){api.post('/wechat/conversation/message/'+id+'/read',{}).then(function(){if(btn){var p=btn.closest('.conv-msg-actions');if(p)p.remove();}}).catch(function(e){Admin.showToast(e.message||'操作失败','error');});}
function _markSessionRead(sid){api.post('/wechat/conversation/session/'+sid+'/read',{}).then(function(){Admin.showToast('已标记已读');}).catch(function(e){Admin.showToast(e.message||'操作失败','error');});}

// ========= 编辑会话 =========
function _editSession(sid){
 api.get('/wechat/conversation/session/'+sid).then(function(s){
  if(!s){Admin.showToast('会话不存在','error');return;}
  Admin.showModal({title:'编辑会话',body:Admin.buildForm([{name:'topic',label:'主题',placeholder:'主题',default:s.topic||''},{name:'tags',label:'标签',placeholder:'逗号分隔',default:s.tags||''},{name:'remark',label:'备注',type:'textarea',placeholder:'备注',default:s.remark||''},{name:'priority',label:'优先级',type:'select',default:String(s.priority||0),options:[{value:'0',label:'普通'},{value:'1',label:'高'},{value:'2',label:'紧急'}]}]),confirmText:'保存',onConfirm:function(){
   var d=Admin.getFormValues([{name:'topic'},{name:'tags'},{name:'remark'},{name:'priority',type:'select',options:[{value:'0'},{value:'1'},{value:'2'}]}]);
   Admin.closeModal();var b={};if(d.topic)b.topic=d.topic;if(d.tags)b.tags=d.tags;if(d.remark)b.remark=d.remark;if(d.priority!=='')b.priority=parseInt(d.priority);
   api.put('/wechat/conversation/session/'+sid,b).then(function(){Admin.showToast('已更新');loadDt(sid);refreshList();}).catch(function(e){Admin.showToast(e.message||'更新失败','error');});
  }});
 }).catch(function(){Admin.showToast('加载会话信息失败','error');});
}

function _viewSummary(sid){
 api.get('/wechat/conversation/session/'+sid+'/summary').then(function(d){
  d=d||{};var tags=d.tags&&Array.isArray(d.tags)?d.tags.join(', '):(d.tags||'-');
  Admin.showDrawer({title:'会话摘要',body:'<div class="conv-detail-info">'+
   '<div class="detail-row"><span class="detail-label">Session</span><span class="detail-value"><code>'+Admin.escapeHtml(sid)+'</code></span></div>'+
   '<div class="detail-row"><span class="detail-label">OpenID</span><span class="detail-value"><code>'+Admin.escapeHtml(d.openid||'-')+'</code></span></div>'+
   '<div class="detail-row"><span class="detail-label">状态</span><span class="detail-value">'+sHTML(d.status)+'</span></div>'+
   '<div class="detail-row"><span class="detail-label">类型</span><span class="detail-value">'+(d.session_type===2?'智能':'客服')+'</span></div>'+
   (d.topic?'<div class="detail-row"><span class="detail-label">主题</span><span class="detail-value">'+Admin.escapeHtml(d.topic)+'</span></div>':'')+
   '<div class="detail-row"><span class="detail-label">消息数</span><span class="detail-value">'+(d.message_count||0)+'</span></div>'+
   '<div class="detail-row"><span class="detail-label">未读数</span><span class="detail-value">'+(d.unread_count||0)+'</span></div>'+
   '<div class="detail-row"><span class="detail-label">客服</span><span class="detail-value">'+(d.staff_id?Admin.escapeHtml(d.staff_id):'<span class="u-text-muted">未分配</span>')+'</span></div>'+
   '<div class="detail-row"><span class="detail-label">标签</span><span class="detail-value">'+Admin.escapeHtml(tags)+'</span></div>'+
   '<div class="detail-row"><span class="detail-label">创建</span><span class="detail-value">'+Admin.formatTime(d.opened_at)+'</span></div>'+
   (d.closed_at?'<div class="detail-row"><span class="detail-label">关闭</span><span class="detail-value">'+Admin.formatTime(d.closed_at)+'</span></div>':'')+
  '</div>'});}).catch(function(){Admin.showToast('加载摘要失败','error');});
}

function _exportMessages(sid){
 api.get('/wechat/conversation/session/'+sid+'/export').then(function(msgs){
  var lst=Array.isArray(msgs)?msgs:(msgs&&msgs.list?msgs.list:[]);
  if(!lst||!lst.length){Admin.showToast('暂无消息可导出','info');return;}
  var rows=[['时间','发送者','类型','内容','图片','标题','描述','URL']];
  lst.forEach(function(m){rows.push([Admin.formatTime(m.sent_at||m.created_at),m.sender_type===2?'客服':(m.sender_type===3?'系统':'用户'),m.msg_type||'text',m.content||'',m.pic_url||'',m.title||'',m.description||'',m.url||'']);});
  var csv=rows.map(function(r){return r.map(function(v){return '"'+String(v).replace(/"/g,'""')+'"';}).join(',');}).join('\n');
  var blob=new Blob(['\uFEFF'+csv],{type:'text/csv;charset=utf-8;'});
  var a=document.createElement('a');a.href=URL.createObjectURL(blob);a.download='conv_'+sid+'_'+new Date().toISOString().slice(0,10)+'.csv';
  document.body.appendChild(a);a.click();document.body.removeChild(a);URL.revokeObjectURL(a.href);
  Admin.showToast('导出成功，共'+lst.length+'条');
 }).catch(function(e){Admin.showToast(e.message||'导出失败','error');});
}

function _assignStaff(sid){Admin.showModal({title:'分配客服',body:'<div class="form-group"><label class="required">客服 ID</label><input class="form-control" id="f_stf" placeholder="请输入客服 ID"></div>',confirmText:'分配',onConfirm:function(){var v=document.getElementById('f_stf').value.trim();if(!v){Admin.showToast('请输入客服 ID','error');return;}Admin.closeModal();api.post('/wechat/conversation/session/'+sid+'/assign',{staff_id:v}).then(function(){Admin.showToast('分配成功');refreshList();}).catch(function(e){Admin.showToast(e.message||'分配失败','error');});}});}
function _closeSession(sid){Admin.confirm({text:'确定关闭此会话？关闭后用户无法继续发送消息。',confirmText:'关闭',danger:true,onOk:function(){api.del('/wechat/conversation/session/'+sid).then(function(){Admin.showToast('已关闭');Admin.closeDrawer();refreshList();refreshStats();}).catch(function(e){Admin.showToast(e.message||'关闭失败','error');});}});}
function _searchSessions(){var inp=document.getElementById('ssSInp'),sel=document.getElementById('ssStSel');ss=inp?inp.value.trim():'';sst=sel?sel.value:'';sp=1;refreshList();}
function _refreshOverview(){refreshStats();Admin.showToast('已刷新');}

// ========= 异常管理页面 =========
function renderExceptions(container){
 container.innerHTML=
  '<div class="page-header"><div class="page-title">异常管理</div><div class="header-actions">'+
   '<button class="btn btn-outline btn-sm" onclick="AdminModule._recordException()">+ 记录异常</button>'+
   '<button class="btn btn-outline btn-sm" onclick="AdminModule._showExceptionQuick()">快捷记录</button>'+
  '</div></div>'+
  '<div class="stats-grid" id="exStats"></div>'+
  '<div class="table-wrapper"><div class="table-toolbar"><div class="search-box">'+
   '<select id="exLv"><option value="">全部级别</option><option value="3">高</option><option value="2">中</option><option value="1">低</option></select>'+
   '<select id="exSt"><option value="">全部状态</option><option value="0">待处理</option><option value="1">处理中</option><option value="2">已解决</option><option value="3">已忽略</option></select>'+
   '<select id="exTp"><option value="">全部类型</option><option value="1">发送失败</option><option value="2">超时</option><option value="3">系统错误</option><option value="4">投诉</option></select>'+
   '<button class="btn btn-primary" onclick="AdminModule._searchExceptions()">筛选</button>'+
  '</div></div><div id="exTbl"></div><div class="pagination" id="exPag"></div></div>';
 refreshExStats();refreshExList();
}

function refreshExStats(){
 var el=document.getElementById('exStats');if(!el)return;
 el.innerHTML='<div class="loading"><div class="spinner"></div>加载中...</div>';
 api.get('/wechat/conversation/exception/stats').then(function(d){
  d=d||{};el.innerHTML=
   '<div class="stat-card"><div class="stat-label">待处理</div><div class="stat-value u-text-danger">'+(d.pending||0)+'</div></div>'+
   '<div class="stat-card"><div class="stat-label">高级别</div><div class="stat-value warning">'+(d.high_level||0)+'</div></div>'+
   '<div class="stat-card"><div class="stat-label">今日新增</div><div class="stat-value info">'+(d.today||0)+'</div></div>';
 }).catch(function(){el.innerHTML='<div class="empty-state"><div class="empty-icon">⚠️</div><div class="empty-text">加载失败</div></div>';});
}

function refreshExList(){
 var el=document.getElementById('exTbl'),pag=document.getElementById('exPag');if(!el)return;
 el.innerHTML='<div class="loading"><div class="spinner"></div>加载中...</div>';
 var p={page:ep,page_size:20};if(ef.level)p.level=ef.level;if(ef.status)p.status=ef.status;if(ef.exception_type)p.exception_type=ef.exception_type;
 api.get('/wechat/conversation/exceptions',p).then(function(d){
  var list=d.list||d.data||[],total=d.total||d.total_count||list.length;
  renderExTbl(el,list);
  if(pag)Admin.renderPagination(pag,ep,Math.ceil(total/20)||1,total,function(pg){ep=pg;refreshExList();});
 }).catch(function(){el.innerHTML='<div class="empty-state"><div class="empty-icon">⚠️</div><div class="empty-text">加载失败</div></div>';if(pag)pag.innerHTML='';});
}

function renderExTbl(el,list){
 if(!list||!list.length){el.innerHTML='<div class="empty-state"><div class="empty-icon">✅</div><div class="empty-text">暂无异常记录</div></div>';return;}
 var h='<table class="data-table"><thead><tr><th>类型</th><th>级别</th><th>内容</th><th>状态</th><th>错误码</th><th>时间</th><th>操作</th></tr></thead><tbody>';
 list.forEach(function(e){
  var ct=e.content?(e.content.length>40?Admin.escapeHtml(e.content.substring(0,40))+'...':Admin.escapeHtml(e.content)):'-';
  h+='<tr><td>'+exTpHTML(e.exception_type)+'</td><td>'+exLvHTML(e.level)+'</td><td class="u-maxw-200 u-ellipsis">'+ct+'</td><td>'+exStHTML(e.status)+'</td><td><code class="u-text-12">'+Admin.escapeHtml(e.error_code||'-')+'</code></td><td class="u-nowrap">'+Admin.formatTime(e.created_at)+'</td><td><div class="table-actions">'+
   ((e.status===0||e.status===1)?'<button class="btn btn-sm btn-text" onclick="AdminModule._handleException(\''+e.id+'\')">处理</button>':'')+
   '<button class="btn btn-sm btn-text" onclick="AdminModule._viewExceptionDetail(\''+e.id+'\')">详情</button>'+
  '</div></td></tr>';
 });
 el.innerHTML=h+'</tbody></table>';
}
function exTpHTML(t){var m={1:'发送失败',2:'超时',3:'系统错误',4:'投诉'};return '<span class="badge badge-info">'+(m[t]||'未知')+'</span>';}
function exLvHTML(l){return l===3?'<span class="exc-level exc-level-high">高</span>':l===2?'<span class="exc-level exc-level-medium">中</span>':'<span class="exc-level">低</span>';}
function exStHTML(s){return s===0?'<span class="badge badge-danger">待处理</span>':s===1?'<span class="badge badge-warning">处理中</span>':s===2?'<span class="badge badge-success">已解决</span>':s===3?'<span class="badge u-bg-slate">已忽略</span>':'<span class="badge">未知</span>';}

function _handleException(id){
 Admin.showModal({title:'处理异常',body:
  '<div class="form-group"><label class="required">处理备注</label><textarea class="form-control" id="fExNote" placeholder="处理说明" rows="3"></textarea></div>'+
  '<div class="form-group"><label class="required">处理结果</label><select class="form-control" id="fExSt"><option value="2">已解决</option><option value="1">处理中</option><option value="3">已忽略</option></select></div>',
  confirmText:'提交处理',onConfirm:function(){
  var note=document.getElementById('fExNote').value.trim(),st=document.getElementById('fExSt').value;
  if(!note){Admin.showToast('请输入处理备注','error');return;}Admin.closeModal();
  api.put('/wechat/conversation/exception/'+id,{status:parseInt(st),note:note}).then(function(){Admin.showToast('处理成功');refreshExList();refreshExStats();}).catch(function(e){Admin.showToast(e.message||'处理失败','error');});
 }});
}

function _viewExceptionDetail(id){
 api.get('/wechat/conversation/exception/'+id).then(function(e){
  if(!e){Admin.showToast('加载详情失败','error');return;}
  var tp={1:'发送失败',2:'超时',3:'系统错误',4:'投诉'},lv={1:'低',2:'中',3:'高'},st={0:'待处理',1:'处理中',2:'已解决',3:'已忽略'};
  // context 是字符串，不需要 JSON.stringify（直接显示文本）
  var ctx=e.context||'';
  Admin.showDrawer({title:'异常详情 #'+e.id,body:
   (e.session_id?'<div class="detail-row"><span class="detail-label">会话ID</span><span class="detail-value"><code>'+Admin.escapeHtml(e.session_id)+'</code></span></div>':'')+
   (e.openid?'<div class="detail-row"><span class="detail-label">用户OpenID</span><span class="detail-value"><code>'+Admin.escapeHtml(e.openid)+'</code></span></div>':'')+
   '<div class="detail-row"><span class="detail-label">类型</span><span class="detail-value">'+(tp[e.exception_type]||'未知')+'</span></div>'+
   '<div class="detail-row"><span class="detail-label">级别</span><span class="detail-value">'+(lv[e.level]||'未知')+'</span></div>'+
   '<div class="detail-row"><span class="detail-label">状态</span><span class="detail-value">'+(st[e.status]||'未知')+'</span></div>'+
   '<div class="detail-row"><span class="detail-label">内容</span><span class="detail-value">'+Admin.escapeHtml(e.content||'-')+'</span></div>'+
   (e.error_code?'<div class="detail-row"><span class="detail-label">错误码</span><span class="detail-value"><code>'+Admin.escapeHtml(e.error_code)+'</code></span></div>':'')+
   (e.error_msg?'<div class="detail-row"><span class="detail-label">错误信息</span><span class="detail-value">'+Admin.escapeHtml(e.error_msg)+'</span></div>':'')+
   (e.stack_trace?'<div class="detail-row"><span class="detail-label">堆栈</span><span class="detail-value"><pre class="code-preview-lg">'+Admin.escapeHtml(e.stack_trace)+'</pre></span></div>':'')+
   (ctx?'<div class="detail-row"><span class="detail-label">上下文</span><span class="detail-value"><pre class="code-preview-sm">'+Admin.escapeHtml(ctx)+'</pre></span></div>':'')+
   (e.handle_note?'<div class="detail-row"><span class="detail-label">处理备注</span><span class="detail-value">'+Admin.escapeHtml(e.handle_note)+'</span></div>':'')+
   '<div class="detail-row"><span class="detail-label">创建时间</span><span class="detail-value">'+Admin.formatTime(e.created_at)+'</span></div>'+
   (e.handled_at?'<div class="detail-row"><span class="detail-label">处理时间</span><span class="detail-value">'+Admin.formatTime(e.handled_at)+'</span></div>':'')
  });
 }).catch(function(){Admin.showToast('请求失败','error');});
}

function _searchExceptions(){
 var lv=document.getElementById('exLv'),st=document.getElementById('exSt'),tp=document.getElementById('exTp');
 ef.level=lv?lv.value:'';ef.status=st?st.value:'';ef.exception_type=tp?tp.value:'';ep=1;refreshExList();
}

// ========= 记录异常 =========
function _recordException(){
 Admin.showModal({title:'记录异常',body:Admin.buildForm([
  {name:'session_id',label:'Session ID',required:true,placeholder:'Session ID'},
  {name:'openid',label:'OpenID',placeholder:'选填'},
  {name:'exception_type',label:'异常类型',type:'select',default:'1',options:[{value:'1',label:'发送失败'},{value:'2',label:'超时'},{value:'3',label:'系统错误'},{value:'4',label:'投诉'}]},
  {name:'level',label:'级别',type:'select',default:'2',options:[{value:'1',label:'低'},{value:'2',label:'中'},{value:'3',label:'高'}]},
  {name:'content',label:'异常内容',type:'textarea',placeholder:'异常描述'},
  {name:'error_code',label:'错误码',placeholder:'选填'},
  {name:'error_msg',label:'错误信息',placeholder:'选填'}
 ]),confirmText:'提交',onConfirm:function(){
  var d=Admin.getFormValues([
   {name:'session_id'},{name:'openid'},{name:'exception_type',type:'select',options:[{value:'1'},{value:'2'},{value:'3'},{value:'4'}]},
   {name:'level',type:'select',options:[{value:'1'},{value:'2'},{value:'3'}]},{name:'content'},{name:'error_code'},{name:'error_msg'}
  ]);
  if(!d.session_id){Admin.showToast('请输入 Session ID','error');return;}Admin.closeModal();
  var body={session_id:d.session_id,exception_type:parseInt(d.exception_type)};
  if(d.openid)body.openid=d.openid;if(d.level)body.level=parseInt(d.level);
  if(d.content)body.content=d.content;if(d.error_code)body.error_code=d.error_code;if(d.error_msg)body.error_msg=d.error_msg;
  api.post('/wechat/conversation/exception',body).then(function(){Admin.showToast('记录成功');refreshExList();refreshExStats();}).catch(function(e){Admin.showToast(e.message||'记录失败','error');});
 }});
}

// ========= 快捷异常记录 =========
function _showExceptionQuick(){
 Admin.showModal({title:'快捷记录',body:
  '<div class="form-group"><label class="required">Session ID</label><input class="form-control" id="fQSession" placeholder="Session ID"></div>'+
  '<div class="form-group"><label>OpenID</label><input class="form-control" id="fQOpenid" placeholder="选填"></div>'+
  '<div class="form-group"><label>内容</label><textarea class="form-control" id="fQContent" placeholder="异常内容" rows="2"></textarea></div>'+
  '<div class="u-flex-8 u-mt-8">'+
   '<button class="btn btn-sm btn-outline u-flex-1" onclick="AdminModule._quickSendError()">📤 发送失败</button>'+
   '<button class="btn btn-sm btn-outline u-flex-1" onclick="AdminModule._quickTimeout()">⏱ 超时</button>'+
   '<button class="btn btn-sm btn-outline u-flex-1" onclick="AdminModule._quickSysError()">🔧 系统错误</button>'+
   '<button class="btn btn-sm btn-outline u-flex-1" onclick="AdminModule._quickComplaint()">🚨 投诉</button>'+
  '</div>',
  confirmText:false
 });
}

function _quickSendError(){doQuick('/wechat/conversation/exception/send-error','发送失败');}
function _quickTimeout(){doQuick('/wechat/conversation/exception/timeout','超时');}
function _quickSysError(){doQuick('/wechat/conversation/exception/system-error','系统错误');}
function _quickComplaint(){doQuick('/wechat/conversation/exception/complaint','投诉');}

function doQuick(url,label){
 var sid=document.getElementById('fQSession'),oid=document.getElementById('fQOpenid'),ct=document.getElementById('fQContent');
 var body={session_id:sid?sid.value.trim():''};
 if(!body.session_id){Admin.showToast('请输入 Session ID','error');return;}
 if(oid&&oid.value.trim())body.openid=oid.value.trim();
 if(ct&&ct.value.trim())body.content=ct.value.trim();
 Admin.closeModal();
 api.post(url,body).then(function(){Admin.showToast(label+'记录成功');refreshExList();refreshExStats();}).catch(function(e){Admin.showToast(e.message||'记录失败','error');});
}

// ========= 公开 API =========
window.AdminModule={
 render:render,
 _showOverview:_showOverview,
 _refreshOverview:_refreshOverview,
 _lookupByOpenID:_lookupByOpenID,
 _createSession:_createSession,
 _viewSession:_viewSession,
 _viewSummary:_viewSummary,
 _editSession:_editSession,
 _exportMessages:_exportMessages,
 _assignStaff:_assignStaff,
 _closeSession:_closeSession,
 _searchSessions:_searchSessions,
 _sendReply:_sendReply,
 _markMsgRead:_markMsgRead,
 _markSessionRead:_markSessionRead,
 _searchInSession:_searchInSession,
 _clearSearch:_clearSearch,
 _handleException:_handleException,
 _viewExceptionDetail:_viewExceptionDetail,
 _searchExceptions:_searchExceptions,
 _recordException:_recordException,
 _showExceptionQuick:_showExceptionQuick,
 _quickSendError:_quickSendError,
 _quickTimeout:_quickTimeout,
 _quickSysError:_quickSysError,
 _quickComplaint:_quickComplaint
};
})();
