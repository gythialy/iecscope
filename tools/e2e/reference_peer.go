package main

// A controlled station written from the wire format alone, in the layout
// lib60870 uses: C_IC_NA_1 and M_EI_NA_1 carry the value and no information
// object address. It exists because neither Go stack the harness can link
// models that form — go-iecp5 and otfabric both write a 3-octet address into
// C_IC — so a library peer would measure their bug, not ours.
//
// Nothing here is shared with g60870: the frames are literals from the
// standard, the sequence numbers are the only state.

import (
	"encoding/binary"
	"fmt"
	"io"
	"net"
	"os"
	"sync"
)

var (
	// M_EI_NA_1, COI 0: one octet after the header.
	frameEndOfInit = []byte{0x46, 0x01, 0x04, 0x00, 0x01, 0x00, 0x00}
	// C_IC_NA_1 actcon/actterm, QOI 20: one octet after the header.
	frameActCon  = []byte{0x64, 0x01, 0x07, 0x00, 0x01, 0x00, 0x14}
	frameActTerm = []byte{0x64, 0x01, 0x0a, 0x00, 0x01, 0x00, 0x14}
)

type referencePeer struct {
	ln net.Listener

	mu       sync.Mutex
	cicBody  int // octets the master put in C_IC_NA_1 after the header
	switchOn bool
}

func startReferencePeer(addr string) (*referencePeer, error) {
	ln, err := net.Listen("tcp", addr)
	if err != nil {
		return nil, fmt.Errorf("reference peer: %w", err)
	}
	p := &referencePeer{ln: ln}
	go p.accept()
	return p, nil
}

func (p *referencePeer) Close() error { return p.ln.Close() }

// InterrogationBody is the size of the C_IC information object the master sent.
func (p *referencePeer) InterrogationBody() int {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.cicBody
}

func (p *referencePeer) accept() {
	for {
		conn, err := p.ln.Accept()
		if err != nil {
			return
		}
		go p.session(conn)
	}
}

func (p *referencePeer) session(conn net.Conn) {
	defer func() { _ = conn.Close() }()

	var send, recv uint16
	write := func(asdu []byte) error {
		frame := iFrame(send, recv, asdu)
		send++
		if logFrames {
			fmt.Fprintf(os.Stderr, "peer TX % x\n", frame)
		}
		_, err := conn.Write(frame)
		return err
	}

	for {
		frame, err := readAPCI(conn)
		if err != nil {
			return
		}
		if logFrames {
			fmt.Fprintf(os.Stderr, "peer RX % x\n", frame)
		}
		switch {
		case len(frame) == 6 && frame[2]&0x03 == 0x03: // U-frame
			switch frame[2] {
			case 0x07: // STARTDT act
				if _, err := conn.Write(uFrame(0x0b)); err != nil {
					return
				}
				if err := write(frameEndOfInit); err != nil {
					return
				}
			case 0x13: // STOPDT act
				_, _ = conn.Write(uFrame(0x23))
			case 0x43: // TESTFR act
				_, _ = conn.Write(uFrame(0x83))
			}
		case frame[2]&0x01 == 0: // I-frame
			recv++
			if err := p.handle(frame[6:], write); err != nil {
				return
			}
		}
	}
}

// handle answers one ASDU. Only what the plan asks for is implemented.
func (p *referencePeer) handle(asdu []byte, write func([]byte) error) error {
	if len(asdu) < 6 {
		return fmt.Errorf("asdu shorter than a header: % x", asdu)
	}
	switch asdu[0] {
	case 0x64: // C_IC_NA_1
		p.mu.Lock()
		p.cicBody = len(asdu) - 6
		on := p.switchOn
		p.mu.Unlock()

		if err := write(frameActCon); err != nil {
			return err
		}
		if err := write(singlePoint(1001, on)); err != nil {
			return err
		}
		if err := write([]byte{0x03, 0x01, 0x14, 0x00, 0x01, 0x00, 0xea, 0x03, 0x00, 0x02}); err != nil {
			return err
		}
		if err := write([]byte{0x0d, 0x01, 0x14, 0x00, 0x01, 0x00, 0xd1, 0x07, 0x00, 0x14, 0xae, 0x47, 0x41, 0x00}); err != nil {
			return err
		}
		return write(frameActTerm)

	case 0x66: // C_RD_NA_1: the address is the object to read
		if len(asdu) < 9 {
			return fmt.Errorf("read without an address: % x", asdu)
		}
		ioa := uint32(asdu[6]) | uint32(asdu[7])<<8 | uint32(asdu[8])<<16
		switch ioa {
		case 1001:
			p.mu.Lock()
			on := p.switchOn
			p.mu.Unlock()
			return write(singlePoint(1001, on))
		case 2001:
			return write([]byte{0x0d, 0x01, 0x05, 0x00, 0x01, 0x00, 0xd1, 0x07, 0x00, 0x14, 0xae, 0x47, 0x41, 0x00})
		}
		return nil

	case 0x2d: // C_SC_NA_1
		if len(asdu) < 10 {
			return fmt.Errorf("command without an SCO: % x", asdu)
		}
		ioa := uint32(asdu[6]) | uint32(asdu[7])<<8 | uint32(asdu[8])<<16
		sco := asdu[9]
		if err := write(replyWith(asdu, 0x07)); err != nil {
			return err
		}
		if sco&0x80 != 0 || ioa != 1001 {
			return nil // a select changes nothing
		}
		on := sco&0x01 != 0
		p.mu.Lock()
		p.switchOn = on
		p.mu.Unlock()
		if err := write([]byte{0x01, 0x01, 0x03, 0x00, 0x01, 0x00, 0xe9, 0x03, 0x00, byte(boolByte(on))}); err != nil {
			return err
		}
		return write(replyWith(asdu, 0x0a))

	case 0x67: // C_CS_NA_1
		return write(replyWith(asdu, 0x07))
	}
	return nil
}

// replyWith copies an ASDU and replaces its cause of transmission.
func replyWith(asdu []byte, cause byte) []byte {
	out := append([]byte(nil), asdu...)
	out[2] = cause
	out[3] = 0x00
	return out
}

func singlePoint(ioa uint32, on bool) []byte {
	return []byte{
		0x01, 0x01, 0x14, 0x00, 0x01, 0x00,
		byte(ioa), byte(ioa >> 8), byte(ioa >> 16), boolByte(on),
	}
}

func boolByte(on bool) byte {
	if on {
		return 1
	}
	return 0
}

// readAPCI reads one frame: the start octet, the length, and the rest.
func readAPCI(r io.Reader) ([]byte, error) {
	head := make([]byte, 2)
	if _, err := io.ReadFull(r, head); err != nil {
		return nil, err
	}
	if head[0] != 0x68 {
		return nil, fmt.Errorf("frame starts with 0x%02x, not 0x68", head[0])
	}
	rest := make([]byte, int(head[1]))
	if _, err := io.ReadFull(r, rest); err != nil {
		return nil, err
	}
	return append(head, rest...), nil
}

func uFrame(function byte) []byte {
	return []byte{0x68, 0x04, function, 0x00, 0x00, 0x00}
}

func iFrame(send, recv uint16, asdu []byte) []byte {
	frame := make([]byte, 6, 6+len(asdu))
	frame[0], frame[1] = 0x68, byte(4+len(asdu))
	binary.LittleEndian.PutUint16(frame[2:], send<<1)
	binary.LittleEndian.PutUint16(frame[4:], recv<<1)
	return append(frame, asdu...)
}
