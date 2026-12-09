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
		app.Workspace()
		app.Dark.Set(shot.dark)
		tt := myui.NewTester(app.View, 1440, 900)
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
		app.Workspace()
		app.SelectView(v.idx)
		tt := myui.NewTester(app.View, 1440, 900)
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
			app.Workspace()
			app.Dark.Set(dark)
			app.OpenSettings()
			app.SelectSettingsTab(i)
			tt := myui.NewTester(app.View, 1440, 900)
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
	seeded := func() *instance.Manager {
		shoots++
		mgr := instance.NewManager(shootDir(shoots), instance.DefaultCeiling)
		l2, p2 := holdPort()
		l3, p3 := holdPort()
		first, err := mgr.Create(instance.Spec{Name: "RTU-2", Role: instance.Slave, Proto: instance.Proto104, Port: p2, CA: 1, Dataset: "装置 A"})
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
	shootApp := func(name string, dark bool, drive func(app *ui.App, tt *myui.Tester)) {
		rows := ledger.New(ledger.DefaultCapacity)
		sess := session.New(rows)
		sess.SetParams(session.DefaultParams())
		sample(rows)
		mgr := seeded()
		defer func() { _ = mgr.Close() }()

		app := ui.New(rows, sess, nil, mgr)
		app.Dark.Set(dark)
		tt := myui.NewTester(app.View, 1440, 900)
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

	shoot("instances-light", false, nil)
	shoot("instances-dark", true, nil)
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

	// Every screen the contract draws, in both themes. A board with no frame
	// here is a designed screen nobody has looked at since it was drawn, which
	// is how the workspace shipped with a panel rail the design never had.
	for _, dark := range []bool{false, true} {
		theme := "light"
		if dark {
			theme = "dark"
		}
		for _, s := range []struct {
			surface string
			pane    string
			name    string
		}{
			{"workspace", "ledger", "workspace"},
			{"workspace", "settings", "settings"},
			{"workspace", "commands", "commands"},
			{"workspace", "objects", "objects"},
			{"workspace", "files", "files"},
			{"workspace", "simulation", "simulation"},
			{"workspace", "detail", "detail"},
			{"dataset", "", "dataset-editor"},
			{"assets", "", "assets"},
		} {
			surface, pane, name := s.surface, s.pane, s.name
			shootApp(name+"-"+theme, dark, func(app *ui.App, tt *myui.Tester) {
				if err := app.Show(surface, pane); err != nil {
					log.Fatalf("%s: %v", name, err)
				}
				tt.Frame()
			})
		}
	}
}
