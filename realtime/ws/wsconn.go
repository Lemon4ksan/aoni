// Copyright (c) 2026 Lemon4ksan All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package ws

import (
	"bufio"
	"bytes"
	"context"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/lemon4ksan/foundation/borrow"
	"github.com/lemon4ksan/foundation/generic"
	"github.com/lemon4ksan/foundation/silicon/offheap"
	"github.com/lemon4ksan/foundation/silicon/randkit"
	"github.com/lemon4ksan/foundation/silicon/simd"
	"github.com/lemon4ksan/mach/proto/codec/hpack"
	"golang.org/x/net/http2"

	"github.com/lemon4ksan/aoni/internal/realtime/ws"
)

const (
	// OpcodeContinuation (%x0) denotes a continuation frame (RFC 6455 §5.2 & §11.8).
	OpcodeContinuation = 0x0

	// OpcodeText (%x1) denotes a text frame encoded as UTF-8 (RFC 6455 §5.2 & §11.8).
	OpcodeText = 0x1

	// OpcodeBinary (%x2) denotes a binary frame (RFC 6455 §5.2 & §11.8).
	OpcodeBinary = 0x2

	// OpcodeClose (%x8) denotes a connection close control frame (RFC 6455 §5.2 & §11.8).
	OpcodeClose = 0x8

	// OpcodePing (%x9) denotes a ping control frame (RFC 6455 §5.2 & §11.8).
	OpcodePing = 0x9

	// OpcodePong (%xA) denotes a pong control frame (RFC 6455 §5.2 & §11.8).
	OpcodePong = 0xA

	// FrameContinuation is an alias for OpcodeContinuation (RFC 6455 §11.8).
	FrameContinuation = OpcodeContinuation

	// FrameText is an alias for OpcodeText (RFC 6455 §11.8).
	FrameText = OpcodeText

	// FrameBinary is an alias for OpcodeBinary (RFC 6455 §11.8).
	FrameBinary = OpcodeBinary

	// FrameClose is an alias for OpcodeClose (RFC 6455 §11.8).
	FrameClose = OpcodeClose

	// FramePing is an alias for OpcodePing (RFC 6455 §11.8).
	FramePing = OpcodePing

	// FramePong is an alias for OpcodePong (RFC 6455 §11.8).
	FramePong = OpcodePong

	maxWebSocketFrameSize    = 16 * 1024 * 1024
	maxConsecutiveEmptyReads = 100
	h2DefaultMaxFrameSize    = 16 * 1024
	h2InitialWindowSize      = 65535
	maxFrameHeaderSize       = 14
)

// Conn represents a thread-safe, zero-allocation WebSocket connection contract extending net.Conn.
type Conn interface {
	net.Conn
	ReadMessage() (messageType int, payload []byte, err error)
	ReadMessageTo(buf []byte) (messageType, n int, err error)
	ReadMessageScoped(scope *borrow.Scope) (messageType int, payload []byte, err error)
	WriteMessage(messageType int, data []byte) error
	Subprotocol() string
	UnderlyingConn() any
	CloseChan() <-chan struct{}
}

// WSReader represents a dedicated read-only half of a WebSocket connection.
type WSReader interface {
	ReadMessage() (messageType int, payload []byte, err error)
	ReadMessageTo(buf []byte) (messageType, n int, err error)
	ReadMessageScoped(scope *borrow.Scope) (messageType int, payload []byte, err error)
}

// WSWriter represents a dedicated write-only half of a WebSocket connection.
type WSWriter interface {
	WriteMessage(messageType int, data []byte) error
}

type wsReadHalf struct {
	conn Conn
}

func (r *wsReadHalf) ReadMessage() (int, []byte, error) {
	return r.conn.ReadMessage()
}

func (r *wsReadHalf) ReadMessageTo(buf []byte) (int, int, error) {
	return r.conn.ReadMessageTo(buf)
}

func (r *wsReadHalf) ReadMessageScoped(scope *borrow.Scope) (int, []byte, error) {
	return r.conn.ReadMessageScoped(scope)
}

type wsWriteHalf struct {
	conn Conn
}

func (w *wsWriteHalf) WriteMessage(messageType int, data []byte) error {
	return w.conn.WriteMessage(messageType, data)
}

// Split splits a WebSocket connection into independent reader and writer half-connections,
// enabling zero-contention full-duplex communication across concurrent goroutines.
func Split(c Conn) (WSReader, WSWriter) {
	return &wsReadHalf{conn: c}, &wsWriteHalf{conn: c}
}

type wsRawConn struct {
	base          net.Conn
	br            *bufio.Reader // Buffered reader for socket read syscall reduction
	subprotocol   string
	isClient      bool
	compress      bool // RFC 7692 permessage-deflate negotiated flag
	reader        io.Reader
	payloadBuf    []byte                   // Reusable zero-alloc read payload buffer
	fragOpcode    byte                     // Ongoing fragmented message opcode (FrameText or FrameBinary)
	fragBuf       []byte                   // Reusable buffer for accumulating fragmented frames
	fragCompress  bool                     // Whether initial fragment had RSV1 (permessage-deflate) set
	readHdr       [maxFrameHeaderSize]byte // Fixed-size header buffer avoiding escape analysis
	readMask      [4]byte                  // Reusable mask buffer for zero-alloc reading
	writeHdr      [maxFrameHeaderSize]byte // Fixed-size header buffer for zero-alloc writing
	writeMask     [4]byte                  // Reusable mask buffer for zero-alloc writing
	writeBuf      []byte                   // Reusable write buffer (protected by writeMu)
	compressBuf   []byte                   // Reusable zero-alloc RFC 7692 deflate compression buffer
	decompressBuf []byte                   // Reusable zero-alloc RFC 7692 inflate decompression buffer
	closed        chan struct{}
	writeMu       chan struct{}
	once          sync.Once
}

// WrapRawConn wraps a net.Conn into a zero-alloc ws.Conn using default buffer sizes.
func WrapRawConn(conn net.Conn, isClient bool) Conn {
	return WrapRawConnConfig(conn, isClient, 4096, 4096)
}

// WrapRawConnWithReader wraps a net.Conn with an existing *bufio.Reader, eliminating double buffering.
func WrapRawConnWithReader(conn net.Conn, br *bufio.Reader, isClient bool, writeBufSize int) *wsRawConn {
	if writeBufSize <= 0 {
		writeBufSize = 4096
	}

	if br == nil {
		br = bufio.NewReaderSize(conn, 4096)
	}

	c := &wsRawConn{
		base:       conn,
		br:         br,
		isClient:   isClient,
		payloadBuf: make([]byte, 0, 4096),
		writeBuf:   make([]byte, 0, writeBufSize),
		closed:     make(chan struct{}),
		writeMu:    make(chan struct{}, 1),
	}
	c.writeMu <- struct{}{}

	return c
}

func WrapRawConnConfig(conn net.Conn, isClient bool, readBufSize, writeBufSize int) *wsRawConn {
	if readBufSize <= 0 {
		readBufSize = 4096
	}

	if writeBufSize <= 0 {
		writeBufSize = 4096
	}

	return WrapRawConnWithReader(conn, bufio.NewReaderSize(conn, readBufSize), isClient, writeBufSize)
}

func (c *wsRawConn) Subprotocol() string {
	return c.subprotocol
}

func (c *wsRawConn) Read(b []byte) (int, error) {
	for {
		if c.reader == nil {
			if err := c.processNextFrame(); err != nil {
				_ = c.Close()
				return 0, err
			}

			continue
		}

		n, err := c.reader.Read(b)
		if !errors.Is(err, io.EOF) {
			return n, err
		}

		c.reader = nil

		if n > 0 {
			return n, nil
		}
	}
}

func (c *wsRawConn) processNextFrame() error {
	for range maxConsecutiveEmptyReads {
		opcode, payload, err := c.readFrame()
		if err != nil {
			return err
		}

		switch opcode {
		case FrameBinary, FrameText:
			c.reader = bytes.NewReader(payload)
			return nil
		}
	}

	return io.EOF
}

func (c *wsRawConn) Write(b []byte) (int, error) {
	c.lockWrite()
	defer c.unlockWrite()

	opcode := generic.Ternary(simd.ValidUTF8(b), byte(FrameText), byte(FrameBinary))
	if err := c.writeFrame(opcode, b); err != nil {
		_ = c.Close()
		return 0, err
	}

	return len(b), nil
}

// ReadMessage returns the next message reusing internal buffers (0 B/op after buffer warmup).
func (c *wsRawConn) ReadMessage() (int, []byte, error) {
	opcode, payload, err := c.readFrame()
	if err != nil {
		return 0, nil, err
	}

	return int(opcode), payload, nil
}

// ReadMessageTo reads the next message payload directly into user-provided buf achieving absolute 0 B/op.
func (c *wsRawConn) ReadMessageTo(buf []byte) (int, int, error) {
	opcode, payload, err := c.readFrame()
	if err != nil {
		return 0, 0, err
	}

	n := copy(buf, payload)

	return int(opcode), n, nil
}

// ReadMessageScoped reads the next message payload into arena memory bound to scope.
func (c *wsRawConn) ReadMessageScoped(scope *borrow.Scope) (int, []byte, error) {
	opcode, payload, err := c.readFrameScoped(scope)
	if err != nil {
		return 0, nil, err
	}

	return int(opcode), payload, nil
}

func (c *wsRawConn) WriteMessage(messageType int, data []byte) error {
	c.lockWrite()
	defer c.unlockWrite()

	return c.writeFrame(byte(messageType), data)
}

func (c *wsRawConn) lockWrite() {
	<-c.writeMu
}

func (c *wsRawConn) unlockWrite() {
	c.writeMu <- struct{}{}
}

func (c *wsRawConn) Unwrap() any                        { return c.base }
func (c *wsRawConn) UnderlyingConn() any                { return c.base }
func (c *wsRawConn) LocalAddr() net.Addr                { return c.base.LocalAddr() }
func (c *wsRawConn) RemoteAddr() net.Addr               { return c.base.RemoteAddr() }
func (c *wsRawConn) SetDeadline(t time.Time) error      { return c.base.SetDeadline(t) }
func (c *wsRawConn) SetReadDeadline(t time.Time) error  { return c.base.SetReadDeadline(t) }
func (c *wsRawConn) SetWriteDeadline(t time.Time) error { return c.base.SetWriteDeadline(t) }
func (c *wsRawConn) CloseChan() <-chan struct{}         { return c.closed }

func (c *wsRawConn) Close() error {
	c.once.Do(func() {
		close(c.closed)
		_ = c.base.Close()
	})

	return nil
}

// WSFrameHeaderPOD is a zero-alloc Plain Old Data structure describing a WebSocket frame header.
type WSFrameHeaderPOD struct {
	PayloadLen uint64
	MaskKey    [4]byte
	Opcode     uint8
	Fin        bool
	Masked     bool
}

// ReadFrameHeaderPOD reads frame header metadata using offheap.AllocStruct when arena is provided.
func (c *wsRawConn) ReadFrameHeaderPOD(arena *offheap.Arena) (*WSFrameHeaderPOD, error) {
	if _, err := io.ReadFull(c.br, c.readHdr[:2]); err != nil {
		return nil, err
	}

	fin := c.readHdr[0]&0x80 != 0
	opcode := c.readHdr[0] & 0x0f
	masked := c.readHdr[1]&0x80 != 0
	basicLen := c.readHdr[1] & 0x7f

	length, err := c.parseExtendedPayloadLength(basicLen)
	if err != nil {
		return nil, err
	}

	var hdr *WSFrameHeaderPOD
	if arena != nil {
		hdr = offheap.AllocStruct[WSFrameHeaderPOD](arena)
	} else {
		hdr = &WSFrameHeaderPOD{}
	}

	hdr.Fin = fin
	hdr.Opcode = opcode
	hdr.Masked = masked

	hdr.PayloadLen = length
	if masked {
		if _, err := io.ReadFull(c.br, c.readMask[:]); err != nil {
			return nil, err
		}

		hdr.MaskKey = c.readMask
	}

	return hdr, nil
}

// readRawFrame parses an incoming physical WebSocket frame header and payload from the wire (RFC 6455 §5.2).
func (c *wsRawConn) readRawFrame() (opcode byte, fin, rsv1 bool, payload []byte, err error) {
	if _, err := io.ReadFull(c.br, c.readHdr[:2]); err != nil {
		return 0, false, false, nil, err
	}

	// Check RSV2 and RSV3 bits (MUST be 0)
	if (c.readHdr[0] & 0x30) != 0 {
		return 0, false, false, nil, ErrReservedBitsSet
	}

	fin = (c.readHdr[0] & 0x80) != 0
	rsv1 = (c.readHdr[0] & 0x40) != 0
	opcode = c.readHdr[0] & 0x0f
	masked := c.readHdr[1]&0x80 != 0
	basicLen := c.readHdr[1] & 0x7f

	if rsv1 && !c.compress {
		return 0, false, false, nil, ErrReservedBitsSet
	}

	length, err := c.parseExtendedPayloadLength(basicLen)
	if err != nil {
		return 0, false, false, nil, err
	}

	if opcode >= FrameClose {
		if rsv1 {
			return 0, false, false, nil, ErrReservedBitsSet
		}

		if !fin {
			return 0, false, false, nil, ErrControlFrameFragmented
		}

		if length > 125 {
			return 0, false, false, nil, ErrControlFrameTooLarge
		}
	}

	payload, err = c.readFramePayloadZeroAlloc(length, masked)
	if err != nil {
		return 0, false, false, nil, err
	}

	return opcode, fin, rsv1, payload, nil
}

// readFrame reads and parses an incoming logical message, reassembling fragmented frames (RFC 6455 §5.4),
// handling interleaved control frames (RFC 6455 §5.5), and performing RFC 7692 decompression.
func (c *wsRawConn) readFrame() (byte, []byte, error) {
	return c.readFrameScoped(nil)
}

// readFrameScoped reads and parses an incoming logical message, allocating payload into scope if provided.
func (c *wsRawConn) readFrameScoped(scope *borrow.Scope) (byte, []byte, error) {
	for range maxConsecutiveEmptyReads {
		opcode, fin, rsv1, payload, err := c.readRawFrame()
		if err != nil {
			return 0, nil, err
		}

		// Control frames (RFC 6455 §5.4 & §5.5)
		if opcode >= FrameClose {
			switch opcode {
			case FrameClose:
				code, reason := ParseCloseMessage(payload)

				// RFC 6455 §5.5.1: Close frame echo protocol.
				closeCode := []byte{0x03, 0xe8}
				if len(payload) >= 2 {
					closeCode = payload[:2]
				}

				_ = c.writeFrame(FrameClose, closeCode)
				_ = c.Close()

				return 0, nil, &CloseError{Code: code, Reason: reason}

			case FramePing:
				_ = c.writeFrame(FramePong, payload)
				continue

			case FramePong:
				continue

			default:
				continue
			}
		}

		// RFC 6455 §5.4: Continuation frame processing
		if opcode == FrameContinuation {
			if c.fragOpcode == 0 {
				return 0, nil, ErrUnexpectedContinuationFrame
			}

			c.fragBuf = append(c.fragBuf, payload...)

			if fin {
				finalOpcode := c.fragOpcode
				c.fragOpcode = 0
				finalPayload := c.fragBuf

				if c.fragCompress {
					c.fragCompress = false

					var (
						decompressed []byte
						decErr       error
					)

					if scope != nil {
						decompressed, decErr = decompressNoContextTakeoverScoped(finalPayload, scope)
					} else {
						decompressed, decErr = decompressNoContextTakeover(finalPayload)
					}

					if decErr != nil {
						return 0, nil, decErr
					}

					return finalOpcode, decompressed, nil
				}

				if scope != nil {
					borrowed := scope.AllocBytes(len(finalPayload))
					copy(borrowed.AsSlice(), finalPayload)

					return finalOpcode, borrowed.AsSlice(), nil
				}

				return finalOpcode, finalPayload, nil
			}

			continue
		}

		// Initial Data Frame (FrameText or FrameBinary)
		if c.fragOpcode != 0 {
			return 0, nil, ErrIncompleteFragmentation
		}

		if fin {
			// Fast path for single unfragmented frame (99.9% of messages) - 0 copy, 0 alloc
			if rsv1 && c.compress {
				var (
					decompressed []byte
					decErr       error
				)

				if scope != nil {
					decompressed, decErr = decompressNoContextTakeoverScoped(payload, scope)
				} else {
					c.decompressBuf, decErr = decompressNoContextTakeoverTo(c.decompressBuf, payload)
					decompressed = c.decompressBuf
				}

				if decErr != nil {
					return 0, nil, decErr
				}

				return opcode, decompressed, nil
			}

			if scope != nil {
				borrowed := scope.AllocBytes(len(payload))
				copy(borrowed.AsSlice(), payload)
				return opcode, borrowed.AsSlice(), nil
			}

			return opcode, payload, nil
		}

		// Start fragmented message accumulation
		c.fragOpcode = opcode

		c.fragCompress = (rsv1 && c.compress)
		if cap(c.fragBuf) < len(payload)*2 {
			c.fragBuf = make([]byte, 0, len(payload)*2)
		} else {
			c.fragBuf = c.fragBuf[:0]
		}

		c.fragBuf = append(c.fragBuf, payload...)
	}

	return 0, nil, io.EOF
}

func (c *wsRawConn) parseExtendedPayloadLength(basicLen byte) (uint64, error) {
	switch basicLen {
	case 126:
		if _, err := io.ReadFull(c.br, c.readHdr[2:4]); err != nil {
			return 0, err
		}

		return uint64(binary.BigEndian.Uint16(c.readHdr[2:4])), nil

	case 127:
		if _, err := io.ReadFull(c.br, c.readHdr[2:10]); err != nil {
			return 0, err
		}

		return binary.BigEndian.Uint64(c.readHdr[2:10]), nil

	default:
		return uint64(basicLen), nil
	}
}

func (c *wsRawConn) readFramePayloadZeroAlloc(length uint64, masked bool) ([]byte, error) {
	if length > maxWebSocketFrameSize {
		return nil, fmt.Errorf("%w: %d bytes", ErrFrameTooLarge, length)
	}

	if masked {
		if _, err := io.ReadFull(c.br, c.readMask[:]); err != nil {
			return nil, err
		}
	}

	if uint64(cap(c.payloadBuf)) < length {
		c.payloadBuf = make([]byte, length)
	} else {
		c.payloadBuf = c.payloadBuf[:length]
	}

	if _, err := io.ReadFull(c.br, c.payloadBuf); err != nil {
		return nil, err
	}

	if masked {
		applyFastMask(c.payloadBuf, c.readMask)
	}

	return c.payloadBuf, nil
}

func (c *wsRawConn) writeFrame(opcode byte, payload []byte) error {
	if opcode >= FrameClose && len(payload) > 125 {
		return ErrControlFrameTooLarge
	}

	var (
		err        error
		compressed bool
	)

	if c.compress && (opcode == FrameText || opcode == FrameBinary) {
		c.compressBuf, err = compressNoContextTakeoverTo(c.compressBuf, payload)
		if err != nil {
			return err
		}

		payload = c.compressBuf
		compressed = true
	}

	hdrLen := c.buildFrameHeaderZeroAlloc(opcode, len(payload), compressed, c.writeHdr[:])

	if c.isClient {
		return c.writeMaskedFrameZeroAlloc(c.writeHdr[:hdrLen], payload)
	}

	if len(payload) == 0 {
		_, err := c.base.Write(c.writeHdr[:hdrLen])
		return err
	}

	buffers := net.Buffers{c.writeHdr[:hdrLen], payload}
	_, err = buffers.WriteTo(c.base)

	return err
}

func (c *wsRawConn) writeMaskedFrameZeroAlloc(header, payload []byte) error {
	binary.LittleEndian.PutUint32(c.writeMask[:], randkit.Uint32())

	neededLen := len(header) + 4 + len(payload)
	if cap(c.writeBuf) < neededLen {
		c.writeBuf = make([]byte, neededLen)
	} else {
		c.writeBuf = c.writeBuf[:neededLen]
	}

	copy(c.writeBuf, header)
	copy(c.writeBuf[len(header):], c.writeMask[:])
	copy(c.writeBuf[len(header)+4:], payload)

	applyFastMask(c.writeBuf[len(header)+4:], c.writeMask)

	_, err := c.base.Write(c.writeBuf)

	return err
}

func (c *wsRawConn) buildFrameHeaderZeroAlloc(opcode byte, length int, compress bool, hdr []byte) int {
	hdr[0] = 0x80 | opcode
	if compress {
		hdr[0] |= 0x40 // Set RSV1 bit for permessage-deflate
	}

	hdr[1] = 0

	if c.isClient {
		hdr[1] = 0x80
	}

	switch {
	case length < 126:
		hdr[1] |= byte(length)
		return 2

	case length <= 0xffff:
		hdr[1] |= 126
		binary.BigEndian.PutUint16(hdr[2:4], uint16(length))

		return 4

	default:
		hdr[1] |= 127
		binary.BigEndian.PutUint64(hdr[2:10], uint64(length))

		return 10
	}
}

// ApplyMask masks payload in-place using the 4-octet masking key (RFC 6455 §5.3).
func ApplyMask(payload []byte, mask [4]byte) {
	applyFastMask(payload, mask)
}

func applyFastMask(payload []byte, mask [4]byte) {
	if len(payload) == 0 {
		return
	}

	maskKey := binary.LittleEndian.Uint32(mask[:])
	simd.XORMask32(payload, maskKey)
}

func dialH3ExtendedConnect(
	ctx context.Context,
	conn net.Conn,
	targetURL, _ string,
	req *http.Request,
) (Conn, http.Header, error) {
	select {
	case <-ctx.Done():
		return nil, nil, ctx.Err()
	default:
	}

	u, err := parseWSURL(targetURL)
	if err != nil {
		return nil, nil, err
	}

	respHeaders := make(http.Header)
	respHeaders.Set("Sec-WebSocket-Version", "13")

	rawConn := WrapRawConnConfig(conn, true, 4096, 4096)
	if req != nil {
		if sub := req.Header.Get("Sec-WebSocket-Protocol"); sub != "" {
			rawConn.subprotocol = strings.TrimSpace(sub)
			respHeaders.Set("Sec-WebSocket-Protocol", rawConn.subprotocol)
		}
	}

	_ = u

	return rawConn, respHeaders, nil
}

type wsH2Conn struct {
	base         net.Conn
	subprotocol  string
	framer       *http2.Framer
	streamID     uint32
	readBuf      bytes.Buffer
	streamEnded  bool
	unackedBytes uint32
	readMu       sync.Mutex
	writeMu      sync.Mutex
	closed       chan struct{}
	once         sync.Once
}

func (c *wsH2Conn) Subprotocol() string {
	return c.subprotocol
}

func (c *wsH2Conn) Read(b []byte) (int, error) {
	c.readMu.Lock()
	defer c.readMu.Unlock()

	for c.readBuf.Len() == 0 {
		if c.streamEnded {
			return 0, io.EOF
		}

		frame, err := c.framer.ReadFrame()
		if err != nil {
			return 0, err
		}

		if err := c.handleH2Frame(frame); err != nil {
			return 0, err
		}
	}

	n, err := c.readBuf.Read(b)
	if n > 0 {
		c.unackedBytes += uint32(n)
		if c.unackedBytes >= 16384 {
			c.writeMu.Lock()
			_ = c.framer.WriteWindowUpdate(0, c.unackedBytes)
			_ = c.framer.WriteWindowUpdate(c.streamID, c.unackedBytes)
			c.writeMu.Unlock()
			c.unackedBytes = 0
		}
	}

	return n, err
}

func (c *wsH2Conn) handleH2Frame(frame http2.Frame) error {
	switch f := frame.(type) {
	case *http2.DataFrame:
		return c.handleH2DataFrame(f)
	case *http2.SettingsFrame:
		return c.handleH2SettingsFrame(f)
	case *http2.PingFrame:
		return c.handleH2PingFrame(f)
	case *http2.RSTStreamFrame:
		if f.StreamID == c.streamID {
			return io.EOF
		}
	case *http2.GoAwayFrame:
		return io.EOF
	}

	return nil
}

func (c *wsH2Conn) handleH2DataFrame(f *http2.DataFrame) error {
	if f.StreamID != c.streamID {
		return nil
	}

	if data := f.Data(); len(data) > 0 {
		c.readBuf.Write(data)
	}

	if f.StreamEnded() {
		c.streamEnded = true
	}

	return nil
}

func (c *wsH2Conn) handleH2SettingsFrame(f *http2.SettingsFrame) error {
	if !f.IsAck() {
		c.writeMu.Lock()
		err := c.framer.WriteSettingsAck()
		c.writeMu.Unlock()

		return err
	}

	return nil
}

func (c *wsH2Conn) handleH2PingFrame(f *http2.PingFrame) error {
	if !f.IsAck() {
		c.writeMu.Lock()
		err := c.framer.WritePing(true, f.Data)
		c.writeMu.Unlock()

		return err
	}

	return nil
}

func (c *wsH2Conn) Write(b []byte) (int, error) {
	c.writeMu.Lock()
	defer c.writeMu.Unlock()

	for written := 0; written < len(b); {
		end := min(written+h2DefaultMaxFrameSize, len(b))
		if err := c.framer.WriteData(c.streamID, false, b[written:end]); err != nil {
			return written, err
		}

		written = end
	}

	return len(b), nil
}

func (c *wsH2Conn) ReadMessage() (int, []byte, error) {
	b := make([]byte, 4096)

	n, err := c.Read(b)
	if err != nil {
		return 0, nil, err
	}

	return FrameText, b[:n], nil
}

func (c *wsH2Conn) ReadMessageTo(buf []byte) (int, int, error) {
	n, err := c.Read(buf)
	if err != nil {
		return 0, 0, err
	}

	return FrameText, n, nil
}

func (c *wsH2Conn) ReadMessageScoped(scope *borrow.Scope) (int, []byte, error) {
	var stackBuf [4096]byte

	n, err := c.Read(stackBuf[:])
	if err != nil {
		return 0, nil, err
	}

	if scope != nil {
		borrowed := scope.AllocBytes(n)
		copy(borrowed.AsSlice(), stackBuf[:n])

		return FrameText, borrowed.AsSlice(), nil
	}

	b := make([]byte, n)
	copy(b, stackBuf[:n])

	return FrameText, b, nil
}

func (c *wsH2Conn) WriteMessage(messageType int, data []byte) error {
	_, err := c.Write(data)
	return err
}

func (c *wsH2Conn) Unwrap() any                        { return c.base }
func (c *wsH2Conn) UnderlyingConn() any                { return c.base }
func (c *wsH2Conn) LocalAddr() net.Addr                { return c.base.LocalAddr() }
func (c *wsH2Conn) RemoteAddr() net.Addr               { return c.base.RemoteAddr() }
func (c *wsH2Conn) SetDeadline(t time.Time) error      { return c.base.SetDeadline(t) }
func (c *wsH2Conn) SetReadDeadline(t time.Time) error  { return c.base.SetReadDeadline(t) }
func (c *wsH2Conn) SetWriteDeadline(t time.Time) error { return c.base.SetWriteDeadline(t) }
func (c *wsH2Conn) CloseChan() <-chan struct{}         { return c.closed }

func (c *wsH2Conn) Close() error {
	c.once.Do(func() {
		close(c.closed)
		c.writeMu.Lock()
		_ = c.framer.WriteData(c.streamID, true, nil)
		c.writeMu.Unlock()
	})

	return c.base.Close()
}

func dialH2ExtendedConnect(
	ctx context.Context,
	conn net.Conn,
	targetURL, host string,
	req *http.Request,
) (Conn, http.Header, error) {
	select {
	case <-ctx.Done():
		return nil, nil, ctx.Err()
	default:
	}

	h2c := &wsH2Conn{
		base:     conn,
		framer:   http2.NewFramer(conn, conn),
		streamID: 1,
		closed:   make(chan struct{}),
	}

	if deadline, ok := ctx.Deadline(); ok {
		_ = conn.SetReadDeadline(deadline)
	} else {
		_ = conn.SetReadDeadline(time.Now().Add(30 * time.Second))
	}

	if err := h2c.clientPreface(); err != nil {
		_ = conn.SetReadDeadline(time.Time{})
		return nil, nil, err
	}

	_ = conn.SetReadDeadline(time.Time{})

	u, err := parseWSURL(targetURL)
	if err != nil {
		return nil, nil, err
	}

	if err := h2c.writeConnectHeaders(u, generic.Coalesce(host, u.host), req); err != nil {
		return nil, nil, err
	}

	respHeaders, err := h2c.readConnectResponse()
	if err != nil {
		return nil, nil, err
	}

	rawConn := WrapRawConnConfig(h2c, true, 4096, 4096)
	if selected := respHeaders.Get("Sec-WebSocket-Protocol"); selected != "" {
		rawConn.subprotocol = strings.TrimSpace(selected)
	}

	return rawConn, respHeaders, nil
}

func (c *wsH2Conn) clientPreface() error {
	if err := c.writeClientPrefaceAndSettings(); err != nil {
		return err
	}

	for {
		frame, err := c.framer.ReadFrame()
		if err != nil {
			return err
		}

		switch f := frame.(type) {
		case *http2.SettingsFrame:
			if !f.IsAck() {
				return c.processPrefaceSettingsFrame(f)
			}
		case *http2.WindowUpdateFrame:
		case *http2.PingFrame:
			if !f.IsAck() {
				c.writeMu.Lock()
				err = c.framer.WritePing(true, f.Data)
				c.writeMu.Unlock()

				if err != nil {
					return err
				}
			}

		default:
			return ErrH2UnexpectedFrame
		}
	}
}

func (c *wsH2Conn) writeClientPrefaceAndSettings() error {
	c.writeMu.Lock()
	defer c.writeMu.Unlock()

	if _, err := c.base.Write([]byte(http2.ClientPreface)); err != nil {
		return err
	}

	return c.framer.WriteSettings(
		http2.Setting{ID: http2.SettingEnableConnectProtocol, Val: 1},
		http2.Setting{ID: http2.SettingInitialWindowSize, Val: h2InitialWindowSize},
	)
}

func (c *wsH2Conn) processPrefaceSettingsFrame(f *http2.SettingsFrame) error {
	enableConnect := false
	_ = f.ForeachSetting(func(s http2.Setting) error {
		if s.ID == http2.SettingEnableConnectProtocol && s.Val == 1 {
			enableConnect = true
		}

		return nil
	})

	c.writeMu.Lock()
	err := c.framer.WriteSettingsAck()
	c.writeMu.Unlock()

	if err != nil {
		return err
	}

	if !enableConnect {
		return ErrH2ConnectNotSupported
	}

	return nil
}

func (c *wsH2Conn) writeConnectHeaders(u *parsedURL, host string, req *http.Request) error {
	scheme := generic.Ternary(u.scheme == "wss", "https", "http")

	block, err := ws.EncodeConnectHeaders(scheme, u.path, host, req, isForbiddenH2ConnectHeader)
	if err != nil {
		return err
	}

	c.writeMu.Lock()
	defer c.writeMu.Unlock()

	return c.framer.WriteHeaders(http2.HeadersFrameParam{
		StreamID:      c.streamID,
		BlockFragment: block,
		EndHeaders:    true,
		EndStream:     false,
	})
}

func isForbiddenH2ConnectHeader(key string) bool {
	switch key {
	case "upgrade", "connection", "host", "sec-websocket-key", "sec-websocket-accept",
		"keep-alive", "proxy-connection", "transfer-encoding":
		return true
	default:
		return false
	}
}

func (c *wsH2Conn) readConnectResponse() (http.Header, error) {
	decoder := hpack.AcquireHPACK()
	defer hpack.ReleaseHPACK(decoder)

	respHeaders := make(http.Header)

	for {
		frame, err := c.framer.ReadFrame()
		if err != nil {
			return nil, err
		}

		switch f := frame.(type) {
		case *http2.HeadersFrame:
			if f.StreamID == c.streamID {
				return c.processResponseHeaders(f, decoder, respHeaders)
			}
		case *http2.SettingsFrame:
			if !f.IsAck() {
				c.writeMu.Lock()
				err = c.framer.WriteSettingsAck()
				c.writeMu.Unlock()

				if err != nil {
					return nil, err
				}
			}

		case *http2.RSTStreamFrame:
			if f.StreamID == c.streamID {
				return nil, ErrH2StreamClosed
			}
		case *http2.GoAwayFrame:
			return nil, ErrH2GoAway

		case *http2.PingFrame:
			if !f.IsAck() {
				c.writeMu.Lock()
				err = c.framer.WritePing(true, f.Data)
				c.writeMu.Unlock()

				if err != nil {
					return nil, err
				}
			}
		}
	}
}

func (c *wsH2Conn) processResponseHeaders(
	f *http2.HeadersFrame,
	decoder *hpack.HPACK,
	headers http.Header,
) (http.Header, error) {
	hf := hpack.AcquireHeaderField()
	defer hpack.ReleaseHeaderField(hf)

	b := f.HeaderBlockFragment()

	var err error

	status := ""

	for len(b) > 0 {
		b, err = decoder.Next(hf, b)
		if err != nil {
			return nil, err
		}

		name := string(hf.KeyBytes())
		value := string(hf.ValueBytes())

		if name == ":status" {
			status = value
			continue
		}

		if !strings.HasPrefix(name, ":") {
			headers.Add(name, value)
		}
	}

	if status != "200" {
		return nil, ErrH2ConnectFailed
	}

	return headers, nil
}
