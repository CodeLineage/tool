package ulog

import (
	"fmt"
	"time"

	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

// Field constructors forwarding to zap, so callers need not import zap.

func Skip() Field                                      { return zap.Skip() }
func Binary(k string, v []byte) Field                  { return zap.Binary(k, v) }
func Bool(k string, v bool) Field                      { return zap.Bool(k, v) }
func Boolp(k string, v *bool) Field                    { return zap.Boolp(k, v) }
func ByteString(k string, v []byte) Field              { return zap.ByteString(k, v) }
func Complex128(k string, v complex128) Field          { return zap.Complex128(k, v) }
func Complex128p(k string, v *complex128) Field        { return zap.Complex128p(k, v) }
func Complex64(k string, v complex64) Field            { return zap.Complex64(k, v) }
func Complex64p(k string, v *complex64) Field          { return zap.Complex64p(k, v) }
func Float64(k string, v float64) Field                { return zap.Float64(k, v) }
func Float64p(k string, v *float64) Field              { return zap.Float64p(k, v) }
func Float32(k string, v float32) Field                { return zap.Float32(k, v) }
func Float32p(k string, v *float32) Field              { return zap.Float32p(k, v) }
func Int(k string, v int) Field                        { return zap.Int(k, v) }
func Intp(k string, v *int) Field                      { return zap.Intp(k, v) }
func Int64(k string, v int64) Field                    { return zap.Int64(k, v) }
func Int64p(k string, v *int64) Field                  { return zap.Int64p(k, v) }
func Int32(k string, v int32) Field                    { return zap.Int32(k, v) }
func Int32p(k string, v *int32) Field                  { return zap.Int32p(k, v) }
func Int16(k string, v int16) Field                    { return zap.Int16(k, v) }
func Int16p(k string, v *int16) Field                  { return zap.Int16p(k, v) }
func Int8(k string, v int8) Field                      { return zap.Int8(k, v) }
func Int8p(k string, v *int8) Field                    { return zap.Int8p(k, v) }
func String(k string, v string) Field                  { return zap.String(k, v) }
func Stringp(k string, v *string) Field                { return zap.Stringp(k, v) }
func Strings(k string, v []string) Field               { return zap.Strings(k, v) }
func Uint(k string, v uint) Field                      { return zap.Uint(k, v) }
func Uintp(k string, v *uint) Field                    { return zap.Uintp(k, v) }
func Uint64(k string, v uint64) Field                  { return zap.Uint64(k, v) }
func Uint64p(k string, v *uint64) Field                { return zap.Uint64p(k, v) }
func Uint32(k string, v uint32) Field                  { return zap.Uint32(k, v) }
func Uint32p(k string, v *uint32) Field                { return zap.Uint32p(k, v) }
func Uint16(k string, v uint16) Field                  { return zap.Uint16(k, v) }
func Uint16p(k string, v *uint16) Field                { return zap.Uint16p(k, v) }
func Uint8(k string, v uint8) Field                    { return zap.Uint8(k, v) }
func Uint8p(k string, v *uint8) Field                  { return zap.Uint8p(k, v) }
func Uintptr(k string, v uintptr) Field                { return zap.Uintptr(k, v) }
func Uintptrp(k string, v *uintptr) Field              { return zap.Uintptrp(k, v) }
func Reflect(k string, v any) Field                    { return zap.Reflect(k, v) }
func Namespace(k string) Field                         { return zap.Namespace(k) }
func Stringer(k string, v fmt.Stringer) Field          { return zap.Stringer(k, v) }
func Time(k string, v time.Time) Field                 { return zap.Time(k, v) }
func Timep(k string, v *time.Time) Field               { return zap.Timep(k, v) }
func Stack(k string) Field                             { return zap.Stack(k) }
func StackSkip(k string, skip int) Field               { return zap.StackSkip(k, skip) }
func Duration(k string, v time.Duration) Field         { return zap.Duration(k, v) }
func Durationp(k string, v *time.Duration) Field       { return zap.Durationp(k, v) }
func Object(k string, v zapcore.ObjectMarshaler) Field { return zap.Object(k, v) }
func Inline(v zapcore.ObjectMarshaler) Field           { return zap.Inline(v) }
func Dict(k string, v ...Field) Field                  { return zap.Dict(k, v...) }
func Any(k string, v any) Field                        { return zap.Any(k, v) }
func NamedError(k string, err error) Field             { return zap.NamedError(k, err) }

// Err is zap.Error, renamed because Error is taken by the logging function.
func Err(err error) Field { return zap.Error(err) }
