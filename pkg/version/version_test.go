package version

import "testing"

// TestFullNumber 验证 frpmgr 基底版本与 Lolia 自有版本号按约定拼接喵~
func TestFullNumber(t *testing.T) {
	// 保存原值，测试结束后恢复喵~
	originalNumber, originalLoliaVersion := Number, LoliaVersion
	// 测试结束后恢复包级变量，避免影响其他测试喵~
	t.Cleanup(func() {
		// 恢复基底版本号喵~
		Number = originalNumber
		// 恢复 Lolia 自有版本号喵~
		LoliaVersion = originalLoliaVersion
	})
	// 使用固定的基底与自有版本验证拼接格式喵~
	Number = "1.28.0"
	// 使用当前约定的自有版本样例喵~
	LoliaVersion = "0.1.0"
	// 完整版本号应为 frpmgr 基底版本加 Lolia 自有版本喵~
	if got := FullNumber(); got != "1.28.0-lolia.0.1.0" {
		// 拼接格式错误会影响界面显示和 Release tag 匹配喵~
		t.Fatalf("FullNumber() = %q，期望 %q", got, "1.28.0-lolia.0.1.0")
	}
}
