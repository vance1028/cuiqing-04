package main

import (
	"bytes"
	"errors"
	"strings"
	"testing"

	"cuiqing/internal/errs"
)

// runCommand runs one subcommand and hands back what it printed.
func runCommand(t *testing.T, args ...string) string {
	t.Helper()
	var out bytes.Buffer
	if err := run(args, &out); err != nil {
		t.Fatalf("cuiqing %s: %v", strings.Join(args, " "), err)
	}
	return out.String()
}

func TestNoArgumentsPrintsTheUsage(t *testing.T) {
	got := runCommand(t)
	if !strings.Contains(got, "cuiqing - 蚕种冷藏催青工作台") {
		t.Errorf("the usage reads %q", got)
	}
	for _, command := range []string{"overview", "lots", "rooms", "cards", "chill",
		"schedule", "light", "layout", "climate", "sweep", "hatch", "bands",
		"varieties", "states", "worst", "serve", "version", "help"} {
		if !strings.Contains(got, command) {
			t.Errorf("the usage does not mention %q", command)
		}
	}
}

func TestVersionAndHelp(t *testing.T) {
	if got := runCommand(t, "version"); !strings.Contains(got, "cuiqing 0.6.0") {
		t.Errorf("version printed %q", got)
	}
	for _, flag := range []string{"help", "-h", "--help"} {
		if got := runCommand(t, flag); !strings.Contains(got, "usage: cuiqing") {
			t.Errorf("%s printed %q", flag, got)
		}
	}
}

func TestUnknownCommand(t *testing.T) {
	var out bytes.Buffer
	err := run([]string{"nope"}, &out)
	if err == nil {
		t.Fatal("an unknown command was accepted")
	}
	if !errors.Is(err, errs.BadRequest) {
		t.Errorf("an unknown command failed with %v", err)
	}
	if got := exitCode(err); got != 2 {
		t.Errorf("an unknown command exits %d, want 2", got)
	}
	if !strings.Contains(out.String(), "usage: cuiqing") {
		t.Errorf("an unknown command printed %q", out.String())
	}
}

func TestOverviewCommand(t *testing.T) {
	got := runCommand(t, "overview")
	for _, want := range []string{
		"蚕种 10 批，208 张，5200000 卵，品种 3 个",
		"冷藏 2 批（20%），催青 3 批，转青 1 批，孵化 2 批，淘汰 1 批",
		"浸酸 4 批，冷藏合格 6 批",
		"房间 6 间（冷库 2，催青室 4），蚕种框 12/136（8%）",
		"传感器失联 1 间，越限 2 间，平均孵化率 93%",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("the overview does not contain %q:\n%s", want, got)
		}
	}
}

func TestLotsCommand(t *testing.T) {
	got := runCommand(t, "lots")
	lines := strings.Split(strings.TrimSpace(got), "\n")
	if len(lines) != 11 {
		t.Fatalf("%d line(s), want 11:\n%s", len(lines), got)
	}
	if !strings.HasPrefix(lines[0], "CQ-0001 一号批") {
		t.Errorf("the first line reads %q", lines[0])
	}
	if !strings.Contains(lines[0], "未浸酸") {
		t.Errorf("the first line does not say the lot was never bathed: %q", lines[0])
	}
	if !strings.Contains(lines[1], "浸酸 5 分钟") {
		t.Errorf("the second line does not show the bath: %q", lines[1])
	}
	if lines[10] != "合计 10 批" {
		t.Errorf("the last line reads %q", lines[10])
	}
}

func TestRoomsCommand(t *testing.T) {
	got := runCommand(t, "rooms")
	for _, want := range []string{
		"CQ-C1 一号冷库 冷库 蚕种 2 批 70 张 框 4/40（10%）覆盖 70 张",
		"CQ-F1 一号催青室 催青室 蚕种 2 批 30 张 框 3/24（12%）覆盖 30 张",
		"CQ-F4 四号催青室 催青室 蚕种 0 批 0 张 框 0/12（0%）覆盖 0 张",
		"合计 6 间",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("the room report does not contain %q:\n%s", want, got)
		}
	}
}

func TestChillCommand(t *testing.T) {
	got := runCommand(t, "chill")
	for _, want := range []string{
		"CQ-0001 45 天 3.2℃ 冷藏合格 45 天",
		"CQ-0002 20 天 3.0℃ 冷藏不足，还差 10 天",
		"CQ-0007 130 天 3.0℃ 冷藏超期 10 天",
		"CQ-0008 40 天 7.2℃ 冷藏温度越限 7.2℃",
		"合计 10 批：合格 6，不足 2，超期 1，越温 1，累计 523 天",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("the chill report does not contain %q:\n%s", want, got)
		}
	}
}

func TestScheduleCommand(t *testing.T) {
	got := runCommand(t, "schedule")
	lines := strings.Split(strings.TrimSpace(got), "\n")
	if len(lines) != 14 {
		t.Fatalf("%d line(s), want 14:\n%s", len(lines), got)
	}
	for _, want := range []string{
		"第 -2 日 预备 22.5℃ 湿度 78% 第 2 层 明 18 小时",
		"第 -1 日 预备 22.5℃ 湿度 78% 第 3 层 明 18 小时",
		"第 1 日 前期 22.8℃ 湿度 80% 第 2 层 明 18 小时",
		"第 6 日 后期 25.2℃ 湿度 82% 第 1 层 明 18 小时",
		"第 11 日 转青 25.8℃ 湿度 84% 第 3 层 明 18 小时",
		"合计 13 日",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("the schedule does not contain %q:\n%s", want, got)
		}
	}
}

func TestLightCommand(t *testing.T) {
	cases := []struct {
		hour string
		want string
	}{
		{"0", "第 0 小时（当日第 0 小时）明"},
		{"20", "第 20 小时（当日第 20 小时）暗"},
		{"-3", "第 -3 小时（当日第 21 小时）暗"},
		{"-24", "第 -24 小时（当日第 0 小时）明"},
		{"-48", "第 -48 小时（当日第 0 小时）明"},
	}
	for _, tc := range cases {
		got := runCommand(t, "light", "-hour", tc.hour)
		if !strings.Contains(got, tc.want) {
			t.Errorf("light -hour %s printed %q, want %q", tc.hour, got, tc.want)
		}
		if !strings.Contains(got, "一昼夜 24 小时：明 18 小时，暗 6 小时") {
			t.Errorf("light -hour %s does not print the lighting day: %q", tc.hour, got)
		}
	}

	var out bytes.Buffer
	if err := run([]string{"light", "-hour", "-49"}, &out); err == nil {
		t.Error("an hour before the preparation was accepted")
	}
	if err := run([]string{"light", "-hour", "264"}, &out); err == nil {
		t.Error("an hour past the schedule was accepted")
	}
}

func TestLayoutCommand(t *testing.T) {
	got := runCommand(t, "layout", "-room", "CQ-C1")
	for _, want := range []string{
		"CQ-C1 一号冷库 每框 20 张，共 40 框",
		"第 1 框 CQ-0001 20 张 第 1 层",
		"第 4 框 CQ-0002 15 张 第 1 层",
		"蚕种 2 批 70 张，装框 4 个覆盖 70 张，缺 0 张",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("the layout does not contain %q:\n%s", want, got)
		}
	}

	empty := runCommand(t, "layout", "-room", "CQ-F4")
	if !strings.Contains(empty, "蚕种 0 批 0 张，装框 0 个覆盖 0 张，缺 0 张") {
		t.Errorf("the layout of an empty room reads %q", empty)
	}

	var out bytes.Buffer
	if err := run([]string{"layout", "-room", "CQ-R9"}, &out); err == nil {
		t.Error("a room that does not exist was laid out")
	}
}

func TestClimateCommand(t *testing.T) {
	got := runCommand(t, "climate")
	for _, want := range []string{
		"CQ-C1 一号冷库 3.2℃ 湿度 60%（2 次尝试）",
		"CQ-C2 二号冷库 读数失败 TEMP_OUT_OF_BAND（2 次尝试）",
		"CQ-F1 一号催青室 22.8℃ 湿度 80%（1 次尝试）",
		"CQ-F2 二号催青室 读数失败 HUMIDITY_OUT_OF_BAND（1 次尝试）",
		"CQ-F3 三号催青室 读数失败 SENSOR_GONE（1 次尝试）",
		"合计 6 间",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("the climate does not contain %q:\n%s", want, got)
		}
	}
}

func TestSweepCommand(t *testing.T) {
	got := runCommand(t, "sweep")
	for _, want := range []string{
		"CQ-C1 一号冷库 3.2℃ 湿度 60% 偏差 0 蚕种 2 批 70 张 达标",
		"CQ-C2 二号冷库 失败 TEMP_OUT_OF_BAND",
		"CQ-F1 一号催青室 22.8℃ 湿度 80% 偏差 -24 蚕种 2 批 30 张 越限",
		"CQ-F4 四号催青室 空置，跳过",
		"巡检 5 间，跳过 1 间，失败 3 间，越限 4 间，蚕种 7 批 151 张",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("the sweep does not contain %q:\n%s", want, got)
		}
	}
}

func TestHatchCommand(t *testing.T) {
	got := runCommand(t, "hatch")
	for _, want := range []string{
		"CQ-0006 六号批 秋丰×白玉 15 张 孵化 96%（good）转青 97% 360000 头",
		"CQ-0007 七号批 春蕾×镇珠 20 张 孵化 91%（fair）转青 92% 455000 头",
		"合计 2 批 35 张 875000 卵，孵出 815000 头，平均 93%，优 1，差 0",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("the hatch report does not contain %q:\n%s", want, got)
		}
	}
}

func TestBandsAndVarietiesAndStatesCommands(t *testing.T) {
	bands := runCommand(t, "bands")
	for _, want := range []string{"good 优 1 批 15 张", "fair 良 1 批 20 张", "poor 差 0 批 0 张"} {
		if !strings.Contains(bands, want) {
			t.Errorf("the bands do not contain %q:\n%s", want, bands)
		}
	}

	varieties := runCommand(t, "varieties")
	for _, want := range []string{
		"春蕾×镇珠 3 批 78 张 浸酸 0 批 孵化 1 批",
		"秋丰×白玉 4 批 65 张 浸酸 3 批 孵化 1 批",
		"菁松×皓月 3 批 65 张 浸酸 1 批 孵化 0 批",
		"春蕾×镇珠 平均孵化 91% 最好 CQ-0007",
		"秋丰×白玉 平均孵化 96% 最好 CQ-0006",
	} {
		if !strings.Contains(varieties, want) {
			t.Errorf("the varieties do not contain %q:\n%s", want, varieties)
		}
	}

	states := runCommand(t, "states")
	for _, want := range []string{
		"stored 入库 1 批 22 张",
		"chilled 冷藏 2 批 70 张",
		"forcing 催青 3 批 46 张",
		"greened 转青 1 批 25 张",
		"hatched 孵化 2 批 35 张",
		"scrapped 淘汰 1 批 10 张",
	} {
		if !strings.Contains(states, want) {
			t.Errorf("the states do not contain %q:\n%s", want, states)
		}
	}
}

func TestWorstCommand(t *testing.T) {
	got := runCommand(t, "worst")
	if !strings.Contains(got, "CQ-0007 七号批 孵化 91%（fair）") {
		t.Errorf("the worst report reads %q", got)
	}
	if !strings.Contains(got, "合计 1 批低于 95%") {
		t.Errorf("the worst report does not sum up: %q", got)
	}
}

func TestCardsCommand(t *testing.T) {
	got := runCommand(t, "cards")
	for _, want := range []string{
		"CQ-0001 一号批 春蕾×镇珠 40 张 冷藏",
		"    未浸酸",
		"    冷藏合格 45 天",
		"    浸酸 6 分钟，比重 1.092，47.8℃",
		"    催青第 7 日 后期 第 2 层 余 4 日 63%",
		"    孵化 96%（good）转青 97%",
		"合计 10 张卡",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("the cards do not contain %q:\n%s", want, got)
		}
	}
}

func TestNewAppLoadsTheDemoSet(t *testing.T) {
	var out bytes.Buffer
	app, err := newApp(&out)
	if err != nil {
		t.Fatalf("build the app: %v", err)
	}
	overview, err := app.report.Overview()
	if err != nil {
		t.Fatalf("the overview: %v", err)
	}
	if overview.Lots != 10 || overview.Rooms != 6 {
		t.Errorf("the app loaded %d lot(s) and %d room(s)", overview.Lots, overview.Rooms)
	}
	if app.handler(nil) == nil {
		t.Error("the app has no HTTP handler")
	}
}

func TestExitCodes(t *testing.T) {
	cases := []struct {
		err  error
		want int
	}{
		{nil, 0},
		{errs.New(errs.CodeShedBusy, "x"), 4},
		{errs.New(errs.CodeCancelled, "x"), 3},
		{errs.New(errs.CodeBadRequest, "x"), 2},
		{errs.New(errs.CodeLotNotFound, "x"), 1},
		{errors.New("plain"), 1},
	}
	for _, tc := range cases {
		if got := exitCode(tc.err); got != tc.want {
			t.Errorf("exitCode(%v) = %d, want %d", tc.err, got, tc.want)
		}
	}
}

func TestServeRefusesABadFlag(t *testing.T) {
	var out bytes.Buffer
	app, err := newApp(&out)
	if err != nil {
		t.Fatalf("build the app: %v", err)
	}
	if err := app.serve([]string{"-nope"}); err == nil {
		t.Error("a flag the serve command does not know was accepted")
	}
}
