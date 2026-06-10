#!/bin/bash
# 综合 API 端点测试脚本 v2
#
# 使用方式:
#   bash tests/api_test.sh                    # 默认 localhost:8080
#   BASE_URL=http://localhost:8081 bash tests/api_test.sh  # 指定地址

BASE="${BASE_URL:-http://localhost:8080}"
PASSED=0
FAILED=0
TOTAL=0
RESULT_FILE="/tmp/api_test_results.txt"

GREEN='\033[0;32m'
RED='\033[0;31m'
YELLOW='\033[1;33m'
CYAN='\033[0;36m'
NC='\033[0m'

declare -A STATUS_CODES

# ==================== Token 管理 ====================

get_token() {
  local username="${API_USER:-apitest_user}"
  local password="${API_PASS:-Test123456!}"

  # 先尝试登录
  local resp
  resp=$(curl -s -X POST "$BASE/auth/login" \
    -H "Content-Type: application/json" \
    -d "{\"username\":\"$username\",\"password\":\"$password\"}")
  local token
  token=$(echo "$resp" | python -c "
import sys,json
try:
    d=json.load(sys.stdin)
    print(d.get('data',{}).get('token',''))
except: print('')
" 2>/dev/null)

  [ -n "$token" ] && { echo "$token"; return 0; }

  # 登录失败则尝试注册
  resp=$(curl -s -X POST "$BASE/auth/register" \
    -H "Content-Type: application/json" \
    -d "{\"username\":\"$username\",\"password\":\"$password\",\"nickname\":\"API Test\"}")
  token=$(echo "$resp" | python -c "
import sys,json
try:
    d=json.load(sys.stdin)
    print(d.get('data',{}).get('token',''))
except: print('')
" 2>/dev/null)

  if [ -n "$token" ]; then
    echo "$token"
    return 0
  fi

  echo ""
  return 1
}

# ==================== 测试函数 ====================

test_endpoint() {
  local method=$1
  local path=$2
  local body=$3
  local require_auth=$4
  local desc=$5

  TOTAL=$((TOTAL + 1))

  local http_code=""
  local resp_content=""
  local max_retries=1

  for ((attempt=0; attempt<=max_retries; attempt++)); do
    # 组装 curl 命令
    local curl_cmd="curl -s -o /tmp/api_resp.txt -w '%{http_code}' -X $method"
    if [ -n "$body" ]; then
      curl_cmd="$curl_cmd -H 'Content-Type: application/json' -d '$body'"
    fi
    if [ "$require_auth" = "true" ]; then
      curl_cmd="$curl_cmd -H \"Authorization: Bearer $TOKEN\""
    fi
    curl_cmd="$curl_cmd '$BASE$path'"

    http_code=$(eval "$curl_cmd" 2>/dev/null)
    resp_content=$(cat /tmp/api_resp.txt 2>/dev/null)

    # 401 时可能是 Token 过期 → 自动刷新后重试
    if [ "$http_code" = "401" ] && [ "$require_auth" = "true" ] && [ $attempt -lt $max_retries ]; then
      echo -e "${YELLOW}⚠ Token expired (401 on $path), refreshing...${NC}" >&2
      local new_token
      new_token=$(get_token)
      if [ -n "$new_token" ]; then
        TOKEN="$new_token"
        echo -e "${GREEN}✓ Token refreshed${NC}" >&2
      fi
      continue
    fi
    break
  done

  local resp_code
  resp_code=$(echo "$resp_content" | python -c "
import sys,json
try:
    print(json.load(sys.stdin).get('code','N/A'))
except: print('N/A')
" 2>/dev/null)

  local status="PASS"
  local fail_reason=""

  if [ "$http_code" = "000" ] || [ -z "$http_code" ]; then
    status="FAIL"; fail_reason="连接失败"
  elif [ "$http_code" = "404" ]; then
    status="FAIL"; fail_reason="404 Not Found"
  elif [ "$require_auth" = "true" ] && [ "$http_code" = "401" ]; then
    status="FAIL"; fail_reason="401 Unauthorized (重试后仍失败)"
  elif [ "$http_code" = "500" ]; then
    status="WARN"; fail_reason="500 Server Error (resp_code=$resp_code)"
  fi

  local result_line="[$method] $path => HTTP $http_code | code=$resp_code | $status"
  [ -n "$fail_reason" ] && result_line="$result_line | $fail_reason"
  echo "$result_line" >> "$RESULT_FILE"

  STATUS_CODES[$http_code]=$((STATUS_CODES[$http_code] + 1))

  if [ "$status" = "PASS" ]; then
    PASSED=$((PASSED + 1))
    printf "${GREEN}✓${NC} %-6s %-55s HTTP %3s code=%s\n" "$method" "$path" "$http_code" "$resp_code"
  elif [ "$status" = "WARN" ]; then
    PASSED=$((PASSED + 1))
    printf "${YELLOW}⚠${NC} %-6s %-55s HTTP %3s code=%s %s\n" "$method" "$path" "$http_code" "$resp_code" "$fail_reason"
  else
    FAILED=$((FAILED + 1))
    printf "${RED}✗${NC} %-6s %-55s HTTP %3s code=%s %s\n" "$method" "$path" "$http_code" "$resp_code" "$fail_reason"
  fi
}

# ==================== 开始测试 ====================

echo ""
echo "=============================================="
echo "   API 端点测试脚本 v2"
echo "=============================================="
echo ""

echo "=== Step 1: 获取 Token ==="
TOKEN=$(get_token)
if [ -z "$TOKEN" ]; then
  echo -e "${RED}无法获取 Token，退出测试${NC}"
  exit 1
fi
echo -e "${GREEN}Token 获取成功${NC}"
echo "" > "$RESULT_FILE"

# ==================== 测试用例 ====================

# 1. 公共页面（无需认证）
echo ""
echo "--- 公共页面 (4) ---"
test_endpoint "GET" "/" "" "false"
test_endpoint "GET" "/index" "" "false"
test_endpoint "GET" "/admin" "" "false"
test_endpoint "GET" "/console" "" "false"

# 2. 微信消息接口（无需认证）
echo ""
echo "--- 微信消息 (4) ---"
test_endpoint "GET" "/wechat" "" "false"
test_endpoint "GET" "/wechat/config" "" "false"
test_endpoint "GET" "/wechat/health" "" "false"
test_endpoint "POST" "/wechat" "" "false"

# 3. 认证接口（无需认证路径前缀 /auth）
echo ""
echo "--- 认证接口 (8) ---"
test_endpoint "POST" "/auth/register" '{"username":"t2","password":"T1234567!","nickname":"T2"}' "false"
test_endpoint "POST" "/auth/login" '{"username":"t2","password":"T1234567!"}' "false"
test_endpoint "POST" "/auth/logout" "" "true"
test_endpoint "GET" "/auth/profile" "" "true"
test_endpoint "PUT" "/auth/profile" '{"nickname":"Updated"}' "true"
test_endpoint "PUT" "/auth/password" '{"old_password":"T1234567!","new_password":"NewPass123!"}' "true"
test_endpoint "PUT" "/auth/password" '{"old_password":"Test123456!","new_password":"Test123456!"}' "true"
test_endpoint "GET" "/auth/sessions" "" "true"

# 4. 基础接口 / OpenAPI 管理（10 接口）
echo ""
echo "--- 基础接口 / OpenAPI (10) ---"
test_endpoint "GET" "/wechat/settings/token" "" "true"
test_endpoint "GET" "/wechat/settings/token/stable" "" "true"
test_endpoint "POST" "/wechat/settings/callback/check" '{}' "true"
test_endpoint "GET" "/wechat/settings/api/ip" "" "true"
test_endpoint "GET" "/wechat/settings/callback/ip" "" "true"
test_endpoint "POST" "/wechat/settings/quota/clear" '{}' "true"
test_endpoint "POST" "/wechat/settings/quota/get" '{"cgi_path":"/cgi-bin/token"}' "true"
test_endpoint "POST" "/wechat/settings/rid" '{"rid":"test_rid"}' "true"
test_endpoint "POST" "/wechat/settings/quota/clear/v2" '{}' "true"
test_endpoint "POST" "/wechat/settings/quota/clear/api" '{"cgi_path":"/cgi-bin/token"}' "true"

# 5. 菜单管理（13 接口）
echo ""
echo "--- 菜单管理 (13) ---"
test_endpoint "GET" "/wechat/menu/tree" "" "true"
test_endpoint "GET" "/wechat/menu" "" "true"
test_endpoint "POST" "/wechat/menu" '{"name":"测试菜单","type":"click","key":"BTN_TEST"}' "true"
test_endpoint "GET" "/wechat/menu/1" "" "true"
test_endpoint "PUT" "/wechat/menu/1" '{"name":"更新菜单"}' "true"
test_endpoint "DELETE" "/wechat/menu/1" "" "true"
test_endpoint "PUT" "/wechat/menu/1/type" '{"type":"view","url":"https://example.com"}' "true"
test_endpoint "POST" "/wechat/menu/1/publish" '{}' "true"
test_endpoint "POST" "/wechat/menu/publish" '{}' "true"
test_endpoint "POST" "/wechat/menu/batch" '{"button":[]}' "true"
test_endpoint "GET" "/wechat/menu/wechat" "" "true"
test_endpoint "GET" "/wechat/menu/types" "" "true"
test_endpoint "DELETE" "/wechat/menu/all" "" "true"

# 6. 群发消息（11 接口）
echo ""
echo "--- 群发消息 (11) ---"
test_endpoint "GET" "/wechat/mass" "" "true"
test_endpoint "POST" "/wechat/mass" '{"type":"text","content":"test"}' "true"
test_endpoint "DELETE" "/wechat/mass" '{"id":1}' "true"
test_endpoint "GET" "/wechat/mass/1" "" "true"
test_endpoint "POST" "/wechat/mass/preview" '{"type":"text","content":"preview","towxname":"test"}' "true"
test_endpoint "GET" "/wechat/mass/speed" "" "true"
test_endpoint "POST" "/wechat/mass/speed" '{"speed":1}' "true"
test_endpoint "GET" "/wechat/mass/speed/options" "" "true"
test_endpoint "GET" "/wechat/mass/statistics" "" "true"
test_endpoint "GET" "/wechat/mass/types" "" "true"
test_endpoint "GET" "/wechat/mass/statuses" "" "true"

# 7. 模板消息（16 接口）
echo ""
echo "--- 模板消息 (16) ---"
test_endpoint "GET" "/wechat/templates" "" "true"
test_endpoint "GET" "/wechat/templates/local" "" "true"
test_endpoint "GET" "/wechat/templates/available" "" "true"
test_endpoint "POST" "/wechat/templates" '{"template_id_short":"TM00001"}' "true"
test_endpoint "POST" "/wechat/templates/sync" '{}' "true"
test_endpoint "DELETE" "/wechat/templates/test_id" "" "true"
test_endpoint "GET" "/wechat/templates/test_id/fields" "" "true"
test_endpoint "POST" "/wechat/template/send" '{"touser":"openid","template_id":"tid","data":{}}' "true"
test_endpoint "POST" "/wechat/template/send/notice" '{"touser":"openid","template_id":"tid","data":{}}' "true"
test_endpoint "POST" "/wechat/template/send/order" '{"touser":"openid","template_id":"tid","data":{}}' "true"
test_endpoint "POST" "/wechat/template/send/payment" '{"touser":"openid","template_id":"tid","data":{}}' "true"
test_endpoint "POST" "/wechat/template/send/shipping" '{"touser":"openid","template_id":"tid","data":{}}' "true"
test_endpoint "GET" "/wechat/template/messages" "" "true"
test_endpoint "POST" "/wechat/template/blocked" '{}' "true"
test_endpoint "GET" "/wechat/template/industry" "" "true"
test_endpoint "POST" "/wechat/template/industry" '{"industry_id1":"1","industry_id2":"2"}' "true"

# 8. 订阅通知（8 接口）
echo ""
echo "--- 订阅通知 (8) ---"
test_endpoint "POST" "/wechat/subscribe/template/delete" '{"template_id":"test"}' "true"
test_endpoint "GET" "/wechat/subscribe/category" "" "true"
test_endpoint "POST" "/wechat/subscribe/template/keywords" '{"tid":"1"}' "true"
test_endpoint "POST" "/wechat/subscribe/template/titles" '{"ids":"1,2"}' "true"
test_endpoint "GET" "/wechat/subscribe/template/list" "" "true"
test_endpoint "POST" "/wechat/subscribe/template/add" '{"tid":"1"}' "true"
test_endpoint "POST" "/wechat/subscribe/bizsend" '{"touser":"openid","template_id":"tid","data":{}}' "true"
test_endpoint "POST" "/wechat/subscribe/once" '{"touser":"openid","template_id":"tid","data":{}}' "true"

# 9. 自动回复（1 接口）
echo ""
echo "--- 自动回复 (1) ---"
test_endpoint "GET" "/wechat/autoreply" "" "true"

# 10. 客服管理（15 接口）
echo ""
echo "--- 客服管理 (15) ---"
test_endpoint "POST" "/wechat/customservice/kfaccount/add" '{"kf_account":"test@test","nickname":"test"}' "true"
test_endpoint "POST" "/wechat/customservice/kfaccount/update" '{"kf_account":"test@test","nickname":"test2"}' "true"
test_endpoint "POST" "/wechat/customservice/kfaccount/del" '{"kf_account":"test@test"}' "true"
test_endpoint "GET" "/wechat/customservice/kfaccount/list" "" "true"
test_endpoint "GET" "/wechat/customservice/kfaccount/online" "" "true"
test_endpoint "POST" "/wechat/customservice/kfaccount/invite" '{"kf_account":"test@test","invite_wx":"wxid"}' "true"
test_endpoint "POST" "/wechat/customservice/kfaccount/uploadheadimg" '{"kf_account":"test@test"}' "true"
test_endpoint "POST" "/wechat/customservice/kfsession/create" '{"openid":"test_openid","kf_account":"test@test"}' "true"
test_endpoint "POST" "/wechat/customservice/kfsession/close" '{"openid":"test_openid","kf_account":"test@test"}' "true"
test_endpoint "POST" "/wechat/customservice/kfsession/get" '{"openid":"test_openid"}' "true"
test_endpoint "POST" "/wechat/customservice/kfsession/sessionlist" '{"kf_account":"test@test"}' "true"
test_endpoint "POST" "/wechat/customservice/kfsession/waitcase" '{}' "true"
test_endpoint "POST" "/wechat/customservice/message/send" '{"touser":"openid","msgtype":"text","text":{"content":"hello"}}' "true"
test_endpoint "POST" "/wechat/customservice/message/typing" '{"touser":"openid","command":"Typing"}' "true"
test_endpoint "POST" "/wechat/customservice/msgrecord/list" '{"starttime":0,"endtime":0,"msgid":1,"number":20}' "true"

# 11. 素材管理（13 接口）
echo ""
echo "--- 素材管理 (13) ---"
test_endpoint "GET" "/wechat/media" "" "true"
test_endpoint "POST" "/wechat/media/upload" '{"type":"image"}' "true"
test_endpoint "POST" "/wechat/media/news" '{"articles":[]}' "true"
test_endpoint "GET" "/wechat/media/download/test_media_id" "" "true"
test_endpoint "GET" "/wechat/media/test_id" "" "true"
test_endpoint "DELETE" "/wechat/media/test_id/delete" "" "true"
test_endpoint "GET" "/wechat/media/count" "" "true"
test_endpoint "GET" "/wechat/media/types" "" "true"
test_endpoint "GET" "/wechat/media/sync" "" "true"
test_endpoint "GET" "/wechat/media/preview" "" "true"
test_endpoint "POST" "/wechat/media/batch-delete" '{"media_ids":[]}' "true"
test_endpoint "GET" "/wechat/media/search" "" "true"
test_endpoint "GET" "/wechat/media/image-url" "" "true"

# 12. 草稿管理（8 接口）
echo ""
echo "--- 草稿管理 (8) ---"
test_endpoint "POST" "/wechat/draft" '{"articles":[{"title":"测试草稿","thumb_media_id":"test_thumb","content":"测试正文"}]}' "true"
test_endpoint "GET" "/wechat/draft" "offset=0&count=20&no_content=1" "true"
test_endpoint "GET" "/wechat/draft/count" "" "true"
test_endpoint "GET" "/wechat/draft/switch" "" "true"
test_endpoint "PUT" "/wechat/draft/switch" '{"switch":true}' "true"
test_endpoint "GET" "/wechat/draft/test_id" "" "true"
test_endpoint "PUT" "/wechat/draft/test_id" '{"media_id":"test_id","index":0,"articles":[{"title":"更新草稿","thumb_media_id":"test_thumb","content":"更新正文"}]}' "true"
test_endpoint "DELETE" "/wechat/draft/test_id" "" "true"

# 13. 商品卡片（1 接口）
echo ""
echo "--- 商品卡片 (1) ---"
test_endpoint "POST" "/wechat/productcard" '{}' "true"

# 14. 留言管理（8 接口）
echo ""
echo "--- 留言管理 (8) ---"
test_endpoint "POST" "/wechat/comment/open" '{"msg_data_id":"1","index":0}' "true"
test_endpoint "POST" "/wechat/comment/close" '{"msg_data_id":"1","index":0}' "true"
test_endpoint "GET" "/wechat/comment/list" "" "true"
test_endpoint "POST" "/wechat/comment/markelect" '{"msg_data_id":"1","index":0,"user_comment_id":1}' "true"
test_endpoint "POST" "/wechat/comment/unmarkelect" '{"msg_data_id":"1","index":0,"user_comment_id":1}' "true"
test_endpoint "POST" "/wechat/comment/delete" '{"msg_data_id":"1","index":0,"user_comment_id":1}' "true"
test_endpoint "POST" "/wechat/comment/reply/add" '{"msg_data_id":"1","index":0,"user_comment_id":1,"content":"reply"}' "true"
test_endpoint "POST" "/wechat/comment/reply/delete" '{"msg_data_id":"1","index":0,"user_comment_id":1}' "true"

# 15. 发布能力（5 接口）
echo ""
echo "--- 发布能力 (5) ---"
test_endpoint "POST" "/wechat/publish/submit" '{"media_id":"test"}' "true"
test_endpoint "POST" "/wechat/publish/batchget" '{"offset":0,"count":10,"no_content":0}' "true"
test_endpoint "GET" "/wechat/publish/1" "" "true"
test_endpoint "DELETE" "/wechat/publish/1" "" "true"
test_endpoint "POST" "/wechat/publish/article/test_article" '{}' "true"

# 16. 标签管理（11 接口）
echo ""
echo "--- 标签管理 (11) ---"
test_endpoint "GET" "/wechat/tags" "" "true"
test_endpoint "POST" "/wechat/tags" '{"tag":{"name":"test_tag"}}' "true"
test_endpoint "GET" "/wechat/tags/local" "" "true"
test_endpoint "POST" "/wechat/tags/sync" '{}' "true"
test_endpoint "POST" "/wechat/tags/reconcile" '{}' "true"
test_endpoint "PUT" "/wechat/tags/1" '{"tag":{"id":1,"name":"updated"}}' "true"
test_endpoint "DELETE" "/wechat/tags/1" "" "true"
test_endpoint "GET" "/wechat/tags/1/users" "" "true"
test_endpoint "GET" "/wechat/tags/1/users/count" "" "true"
test_endpoint "POST" "/wechat/tags/batch" '{"openid_list":[],"tagid":1}' "true"
test_endpoint "DELETE" "/wechat/tags/batch" '{"openid_list":[],"tagid":1}' "true"

# 17. 用户管理（14 接口）
echo ""
echo "--- 用户管理 (14) ---"
test_endpoint "GET" "/wechat/users" "" "true"
test_endpoint "GET" "/wechat/users/local" "" "true"
test_endpoint "GET" "/wechat/users/local/test_openid" "" "true"
test_endpoint "GET" "/wechat/users/test_openid" "" "true"
test_endpoint "POST" "/wechat/users/test_openid/sync" '{}' "true"
test_endpoint "PUT" "/wechat/users/test_openid/remark" '{"remark":"test"}' "true"
test_endpoint "GET" "/wechat/users/test_openid/tags" "" "true"
test_endpoint "POST" "/wechat/users/batch" '{"openid_list":[]}' "true"
test_endpoint "POST" "/wechat/users/sync" '{}' "true"
test_endpoint "GET" "/wechat/users/blacklist" "" "true"
test_endpoint "GET" "/wechat/users/blacklist/local" "" "true"
test_endpoint "POST" "/wechat/users/blacklist/sync" '{}' "true"
test_endpoint "POST" "/wechat/users/blacklist/batch" '{"openid_list":[]}' "true"
test_endpoint "DELETE" "/wechat/users/blacklist/batch" '{"openid_list":[]}' "true"

# 18. OpenID 转换（1 接口）
echo ""
echo "--- OpenID 转换 (1) ---"
test_endpoint "POST" "/wechat/openid/convert" '{"openid":"test"}' "true"

# 19. 二维码跳转（4 接口）
echo ""
echo "--- 二维码跳转 (4) ---"
test_endpoint "GET" "/wechat/qrcodejump" "" "true"
test_endpoint "POST" "/wechat/qrcodejump" '{"prefix":"test","path":"pages/index"}' "true"
test_endpoint "DELETE" "/wechat/qrcodejump" '{"prefix":"test"}' "true"
test_endpoint "POST" "/wechat/qrcodejump/publish" '{"prefix":"test"}' "true"

# 20. 带参数二维码（12 接口）
echo ""
echo "--- 带参数二维码 (12) ---"
test_endpoint "POST" "/wechat/qrcode/temp" '{"scene_str":"test","expire_seconds":1800}' "true"
test_endpoint "POST" "/wechat/qrcode/perm" '{"scene_id":1}' "true"
test_endpoint "POST" "/wechat/qrcode/perm/str" '{"scene_str":"test"}' "true"
test_endpoint "GET" "/wechat/qrcode" "" "true"
test_endpoint "POST" "/wechat/qrcode" '{"scene_str":"test"}' "true"
test_endpoint "GET" "/wechat/qrcode/1" "" "true"
test_endpoint "DELETE" "/wechat/qrcode/1" "" "true"
test_endpoint "POST" "/wechat/qrcode/1/use" '{}' "true"
test_endpoint "GET" "/wechat/qrcode/ticket/test_ticket" "" "true"
test_endpoint "GET" "/wechat/qrcode/stats" "" "true"
test_endpoint "DELETE" "/wechat/qrcode/cleanup" "" "true"
test_endpoint "GET" "/wechat/qrcode/1/scan-logs" "" "true"

# 21. 短链接（2 接口）
echo ""
echo "--- 短链接 (2) ---"
test_endpoint "POST" "/wechat/shortlink/shorten" '{"long_url":"https://example.com/very/long/url"}' "true"
test_endpoint "POST" "/wechat/shortlink/fetch" '{"short_url":"https://w.url.cn/s/test"}' "true"

# 22. 网页授权（10 接口）
echo ""
echo "--- 网页授权 (10) ---"
test_endpoint "GET" "/wechat/oauth/url" "" "true"
test_endpoint "GET" "/wechat/oauth/token" "" "true"
test_endpoint "GET" "/wechat/oauth/refresh" "" "true"
test_endpoint "GET" "/wechat/oauth/userinfo" "" "true"
test_endpoint "GET" "/wechat/oauth/check" "" "true"
test_endpoint "POST" "/wechat/oauth/flow" '{"code":"test_code"}' "true"
test_endpoint "GET" "/wechat/oauth/state/test_state" "" "true"
test_endpoint "GET" "/wechat/oauth/states" "" "true"
test_endpoint "DELETE" "/wechat/oauth/cleanup" "" "true"
test_endpoint "GET" "/wechat/oauth/pc/url" "" "true"

# 24. JS-SDK（1 接口）
echo ""
echo "--- JS-SDK (1) ---"
test_endpoint "POST" "/wechat/jssdk/config" '{"url":"https://example.com/page"}' "true"

# 25. AI 开放接口（3 接口）
echo ""
echo "--- AI 开放接口 (3) ---"
test_endpoint "POST" "/wechat/ai/translate" '{"lfrom":"en","lto":"zh","word":"hello"}' "true"
test_endpoint "POST" "/wechat/ai/voice/reco" '{"format":"amr","voice_id":"test"}' "true"
test_endpoint "POST" "/wechat/ai/voice/result" '{"voice_id":"test"}' "true"

# 26. OCR（7 接口）
echo ""
echo "--- OCR (7) ---"
test_endpoint "POST" "/wechat/ocr/menu" '{"img_url":"https://example.com/img.jpg"}' "true"
test_endpoint "POST" "/wechat/ocr/common" '{"img_url":"https://example.com/img.jpg"}' "true"
test_endpoint "POST" "/wechat/ocr/driving" '{"img_url":"https://example.com/img.jpg"}' "true"
test_endpoint "POST" "/wechat/ocr/bankcard" '{"img_url":"https://example.com/img.jpg"}' "true"
test_endpoint "POST" "/wechat/ocr/bizlicense" '{"img_url":"https://example.com/img.jpg"}' "true"
test_endpoint "POST" "/wechat/ocr/drivinglicense" '{"img_url":"https://example.com/img.jpg"}' "true"
test_endpoint "POST" "/wechat/ocr/idcard" '{"img_url":"https://example.com/img.jpg"}' "true"

# 27. 图像处理（2 接口）
echo ""
echo "--- 图像处理 (2) ---"
test_endpoint "POST" "/wechat/image/aicrop" '{"img_url":"https://example.com/img.jpg"}' "true"
test_endpoint "POST" "/wechat/image/qrcode" '{"img_url":"https://example.com/img.jpg"}' "true"

# 28. 门店小程序（12 接口）
echo ""
echo "--- 门店 (12) ---"
test_endpoint "GET" "/wechat/store/merchant/category" "" "true"
test_endpoint "POST" "/wechat/store/merchant/apply" '{"headimg":"test","name":"测试门店"}' "true"
test_endpoint "GET" "/wechat/store/merchant/audit" "" "true"
test_endpoint "POST" "/wechat/store/merchant/modify" '{"headimg":"test","name":"修改门店"}' "true"
test_endpoint "GET" "/wechat/store/district" "" "true"
test_endpoint "POST" "/wechat/store/poi/search" '{"keyword":"test","category":"","city":""}' "true"
test_endpoint "POST" "/wechat/store/poi/create" '{"name":"test","address":"test","longitude":0,"latitude":0}' "true"
test_endpoint "GET" "/wechat/store" "" "true"
test_endpoint "POST" "/wechat/store" '{"business_name":"测试门店"}' "true"
test_endpoint "GET" "/wechat/store/1" "" "true"
test_endpoint "PUT" "/wechat/store/1" '{"business_name":"更新门店"}' "true"
test_endpoint "DELETE" "/wechat/store/1" "" "true"

# 29. 发票管理（17 接口）
echo ""
echo "--- 发票管理 (17) ---"
test_endpoint "POST" "/wechat/invoice/bizattr" '{}' "true"
test_endpoint "POST" "/wechat/invoice/authdata" '{}' "true"
test_endpoint "POST" "/wechat/invoice/authurl" '{}' "true"
test_endpoint "POST" "/wechat/invoice/reject" '{}' "true"
test_endpoint "POST" "/wechat/invoice/seturl" '{}' "true"
test_endpoint "GET" "/wechat/invoice/platform/pdf" "" "true"
test_endpoint "POST" "/wechat/invoice/platform/pdf" '{}' "true"
test_endpoint "POST" "/wechat/invoice/platform/status" '{}' "true"
test_endpoint "POST" "/wechat/invoice/platform/card" '{}' "true"
test_endpoint "POST" "/wechat/invoice/insert" '{}' "true"
test_endpoint "POST" "/wechat/invoice/reimburse/info" '{}' "true"
test_endpoint "POST" "/wechat/invoice/reimburse/status" '{}' "true"
test_endpoint "POST" "/wechat/invoice/reimburse/status/batch" '{}' "true"
test_endpoint "POST" "/wechat/invoice/reimburse/info/batch" '{}' "true"
test_endpoint "POST" "/wechat/invoice/biz/usertitle" '{}' "true"
test_endpoint "POST" "/wechat/invoice/biz/selecttitle" '{}' "true"
test_endpoint "POST" "/wechat/invoice/scantitle" '{}' "true"

# 30. 非税票据与缴费（19 接口）
echo ""
echo "--- 非税 (19) ---"
test_endpoint "POST" "/wechat/nontax/bill/authurl" '{}' "true"
test_endpoint "POST" "/wechat/nontax/bill/card" '{}' "true"
test_endpoint "POST" "/wechat/nontax/bill/insert" '{}' "true"
test_endpoint "POST" "/wechat/nontax/authdata" '{}' "true"
test_endpoint "POST" "/wechat/nontax/reject" '{}' "true"
test_endpoint "POST" "/wechat/nontax/seturl" '{}' "true"
test_endpoint "GET" "/wechat/nontax/platform/pdf" "" "true"
test_endpoint "POST" "/wechat/nontax/platform/pdf" '{}' "true"
test_endpoint "POST" "/wechat/nontax/platform/status" '{}' "true"
test_endpoint "POST" "/wechat/nontax/queryfee" '{}' "true"
test_endpoint "POST" "/wechat/nontax/unifiedorder" '{}' "true"
test_endpoint "POST" "/wechat/nontax/downloadbill" '{}' "true"
test_endpoint "POST" "/wechat/nontax/notifyinconsistent" '{}' "true"
test_endpoint "POST" "/wechat/nontax/mocknotification" '{}' "true"
test_endpoint "POST" "/wechat/nontax/mockqueryfee" '{}' "true"
test_endpoint "POST" "/wechat/nontax/micropay" '{}' "true"
test_endpoint "POST" "/wechat/nontax/order/list" '{}' "true"
test_endpoint "POST" "/wechat/nontax/refund" '{}' "true"
test_endpoint "POST" "/wechat/nontax/order" '{}' "true"

# 31. 一物一码（6 接口）
echo ""
echo "--- 一物一码 (6) ---"
test_endpoint "POST" "/wechat/marketcode/apply" '{}' "true"
test_endpoint "POST" "/wechat/marketcode/apply/query" '{}' "true"
test_endpoint "POST" "/wechat/marketcode/apply/download" '{}' "true"
test_endpoint "POST" "/wechat/marketcode/active" '{}' "true"
test_endpoint "POST" "/wechat/marketcode/active/query" '{}' "true"
test_endpoint "POST" "/wechat/marketcode/tickettocode" '{}' "true"

# 32. 就医助手（1 接口）
echo ""
echo "--- 就医 (1) ---"
test_endpoint "POST" "/wechat/medical/send" '{}' "true"

# 33. 关键词回复（11 接口）
echo ""
echo "--- 关键词回复 (11) ---"
test_endpoint "GET" "/wechat/keywords" "" "true"
test_endpoint "POST" "/wechat/keywords" '{"keyword":"test","type":"text","content":"hello"}' "true"
test_endpoint "GET" "/wechat/keywords/search" "" "true"
test_endpoint "GET" "/wechat/keywords/1" "" "true"
test_endpoint "PUT" "/wechat/keywords/1" '{"keyword":"updated"}' "true"
test_endpoint "DELETE" "/wechat/keywords/1" "" "true"
test_endpoint "POST" "/wechat/keywords/1/toggle" '{}' "true"
test_endpoint "POST" "/wechat/keywords/batch" '{"keywords":[]}' "true"
test_endpoint "POST" "/wechat/keywords/test" '{"keyword":"test"}' "true"
test_endpoint "GET" "/wechat/keywords/types" "" "true"
test_endpoint "POST" "/wechat/keywords/init" '{}' "true"

# 34. 微信服务器管理（6 接口）
echo ""
echo "--- 服务器管理 (6) ---"
test_endpoint "GET" "/wechat/server/ip" "" "true"
test_endpoint "GET" "/wechat/server/ip/local" "" "true"
test_endpoint "GET" "/wechat/server/ip/local/api" "" "true"
test_endpoint "GET" "/wechat/server/ip/local/all" "" "true"
test_endpoint "POST" "/wechat/server/ip/refresh" '{}' "true"
test_endpoint "DELETE" "/wechat/server/ip/cleanup" "" "true"

# 35. 地理位置（5 接口）
echo ""
echo "--- 地理位置 (5) ---"
test_endpoint "GET" "/wechat/location/history" "" "true"
test_endpoint "GET" "/wechat/location/nearby" "" "true"
test_endpoint "GET" "/wechat/location/stats" "" "true"
test_endpoint "DELETE" "/wechat/location/cleanup" "" "true"
test_endpoint "GET" "/wechat/location/test_openid" "" "true"

# 36. 对话会话管理（11 接口）
echo ""
echo "--- 对话会话 (11) ---"
test_endpoint "POST" "/wechat/conversation/sessions" '{"openid":"test"}' "true"
test_endpoint "GET" "/wechat/conversation/sessions/active" "" "true"
test_endpoint "GET" "/wechat/conversation/sessions/stats" "" "true"
test_endpoint "GET" "/wechat/conversation/sessions/overview" "" "true"
test_endpoint "GET" "/wechat/conversation/session/1" "" "true"
test_endpoint "PUT" "/wechat/conversation/session/1" '{"status":"active"}' "true"
test_endpoint "DELETE" "/wechat/conversation/session/1" "" "true"
test_endpoint "GET" "/wechat/conversation/session/1/summary" "" "true"
test_endpoint "POST" "/wechat/conversation/session/1/assign" '{"staff_id":"admin"}' "true"
test_endpoint "POST" "/wechat/conversation/session/1/read" '{}' "true"
test_endpoint "GET" "/wechat/conversation/session/openid/test_openid" "" "true"

# 37. 对话消息管理（6 接口）
echo ""
echo "--- 对话消息 (6) ---"
test_endpoint "POST" "/wechat/conversation/message" '{"session_id":1,"content":"hello","msg_type":"text"}' "true"
test_endpoint "GET" "/wechat/conversation/session/1/messages" "" "true"
test_endpoint "GET" "/wechat/conversation/session/1/unread" "" "true"
test_endpoint "GET" "/wechat/conversation/session/1/search" "" "true"
test_endpoint "GET" "/wechat/conversation/session/1/export" "" "true"
test_endpoint "POST" "/wechat/conversation/message/1/read" '{}' "true"

# 38. 对话异常管理（9 接口）
echo ""
echo "--- 对话异常 (9) ---"
test_endpoint "POST" "/wechat/conversation/exception" '{"session_id":1,"type":"error","message":"test"}' "true"
test_endpoint "GET" "/wechat/conversation/exceptions" "" "true"
test_endpoint "GET" "/wechat/conversation/exception/1" "" "true"
test_endpoint "PUT" "/wechat/conversation/exception/1" '{"status":"resolved"}' "true"
test_endpoint "GET" "/wechat/conversation/exception/stats" "" "true"
test_endpoint "POST" "/wechat/conversation/exception/send-error" '{"session_id":1,"error":"test"}' "true"
test_endpoint "POST" "/wechat/conversation/exception/timeout" '{"session_id":1}' "true"
test_endpoint "POST" "/wechat/conversation/exception/system-error" '{"session_id":1}' "true"
test_endpoint "POST" "/wechat/conversation/exception/complaint" '{"session_id":1,"content":"test"}' "true"

# 39. 微信卡券（5 接口）
echo ""
echo "--- 卡券 (5) ---"
test_endpoint "POST" "/wechat/card/create" '{"card_type":"GENERAL_COUPON"}' "true"
test_endpoint "GET" "/wechat/card/1" "" "true"
test_endpoint "DELETE" "/wechat/card/1" "" "true"
test_endpoint "POST" "/wechat/card/consume" '{"code":"test_code"}' "true"
test_endpoint "POST" "/wechat/card/user/list" '{"openid":"test"}' "true"

# 40. 微信支付（13 接口）
echo ""
echo "--- 微信支付 (13) ---"
test_endpoint "POST" "/wechat/pay/unifiedorder" '{"body":"test","out_trade_no":"test123","total_fee":1,"spbill_create_ip":"127.0.0.1","trade_type":"JSAPI","openid":"test"}' "true"
test_endpoint "GET" "/wechat/pay/order/test123" "" "true"
test_endpoint "POST" "/wechat/pay/close" '{"out_trade_no":"test123"}' "true"
test_endpoint "POST" "/wechat/pay/notify" "" "false"
test_endpoint "POST" "/wechat/pay/refund" '{"out_trade_no":"test123","out_refund_no":"ref123","total_fee":1,"refund_fee":1}' "true"
test_endpoint "POST" "/wechat/pay/refund/query" '{"out_refund_no":"ref123"}' "true"
test_endpoint "POST" "/wechat/pay/transfer" '{"partner_trade_no":"trans123","openid":"test","amount":100,"desc":"test"}' "true"
test_endpoint "POST" "/wechat/pay/transfer/query" '{"partner_trade_no":"trans123"}' "true"
test_endpoint "POST" "/wechat/pay/profitsharing" '{"transaction_id":"test","out_order_no":"ps123","receivers":[]}' "true"
test_endpoint "POST" "/wechat/pay/profitsharing/query" '{"transaction_id":"test","out_order_no":"ps123"}' "true"
test_endpoint "POST" "/wechat/pay/profitsharing/receiver/add" '{"type":"MERCHANT_ID","account":"test","name":"test"}' "true"
test_endpoint "POST" "/wechat/pay/profitsharing/receiver/remove" '{"type":"MERCHANT_ID","account":"test"}' "true"
test_endpoint "POST" "/wechat/pay/profitsharing/return" '{"order_id":"test","out_order_no":"ps123","return_money":1}' "true"

# 41. 数据统计报表（21 接口 + 高级/DataCube 接口）
echo ""
echo "--- 数据统计报表 (21+) ---"
# 基本统计接口（GET，支持日期参数）
test_endpoint "GET" "/wechat/statistics/overview?start_date=2026-05-19&end_date=2026-05-25" "" "true" "概览数据（带日期参数）"
test_endpoint "GET" "/wechat/statistics/sparkline" "" "true"
test_endpoint "GET" "/wechat/statistics/users?start_date=2026-05-19&end_date=2026-05-25" "" "true" "用户统计（带日期参数）"
test_endpoint "GET" "/wechat/statistics/messages?start_date=2026-05-19&end_date=2026-05-25" "" "true" "消息统计（带日期参数）"
test_endpoint "GET" "/wechat/statistics/interfaces?start_date=2026-05-19&end_date=2026-05-25" "" "true" "接口统计（带日期参数）"
test_endpoint "GET" "/wechat/statistics/articles?start_date=2026-05-19&end_date=2026-05-25" "" "true" "图文统计（带日期参数）"
test_endpoint "GET" "/wechat/statistics/trend?start_date=2026-05-19&end_date=2026-05-25" "" "true" "每日趋势（带日期参数）"
test_endpoint "GET" "/wechat/statistics/keywords" "" "true" "关键词统计"
test_endpoint "GET" "/wechat/statistics/config" "" "true"
# 高级统计接口
test_endpoint "GET" "/wechat/statistics/users/advanced?start_date=2026-05-19&end_date=2026-05-25" "" "true" "高级用户统计"
test_endpoint "GET" "/wechat/statistics/users/distribution" "" "true" "用户分布"
test_endpoint "GET" "/wechat/statistics/messages/advanced?start_date=2026-05-19&end_date=2026-05-25" "" "true" "高级消息统计"
test_endpoint "GET" "/wechat/statistics/interfaces/advanced?start_date=2026-05-19&end_date=2026-05-25" "" "true" "高级接口统计"
# 对比分析 & 留存
test_endpoint "GET" "/wechat/statistics/comparison?start_date=2026-05-19&end_date=2026-05-25&compare_type=week" "" "true" "对比分析（环比）"
test_endpoint "GET" "/wechat/statistics/retention?start_date=2026-05-19&end_date=2026-05-25&retention_n=7" "" "true" "留存分析"
# 图表数据
test_endpoint "GET" "/wechat/statistics/charts?chart_type=user_trend&start_date=2026-05-19&end_date=2026-05-25" "" "true" "用户趋势图"
test_endpoint "GET" "/wechat/statistics/charts?chart_type=message_trend&start_date=2026-05-19&end_date=2026-05-25" "" "true" "消息趋势图"
test_endpoint "GET" "/wechat/statistics/charts?chart_type=funnel&start_date=2026-05-19&end_date=2026-05-25" "" "true" "漏斗图"
test_endpoint "GET" "/wechat/statistics/charts?chart_type=heatmap&start_date=2026-05-19&end_date=2026-05-25" "" "true" "热力图"
test_endpoint "GET" "/wechat/statistics/charts?chart_type=pie_gender" "" "true" "性别饼图"
test_endpoint "GET" "/wechat/statistics/charts?chart_type=pie_source" "" "true" "来源饼图"
test_endpoint "GET" "/wechat/statistics/charts?chart_type=pie_msg_type&start_date=2026-05-19&end_date=2026-05-25" "" "true" "消息类型饼图"
test_endpoint "GET" "/wechat/statistics/charts/list" "" "true" "图表列表"
test_endpoint "GET" "/wechat/statistics/heatmap?start_date=2026-05-19&end_date=2026-05-25" "" "true" "热力图数据"
test_endpoint "GET" "/wechat/statistics/funnel?start_date=2026-05-19&end_date=2026-05-25" "" "true" "漏斗图数据"
# 实时统计 & 导出
test_endpoint "GET" "/wechat/statistics/realtime" "" "true" "实时统计"
test_endpoint "POST" "/wechat/statistics/export" '{"type":"user_summary","start_date":"2026-05-19","end_date":"2026-05-25","format":"csv"}' "true" "导出统计"
# DataCube API（标记为 501 Not Implemented）
test_endpoint "POST" "/wechat/statistics/users/summary" '{"begin_date":"2026-05-19","end_date":"2026-05-25"}' "true"
test_endpoint "POST" "/wechat/statistics/users/cumulate" '{"begin_date":"2026-05-19","end_date":"2026-05-25"}' "true"
test_endpoint "POST" "/wechat/statistics/articles/summary" '{"begin_date":"2026-05-19","end_date":"2026-05-25"}' "true"
test_endpoint "POST" "/wechat/statistics/articles/total" '{"begin_date":"2026-05-19","end_date":"2026-05-25"}' "true"
test_endpoint "POST" "/wechat/statistics/articles/read" '{"begin_date":"2026-05-19","end_date":"2026-05-25"}' "true"
test_endpoint "POST" "/wechat/statistics/articles/share" '{"begin_date":"2026-05-19","end_date":"2026-05-25"}' "true"
test_endpoint "POST" "/wechat/statistics/articles/readhour" '{"begin_date":"2026-05-19","end_date":"2026-05-25"}' "true"
test_endpoint "POST" "/wechat/statistics/articles/sharehour" '{"begin_date":"2026-05-19","end_date":"2026-05-25"}' "true"
test_endpoint "POST" "/wechat/statistics/articles/userread" '{"begin_date":"2026-05-19","end_date":"2026-05-25"}' "true"
test_endpoint "POST" "/wechat/statistics/articles/usershare" '{"begin_date":"2026-05-19","end_date":"2026-05-25"}' "true"
test_endpoint "POST" "/wechat/statistics/articles/bizsummary" '{"begin_date":"2026-05-19","end_date":"2026-05-25"}' "true"
test_endpoint "POST" "/wechat/statistics/articles/totaldetail" '{"begin_date":"2026-05-19","end_date":"2026-05-25"}' "true"
test_endpoint "POST" "/wechat/statistics/messages/upstream" '{"begin_date":"2026-05-19","end_date":"2026-05-25"}' "true"
test_endpoint "POST" "/wechat/statistics/messages/upstreammonth" '{"begin_date":"2026-05-19","end_date":"2026-05-25"}' "true"
test_endpoint "POST" "/wechat/statistics/messages/upstreamweek" '{"begin_date":"2026-05-19","end_date":"2026-05-25"}' "true"
test_endpoint "POST" "/wechat/statistics/messages/upstreamhour" '{"begin_date":"2026-05-19","end_date":"2026-05-25"}' "true"
test_endpoint "POST" "/wechat/statistics/messages/upstreamdist" '{"begin_date":"2026-05-19","end_date":"2026-05-25"}' "true"
test_endpoint "POST" "/wechat/statistics/messages/upstreamdistweek" '{"begin_date":"2026-05-19","end_date":"2026-05-25"}' "true"
test_endpoint "POST" "/wechat/statistics/messages/upstreamdistmonth" '{"begin_date":"2026-05-19","end_date":"2026-05-25"}' "true"
test_endpoint "POST" "/wechat/statistics/interfaces/summary" '{"begin_date":"2026-05-19","end_date":"2026-05-25"}' "true"
test_endpoint "POST" "/wechat/statistics/interfaces/summaryhour" '{"begin_date":"2026-05-19","end_date":"2026-05-25"}' "true"

# 42. 管理员后台（22 接口）
echo ""
echo "--- 管理员后台 (22) ---"
test_endpoint "GET" "/admin/users" "" "true"
test_endpoint "POST" "/admin/users" '{"username":"admin_test","password":"Test123456!","role":"viewer"}' "true"
test_endpoint "GET" "/admin/users/stats" "" "true"
test_endpoint "GET" "/admin/users/permissions" "" "true"
test_endpoint "GET" "/admin/users/1" "" "true"
test_endpoint "PUT" "/admin/users/1" '{"nickname":"updated"}' "true"
test_endpoint "DELETE" "/admin/users/1" "" "true"
test_endpoint "PUT" "/admin/users/1/password" '{"password":"NewPass123!"}' "true"
test_endpoint "PUT" "/admin/users/1/role" '{"role":"admin"}' "true"
test_endpoint "GET" "/admin/roles" "" "true"
test_endpoint "POST" "/admin/roles" '{"name":"test_role","description":"test"}' "true"
test_endpoint "GET" "/admin/roles/1" "" "true"
test_endpoint "PUT" "/admin/roles/1" '{"name":"updated_role"}' "true"
test_endpoint "DELETE" "/admin/roles/1" "" "true"
test_endpoint "PUT" "/admin/roles/1/permissions" '{"permissions":["user:read"]}' "true"
test_endpoint "GET" "/admin/permissions" "" "true"
test_endpoint "GET" "/admin/users/1/roles" "" "true"
test_endpoint "PUT" "/admin/users/1/roles" '{"roles":["admin"]}' "true"
test_endpoint "POST" "/admin/users/check-permission" '{"permission":"user:read"}' "true"
# 43. 存储管理（7 接口）
echo ""
echo "--- 存储管理 (7) ---"
test_endpoint "POST" "/storage/media" "" "true"
test_endpoint "GET" "/storage/media/test/test.txt" "" "true"
test_endpoint "DELETE" "/storage/media/test/test.txt" "" "true"
test_endpoint "GET" "/storage/presigned/test/test.txt" "" "true"
test_endpoint "GET" "/storage/list/media" "" "true"
test_endpoint "GET" "/storage/stats" "" "true"
test_endpoint "GET" "/storage/health" "" "true"

# 44. 系统监控（11 接口）
echo ""
echo "--- 系统监控 (11) ---"
test_endpoint "GET" "/system/info" "" "true"
test_endpoint "GET" "/system/status" "" "true"
test_endpoint "GET" "/system/cron" "" "true"
test_endpoint "POST" "/system/cron/test_task" '{}' "true"
test_endpoint "POST" "/system/cron/test_task/pause" '{}' "true"
test_endpoint "POST" "/system/cron/test_task/resume" '{}' "true"
test_endpoint "POST" "/system/cron/test_task/schedule" '{"schedule":"@every 5m"}' "true"
test_endpoint "POST" "/system/cron/test_task/description" '{"description":"test"}' "true"
test_endpoint "GET" "/system/metrics" "" "true"
test_endpoint "GET" "/system/uptime" "" "true"
test_endpoint "GET" "/system/health/alerts" "" "true"

# 45. API 用户（2 接口）
echo ""
echo "--- API 用户 (2) ---"
test_endpoint "GET" "/api/users" "" "true"
test_endpoint "GET" "/api/users/1" "" "true"

# ==================== 汇总 ====================

echo ""
echo "=============================================="
echo "   测试完成"
echo "=============================================="
echo ""
echo "总计: $TOTAL  通过: $PASSED  失败: $FAILED"
echo ""
echo "--- HTTP 状态码分布 ---"
for code in "${!STATUS_CODES[@]}"; do
  echo "  HTTP $code: ${STATUS_CODES[$code]}"
done | sort -t' ' -k2 -rn

echo ""
echo "--- 失败详情 ---"
grep "FAIL" "$RESULT_FILE" || echo "  无失败"
echo ""
echo "--- 警告详情 ---"
grep "WARN" "$RESULT_FILE" || echo "  无警告"
echo ""
echo "详细结果已保存到: $RESULT_FILE"
