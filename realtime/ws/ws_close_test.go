// Copyright (c) 2026 Lemon4ksan All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package ws_test

import (
	"bytes"
	"encoding/binary"
	"errors"
	"net"
	"testing"
	"time"

	"github.com/lemon4ksan/aoni/realtime/ws"
)

type closeTestConn struct {
	readBuf  *bytes.Reader
	writeBuf *bytes.Buffer
	closed   bool
}

func (m *closeTestConn) Read(b []byte) (int, error)         { return m.readBuf.Read(b) }
func (m *closeTestConn) Write(b []byte) (int, error)        { return m.writeBuf.Write(b) }
func (m *closeTestConn) Close() error                       { m.closed = true; return nil }
func (m *closeTestConn) LocalAddr() net.Addr                { return &net.IPAddr{} }
func (m *closeTestConn) RemoteAddr() net.Addr               { return &net.IPAddr{} }
func (m *closeTestConn) SetDeadline(_ time.Time) error      { return nil }
func (m *closeTestConn) SetReadDeadline(_ time.Time) error  { return nil }
func (m *closeTestConn) SetWriteDeadline(_ time.Time) error { return nil }

func buildServerFrame(opcode byte, payload []byte) []byte {
	hdr := make([]byte, 2)
	hdr[0] = 0x80 | (opcode & 0x0f)

	switch {
	case len(payload) < 126:
		hdr[1] = byte(len(payload))
	default:
		hdr = make([]byte, 4)
		hdr[0] = 0x80 | (opcode & 0x0f)
		hdr[1] = 126
		binary.BigEndian.PutUint16(hdr[2:4], uint16(len(payload)))
	}

	out := make([]byte, len(hdr)+len(payload))
	copy(out, hdr)
	copy(out[len(hdr):], payload)

	return out
}

func TestReadMessage_CloseFrameReturnsCloseError(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name       string
		frameData  []byte
		wantCode   int
		wantReason string
		wantEcho   uint16
	}{
		{
			name:       "custom code and reason",
			frameData:  buildServerFrame(ws.FrameClose, ws.FormatCloseMessage(4005, "shutdown requested")),
			wantCode:   4005,
			wantReason: "shutdown requested",
			wantEcho:   4005,
		},
		{
			name:       "normal closure with reason",
			frameData:  buildServerFrame(ws.FrameClose, ws.FormatCloseMessage(ws.StatusNormalClosure, "bye")),
			wantCode:   ws.StatusNormalClosure,
			wantReason: "bye",
			wantEcho:   ws.StatusNormalClosure,
		},
		{
			name:       "empty close payload",
			frameData:  buildServerFrame(ws.FrameClose, nil),
			wantCode:   ws.StatusNoStatusRcvd,
			wantReason: "",
			wantEcho:   ws.StatusNormalClosure,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			mock := &closeTestConn{
				readBuf:  bytes.NewReader(tt.frameData),
				writeBuf: bytes.NewBuffer(nil),
			}

			conn := ws.WrapRawConn(mock, true)

			_, _, err := conn.ReadMessage()
			if err == nil {
				t.Fatal("expected CloseError, got nil")
			}

			if !ws.IsCloseError(err, tt.wantCode) {
				t.Fatalf("expected IsCloseError(%d) to be true, got err=%v", tt.wantCode, err)
			}

			var closeErr *ws.CloseError
			if !errors.As(err, &closeErr) {
				t.Fatalf("expected *ws.CloseError, got %T", err)
			}

			if closeErr.Code != tt.wantCode {
				t.Errorf("Code = %d, want %d", closeErr.Code, tt.wantCode)
			}

			if closeErr.Reason != tt.wantReason {
				t.Errorf("Reason = %q, want %q", closeErr.Reason, tt.wantReason)
			}

			if !mock.closed {
				t.Error("expected underlying connection to be closed")
			}

			echoBytes := mock.writeBuf.Bytes()
			if len(echoBytes) < 8 {
				t.Fatalf("expected masked close echo frame (>=8 bytes), got %d bytes", len(echoBytes))
			}

			if echoBytes[0]&0x0f != ws.FrameClose {
				t.Errorf("expected echo opcode FrameClose, got %#x", echoBytes[0]&0x0f)
			}

			var mask [4]byte
			copy(mask[:], echoBytes[2:6])

			echoPayload := make([]byte, len(echoBytes)-6)
			copy(echoPayload, echoBytes[6:])
			ws.ApplyMask(echoPayload, mask)

			gotEchoCode, _ := ws.ParseCloseMessage(echoPayload)
			if gotEchoCode != int(tt.wantEcho) {
				t.Errorf("echoed close code = %d, want %d", gotEchoCode, tt.wantEcho)
			}
		})
	}
}

func TestReadMessageTo_CloseFrameReturnsCloseError(t *testing.T) {
	t.Parallel()

	mock := &closeTestConn{
		readBuf:  bytes.NewReader(buildServerFrame(ws.FrameClose, ws.FormatCloseMessage(4006, "replay attack"))),
		writeBuf: bytes.NewBuffer(nil),
	}

	conn := ws.WrapRawConn(mock, true)
	buf := make([]byte, 128)

	_, _, err := conn.ReadMessageTo(buf)
	if !ws.IsCloseError(err, 4006) {
		t.Fatalf("expected IsCloseError(4006), got %v", err)
	}
}
