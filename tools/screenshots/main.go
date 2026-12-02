// Command screenshots renders the real workspace view into docs/images.
// It uses the headless tester, so the frames are the window's own, not a
// recording of a screen.
package main

import (
	"flag"
	"image/png"
	"log"
	"os"
	"path/filepath"
	"strconv"
	"time"

	myui "github.com/egoist/mygo/ui"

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

		app := ui.New(rows, sess, nil)
		app.Dark = shot.dark
		tt := myui.NewTester(app.View, 1440, 900)
		tt.Frame()
		// Select a middle frame so the inspector has something to show.
		if err := tt.Click("10:24:31.074"); err != nil {
			log.Fatalf("%s: select a row: %v", shot.name, err)
		}
		tt.Frame()
		if tt.FramePending() {
			log.Fatalf("%s: the view did not settle", shot.name)
		}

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
}
