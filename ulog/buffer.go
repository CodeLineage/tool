package ulog

import (
	"bytes"
	"fmt"
	"sync"
	"time"
)

// Buffer levels.
const (
	BufferLevelUnspecified int8 = iota
	BufferLevelDebug
	BufferLevelInfo
	BufferLevelWarn
	BufferLevelError
	BufferLevelPanic
	BufferLevelFatal
)

// maxPooledBufferSize keeps oversized buffers out of the pool.
const maxPooledBufferSize = 64 << 10

var bufferPool = sync.Pool{
	New: func() any { return new(bytes.Buffer) },
}

func getByteBuffer() *bytes.Buffer {
	return bufferPool.Get().(*bytes.Buffer)
}

func putByteBuffer(b *bytes.Buffer) {
	if b.Cap() > maxPooledBufferSize {
		return
	}
	b.Reset()
	bufferPool.Put(b)
}

// Buffer accumulates log content and writes it as a single entry on Output.
// A Buffer is not safe for concurrent use.
type Buffer struct {
	buf  *bytes.Buffer
	flag int8
	done bool
}

// NewBuffer creates a Buffer with initial content in fmt.Sprint style.
func NewBuffer(args ...any) *Buffer {
	b := &Buffer{buf: getByteBuffer()}
	return b.writeArgs(args...)
}

// NewBufferf creates a Buffer with initial content in fmt.Sprintf style.
func NewBufferf(template string, args ...any) *Buffer {
	b := &Buffer{buf: getByteBuffer()}
	return b.write(template, args...)
}

func (b *Buffer) write(template string, args ...any) *Buffer {
	switch {
	case template == "":
		fmt.Fprint(b.buf, args...)
	case len(args) > 0:
		fmt.Fprintf(b.buf, template, args...)
	default:
		b.buf.WriteString(template)
	}
	return b
}

func (b *Buffer) writeArgs(args ...any) *Buffer {
	if len(args) > 0 {
		fmt.Fprint(b.buf, args...)
	}
	return b
}

func (b *Buffer) writeTime() {
	b.buf.WriteByte('\n')
	b.buf.WriteString(time.Now().Format(time.DateTime))
	b.buf.WriteByte(' ')
}

// Append appends s.
func (b *Buffer) Append(s string) *Buffer {
	if !b.done {
		b.buf.WriteString(s)
	}
	return b
}

// Appendf appends content in fmt.Sprintf style.
func (b *Buffer) Appendf(template string, args ...any) *Buffer {
	if !b.done {
		b.write(template, args...)
	}
	return b
}

// AppendWithTime appends a new line prefixed with the current time.
func (b *Buffer) AppendWithTime(args ...any) *Buffer {
	if !b.done {
		b.writeTime()
		b.writeArgs(args...)
	}
	return b
}

// AppendfWithTime appends a new line prefixed with the current time, in fmt.Sprintf style.
func (b *Buffer) AppendfWithTime(template string, args ...any) *Buffer {
	if !b.done {
		b.writeTime()
		b.write(template, args...)
	}
	return b
}

// Reset clears the content and level, then writes args in fmt.Sprint style.
// A Buffer can be reused after Output by calling Reset.
func (b *Buffer) Reset(args ...any) *Buffer {
	b.reset()
	return b.writeArgs(args...)
}

// Resetf clears the content and level, then writes content in fmt.Sprintf style.
func (b *Buffer) Resetf(template string, args ...any) *Buffer {
	b.reset()
	return b.write(template, args...)
}

func (b *Buffer) reset() {
	if b.done {
		b.buf = getByteBuffer()
	} else {
		b.buf.Reset()
	}
	b.flag = BufferLevelUnspecified
	b.done = false
}

// String returns the buffered content.
func (b *Buffer) String() string {
	if b.done {
		return ""
	}
	return b.buf.String()
}

// Output writes the buffered content at the level set by Flag (or Debug/Info/...)
// and releases the buffer. Nothing is written if no level is set. Further
// calls are no-ops until Reset.
func (b *Buffer) Output() {
	if b.done {
		return
	}
	l := load().sugared
	msg := b.buf.String()
	putByteBuffer(b.buf)
	b.buf = nil
	b.done = true
	switch b.flag {
	case BufferLevelDebug:
		l.Debug(msg)
	case BufferLevelInfo:
		l.Info(msg)
	case BufferLevelWarn:
		l.Warn(msg)
	case BufferLevelError:
		l.Error(msg)
	case BufferLevelPanic:
		l.Panic(msg)
	case BufferLevelFatal:
		l.Fatal(msg)
	}
}

// Flag sets the output level, one of the BufferLevel* constants.
func (b *Buffer) Flag(l int8) *Buffer {
	b.flag = l
	return b
}

// Debug sets the output level to Debug.
func (b *Buffer) Debug() *Buffer { return b.Flag(BufferLevelDebug) }

// Info sets the output level to Info.
func (b *Buffer) Info() *Buffer { return b.Flag(BufferLevelInfo) }

// Warn sets the output level to Warn.
func (b *Buffer) Warn() *Buffer { return b.Flag(BufferLevelWarn) }

// Error sets the output level to Error.
func (b *Buffer) Error() *Buffer { return b.Flag(BufferLevelError) }

// Panic sets the output level to Panic.
func (b *Buffer) Panic() *Buffer { return b.Flag(BufferLevelPanic) }

// Fatal sets the output level to Fatal.
func (b *Buffer) Fatal() *Buffer { return b.Flag(BufferLevelFatal) }
