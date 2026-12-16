// Command screenshots renders the real workspace view into docs/images.
// It uses the headless tester, so the frames are the window's own, not a
// recording of a screen.
package main

import (
	"context"
	"flag"
	"image/png"
	"log"
	"net"
	"os"
	"path/filepath"
	"strconv"
	"time"

	myui "github.com/egoist/mygo/ui"

	"github.com/gythialy/iecscope/internal/dataset"
	"github.com/gythialy/iecscope/internal/instance"
	"github.com/gythialy/iecscope/internal/ledger"
	"github.com/gythialy/iecscope/internal/session"
	"github.com/gythialy/iecscope/ui"
)

// frame is one decodable 104 I frame: APCI, ASDU header, one information object.
// The type and COT decide which object it is; the last octet is its value.
func frame(typ, cot byte, ioa uint32, value byte) []byte {
	return []byte{
		0x68, 0x0E, 0x00, 0x00, 0x00, 0x00,
		typ, 0x01, cot, 0x00, 0x01, 0x00,
		byte(ioa), byte(ioa >> 8), byte(ioa >> 16), value,
	}
}

func sample(rows *ledger.Buffer) {
	at := time.Date(2026, 12, 2, 10, 24, 31, 0, time.UTC)
	add := func(dir ledger.Dir, typ, cot byte, ioa uint32, cause, summary string) {
		rows.Append(ledger.Row{
			Seq: uint64(rows.Len() + 1), At: at, Dir: dir, Path: "1",
			Type: typeName(typ), Cause: cause, CA: "1", IOA: strconv.FormatUint(uint64(ioa), 10),
			Length: 14, Summary: summary, Raw: frame(typ, cot, ioa, 1),
		})
		at = at.Add(37 * time.Millisecond)
	}
	add(ledger.Tx, 45, 6, 5001, "激活 · 6", "选中 · 合")
	add(ledger.Rx, 45, 7, 5001, "确认 · 7", "选中确认")
	add(ledger.Tx, 45, 6, 5001, "激活 · 6", "执行 · 合")
	add(ledger.Rx, 45, 7, 5001, "确认 · 7", "执行确认")
	add(ledger.Tx, 100, 6, 0, "激活 · 6", "站总召 QOI=20")
	add(ledger.Rx, 100, 7, 0, "确认 · 7", "ACT_CON")
	add(ledger.Rx, 1, 20, 1001, "总召 · 20", "合")
	add(ledger.Rx, 1, 20, 1002, "总召 · 20", "分")
	add(ledger.Rx, 1, 20, 1003, "总召 · 20", "合")
	add(ledger.Tx, 103, 6, 0, "激活 · 6", "时钟同步请求")
	add(ledger.Rx, 103, 7, 0, "确认 · 7", "站端回显 10:24:31.7")
	add(ledger.Rx, 1, 3, 5001, "突发 · 3", "合 · 10:24:31.4")
}

// demoDataset is a small device description with one block per category: the
// rows the objects and overview boards draw. Values are the ones the boards
// show, so a comparison is about layout rather than about fixtures.
func demoDataset() dataset.Dataset {
	block := func(t dataset.TypeID, from uint32, points []dataset.Point) dataset.Block {
		return dataset.Block{Type: t, From: from, To: from + uint32(len(points)) - 1, Points: points}
	}
	return dataset.Dataset{
		Name: "装置 A",
		Blocks: map[dataset.Category][]dataset.Block{
			dataset.AI: {block(dataset.TypeMMENA1, 2001, []dataset.Point{
				{IOA: 2001, Name: "母线与电压", Value: "10.5"},
				{IOA: 2002, Name: "母线电流", Value: "12.48"},
				{IOA: 2003, Name: "有功功率", Value: "0"},
				{IOA: 2004, Name: "无功功率", Value: "-1"},
				{IOA: 2005, Name: "功率因数", Value: "0.98"},
			})},
			dataset.AO: {block(dataset.TypeCSENA1, 2501, []dataset.Point{
				{IOA: 2501, Name: "目标值", Value: "0"},
				{IOA: 2502, Name: "调节输出", Value: "0"},
			})},
			dataset.DI: {block(dataset.TypeMSPNA1, 1001, []dataset.Point{
				{IOA: 1001, Name: "断路器合位", Value: "合"},
				{IOA: 1002, Name: "隔离开关", Value: "分"},
				{IOA: 1003, Name: "接地刀闸", Value: "分"},
				{IOA: 1004, Name: "保护动作", Value: "分"},
				{IOA: 1005, Name: "弹簧储能", Value: "合"},
				{IOA: 1006, Name: "就地位置", Value: "分"},
			})},
			dataset.DO: {block(dataset.TypeCSCNA1, 5001, []dataset.Point{
				{IOA: 5001, Name: "断路器遥控", Value: "分"},
				{IOA: 5002, Name: "隔离开关遥控", Value: "分"},
			})},
		},
	}
}

func typeName(typ byte) string {
	switch typ {
	case 1:
		return "M_SP_NA_1"
	case 45:
		return "C_SC_NA_1"
	case 100:
		return "C_IC_NA_1"
	case 103:
		return "C_CS_NA_1"
	}
	return "0x" + string("0123456789ABCDEF"[typ>>4]) + string("0123456789ABCDEF"[typ&0x0f])
}

func main() {
	out := flag.String("out", "docs/images", "directory for the PNGs")
	flag.Parse()
	if err := os.MkdirAll(*out, 0o755); err != nil {
		log.Fatal(err)
	}

	for _, shot := range []struct {
		name string
		dark bool
	}{{"workspace-light", false}, {"workspace-dark", true}} {
		rows := ledger.New(ledger.DefaultCapacity)
		sess := session.New(rows)
		sess.SetParams(session.DefaultParams())
		sample(rows)

		app := ui.New(rows, sess, nil, instance.NewManager("", instance.DefaultCeiling))
		app.SeedSystemLanguage()
		app.Workspace()
		// The workspace board is the telegram ledger: select it explicitly
		// (entering now lands on 概览, batch C1), or the row click below
		// finds no ledger rows to select.
		app.SelectView(1)
		app.Dark.Set(shot.dark)
		tt := myui.NewTester(app.View, 1440, 900)
		tt.SetLocale("zh")
		tt.Frame()
		// Select a middle frame so the inspector has something to show.
		if err := tt.Click("10:24:31.074"); err != nil {
			log.Fatalf("%s: select a row: %v", shot.name, err)
		}
		tt.Frame()

		path := filepath.Join(*out, shot.name+".png")
		f, err := os.Create(path)
		if err != nil {
			log.Fatal(err)
		}
		if err := png.Encode(f, tt.Image()); err != nil {
			log.Fatal(err)
		}
		if err := f.Close(); err != nil {
			log.Fatal(err)
		}
	}

	// The five views, in the canvas's order. 对象 is the one this pass changed:
	// it grew the 名称 column (F5.1), so its screenshot is the evidence.
	for _, v := range []struct {
		idx  int
		name string
	}{{0, "overview"}, {1, "telegrams"}, {2, "objects"}, {3, "commands"}, {4, "files"}} {
		rows := ledger.New(ledger.DefaultCapacity)
		sess := session.New(rows)
		sess.SetParams(session.DefaultParams())
		mgr := instance.NewManager("", instance.DefaultCeiling)
		app := ui.New(rows, sess, nil, mgr)
		app.SeedSystemLanguage()
		app.Workspace()
		app.SelectView(v.idx)
		tt := myui.NewTester(app.View, 1440, 900)
		tt.SetLocale("zh")
		tt.Frame()
		path := filepath.Join(*out, "view-"+v.name+".png")
		f, err := os.Create(path)
		if err != nil {
			log.Fatal(err)
		}
		if err := png.Encode(f, tt.Image()); err != nil {
			log.Fatal(err)
		}
		if err := f.Close(); err != nil {
			log.Fatal(err)
		}
	}

	// The settings window: five panes, both themes. It is the canvas's
	// "独立窗口" and the one screen whose five panes must all be photographed —
	// a pane nobody photographed is a pane nobody looked at.
	for _, dark := range []bool{false, true} {
		for i, name := range []string{"network", "data", "records", "appearance", "agent"} {
			rows := ledger.New(ledger.DefaultCapacity)
			sess := session.New(rows)
			sess.SetParams(session.DefaultParams())
			app := ui.New(rows, sess, nil, instance.NewManager("", instance.DefaultCeiling))
			app.SeedSystemLanguage()
			app.Workspace()
			app.Dark.Set(dark)
			app.OpenSettings()
			app.SelectSettingsTab(i)
			tt := myui.NewTester(app.View, 1440, 900)
			tt.SetLocale("zh")
			tt.Frame()
			theme := "light"
			if dark {
				theme = "dark"
			}
			path := filepath.Join(*out, "settings-"+name+"-"+theme+".png")
			f, err := os.Create(path)
			if err != nil {
				log.Fatal(err)
			}
			if err := png.Encode(f, tt.Image()); err != nil {
				log.Fatal(err)
			}
			if err := f.Close(); err != nil {
				log.Fatal(err)
			}
		}
	}

	// The instance list and the wizard, drawn by the same headless tester. The
	// instances are real: two listeners on free ports, so the rows show the
	// states the app actually reaches rather than a hand-set string.
	// Two probes are held open at once so they cannot hand out the same port,
	// then released just before the manager binds: a port that was free a
	// moment ago is the best a screenshot tool can promise.
	holdPort := func() (net.Listener, int) {
		l, err := net.Listen("tcp", "0.0.0.0:0")
		if err != nil {
			log.Fatal(err)
		}
		return l, l.Addr().(*net.TCPAddr).Port
	}

	// One data directory per shoot: a manager that reloads the previous run's
	// instances refuses the same names on the second call, so a second shoot in
	// the same process (or a re-run without cleaning) died with "name is taken".
	shootDir := func(n int) string {
		return filepath.Join(os.TempDir(), "iecscope-shots", strconv.Itoa(os.Getpid())+"-"+strconv.Itoa(n))
	}
	shoots := 0
	seededRTU2Port := 0
	seeded := func() *instance.Manager {
		shoots++
		mgr := instance.NewManager(shootDir(shoots), instance.DefaultCeiling)
		l2, p2 := holdPort()
		// The failure scene needs the held port's number to type it back into
		// the wizard; the manager does not hand its rows to the drive closure.
		seededRTU2Port = p2
		l3, p3 := holdPort()
		spec := instance.Spec{Name: "RTU-2", Role: instance.Slave, Proto: instance.Proto104, Port: p2, CA: 1}
		// A station with a real point table: the objects view is a table, and a
		// screenshot of an empty table cannot be compared with a board that draws
		// rows.
		if err := instance.Import(&spec, demoDataset()); err != nil {
			log.Fatal(err)
		}
		first, err := mgr.Create(spec)
		if err != nil {
			log.Fatal(err)
		}
		second, err := mgr.Create(instance.Spec{Name: "RTU-3", Role: instance.Slave, Proto: instance.Proto104, Port: p3, CA: 1})
		if err != nil {
			log.Fatal(err)
		}
		_ = l2.Close()
		_ = l3.Close()
		if _, err := mgr.Create(instance.Spec{Name: "RTU-1", Role: instance.Master, Proto: instance.Proto104, Host: "127.0.0.1", Port: 1, CA: 1}); err != nil {
			log.Fatal(err)
		}
		if _, err := mgr.Create(instance.Spec{Name: "SITE-A", Role: instance.Master, Proto: instance.Proto101, Device: "/dev/tty.usbserial-1420", Baud: 9600, LinkAddr: 1, CA: 1}); err != nil {
			log.Fatal(err)
		}
		for _, inst := range []*instance.Instance{first, second} {
			if err := mgr.Start(context.Background(), inst.ID); err != nil {
				log.Fatal(err)
			}
		}
		return mgr
	}

	// shoot builds one app and hands the same instance to drive, so a caller that
	// needs to name a surface calls app.Show on the app the tester is drawing.
	shootAppSize := func(name string, dark bool, width, height float32, drive func(app *ui.App, tt *myui.Tester)) {
		rows := ledger.New(ledger.DefaultCapacity)
		sess := session.New(rows)
		sess.SetParams(session.DefaultParams())
		sample(rows)
		mgr := seeded()
		defer func() { _ = mgr.Close() }()

		app := ui.New(rows, sess, nil, mgr)
		app.SeedSystemLanguage()
		app.Dark.Set(dark)
		tt := myui.NewTester(app.View, width, height)
		tt.SetLocale("zh")
		tt.Frame()
		if drive != nil {
			drive(app, tt)
		}
		path := filepath.Join(*out, name+".png")
		f, err := os.Create(path)
		if err != nil {
			log.Fatal(err)
		}
		if err := png.Encode(f, tt.Image()); err != nil {
			log.Fatal(err)
		}
		if err := f.Close(); err != nil {
			log.Fatal(err)
		}
	}

	shootApp := func(name string, dark bool, drive func(app *ui.App, tt *myui.Tester)) {
		shootAppSize(name, dark, 1440, 900, drive)
	}

	// shoot keeps the click-driven callers simple: it wraps shootApp with a
	// drive that only needs the tester.
	shoot := func(name string, dark bool, drive func(*myui.Tester)) {
		shootApp(name, dark, func(_ *ui.App, tt *myui.Tester) {
			if drive != nil {
				drive(tt)
			}
		})
	}

	steps := func(labels ...string) func(*myui.Tester) {
		return func(tt *myui.Tester) {
			for _, label := range labels {
				if err := tt.Click(label); err != nil {
					log.Fatalf("click %q: %v", label, err)
				}
				tt.Frame()
			}
		}
	}

	// Interaction helpers for the scenes the plain click list cannot spell:
	// segmented radios are found by role, fields by accessible name, and a
	// scene that does not reach its state fails here rather than photographing
	// the wrong surface quietly.
	clickRole := func(tt *myui.Tester, role myui.AccessRole, name string) {
		info, ok := tt.AccessByRole(role, name)
		if !ok {
			log.Fatalf("no %v named %q:\n%s", role, name, tt.Texts())
		}
		tt.ClickAt(info.Bounds.Center())
		tt.Frame()
	}
	typeField := func(tt *myui.Tester, name, text string) {
		info, ok := tt.AccessByRole(myui.RoleTextField, name)
		if !ok {
			log.Fatalf("no field named %q:\n%s", name, tt.Texts())
		}
		tt.ClickAt(info.Bounds.Center())
		tt.Frame()
		tt.Key(myui.Cmd, myui.KeyA)
		tt.Key(0, myui.KeyBackspace)
		tt.Type(text)
		tt.Frame()
	}
	requireText := func(tt *myui.Tester, want string) {
		if !tt.HasText(want) {
			log.Fatalf("scene does not read %q:\n%s", want, tt.Texts())
		}
	}
	openNamed := func(name string, show func(*ui.App)) func(*ui.App, *myui.Tester) {
		return func(app *ui.App, tt *myui.Tester) {
			// The sidebar row is the leftmost control carrying the name:
			// selecting by that bound avoids the workspace breadcrumb and
			// any later table cell with the same words.
			var info myui.AccessInfo
			found := false
			for _, ai := range tt.AccessAll() {
				if ai.Name == name && ai.Bounds.X < 240 && ai.Bounds.W > 0 {
					info, found = ai, true
					break
				}
			}
			if !found {
				log.Fatalf("no sidebar instance named %q:\n%s", name, tt.Texts())
			}
			tt.ClickAt(info.Bounds.Center())
			tt.Frame()
			if show != nil {
				show(app)
				tt.Frame()
			}
		}
	}

	// The instance list, both themes. Show is explicit: the window's default
	// screen is the workspace, and a shot that relied on the default would
	// photograph the wrong surface.
	list := func(app *ui.App, tt *myui.Tester) {
		if err := app.Show("instances", ""); err != nil {
			log.Fatalf("instances: %v", err)
		}
		tt.Frame()
	}
	shootApp("instances-light", false, list)
	shootApp("instances-dark", true, list)
	// The wizard in both themes: the contract draws every step twice, so a step
	// that only renders in light is half-checked.
	for _, dark := range []bool{false, true} {
		theme := "light"
		if dark {
			theme = "dark"
		}
		shoot("wizard-1-"+theme, dark, steps("新建实例"))
		shoot("wizard-2-"+theme, dark, steps("新建实例", "下一步"))
		shoot("wizard-3-"+theme, dark, steps("新建实例", "下一步", "下一步"))
	}

	// Every screen the contract draws. A board with no frame here is a designed
	// screen nobody has looked at since it was drawn, which is how the workspace
	// shipped with a panel rail the design never had.
	//
	// The instance is opened by clicking its sidebar row rather than by reaching
	// into the app: the row's press is the path a user takes, and a screenshot
	// that bypasses it can show a state the user cannot reach.
	open := func(index int, clicks ...string) func(*ui.App, *myui.Tester) {
		return func(app *ui.App, tt *myui.Tester) {
			if err := tt.Click("RTU-2"); err != nil {
				log.Fatalf("open RTU-2: %v", err)
			}
			tt.Frame()
			app.SelectView(index)
			tt.Frame()
			for _, c := range clicks {
				if err := tt.Click(c); err != nil {
					log.Fatalf("click %q: %v", c, err)
				}
				tt.Frame()
			}
		}
	}
	for _, s := range []struct {
		name  string
		dark  bool
		drive func(*ui.App, *myui.Tester)
	}{
		{"overview", false, open(0)},
		{"overview-edit", false, open(0, "修改")},
		{"instance-settings", false, open(0, "修改")},
		{"telegrams", false, open(1)},
		{"objects", false, open(2, "点位 2003")},
		{"commands", false, open(3)},
		{"files", false, open(4)},
		{"workspace-dark", true, open(3)},
		{"sidebar-menus", false, func(app *ui.App, tt *myui.Tester) {
			if err := tt.RightClick("RTU-2"); err != nil {
				log.Fatalf("right click RTU-2: %v", err)
			}
			tt.Frame()
		}},
		{"detail", false, func(app *ui.App, tt *myui.Tester) {
			if err := app.Show("workspace", "detail"); err != nil {
				log.Fatalf("detail: %v", err)
			}
			tt.Frame()
		}},
		{"simulation", false, func(app *ui.App, tt *myui.Tester) {
			if err := app.Show("workspace", "simulation"); err != nil {
				log.Fatalf("simulation: %v", err)
			}
			tt.Frame()
		}},
		{"dataset-editor", false, func(app *ui.App, tt *myui.Tester) {
			if err := app.Show("dataset", ""); err != nil {
				log.Fatalf("dataset: %v", err)
			}
			tt.Frame()
		}},
		{"assets", false, func(app *ui.App, tt *myui.Tester) {
			if err := app.Show("assets", ""); err != nil {
				log.Fatalf("assets: %v", err)
			}
			tt.Frame()
		}},
	} {
		s := s
		shootApp(s.name, s.dark, s.drive)
	}

	// The five boards the compare pass used to report as gaps. Each drive ends
	// by naming the words that prove the state, so a renamed label fails the
	// shoot instead of silently pairing a board with the wrong surface.
	shootAppSize("workspace-min", false, 1080, 720, openNamed("RTU-2", func(app *ui.App) { app.SelectView(3) }))
	shootApp("workspace101", false, openNamed("SITE-A", func(app *ui.App) {
		if err := app.Show("workspace", "commands"); err != nil {
			log.Fatalf("workspace101: %v", err)
		}
	}))
	shoot("wizard2-101", false, func(tt *myui.Tester) {
		steps("新建实例")(tt)
		clickRole(tt, myui.RoleRadio, "101")
		steps("下一步")(tt)
		typeField(tt, "串口设备", "/dev/tty.usbserial-1420")
		requireText(tt, "已选 · 未占用")
	})
	shoot("wizard-failure", false, func(tt *myui.Tester) {
		steps("新建实例")(tt)
		steps("下一步")(tt)
		if seededRTU2Port == 0 {
			log.Fatal("wizard-failure: seeded RTU-2 port was not recorded")
		}
		typeField(tt, "监听端口", strconv.Itoa(seededRTU2Port))
		requireText(tt, "被 RTU-2 占用")
	})
	// The board draws the narrow inspector strip open, so expand it and prove
	// the inspector body landed before photographing.
	shootAppSize("telegrams-narrow", false, 1180, 900, func(app *ui.App, tt *myui.Tester) {
		openNamed("RTU-2", func(a *ui.App) { a.SelectView(1) })(app, tt)
		if err := tt.Click("▸"); err != nil {
			log.Fatalf("telegrams-narrow: expand the inspector strip: %v", err)
		}
		tt.Frame()
		requireText(tt, "打开详情")
	})
}
