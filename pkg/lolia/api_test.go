// 本文件测试隧道、节点、frpc 配置、分页和输入校验喵~
package lolia

// 导入本文件所需的上下文、Base64、JSON 和测试工具喵~
import (
	// context 用于普通 API 请求测试喵~
	"context"
	// encoding/base64 用于构造 frpc 配置响应喵~
	"encoding/base64"
	// encoding/json 用于检查请求体和响应解码喵~
	"encoding/json"
	// errors 用于检查哨兵错误喵~
	"errors"
	// net/http 用于测试处理器和状态码喵~
	"net/http"
	// net/url 用于解析捕获的查询字符串喵~
	"net/url"
	// strings 用于断言路径转义和请求体喵~
	"strings"
	// testing 用于测试入口喵~
	"testing"
)

// TestListTunnelsQueryAndPaginationFields 验证隧道单页查询参数和响应字段喵~
func TestListTunnelsQueryAndPaginationFields(t *testing.T) {
	// captured 接收查询请求快照喵~
	captured := make(chan observedRequest, 1)
	// 创建返回一页隧道及坐标的本地服务器喵~
	client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		// 保存请求快照喵~
		captured <- observeRequest(r)
		// 返回包含配置和 node_center 的隧道页喵~
		writeTestResponse(w, http.StatusOK, `{"code":200,"data":{"page":2,"limit":50,"total":51,"total_page":2,"list":[{"id":9,"name":"demo","type":"tcp","status":"active","local_ip":"127.0.0.1","local_port":22,"remote_port":20022,"node_id":3,"node_name":"n","node_address":"node.example","bandwidth_limit":100,"client_version":"1.0","config":{"auto_tls":true,"http_redirect":false,"protocol":"tcp","proxy_protocol_version":"v2"},"node_center":{"latitude":31.2,"longitude":121.4}}]}}`)
	})
	// 设置 OAuth2 令牌喵~
	client.SetToken("token", OAuth2)
	// 请求第 2 页、每页 50、附带地图中心喵~
	page, err := client.ListTunnels(context.Background(), 2, 50, true)
	// 喵~防御：合法响应不应返回错误喵~
	if err != nil {
		// 报告意外错误喵~
		t.Fatalf("ListTunnels() error = %v", err)
	}
	// 读取捕获的请求喵~
	request := <-captured
	// 解析查询参数喵~
	query, err := url.ParseQuery(request.rawQuery)
	// 喵~防御：测试请求必须带合法查询串喵~
	if err != nil {
		// 报告查询解析错误喵~
		t.Fatalf("ParseQuery() error = %v", err)
	}
	// 验证 page、limit、center 都由 url.Values 正确编码喵~
	if request.method != http.MethodGet || request.path != "/user/tunnel" || query.Get("page") != "2" || query.Get("limit") != "50" || query.Get("center") != "true" {
		// 报告请求形状不符喵~
		t.Fatalf("unexpected request: %+v query=%v", request, query)
	}
	// 验证分页字段喵~
	if page.Page != 2 || page.Limit != 50 || page.Total != 51 || page.TotalPage != 2 {
		// 报告分页字段不符喵~
		t.Fatalf("unexpected TunnelPage: %+v", page)
	}
	// 喵~防御：列表长度和首个元素必须可读取喵~
	if len(page.List) != 1 {
		// 报告列表长度不符喵~
		t.Fatalf("len(List) = %d, want 1", len(page.List))
	}
	// 验证嵌套配置和坐标字段喵~
	if page.List[0].Name != "demo" || page.List[0].Config.ProxyProtocolVersion != "v2" || page.List[0].NodeCenter == nil || page.List[0].NodeCenter.Latitude != 31.2 {
		// 报告嵌套字段不符喵~
		t.Fatalf("unexpected TunnelSummary: %+v", page.List[0])
	}
}

// TestListAllTunnelsPagination 验证自动分页、limit=100、页内去重和按总页数停止喵~
func TestListAllTunnelsPagination(t *testing.T) {
	// requests 记录每一页的原始查询串喵~
	requests := make(chan string, 8)
	// 创建按 page 返回不同数据的服务器喵~
	client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		// 记录当前查询串喵~
		requests <- r.URL.RawQuery
		// 根据 page 返回不同页喵~
		switch r.URL.Query().Get("page") {
		// 第一页故意含重复项 a 喵~
		case "1":
			// 写入第一页数据和总页数喵~
			writeTestResponse(w, http.StatusOK, `{"code":200,"data":{"page":1,"limit":100,"total":3,"total_page":2,"list":[{"id":1,"name":"a"},{"id":2,"name":"b"},{"id":1,"name":"a"}]}}`)
		// 第二页返回最后一条 c 喵~
		case "2":
			// 写入第二页数据和总页数喵~
			writeTestResponse(w, http.StatusOK, `{"code":200,"data":{"page":2,"limit":100,"total":3,"total_page":2,"list":[{"id":3,"name":"c"}]}}`)
		// 其他页不应被请求喵~
		default:
			// 写入空页避免测试挂起喵~
			writeTestResponse(w, http.StatusOK, `{"code":200,"data":{"list":[]}}`)
		}
	})
	// 拉取全部隧道喵~
	all, err := client.ListAllTunnels(context.Background())
	// 喵~防御：合法两页响应不应返回错误喵~
	if err != nil {
		// 报告意外错误喵~
		t.Fatalf("ListAllTunnels() error = %v", err)
	}
	// 验证去重后共有三条且顺序保留喵~
	if len(all) != 3 || all[0].Name != "a" || all[1].Name != "b" || all[2].Name != "c" {
		// 报告分页聚合结果不符喵~
		t.Fatalf("unexpected tunnels: %+v", all)
	}
	// 验证只请求了两次喵~
	if len(requests) != 2 {
		// 报告请求次数不符喵~
		t.Fatalf("request count = %d, want 2", len(requests))
	}
	// 检查每页都使用 limit=100 喵~
	for range 2 {
		// 取出记录的查询串喵~
		rawQuery := <-requests
		// 解析查询串喵~
		query, parseErr := url.ParseQuery(rawQuery)
		// 喵~防御：分页请求的查询串必须可解析喵~
		if parseErr != nil || query.Get("limit") != "100" {
			// 报告 limit 或查询串异常喵~
			t.Fatalf("pagination query = %q, err=%v", rawQuery, parseErr)
		}
	}
}

// TestListAllTunnelsEmptyAndStalled 验证空页正常结束和重复页返回分页停滞错误喵~
func TestListAllTunnelsEmptyAndStalled(t *testing.T) {
	// 运行空页场景喵~
	t.Run("empty_page", func(t *testing.T) {
		// requests 记录空页请求次数喵~
		requests := make(chan string, 4)
		// 创建第一页即为空页的服务器喵~
		client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
			// 记录请求喵~
			requests <- r.URL.RawQuery
			// 即使 total_page 声称还有多页，空页也应终止喵~
			writeTestResponse(w, http.StatusOK, `{"code":200,"data":{"list":[],"total":500,"total_page":5}}`)
		})
		// 拉取全部隧道喵~
		all, err := client.ListAllTunnels(context.Background())
		// 喵~防御：空页应正常结束而不是报错喵~
		if err != nil {
			// 报告意外错误喵~
			t.Fatalf("ListAllTunnels() error = %v", err)
		}
		// 验证返回空切片且只请求一次喵~
		if len(all) != 0 || len(requests) != 1 {
			// 报告空页处理异常喵~
			t.Fatalf("len(all)=%d requests=%d", len(all), len(requests))
		}
	})
	// 运行重复页场景喵~
	t.Run("repeated_page", func(t *testing.T) {
		// requests 记录重复页请求次数喵~
		requests := make(chan string, 8)
		// 创建每页都返回同一隧道且声称还有更多页的服务器喵~
		client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
			// 记录当前查询串喵~
			requests <- r.URL.RawQuery
			// 每页都返回完全相同的 a 喵~
			writeTestResponse(w, http.StatusOK, `{"code":200,"data":{"total":500,"total_page":5,"list":[{"id":1,"name":"a"}]}}`)
		})
		// 拉取全部隧道并期望分页停滞错误喵~
		all, err := client.ListAllTunnels(context.Background())
		// 喵~防御：重复页必须被识别为错误，不能无限请求喵~
		if all != nil || !errors.Is(err, ErrPaginationStalled) {
			// 报告重复页处理异常喵~
			t.Fatalf("ListAllTunnels() = (%v, %v), want nil, ErrPaginationStalled", all, err)
		}
		// 验证在第二页就停止喵~
		if len(requests) != 2 {
			// 报告停止时机不符喵~
			t.Fatalf("request count = %d, want 2", len(requests))
		}
	})
}

// TestGetTunnelPathEscapingAndFields 验证隧道名路径转义和详情字段映射喵~
func TestGetTunnelPathEscapingAndFields(t *testing.T) {
	// captured 接收请求快照喵~
	captured := make(chan observedRequest, 1)
	// 创建返回详情的本地服务器喵~
	client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		// 保存请求快照喵~
		captured <- observeRequest(r)
		// 返回包含 tunnel_token 和配置的详情喵~
		writeTestResponse(w, http.StatusOK, `{"code":200,"data":{"id":4,"name":"a/b c","remark":"demo","type":"tcp","status":"inactive","node_id":2,"node_name":"node","node_address":"node.example","local_ip":"127.0.0.1","local_port":22,"remote_port":20022,"custom_domain":"","created_at":"2026-01-01T00:00:00Z","bandwidth_limit":100,"client_version":"1.0","config":{"protocol":"tcp"},"tunnel_token":"tunnel-secret"}}`)
	})
	// 调用 GetTunnel 并传入两侧有空白的特殊名称喵~
	detail, err := client.GetTunnel(context.Background(), "  a/b c  ")
	// 喵~防御：合法详情响应不应返回错误喵~
	if err != nil {
		// 报告意外错误喵~
		t.Fatalf("GetTunnel() error = %v", err)
	}
	// 读取捕获的请求喵~
	request := <-captured
	// 验证 RequestURI 保留 %2F 和 %20 转义喵~
	if !strings.Contains(request.requestURI, "/user/tunnel/a%2Fb%20c") {
		// 报告路径转义不符合预期喵~
		t.Fatalf("RequestURI = %q, want escaped tunnel name", request.requestURI)
	}
	// 验证详情中的令牌和嵌套字段喵~
	if detail.ID != 4 || detail.TunnelToken != "tunnel-secret" || detail.Config.Protocol != "tcp" || detail.CreatedAt == "" {
		// 报告详情解码不符喵~
		t.Fatalf("unexpected TunnelDetail: %+v", detail)
	}
}

// TestCreateTunnelRequestBodyAnd201StringCode 验证创建字段、HTTP 201、字符串 code 和 token 映射喵~
func TestCreateTunnelRequestBodyAnd201StringCode(t *testing.T) {
	// captured 接收创建请求快照喵~
	captured := make(chan observedRequest, 1)
	// 创建返回 HTTP 201 和字符串 code 的服务器喵~
	client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		// 保存请求快照喵~
		captured <- observeRequest(r)
		// 返回创建后的隧道，token 字段不是 tunnel_token 喵~
		writeTestResponse(w, http.StatusCreated, `{"code":"201","msg":"created","data":{"id":5,"name":"created-name","type":"tcp","status":"inactive","token":"created-token"}}`)
	})
	// 构造带可选字段的创建请求，Type 故意大写以验证规范化喵~
	request := CreateTunnelRequest{NodeID: 12, Type: "TCP", LocalIP: "127.0.0.1", LocalPort: 22, RemotePort: 2222, Remark: "SSH"}
	// 调用 CreateTunnel 喵~
	created, err := client.CreateTunnel(context.Background(), request)
	// 喵~防御：201 字符串 code 应被视为成功喵~
	if err != nil {
		// 报告意外错误喵~
		t.Fatalf("CreateTunnel() error = %v", err)
	}
	// 读取捕获的请求喵~
	observed := <-captured
	// 验证 POST 路径和 JSON Content-Type 喵~
	if observed.method != http.MethodPost || observed.path != "/user/tunnel" || observed.contentType != "application/json" {
		// 报告创建请求形状不符喵~
		t.Fatalf("unexpected create request: %+v", observed)
	}
	// 解析请求体到 map 以检查字段名和 omitempty 喵~
	var body map[string]any
	// 喵~防御：请求体必须是合法 JSON 喵~
	if err := json.Unmarshal([]byte(observed.body), &body); err != nil {
		// 报告 JSON 解码错误喵~
		t.Fatalf("unmarshal create body: %v", err)
	}
	// 验证必填和可选字段值喵~
	if body["node_id"] != float64(12) || body["type"] != "tcp" || body["local_ip"] != "127.0.0.1" || body["local_port"] != float64(22) || body["remote_port"] != float64(2222) || body["remark"] != "SSH" {
		// 报告请求字段不符喵~
		t.Fatalf("unexpected create body: %v", body)
	}
	// 验证空 CustomDomain 因 omitempty 没有出现在请求体喵~
	if _, exists := body["custom_domain"]; exists {
		// 报告空可选字段被发送喵~
		t.Fatalf("empty custom_domain should be omitted: %v", body)
	}
	// 验证创建响应 token 被映射为 TunnelToken 喵~
	if created.ID != 5 || created.Name != "created-name" || created.TunnelToken != "created-token" || created.Status != "inactive" {
		// 报告创建结果映射不符喵~
		t.Fatalf("unexpected created tunnel: %+v", created)
	}
}

// TestCreateTunnelOmitsZeroOptionalFields 验证零值可选字段不会出现在 JSON 请求体喵~
func TestCreateTunnelOmitsZeroOptionalFields(t *testing.T) {
	// captured 接收创建请求快照喵~
	captured := make(chan observedRequest, 1)
	// 创建只返回最小成功数据的服务器喵~
	client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		// 保存请求快照喵~
		captured <- observeRequest(r)
		// 返回最小创建结果喵~
		writeTestResponse(w, http.StatusCreated, `{"code":201,"data":{"name":"minimal"}}`)
	})
	// 只填写必填字段，三个可选字段都为零值喵~
	request := CreateTunnelRequest{NodeID: 1, Type: "tcp", LocalIP: "127.0.0.1", LocalPort: 80}
	// 调用创建接口喵~
	_, err := client.CreateTunnel(context.Background(), request)
	// 喵~防御：最小合法请求不应返回错误喵~
	if err != nil {
		// 报告意外错误喵~
		t.Fatalf("CreateTunnel() error = %v", err)
	}
	// 解析请求体为 map 喵~
	var body map[string]any
	// 读取捕获请求喵~
	observed := <-captured
	// 喵~防御：请求体必须是合法 JSON 喵~
	if err := json.Unmarshal([]byte(observed.body), &body); err != nil {
		// 报告 JSON 解码错误喵~
		t.Fatalf("unmarshal create body: %v", err)
	}
	// 检查三个零值可选字段都被省略喵~
	for _, key := range []string{"remote_port", "custom_domain", "remark"} {
		// 喵~防御：可选零值不应发送喵~
		if _, exists := body[key]; exists {
			// 报告可选字段未省略喵~
			t.Fatalf("zero optional field %q should be omitted: %v", key, body)
		}
	}
}

// TestCreateTunnelValidation 验证无效创建输入在本地被拒绝且不发送请求喵~
func TestCreateTunnelValidation(t *testing.T) {
	// cases 覆盖必填字段和端口边界喵~
	cases := []struct {
		// name 是子测试名称喵~
		name string
		// request 是待校验请求喵~
		request CreateTunnelRequest
		// 为每个校验场景提供参数喵~
	}{
		// 节点 ID 为零应拒绝喵~
		{name: "zero_node", request: CreateTunnelRequest{Type: "tcp", LocalIP: "127.0.0.1", LocalPort: 22}},
		// 未知隧道类型应拒绝喵~
		{name: "bad_type", request: CreateTunnelRequest{NodeID: 1, Type: "bad", LocalIP: "127.0.0.1", LocalPort: 22}},
		// 空本地 IP 应拒绝喵~
		{name: "empty_ip", request: CreateTunnelRequest{NodeID: 1, Type: "tcp", LocalPort: 22}},
		// 零本地端口应拒绝喵~
		{name: "bad_local_port", request: CreateTunnelRequest{NodeID: 1, Type: "tcp", LocalIP: "127.0.0.1"}},
		// 越界远程端口应拒绝喵~
		{name: "bad_remote_port", request: CreateTunnelRequest{NodeID: 1, Type: "tcp", LocalIP: "127.0.0.1", LocalPort: 22, RemotePort: 70000}},
		// HTTP 隧道缺少域名应拒绝喵~
		{name: "missing_domain", request: CreateTunnelRequest{NodeID: 1, Type: "http", LocalIP: "127.0.0.1", LocalPort: 80}},
	}
	// 逐个非法请求运行子测试喵~
	for _, tc := range cases {
		// 固定循环变量以避免闭包问题喵~
		tc := tc
		// 运行当前校验测试喵~
		t.Run(tc.name, func(t *testing.T) {
			// hit 记录是否意外发送了请求喵~
			hit := make(chan struct{}, 1)
			// 创建命中即记录请求的服务器喵~
			client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
				// 标记发生了请求喵~
				hit <- struct{}{}
				// 返回成功响应以防万一喵~
				writeTestResponse(w, http.StatusCreated, `{"code":201,"data":{"name":"unexpected"}}`)
			})
			// 调用创建接口喵~
			_, err := client.CreateTunnel(context.Background(), tc.request)
			// apiErr 用于检查错误类别喵~
			var apiErr *APIError
			// 喵~防御：参数错误必须是 InvalidInput 类 APIError 喵~
			if !errors.As(err, &apiErr) || apiErr.Kind != ErrorKindInvalidInput {
				// 报告参数错误类别不符喵~
				t.Fatalf("error = %v, kind=%v", err, apiErr)
			}
			// 确认没有向服务器发送请求喵~
			select {
			// 收到 hit 说明本地校验没有生效喵~
			case <-hit:
				// 报告请求被错误发送喵~
				t.Fatal("invalid create request was sent")
			// 没有请求符合预期喵~
			default:
			}
		})
	}
}

// TestUpdateTunnelRequestBodyAndResponse 验证编辑隧道的 PUT、字段、路径转义和服务端提示喵~
func TestUpdateTunnelRequestBodyAndResponse(t *testing.T) {
	// captured 接收编辑请求快照喵~
	captured := make(chan observedRequest, 1)
	// 创建返回更新后详情和下线提示的本地服务器喵~
	client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		// 保存请求快照喵~
		captured <- observeRequest(r)
		// 返回更新后的隧道详情和顶层 msg 提示喵~
		writeTestResponse(w, http.StatusOK, `{"code":200,"msg":"更新成功，隧道已下线，请重新连接客户端使配置生效","data":{"id":5,"name":"demo","type":"tcp","status":"inactive","local_ip":"127.0.0.1","local_port":2222,"custom_domain":"","remark":"新备注","config":{"auto_tls":false,"http_redirect":false,"protocol":"kcp","proxy_protocol_version":"v2"}}}`)
	})
	// 准备带两侧空白的本地 IP、端口和备注，验证规范化喵~
	localIP := " 127.0.0.1 "
	// 准备新的本地端口喵~
	localPort := 2222
	// 准备新的备注喵~
	remark := " 新备注 "
	// 调用编辑接口并验证隧道名路径转义喵~
	updated, message, err := client.UpdateTunnel(context.Background(), "a/b c", UpdateTunnelRequest{
		// 提供新的本地 IP 喵~
		LocalIP: &localIP,
		// 提供新的本地端口喵~
		LocalPort: &localPort,
		// 提供新的备注喵~
		Remark: &remark,
	})
	// 喵~防御：合法编辑请求不应返回错误喵~
	if err != nil {
		// 报告意外错误喵~
		t.Fatalf("UpdateTunnel() error = %v", err)
	}
	// 读取捕获的请求喵~
	request := <-captured
	// 验证 PUT、转义后的隧道名路径和 JSON Content-Type 喵~
	if request.method != http.MethodPut || request.requestURI != "/user/tunnel/a%2Fb%20c" || request.contentType != "application/json" {
		// 报告编辑请求形状不符喵~
		t.Fatalf("unexpected update request: %+v", request)
	}
	// 解析请求体为 map 以检查字段名和省略规则喵~
	var body map[string]any
	// 喵~防御：请求体必须是合法 JSON 喵~
	if err := json.Unmarshal([]byte(request.body), &body); err != nil {
		// 报告 JSON 解码错误喵~
		t.Fatalf("unmarshal update body: %v", err)
	}
	// 验证本地 IP、端口和备注都被清理后发送喵~
	if body["local_ip"] != "127.0.0.1" || body["local_port"] != float64(2222) || body["remark"] != "新备注" {
		// 报告编辑请求字段不符喵~
		t.Fatalf("unexpected update body: %v", body)
	}
	// 验证未提供的 custom_domain 不发送喵~
	if _, exists := body["custom_domain"]; exists {
		// 报告 nil 字段被错误发送喵~
		t.Fatalf("nil custom_domain should be omitted: %v", body)
	}
	// 验证顶层 msg 作为服务端提示返回喵~
	if message != "更新成功，隧道已下线，请重新连接客户端使配置生效" {
		// 报告服务端提示不符喵~
		t.Fatalf("message = %q", message)
	}
	// 验证更新后的详情字段和高级配置喵~
	if updated.Name != "demo" || updated.LocalPort != 2222 || updated.Status != "inactive" || updated.Config.Protocol != "kcp" {
		// 报告更新结果映射不符喵~
		t.Fatalf("unexpected updated tunnel: %+v", updated)
	}
}

// TestUpdateTunnelClearsRemarkAndOmitsNilFields 验证非 nil 空备注会清空且其他 nil 字段被省略喵~
func TestUpdateTunnelClearsRemarkAndOmitsNilFields(t *testing.T) {
	// captured 接收编辑请求快照喵~
	captured := make(chan observedRequest, 1)
	// 创建只返回最小成功数据的本地服务器喵~
	client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		// 保存请求快照喵~
		captured <- observeRequest(r)
		// 返回编辑后的最小隧道数据喵~
		writeTestResponse(w, http.StatusOK, `{"code":200,"msg":"没有字段变更","data":{"name":"demo"}}`)
	})
	// 非 nil 的空字符串表示明确清空备注喵~
	emptyRemark := ""
	// 只提交备注字段喵~
	updated, message, err := client.UpdateTunnel(context.Background(), "demo", UpdateTunnelRequest{Remark: &emptyRemark})
	// 喵~防御：清空备注应是合法编辑请求喵~
	if err != nil {
		// 报告意外错误喵~
		t.Fatalf("UpdateTunnel() error = %v", err)
	}
	// 读取捕获的请求喵~
	request := <-captured
	// 解析请求体为 map 喵~
	var body map[string]any
	// 喵~防御：请求体必须是合法 JSON 喵~
	if err := json.Unmarshal([]byte(request.body), &body); err != nil {
		// 报告 JSON 解码错误喵~
		t.Fatalf("unmarshal update body: %v", err)
	}
	// 验证只有 remark 被发送且值为空字符串喵~
	if len(body) != 1 || body["remark"] != "" {
		// 报告空备注或省略规则不符喵~
		t.Fatalf("unexpected clear remark body: %v", body)
	}
	// 验证更新结果和服务端提示喵~
	if updated.Name != "demo" || message != "没有字段变更" {
		// 报告最小响应解析异常喵~
		t.Fatalf("UpdateTunnel() = (%+v, %q), want demo and no-change message", updated, message)
	}
}

// TestUpdateTunnelValidation 验证非法编辑请求在本地被拒绝且不发送请求喵~
func TestUpdateTunnelValidation(t *testing.T) {
	// cases 覆盖空名称、无字段、非法 IP、端口边界和超长文本喵~
	cases := []struct {
		// name 是子测试名称喵~
		name string
		// tunnelName 是待编辑隧道名喵~
		tunnelName string
		// request 是待校验的编辑请求喵~
		request UpdateTunnelRequest
	}{
		// 空隧道名不能用于编辑喵~
		{name: "empty_name", tunnelName: " ", request: UpdateTunnelRequest{Remark: updateTestStringPointer("x")}},
		// 所有字段都为 nil 时应拒绝喵~
		{name: "no_fields", tunnelName: "demo"},
		// 非法 IP 应拒绝喵~
		{name: "bad_ip", tunnelName: "demo", request: UpdateTunnelRequest{LocalIP: updateTestStringPointer("not-an-ip")}},
		// 空 IP 应拒绝喵~
		{name: "empty_ip", tunnelName: "demo", request: UpdateTunnelRequest{LocalIP: updateTestStringPointer("   ")}},
		// 零端口应拒绝喵~
		{name: "zero_port", tunnelName: "demo", request: UpdateTunnelRequest{LocalPort: updateTestIntPointer(0)}},
		// 超过 65535 的端口应拒绝喵~
		{name: "large_port", tunnelName: "demo", request: UpdateTunnelRequest{LocalPort: updateTestIntPointer(65536)}},
		// 空自定义域名应拒绝喵~
		{name: "empty_domain", tunnelName: "demo", request: UpdateTunnelRequest{CustomDomain: updateTestStringPointer("   ")}},
		// 超过 256 个字符的域名应拒绝喵~
		{name: "long_domain", tunnelName: "demo", request: UpdateTunnelRequest{CustomDomain: updateTestStringPointer(strings.Repeat("a", 257))}},
		// 超过 500 个字符的备注应拒绝喵~
		{name: "long_remark", tunnelName: "demo", request: UpdateTunnelRequest{Remark: updateTestStringPointer(strings.Repeat("b", 501))}},
	}
	// 逐个非法请求运行子测试喵~
	for _, tc := range cases {
		// 固定循环变量以避免闭包问题喵~
		tc := tc
		// 运行当前校验测试喵~
		t.Run(tc.name, func(t *testing.T) {
			// hit 记录是否意外发送了请求喵~
			hit := make(chan struct{}, 1)
			// 创建命中即记录请求的本地服务器喵~
			client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
				// 标记发生了请求喵~
				hit <- struct{}{}
				// 返回成功响应以防万一喵~
				writeTestResponse(w, http.StatusOK, `{"code":200,"data":{"name":"unexpected"}}`)
			})
			// 调用编辑接口喵~
			_, _, err := client.UpdateTunnel(context.Background(), tc.tunnelName, tc.request)
			// apiErr 用于检查错误类别喵~
			var apiErr *APIError
			// 喵~防御：参数错误必须是 InvalidInput 类 APIError 喵~
			if !errors.As(err, &apiErr) || apiErr.Kind != ErrorKindInvalidInput {
				// 报告参数错误类别不符喵~
				t.Fatalf("error = %v, kind=%v", err, apiErr)
			}
			// 确认没有向服务器发送请求喵~
			select {
			// 收到 hit 说明本地校验没有生效喵~
			case <-hit:
				// 报告请求被错误发送喵~
				t.Fatal("invalid update request was sent")
			// 没有请求符合预期喵~
			default:
			}
		})
	}
}

// TestUpdateTunnelRejectsNullData 验证编辑成功 envelope 缺少 data 时不会报告成功喵~
func TestUpdateTunnelRejectsNullData(t *testing.T) {
	// 创建返回 data=null 的本地服务器喵~
	client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		// 写入缺少必需 data 的成功 envelope 喵~
		writeTestResponse(w, http.StatusOK, `{"code":200,"msg":"更新成功","data":null}`)
	})
	// 准备一个合法备注更新请求喵~
	remark := "新备注"
	// 调用编辑接口喵~
	_, _, err := client.UpdateTunnel(context.Background(), "demo", UpdateTunnelRequest{Remark: &remark})
	// 喵~防御：缺少 data 时应返回解析或空数据错误喵~
	if err == nil {
		// 报告缺失 data 被错误接受喵~
		t.Fatal("UpdateTunnel() error = nil, want decode or empty data error")
	}
}

// updateTestStringPointer 返回编辑请求测试用字符串指针喵~
func updateTestStringPointer(value string) *string {
	// 返回局部变量地址供可选字段测试使用喵~
	return &value
}

// updateTestIntPointer 返回编辑请求测试用整数指针喵~
func updateTestIntPointer(value int) *int {
	// 返回局部变量地址供可选端口测试使用喵~
	return &value
}

// TestDeleteTunnelMessage 验证 DELETE 请求及 data.message 返回，同时验证 null data 可安全处理喵~
func TestDeleteTunnelMessage(t *testing.T) {
	// captured 接收删除请求快照喵~
	captured := make(chan observedRequest, 1)
	// 创建返回删除消息的服务器喵~
	client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		// 保存请求快照喵~
		captured <- observeRequest(r)
		// 返回删除结果消息喵~
		writeTestResponse(w, http.StatusOK, `{"code":200,"data":{"message":"隧道已删除，并已发送下线指令"}}`)
	})
	// 调用删除接口喵~
	message, err := client.DeleteTunnel(context.Background(), "demo")
	// 喵~防御：成功删除不应返回错误喵~
	if err != nil {
		// 报告意外错误喵~
		t.Fatalf("DeleteTunnel() error = %v", err)
	}
	// 验证消息内容喵~
	if message != "隧道已删除，并已发送下线指令" {
		// 报告删除消息不符喵~
		t.Fatalf("message = %q", message)
	}
	// 读取捕获的请求喵~
	request := <-captured
	// 验证 DELETE 方法、路径和空请求体喵~
	if request.method != http.MethodDelete || request.path != "/user/tunnel/demo" || request.body != "" {
		// 报告删除请求形状不符喵~
		t.Fatalf("unexpected delete request: %+v", request)
	}
	// 运行 data=null 的安全处理子测试喵~
	t.Run("null_data", func(t *testing.T) {
		// 创建返回 data=null 的服务器喵~
		client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
			// 写入 data=null 成功 envelope 喵~
			writeTestResponse(w, http.StatusOK, `{"code":200,"data":null}`)
		})
		// 调用删除接口喵~
		message, err := client.DeleteTunnel(context.Background(), "demo")
		// 喵~防御：删除成功但 data=null 时返回空消息而不是 panic 喵~
		if err != nil || message != "" {
			// 报告空 data 处理异常喵~
			t.Fatalf("DeleteTunnel() = (%q, %v), want empty message and nil", message, err)
		}
	})
}

// TestListNodesSendsEmptyObject 验证无分页参数时 POST body 是 {}，以及带参数时的字段和 Bearer 喵~
func TestListNodesSendsEmptyObject(t *testing.T) {
	// captured 接收两次节点请求快照喵~
	captured := make(chan observedRequest, 2)
	// 创建返回空节点页的服务器喵~
	client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		// 保存请求快照喵~
		captured <- observeRequest(r)
		// 返回合法空节点页喵~
		writeTestResponse(w, http.StatusOK, `{"code":200,"data":{"page":1,"limit":20,"total":0,"nodes":[]}}`)
	})
	// 调用无分页参数的单页方法喵~
	page, err := client.ListNodes(context.Background(), 0, 0)
	// 喵~防御：合法请求不应返回错误喵~
	if err != nil {
		// 报告意外错误喵~
		t.Fatalf("ListNodes() error = %v", err)
	}
	// 读取第一次请求喵~
	first := <-captured
	// 验证方法、路径、Content-Type 和 body 精确为 {} 喵~
	if first.method != http.MethodPost || first.path != "/user/nodes" || first.contentType != "application/json" || first.body != "{}" {
		// 报告空分页请求不符喵~
		t.Fatalf("unexpected empty list request: %+v", first)
	}
	// 没有 token 时不应添加 Authorization header 喵~
	if first.authorization != "" {
		// 报告空令牌仍发送鉴权 header 喵~
		t.Fatalf("Authorization = %q, want empty", first.authorization)
	}
	// 验证空节点页长度为零喵~
	if len(page.Nodes) != 0 || page.Total != 0 {
		// 报告空页字段不符喵~
		t.Fatalf("unexpected NodePage: %+v", page)
	}
	// 设置 OAuth2 令牌进行带分页参数请求喵~
	client.SetToken("node-token", OAuth2)
	// 请求第 2 页、每页 50 个节点喵~
	_, err = client.ListNodes(context.Background(), 2, 50)
	// 喵~防御：合法分页请求不应返回错误喵~
	if err != nil {
		// 报告意外错误喵~
		t.Fatalf("ListNodes(page) error = %v", err)
	}
	// 读取第二次请求喵~
	second := <-captured
	// pageRequest 保存解析后的分页字段喵~
	var pageRequest struct {
		// Page 是请求页码喵~
		Page int `json:"page"`
		// Limit 是请求每页数量喵~
		Limit int `json:"limit"`
	}
	// 解析第二次请求体喵~
	if err := json.Unmarshal([]byte(second.body), &pageRequest); err != nil {
		// 报告请求体解析错误喵~
		t.Fatalf("unmarshal node page request: %v", err)
	}
	// 验证分页字段和 Bearer header 喵~
	if pageRequest.Page != 2 || pageRequest.Limit != 50 || second.authorization != "Bearer node-token" {
		// 报告分页请求字段不符喵~
		t.Fatalf("unexpected node page request: %+v body=%+v", second, pageRequest)
	}
}

// TestListAllNodesPagination 验证节点自动翻页使用 limit=1000、解析 POST JSON 并聚合喵~
func TestListAllNodesPagination(t *testing.T) {
	// requests 接收每页请求体分页字段喵~
	requests := make(chan nodeListRequest, 4)
	// 创建根据请求页码返回不同节点的服务器喵~
	client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		// requestBody 保存当前 POST JSON 的分页字段喵~
		var requestBody nodeListRequest
		// 喵~防御：节点请求体必须是可解析 JSON 喵~
		if err := json.NewDecoder(r.Body).Decode(&requestBody); err != nil {
			// 用测试错误记录解析失败喵~
			t.Errorf("decode node request: %v", err)
			// 返回空页让测试结束喵~
			writeTestResponse(w, http.StatusOK, `{"code":200,"data":{"nodes":[]}}`)
			// 结束处理器喵~
			return
		}
		// 记录分页字段喵~
		requests <- requestBody
		// 第一页返回两个节点，第二页返回一个节点喵~
		if requestBody.Page == 1 {
			// 写入第一页喵~
			writeTestResponse(w, http.StatusOK, `{"code":200,"data":{"page":1,"limit":1000,"total":3,"nodes":[{"id":1,"name":"n1","status":"online"},{"id":2,"name":"n2","status":"offline"}]}}`)
		} else { // 喵~防御：非第一页仍返回合法节点页，避免测试处理器无响应喵~
			// 写入第二页喵~
			writeTestResponse(w, http.StatusOK, `{"code":200,"data":{"page":2,"limit":1000,"total":3,"nodes":[{"id":3,"name":"n3","status":"authenticated"}]}}`)
		}
	})
	// 拉取全部节点喵~
	all, err := client.ListAllNodes(context.Background())
	// 喵~防御：合法两页响应不应返回错误喵~
	if err != nil {
		// 报告意外错误喵~
		t.Fatalf("ListAllNodes() error = %v", err)
	}
	// 验证聚合三条节点且状态保留喵~
	if len(all) != 3 || all[0].ID != 1 || all[2].Status != "authenticated" {
		// 报告节点聚合不符喵~
		t.Fatalf("unexpected nodes: %+v", all)
	}
	// 验证请求了两次且每页 limit=1000 喵~
	if len(requests) != 2 {
		// 报告请求次数不符喵~
		t.Fatalf("request count = %d, want 2", len(requests))
	}
	// 逐个检查分页字段喵~
	for page := 1; page <= 2; page++ {
		// 读取请求分页字段喵~
		requestBody := <-requests
		// 验证页码和固定上限喵~
		if requestBody.Page != page || requestBody.Limit != 1000 {
			// 报告分页字段不符喵~
			t.Fatalf("node page request = %+v, want page %d limit 1000", requestBody, page)
		}
	}
}

// TestGetFrpcConfigDecodeAndQuery 验证 tunnel 查询编码、标准与扩展 TOML Base64 解码喵~
func TestGetFrpcConfigDecodeAndQuery(t *testing.T) {
	// captured 接收配置请求快照喵~
	captured := make(chan observedRequest, 1)
	// standardText 是标准 frpc TOML 测试文本喵~
	standardText := "serverAddr = \"127.0.0.1\"\n"
	// loliaText 是扩展 TOML 测试文本喵~
	loliaText := "transport.protocol = \"tcp\"\n"
	// 创建返回两段 Base64 配置的服务器喵~
	client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		// 保存请求快照喵~
		captured <- observeRequest(r)
		// 写入两段 Base64 配置喵~
		writeTestResponse(w, http.StatusOK, `{"code":200,"data":{"config":"`+base64.StdEncoding.EncodeToString([]byte(standardText))+`","lolia_config":"`+base64.StdEncoding.EncodeToString([]byte(loliaText))+`"}}`)
	})
	// tunnelName 包含空格和 ampersand 以验证 url.Values 编码喵~
	tunnelName := "a b&c"
	// 调用 GetFrpcConfig 喵~
	config, err := client.GetFrpcConfig(context.Background(), tunnelName)
	// 喵~防御：合法 Base64 不应返回错误喵~
	if err != nil {
		// 报告意外错误喵~
		t.Fatalf("GetFrpcConfig() error = %v", err)
	}
	// 读取捕获的请求喵~
	request := <-captured
	// 解析查询参数喵~
	query, err := url.ParseQuery(request.rawQuery)
	// 喵~防御：查询串必须可解析喵~
	if err != nil {
		// 报告查询解析错误喵~
		t.Fatalf("ParseQuery() error = %v", err)
	}
	// 验证 GET 路径和 tunnel 参数精确往返喵~
	if request.method != http.MethodGet || request.path != "/user/frpc/config" || query.Get("tunnel") != tunnelName {
		// 报告配置请求形状不符喵~
		t.Fatalf("unexpected config request: %+v query=%v", request, query)
	}
	// 验证两段 TOML 都被正确解码喵~
	if config.Standard != standardText || config.Lolia != loliaText {
		// 报告解码内容不符喵~
		t.Fatalf("unexpected FrpcConfig: %+v", config)
	}
}

// TestGetFrpcConfigDecodeErrors 验证坏 Base64、空标准配置和空扩展配置边界喵~
func TestGetFrpcConfigDecodeErrors(t *testing.T) {
	// 运行坏 Base64 测试喵~
	t.Run("bad_base64", func(t *testing.T) {
		// 创建返回损坏标准配置的服务器喵~
		client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
			// 写入非法 Base64 喵~
			writeTestResponse(w, http.StatusOK, `{"code":200,"data":{"config":"%%%","lolia_config":""}}`)
		})
		// 调用配置接口并期望解析错误喵~
		_, err := client.GetFrpcConfig(context.Background(), "demo")
		// apiErr 用于检查错误类别喵~
		var apiErr *APIError
		// 喵~防御：坏 Base64 必须返回 *APIError 且类别为 Decode 喵~
		if !errors.As(err, &apiErr) || apiErr.Kind != ErrorKindDecode {
			// 报告 Base64 错误分类不符喵~
			t.Fatalf("error = %v, kind=%v", err, apiErr)
		}
	})
	// 运行空标准配置测试喵~
	t.Run("empty_standard", func(t *testing.T) {
		// 创建返回空标准配置和非空扩展配置的服务器喵~
		client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
			// 写入空 config 喵~
			writeTestResponse(w, http.StatusOK, `{"code":200,"data":{"config":"","lolia_config":"dG9tbA=="}}`)
		})
		// 调用配置接口并期望空数据错误喵~
		_, err := client.GetFrpcConfig(context.Background(), "demo")
		// apiErr 用于检查错误类别喵~
		var apiErr *APIError
		// 喵~防御：空标准配置不能当作成功配置返回喵~
		if !errors.As(err, &apiErr) || apiErr.Kind != ErrorKindEmptyData || !errors.Is(err, ErrEmptyData) {
			// 报告空配置错误分类不符喵~
			t.Fatalf("error = %v, kind=%v", err, apiErr)
		}
	})
	// 运行空扩展配置允许测试喵~
	t.Run("empty_lolia_allowed", func(t *testing.T) {
		// 创建只返回标准配置的服务器喵~
		client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
			// 写入合法标准配置和空扩展配置喵~
			writeTestResponse(w, http.StatusOK, `{"code":200,"data":{"config":"c2VydmVyID0gIjEyNy4wLjAuMSIK","lolia_config":""}}`)
		})
		// 调用配置接口喵~
		config, err := client.GetFrpcConfig(context.Background(), "demo")
		// 喵~防御：空扩展配置是接口允许的，应成功返回空 Lolia 喵~
		if err != nil || config.Standard == "" || config.Lolia != "" {
			// 报告空扩展配置处理异常喵~
			t.Fatalf("GetFrpcConfig() = (%+v, %v), want standard config and empty Lolia", config, err)
		}
	})
}

// TestNilAndEmptyInputs 验证 nil 客户端、空名称、负分页和非法 BaseURL 都明确报错喵~
func TestNilAndEmptyInputs(t *testing.T) {
	// assertInvalid 是检查参数错误类别的测试辅助闭包喵~
	assertInvalid := func(t *testing.T, err error) {
		// 标记当前测试辅助调用位置喵~
		t.Helper()
		// apiErr 用于检查错误类别喵~
		var apiErr *APIError
		// 喵~防御：非法输入必须是 InvalidInput 类 APIError 喵~
		if !errors.As(err, &apiErr) || apiErr.Kind != ErrorKindInvalidInput {
			// 报告参数错误分类不符喵~
			t.Fatalf("error = %v, kind=%v, want invalid input", err, apiErr)
		}
	}
	// nil 客户端调用 Me 应安全返回参数错误喵~
	var nilClient *Client
	// 调用 nil 客户端 Me 喵~
	_, err := nilClient.Me(context.Background())
	// 检查 nil 客户端错误喵~
	assertInvalid(t, err)
	// 创建无网络的正常客户端用于空名称校验喵~
	client := NewClient("")
	// 检查空隧道名称的详情请求喵~
	_, err = client.GetTunnel(context.Background(), "   ")
	// 检查错误类别喵~
	assertInvalid(t, err)
	// 检查空隧道名称的删除请求喵~
	_, err = client.DeleteTunnel(context.Background(), "")
	// 检查错误类别喵~
	assertInvalid(t, err)
	// 检查空隧道名称的配置请求喵~
	_, err = client.GetFrpcConfig(context.Background(), " ")
	// 检查错误类别喵~
	assertInvalid(t, err)
	// 检查负页码隧道分页请求喵~
	_, err = client.ListTunnels(context.Background(), -1, 10, false)
	// 检查错误类别喵~
	assertInvalid(t, err)
	// 检查负页码节点分页请求喵~
	_, err = client.ListNodes(context.Background(), 0, -1)
	// 检查错误类别喵~
	assertInvalid(t, err)
	// 创建非法 BaseURL 客户端喵~
	badClient := NewClient("://bad")
	// 喵~防御：非法 BaseURL 必须返回参数错误而不是 panic 喵~
	_, err = badClient.Me(context.Background())
	// 检查错误类别喵~
	assertInvalid(t, err)
}
