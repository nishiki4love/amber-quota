package main

import (
	"image/png"
	"os"
	"path/filepath"
	"testing"

	"github.com/egoist/mygo/ui"
)

// TestAmberQuotaView 在无窗口环境下验证核心交互流程，并确保没有未追踪信号或静态副作用。
func TestAmberQuotaView(t *testing.T) {
	a := newApp()
	tt := ui.NewTester(a.view, 880, 690)

	// 验证初始界面渲染包含标题与示例配额项。
	if !tt.HasText("Amber Quota") {
		t.Fatalf("未找到应用标题，当前文本：%q", tt.Texts())
	}
	if !tt.HasText("Claude API") || !tt.HasText("Gemini Pro") {
		t.Fatalf("未渲染初始配额项，当前文本：%q", tt.Texts())
	}

	// 验证点击单条配额的模拟消耗按钮会更新对应信号与展示。
	before := a.items.Peek()[0].used.Peek()
	if err := tt.Click("模拟消耗 Claude API"); err != nil {
		t.Fatalf("点击模拟消耗按钮失败：%v", err)
	}
	after := a.items.Peek()[0].used.Peek()
	if after <= before {
		t.Errorf("模拟消耗后用量未增加：before=%.0f after=%.0f", before, after)
	}

	// 验证点击单条重置按钮会归零用量。
	if err := tt.Click("重置 Claude API"); err != nil {
		t.Fatalf("点击重置按钮失败：%v", err)
	}
	if got := a.items.Peek()[0].used.Peek(); got != 0 {
		t.Errorf("重置后 Claude API 用量应为 0，实际为 %.0f", got)
	}

	// 验证筛选状态为「预警」时隐藏正常项、保留告急项。
	if err := tt.Click("预警"); err != nil {
		t.Fatalf("切换预警筛选失败：%v", err)
	}
	if !tt.HasText("Gemini Pro") {
		t.Errorf("预警筛选下应显示 Gemini Pro，当前文本：%q", tt.Texts())
	}
	if tt.HasText("GitHub Actions") {
		t.Errorf("预警筛选下不应显示正常的 GitHub Actions")
	}

	// 验证搜索无结果时展示空状态，点击「清除筛选」后恢复列表。
	if err := tt.Click("搜索配额"); err != nil {
		t.Fatalf("聚焦搜索框失败：%v", err)
	}
	tt.Type("NotExistService")
	if !tt.HasText("未找到匹配的配额项") {
		t.Errorf("无匹配结果时应显示空状态提示，当前文本：%q", tt.Texts())
	}
	if err := tt.Click("清除筛选"); err != nil {
		t.Fatalf("点击清除筛选按钮失败：%v", err)
	}
	if !tt.HasText("GitHub Actions") {
		t.Errorf("清除筛选后应恢复显示全部配额项")
	}

	// 验证底部新增配额项流程。
	if err := tt.Click("新服务名称"); err != nil {
		t.Fatalf("聚焦新服务名称输入框失败：%v", err)
	}
	tt.Type("DeepSeek API")
	if err := tt.Click("新增配额"); err != nil {
		t.Fatalf("点击新增配额按钮失败：%v", err)
	}
	if len(a.items.Peek()) != 6 || !tt.HasText("DeepSeek API") {
		t.Errorf("新增配额项未生效，当前总数=%d", len(a.items.Peek()))
	}

	// 验证点击「重置全部」后，所有服务均归零且预警数为 0。
	if err := tt.Click("重置全部"); err != nil {
		t.Fatalf("点击重置全部失败：%v", err)
	}
	for _, it := range a.items.Peek() {
		if it.used.Peek() != 0 {
			t.Errorf("重置全部后 %s 用量应为 0，实际为 %.0f", it.name, it.used.Peek())
		}
	}
	if !tt.HasText("0 项") {
		t.Errorf("重置全部后预警服务数应为 0 项，当前文本：%q", tt.Texts())
	}

	// 验证主题切换按钮可用。
	if err := tt.Click("深色"); err != nil {
		t.Fatalf("切换深色主题失败：%v", err)
	}
	if a.themeMode.Peek() != 2 {
		t.Errorf("深色主题模式信号应为 2，实际为 %d", a.themeMode.Peek())
	}

	// 严格检查 MyGo 1.0 响应式规范。
	if u := tt.Untracked(); len(u) > 0 {
		t.Errorf("存在绑定之外读取的信号：%v", u)
	}
	if se := tt.StaticEffects(); len(se) > 0 {
		t.Errorf("存在未读取任何信号的静态 Effect/Watch：%v", se)
	}

	// 可选：指定 AMBER_PREVIEW_DIR 时导出浅色与深色 2x 渲染图以便视觉验收。
	if dir := os.Getenv("AMBER_PREVIEW_DIR"); dir != "" {
		savePreview := func(name string, dark bool) {
			pa := newApp()
			pt := ui.NewTester(pa.view, 880, 690)
			pt.SetScale(2)
			pt.SetDark(dark)
			pt.Frame()
			f, err := os.Create(filepath.Join(dir, name))
			if err != nil {
				t.Fatalf("创建预览图失败：%v", err)
			}
			defer f.Close()
			if err := png.Encode(f, pt.Image()); err != nil {
				t.Fatalf("编码预览图失败：%v", err)
			}
		}
		savePreview("light.png", false)
		savePreview("dark.png", true)
	}
}
