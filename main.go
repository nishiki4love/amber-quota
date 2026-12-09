package main

import (
	"fmt"
	"log"
	"math"
	"slices"
	"strconv"
	"strings"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// 配额警戒阈值常量（百分比）
const (
	warningRatio  = 0.75
	criticalRatio = 0.90
)

// 琥珀金品牌色定义
var (
	amberLightAccent = s.Hex("#D97706")
	amberDarkAccent  = s.Hex("#F59E0B")
	amberSoftBg      = s.RGBA(245, 158, 11, 0.14)
	dangerSoftBg     = s.RGBA(239, 68, 68, 0.14)
	successSoftBg    = s.RGBA(34, 197, 94, 0.14)
	cardShadow       = s.BoxShadow{Y: 2, Blur: 8, Color: s.RGBA(0, 0, 0, 0.06)}
)

// quotaItem 表示单条服务配额项，其中可变用量 used 存放在独立信号中以实现局部刷新。
type quotaItem struct {
	id       int
	name     string
	category string
	unit     string
	limit    float64
	used     *ui.Signal[float64]
}

// ratio 返回当前配额使用比例，并自动追踪 used 信号。
func (q *quotaItem) ratio() float64 {
	if q.limit <= 0 {
		return 0
	}
	r := q.used.Get() / q.limit
	if r < 0 {
		return 0
	}
	if r > 1 {
		return 1
	}
	return r
}

// statusText 返回配额健康状态文案。
func (q *quotaItem) statusText() string {
	r := q.ratio()
	switch {
	case r >= criticalRatio:
		return "告急"
	case r >= warningRatio:
		return "预警"
	default:
		return "正常"
	}
}

// app 保存整个窗口的响应式状态。
type app struct {
	items      *ui.Signal[[]*quotaItem]
	nextID     int
	query      *ui.Signal[string]
	filterIdx  *ui.Signal[int] // 0: 全部, 1: 正常, 2: 预警
	themeMode  *ui.Signal[int] // 0: 跟随系统, 1: 浅色, 2: 深色
	draftName  *ui.Signal[string]
	draftLimit *ui.Signal[string]
}

// newApp 初始化演示配额数据与界面信号状态。
func newApp() *app {
	initial := []*quotaItem{
		{id: 1, name: "Claude API", category: "模型推理", unit: "k tokens", limit: 1000, used: ui.NewSignal(780.0)},
		{id: 2, name: "OpenAI GPT", category: "模型推理", unit: "k tokens", limit: 1200, used: ui.NewSignal(540.0)},
		{id: 3, name: "Gemini Pro", category: "模型推理", unit: "k tokens", limit: 800, used: ui.NewSignal(736.0)},
		{id: 4, name: "GitHub Actions", category: "持续集成", unit: "分钟", limit: 2000, used: ui.NewSignal(620.0)},
		{id: 5, name: "Cloudflare R2", category: "对象存储", unit: "GB", limit: 500, used: ui.NewSignal(195.0)},
	}
	return &app{
		items:      ui.NewSignalFunc(initial, slices.Equal),
		nextID:     len(initial) + 1,
		query:      ui.NewSignal(""),
		filterIdx:  ui.NewSignal(0),
		themeMode:  ui.NewSignal(0),
		draftName:  ui.NewSignal(""),
		draftLimit: ui.NewSignal("1000"),
	}
}

// 预编码共享样式包，降低元素挂载和更新开销。
var (
	rootStyle = s.Of(
		s.Width(s.Fill),
		s.Height(s.Fill),
		s.Background(s.Palette.Background),
		s.Padding(20, 24),
		s.Gap(16),
	)
	brandDotStyle = s.Of(
		s.Width(12),
		s.Height(12),
		s.Radius(6),
		s.Background(s.Palette.Accent),
		s.NoShrink(true),
	)
	titleStyle = s.Of(
		s.FontSize(22),
		s.FontWeight(s.Bold),
		s.TextColor(s.Palette.Text),
	)
	subtitleStyle = s.Of(
		s.FontSize(12),
		s.TextColor(s.Palette.TextMuted),
	)
	kpiCardStyle = s.Of(
		s.Grow(1),
		s.MinWidth(0),
		s.Padding(14, 16),
		s.Gap(6),
		s.Radius(12),
		s.Background(s.Palette.Surface),
		s.BorderWidth(1),
		s.BorderColor(s.Palette.Border),
		s.Shadow(cardShadow),
	)
	kpiLabelStyle = s.Of(
		s.FontSize(12),
		s.FontWeight(s.Medium),
		s.TextColor(s.Palette.TextMuted),
	)
	kpiValueStyle = s.Of(
		s.FontSize(24),
		s.FontWeight(s.Bold),
		s.FontFeatures("tnum"),
		s.TextColor(s.Palette.Text),
	)
	quotaCardStyle = s.Of(
		s.Width(s.Fill),
		s.Padding(14, 16),
		s.Gap(10),
		s.Radius(12),
		s.Background(s.Palette.Surface),
		s.BorderWidth(1),
		s.BorderColor(s.Palette.Border),
		s.Hover(s.BorderColor(s.Palette.BorderStrong)),
	)
	quotaNameStyle = s.Of(
		s.FontSize(15),
		s.FontWeight(s.Semibold),
		s.TextColor(s.Palette.Text),
	)
	quotaNumberStyle = s.Of(
		s.FontSize(13),
		s.FontWeight(s.Medium),
		s.FontFeatures("tnum"),
		s.TextColor(s.Palette.Text),
	)
	mutedSmallStyle = s.Of(
		s.FontSize(12),
		s.FontFeatures("tnum"),
		s.TextColor(s.Palette.TextMuted),
	)
	pillBaseStyle = s.Of(
		s.Padding(2, 8),
		s.Radius(999),
		s.FontSize(11),
		s.FontWeight(s.Semibold),
	)
	meterStyle = s.Of(
		s.Width(s.Fill),
		s.Height(8),
		s.Radius(4),
		s.Background(s.Palette.Border),
	)
	emptyCardStyle = s.Of(
		s.Width(s.Fill),
		s.Padding(32, 20),
		s.Align(s.Center),
		s.Justify(s.Center),
		s.Gap(10),
		s.Radius(12),
		s.Background(s.Palette.Surface),
		s.BorderWidth(1),
		s.BorderColor(s.Palette.Border),
	)
	footerPanelStyle = s.Of(
		s.Width(s.Fill),
		s.Padding(12, 16),
		s.Gap(10),
		s.Radius(12),
		s.Background(s.Palette.Surface),
		s.BorderWidth(1),
		s.BorderColor(s.Palette.Border),
	)
)

// addQuota 根据底部表单输入新增一条配额记录。
func (a *app) addQuota() {
	name := strings.TrimSpace(a.draftName.Peek())
	if name == "" {
		ui.Current().Toast("请输入服务名称后再新增配额")
		return
	}
	limitVal, err := strconv.ParseFloat(strings.TrimSpace(a.draftLimit.Peek()), 64)
	if err != nil || limitVal <= 0 {
		limitVal = 1000
	}
	item := &quotaItem{
		id:       a.nextID,
		name:     name,
		category: "自定义",
		unit:     "units",
		limit:    limitVal,
		used:     ui.NewSignal(0.0),
	}
	a.nextID++
	// 创建新切片副本再写入信号，遵守不可变切片更新原则。
	a.items.Update(func(prev []*quotaItem) []*quotaItem {
		next := make([]*quotaItem, len(prev)+1)
		copy(next, prev)
		next[len(prev)] = item
		return next
	})
	a.draftName.Set("")
	a.draftLimit.Set("1000")
	ui.Current().Toast("已新增配额项：" + name)
}

// resetAll 将全部配额项的已用量清零。
func (a *app) resetAll() {
	for _, it := range a.items.Peek() {
		it.used.Set(0)
	}
	ui.Current().Toast("已重置全部配额用量")
}

// consumeStep 模拟单条配额增加 10% 的调用消耗。
func consumeStep(it *quotaItem) {
	step := math.Round(it.limit * 0.10)
	if step < 1 {
		step = 1
	}
	it.used.Update(func(v float64) float64 {
		next := v + step
		if next > it.limit {
			return it.limit
		}
		return next
	})
}

// view 构建主窗口界面，在窗口打开时执行一次。
func (a *app) view() {
	lightTheme := ui.LightTheme().WithAccent(amberLightAccent)
	darkTheme := ui.DarkTheme().WithAccent(amberDarkAccent)

	// 监听主题模式信号，动态切换窗口浅色与深色主题。
	ui.Effect(func() {
		mode := a.themeMode.Get()
		c := ui.Current()
		switch mode {
		case 1:
			c.SetTheme(lightTheme)
		case 2:
			c.SetTheme(darkTheme)
		default:
			c.SetThemes(lightTheme, darkTheme)
		}
	})

	// 派生总配额使用率（0 到 1）。
	overallRatio := ui.NewMemo(func() float64 {
		var usedSum, limitSum float64
		for _, it := range a.items.Get() {
			usedSum += it.used.Get()
			limitSum += it.limit
		}
		if limitSum <= 0 {
			return 0
		}
		return usedSum / limitSum
	})

	// 派生总已用额度与总额度汇总文案。
	totalSummary := ui.NewMemo(func() string {
		var usedSum, limitSum float64
		for _, it := range a.items.Get() {
			usedSum += it.used.Get()
			limitSum += it.limit
		}
		return fmt.Sprintf("%.0f / %.0f", usedSum, limitSum)
	})

	// 派生剩余可用额度文案。
	remainingSummary := ui.NewMemo(func() string {
		var usedSum, limitSum float64
		for _, it := range a.items.Get() {
			usedSum += it.used.Get()
			limitSum += it.limit
		}
		rem := math.Max(0, limitSum-usedSum)
		return fmt.Sprintf("剩余 %.0f 额度", rem)
	})

	// 派生处于预警或告急状态的服务计数。
	alertCount := ui.NewMemo(func() int {
		n := 0
		for _, it := range a.items.Get() {
			if it.ratio() >= warningRatio {
				n++
			}
		}
		return n
	})

	// 派生经过关键词与状态筛选后的配额列表。
	filteredItems := ui.NewMemoFunc(func() []*quotaItem {
		kw := strings.ToLower(strings.TrimSpace(a.query.Get()))
		mode := a.filterIdx.Get()
		all := a.items.Get()
		out := make([]*quotaItem, 0, len(all))
		for _, it := range all {
			if kw != "" {
				nameMatch := strings.Contains(strings.ToLower(it.name), kw)
				catMatch := strings.Contains(strings.ToLower(it.category), kw)
				if !nameMatch && !catMatch {
					continue
				}
			}
			r := it.ratio()
			if mode == 1 && r >= warningRatio {
				continue
			}
			if mode == 2 && r < warningRatio {
				continue
			}
			out = append(out, it)
		}
		return out
	}, slices.Equal)

	hasFiltered := ui.NewMemo(func() bool {
		return len(filteredItems.Get()) > 0
	})

	ui.Column().Style(rootStyle).Children(func() {
		// 1. 顶部品牌栏与全局操作
		ui.Row().Style(s.Gap(12), s.Width(s.Fill)).Children(func() {
			ui.Column().Style(s.Gap(3)).Children(func() {
				ui.Row().Style(s.Gap(8)).Children(func() {
					ui.Box().Style(brandDotStyle)
					ui.Text("Amber Quota").Style(titleStyle)
					ui.Badge("Native UI")
				})
				ui.Text("基于 MyGo GPU 原生渲染的实时配额监控演示").Style(subtitleStyle)
			})
			ui.Spacer()
			ui.Segmented(a.themeMode, "自动", "浅色", "深色").Label("主题模式")
			ui.Button("重置全部").OnClick(a.resetAll)
		})

		// 2. 核心统计概览行
		ui.Row().Style(s.Gap(12), s.Width(s.Fill), s.Align(s.Stretch)).Children(func() {
			// 卡片 A：总体使用率
			ui.Column().Style(kpiCardStyle).Children(func() {
				ui.Text("总体配额使用率").Style(kpiLabelStyle)
				ui.Text(func() string {
					return fmt.Sprintf("%.1f%%", overallRatio.Get()*100)
				}).Style(kpiValueStyle)
				ui.Meter(overallRatio, 0, 1, &ui.MeterLevels{
					Warning:  warningRatio,
					Critical: criticalRatio,
				}).Label("总体使用率").Style(meterStyle, s.MarginTop(4))
			})

			// 卡片 B：消耗与剩余总量
			ui.Column().Style(kpiCardStyle).Children(func() {
				ui.Text("已用 / 总预算").Style(kpiLabelStyle)
				ui.Text(totalSummary).Style(kpiValueStyle)
				ui.Text(remainingSummary).Style(mutedSmallStyle)
			})

			// 卡片 C：预警服务数
			ui.Column().Style(kpiCardStyle).Children(func() {
				ui.Text("预警服务数量").Style(kpiLabelStyle)
				ui.Textf("%d 项", alertCount).Style(
					kpiValueStyle,
					s.TextColor(func() s.Color {
						if alertCount.Get() > 0 {
							return s.Palette.Warning
						}
						return s.Palette.Success
					}),
				)
				ui.Text(func() string {
					if alertCount.Get() > 0 {
						return "部分服务接近限额，请关注"
					}
					return "全部配额处于健康区间"
				}).Style(mutedSmallStyle)
			})
		})

		// 3. 搜索与状态筛选栏
		ui.Row().Style(s.Gap(12), s.Width(s.Fill)).Children(func() {
			ui.SearchField(a.query).
				Placeholder("按服务名称或分组筛选...").
				Label("搜索配额").
				Style(s.Grow(1), s.MinWidth(180))
			ui.Segmented(a.filterIdx, "全部", "正常", "预警").Label("状态筛选")
		})

		// 4. 配额卡片滚动列表
		ui.ScrollView().Style(s.Width(s.Fill), s.Grow(1), s.MinHeight(120)).Children(func() {
			ui.Column().Style(s.Width(s.Fill), s.Gap(10), s.Padding(2, 2, 8, 2)).Children(func() {
				ui.Show(hasFiltered, func() {
					ui.For(filteredItems, func(it *quotaItem) int { return it.id }, func(it *quotaItem) {
						renderQuotaCard(it)
					})
				}, func() {
					ui.Column().Style(emptyCardStyle).Children(func() {
						ui.Text("未找到匹配的配额项").Style(quotaNameStyle)
						ui.Text("可以调整搜索关键词，或切换状态筛选查看全部服务。").Style(mutedSmallStyle)
						ui.Button("清除筛选").OnClick(func() {
							a.query.Set("")
							a.filterIdx.Set(0)
						})
					})
				})
			})
		})

		// 5. 底部快捷新增配额栏
		ui.Row().Style(footerPanelStyle).Children(func() {
			ui.Text("新增监控").Style(s.FontSize(13), s.FontWeight(s.Semibold), s.NoShrink(true))
			ui.TextInput(a.draftName).
				Placeholder("输入服务名称，如 DeepSeek API").
				OnSubmit(a.addQuota).
				Label("新服务名称").
				Style(s.Grow(1), s.MinWidth(140))
			ui.TextInput(a.draftLimit).
				Placeholder("上限").
				OnSubmit(a.addQuota).
				Label("配额上限").
				Style(s.Width(96))
			ui.PrimaryButton("新增配额").OnClick(a.addQuota)
		})
	})
}

// renderQuotaCard 渲染单条服务配额卡片。
func renderQuotaCard(it *quotaItem) {
	ui.Column().Style(quotaCardStyle).Children(func() {
		// 第一行：服务名称、分组徽标、状态胶囊、数值与快捷按钮
		ui.Row().Style(s.Width(s.Fill), s.Gap(8)).Children(func() {
			ui.Text(it.name).Style(quotaNameStyle)
			ui.Badge(it.category)
			ui.Text(it.statusText).Style(
				pillBaseStyle,
				s.Background(func() s.Color {
					r := it.ratio()
					switch {
					case r >= criticalRatio:
						return dangerSoftBg
					case r >= warningRatio:
						return amberSoftBg
					default:
						return successSoftBg
					}
				}),
				s.TextColor(func() s.Color {
					r := it.ratio()
					switch {
					case r >= criticalRatio:
						return s.Palette.Danger
					case r >= warningRatio:
						return s.Palette.Warning
					default:
						return s.Palette.Success
					}
				}),
			)
			ui.Spacer()
			ui.Text(func() string {
				return fmt.Sprintf("%.0f / %.0f %s (%.0f%%)", it.used.Get(), it.limit, it.unit, it.ratio()*100)
			}).Style(quotaNumberStyle)
			ui.Button("+10%").
				Label("模拟消耗 " + it.name).
				OnClick(func() { consumeStep(it) })
			ui.Button("重置").
				Label("重置 " + it.name).
				OnClick(func() { it.used.Set(0) })
		})

		// 第二行：配额健康度仪表条
		ui.Meter(it.used, 0, it.limit, &ui.MeterLevels{
			Warning:  it.limit * warningRatio,
			Critical: it.limit * criticalRatio,
		}).Label(it.name + " 配额用量").Style(meterStyle)
	})
}

func main() {
	a := newApp()
	mygo.App.WhenReady(func() {
		mygo.NewWindow(mygo.WindowOptions{
			Title:     "Amber Quota",
			Width:     880,
			Height:    690,
			MinWidth:  680,
			MinHeight: 520,
			// 自动记住用户上次关闭窗口时的位置和尺寸。
			StateKey: "main",
			// 使用 MyGo 原生 GPU 绘图引擎构建界面。
			Content: ui.View(a.view),
		})
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
