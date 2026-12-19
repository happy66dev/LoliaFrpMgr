// 本文件负责用 Windows DPAPI 加密保存 Lolia 账号会话喵~
package ui

import (
	// encoding/json 用于序列化会话字段喵~
	"encoding/json"
	// errors 用于判断会话文件是否不存在喵~
	"errors"
	// fmt 用于构造包含上下文的错误消息喵~
	"fmt"
	// os 用于读写会话文件和删除已退出登录的会话喵~
	"os"
	// strings 用于检查空令牌喵~
	"strings"
	// time 用于记录 OAuth2 访问令牌到期时间喵~
	"time"
	// unsafe 用于把 DPAPI 返回的字节指针转换为 Go 字节切片喵~
	"unsafe"

	// windows 提供当前用户范围的 DPAPI 加解密 API 喵~
	"golang.org/x/sys/windows"
)

// loliaSessionPath 是程序工作目录下加密会话文件的相对路径喵~
const loliaSessionPath = "lolia-session.dat"

// loliaSession 是保存在本机的 Lolia 登录会话数据喵~
type loliaSession struct {
	// AccessToken 是发送给 Lolia API 的 Bearer 访问令牌喵~
	AccessToken string `json:"access_token"`
	// Kind 是令牌来源：legacy_jwt 或 oauth2 喵~
	Kind string `json:"kind"`
	// OAuthClientID 是用户自行填写的 OAuth2 公共客户端标识喵~
	OAuthClientID string `json:"oauth_client_id,omitempty"`
	// RefreshToken 是 OAuth2 刷新令牌，可为空喵~
	RefreshToken string `json:"refresh_token,omitempty"`
	// OAuthExpiresAt 是 OAuth2 访问令牌到期时间，零值表示未知喵~
	OAuthExpiresAt time.Time `json:"oauth_expires_at,omitempty"`
}

// saveLoliaSession 把会话序列化后用当前用户 DPAPI 加密并保存到磁盘喵~
func saveLoliaSession(session loliaSession) error {
	// 喵~防御：没有访问令牌的会话不应写入磁盘，避免生成不可用登录态喵~
	if strings.TrimSpace(session.AccessToken) == "" {
		// 返回明确的参数错误喵~
		return fmt.Errorf("保存 Lolia 登录信息失败：访问令牌为空")
	}
	// 序列化会话字段，不包含任何可执行逻辑喵~
	plainBytes, err := json.Marshal(session)
	// 喵~防御：序列化失败时不能继续写出不完整会话喵~
	if err != nil {
		// 返回序列化错误喵~
		return fmt.Errorf("保存 Lolia 登录信息失败：序列化会话失败：%w", err)
	}
	// 使用 Windows DPAPI 加密会话，只有当前 Windows 用户可以解密喵~
	protectedBytes, err := protectLoliaBytes(plainBytes)
	// 喵~防御：DPAPI 加密失败时不能把明文令牌写入磁盘喵~
	if err != nil {
		// 返回加密错误喵~
		return fmt.Errorf("保存 Lolia 登录信息失败：加密会话失败：%w", err)
	}
	// 写入加密后的会话文件，限制为当前用户读写喵~
	if err = os.WriteFile(loliaSessionPath, protectedBytes, 0600); err != nil {
		// 返回写入错误喵~
		return fmt.Errorf("保存 Lolia 登录信息失败：写入 %q 失败：%w", loliaSessionPath, err)
	}
	// 保存成功后返回 nil 喵~
	return nil
}

// loadLoliaSession 从磁盘读取并解密 Lolia 会话喵~
func loadLoliaSession() (loliaSession, error) {
	// 准备返回零值会话，读取失败时不会泄漏旧数据喵~
	var session loliaSession
	// 读取加密会话文件喵~
	protectedBytes, err := os.ReadFile(loliaSessionPath)
	// 喵~防御：文件不存在表示尚未登录，调用方应正常忽略喵~
	if errors.Is(err, os.ErrNotExist) {
		// 返回原始不存在错误供调用方区分喵~
		return session, err
	}
	// 喵~防御：其他读取错误需要报告给界面但不阻止程序启动喵~
	if err != nil {
		// 返回读取错误喵~
		return session, fmt.Errorf("读取 Lolia 登录信息失败：%w", err)
	}
	// 使用当前用户 DPAPI 解密会话喵~
	plainBytes, err := unprotectLoliaBytes(protectedBytes)
	// 喵~防御：文件被其他用户加密或损坏时不能猜测令牌喵~
	if err != nil {
		// 返回解密错误喵~
		return session, fmt.Errorf("读取 Lolia 登录信息失败：解密会话失败：%w", err)
	}
	// 反序列化解密后的会话 JSON 喵~
	if err = json.Unmarshal(plainBytes, &session); err != nil {
		// 返回解析错误喵~
		return loliaSession{}, fmt.Errorf("读取 Lolia 登录信息失败：解析会话失败：%w", err)
	}
	// 喵~防御：空访问令牌表示损坏会话，不应视为已登录喵~
	if strings.TrimSpace(session.AccessToken) == "" {
		// 返回明确的损坏会话错误喵~
		return loliaSession{}, fmt.Errorf("读取 Lolia 登录信息失败：会话缺少访问令牌")
	}
	// 返回已读取的会话喵~
	return session, nil
}

// clearLoliaSession 删除本机保存的加密会话喵~
func clearLoliaSession() error {
	// 尝试删除会话文件喵~
	err := os.Remove(loliaSessionPath)
	// 喵~防御：文件原本不存在说明已经是未登录状态喵~
	if errors.Is(err, os.ErrNotExist) {
		// 返回成功喵~
		return nil
	}
	// 喵~防御：其他删除错误需要告知调用方喵~
	if err != nil {
		// 返回删除错误喵~
		return fmt.Errorf("清除 Lolia 登录信息失败：%w", err)
	}
	// 删除成功后返回 nil 喵~
	return nil
}

// protectLoliaBytes 使用当前用户 DPAPI 加密字节数组喵~
func protectLoliaBytes(plainBytes []byte) ([]byte, error) {
	// 喵~防御：空切片没有数据指针，不能直接传给 DPAPI 喵~
	if len(plainBytes) == 0 {
		// 返回参数错误喵~
		return nil, fmt.Errorf("待加密数据为空")
	}
	// 构造 DPAPI 输入数据块喵~
	inputBlob := windows.DataBlob{Size: uint32(len(plainBytes)), Data: &plainBytes[0]}
	// 准备接收 DPAPI 分配的加密结果喵~
	var outputBlob windows.DataBlob
	// 调用 DPAPI 加密，禁用 UI 提示以避免后台操作弹窗喵~
	if err := windows.CryptProtectData(&inputBlob, nil, nil, 0, nil, windows.CRYPTPROTECT_UI_FORBIDDEN, &outputBlob); err != nil {
		// 返回加密错误喵~
		return nil, err
	}
	// 确保 DPAPI 分配的输出缓冲区被释放喵~
	defer windows.LocalFree(windows.Handle(unsafe.Pointer(outputBlob.Data)))
	// 复制出加密结果，避免调用方依赖 DPAPI 内存生命周期喵~
	protectedBytes := append([]byte(nil), unsafe.Slice(outputBlob.Data, int(outputBlob.Size))...)
	// 返回独立的加密字节切片喵~
	return protectedBytes, nil
}

// unprotectLoliaBytes 使用当前用户 DPAPI 解密字节数组喵~
func unprotectLoliaBytes(protectedBytes []byte) ([]byte, error) {
	// 喵~防御：空切片没有数据指针，不能直接传给 DPAPI 喵~
	if len(protectedBytes) == 0 {
		// 返回参数错误喵~
		return nil, fmt.Errorf("待解密数据为空")
	}
	// 构造 DPAPI 输入数据块喵~
	inputBlob := windows.DataBlob{Size: uint32(len(protectedBytes)), Data: &protectedBytes[0]}
	// 准备接收 DPAPI 分配的解密结果喵~
	var outputBlob windows.DataBlob
	// 调用 DPAPI 解密，只有当前用户可以解开自己的会话喵~
	if err := windows.CryptUnprotectData(&inputBlob, nil, nil, 0, nil, windows.CRYPTPROTECT_UI_FORBIDDEN, &outputBlob); err != nil {
		// 返回解密错误喵~
		return nil, err
	}
	// 确保 DPAPI 分配的输出缓冲区被释放喵~
	defer windows.LocalFree(windows.Handle(unsafe.Pointer(outputBlob.Data)))
	// 复制出解密结果，避免调用方依赖 DPAPI 内存生命周期喵~
	plainBytes := append([]byte(nil), unsafe.Slice(outputBlob.Data, int(outputBlob.Size))...)
	// 返回独立的明文字节切片喵~
	return plainBytes, nil
}
