package rails

import (
	"errors"
	"fmt"
	"math"
	"math/big"
	"slices"
	"strconv"
	"unicode/utf8"
)

// The subset of Ruby's Marshal 4.8 that plain session and cache data uses.
// Anything carrying a Ruby class is rejected rather than guessed at.

var errMarshal = errors.New("laneshift: bad Marshal data")

type loader struct {
	b       []byte
	symbols []string
	objects []any
	depth   int
}

// MarshalLoad returns nil, bool, int64, float64, string, []byte, []any or map[string]any.
func MarshalLoad(b []byte) (v any, err error) {
	if len(b) < 2 || b[0] != 4 || b[1] != 8 {
		return nil, errMarshal
	}
	l := &loader{b: b[2:]}
	defer func() { // truncated input indexes out of range
		if recover() != nil {
			v, err = nil, errMarshal
		}
	}()
	return l.value()
}

func (l *loader) byte() byte {
	c := l.b[0]
	l.b = l.b[1:]
	return c
}

func (l *loader) long() int {
	c := int(int8(l.byte()))
	switch {
	case c == 0:
		return 0
	case c > 4:
		return c - 5
	case c < -4:
		return c + 5
	case c > 0:
		x := 0
		for i := range c {
			x |= int(l.byte()) << (8 * i)
		}
		return x
	}
	x := -1
	for i := range -c {
		x &^= 0xff << (8 * i)
		x |= int(l.byte()) << (8 * i)
	}
	return x
}

func (l *loader) bytes() []byte {
	n := l.long()
	s := l.b[:n:n]
	l.b = l.b[n:]
	return s
}

// count bounds a collection size by the bytes left, so bad input cannot force a huge allocation.
func (l *loader) count() int {
	n := l.long()
	if n < 0 || n > len(l.b) {
		panic(errMarshal)
	}
	return n
}

// slot reserves this object's back-reference index before its children take theirs.
func (l *loader) slot() int {
	l.objects = append(l.objects, errMarshal) // still being built: a cycle
	return len(l.objects) - 1
}

func (l *loader) value() (any, error) {
	if l.depth++; l.depth > 64 {
		return nil, errMarshal
	}
	defer func() { l.depth-- }()

	switch t := l.byte(); t {
	case '0':
		return nil, nil
	case 'T':
		return true, nil
	case 'F':
		return false, nil
	case 'i':
		return int64(l.long()), nil
	case ':':
		s := string(l.bytes())
		l.symbols = append(l.symbols, s)
		return s, nil
	case ';':
		return l.symbols[l.long()], nil
	case '@':
		v := l.objects[l.long()]
		if v == errMarshal {
			return nil, errMarshal
		}
		return v, nil
	case 'I': // value with instance variables: only string/symbol encodings
		i := len(l.objects)
		v, err := l.value()
		if err != nil {
			return nil, err
		}
		raw, isBytes := v.([]byte)
		for range l.count() {
			name, err := l.value()
			if err != nil {
				return nil, err
			}
			if _, err := l.value(); err != nil {
				return nil, err
			}
			if name != "E" && name != "encoding" {
				return nil, fmt.Errorf("laneshift: unsupported Marshal instance variable %v", name)
			}
		}
		if isBytes {
			if !utf8.Valid(raw) {
				return raw, nil
			}
			s := string(raw)
			l.objects[i] = s
			return s, nil
		}
		return v, nil
	case '"':
		i := l.slot()
		s := l.bytes()
		l.objects[i] = s
		return s, nil
	case 'f':
		i := l.slot()
		f, err := strconv.ParseFloat(string(l.bytes()), 64) // accepts inf, -inf, nan
		l.objects[i] = f
		return f, err
	case 'l':
		i := l.slot()
		sign := l.byte()
		n := l.long() * 2
		le := slices.Clone(l.b[:n])
		l.b = l.b[n:]
		slices.Reverse(le)
		x := new(big.Int).SetBytes(le)
		if sign == '-' {
			x.Neg(x)
		}
		if !x.IsInt64() {
			return nil, errors.New("laneshift: integer beyond 64 bits")
		}
		l.objects[i] = x.Int64()
		return x.Int64(), nil
	case '[':
		i := l.slot()
		a := make([]any, l.count())
		for j := range a {
			v, err := l.value()
			if err != nil {
				return nil, err
			}
			a[j] = v
		}
		l.objects[i] = a
		return a, nil
	case '{':
		i := l.slot()
		n := l.count()
		m := make(map[string]any, n)
		for range n {
			k, err := l.value()
			if err != nil {
				return nil, err
			}
			v, err := l.value()
			if err != nil {
				return nil, err
			}
			switch x := k.(type) {
			case string:
				m[x] = v
			case int64:
				m[strconv.FormatInt(x, 10)] = v
			default:
				return nil, fmt.Errorf("laneshift: unsupported hash key %T", k)
			}
		}
		l.objects[i] = m
		return m, nil
	default:
		return nil, fmt.Errorf("laneshift: unsupported Marshal type %q (a custom Ruby class?)", t)
	}
}

type dumper struct {
	b []byte
	e bool // the :E symbol has been written
}

// MarshalDump writes data Ruby's Marshal.load reads. Maps get String keys.
func MarshalDump(v any) ([]byte, error) {
	d := &dumper{b: []byte{4, 8}}
	err := d.value(v)
	return d.b, err
}

func (d *dumper) long(x int) {
	switch {
	case x == 0:
		d.b = append(d.b, 0)
	case x > 0 && x < 123:
		d.b = append(d.b, byte(x+5))
	case x < 0 && x > -124:
		d.b = append(d.b, byte(x-5))
	default:
		var buf []byte
		for i := 1; i <= 4; i++ {
			buf = append(buf, byte(x))
			x >>= 8
			if x == 0 {
				d.b = append(append(d.b, byte(i)), buf...)
				return
			}
			if x == -1 {
				d.b = append(append(d.b, byte(-i)), buf...)
				return
			}
		}
	}
}

func (d *dumper) raw(s string) {
	d.long(len(s))
	d.b = append(d.b, s...)
}

func (d *dumper) int(x int64) {
	if x >= -(1<<30) && x < 1<<30 { // Ruby's Marshal fixnum range
		d.b = append(d.b, 'i')
		d.long(int(x))
		return
	}
	sign, mag := byte('+'), uint64(x)
	if x < 0 {
		sign, mag = '-', uint64(-x)
	}
	var le []byte
	for ; mag > 0; mag >>= 8 {
		le = append(le, byte(mag))
	}
	if len(le)%2 == 1 {
		le = append(le, 0)
	}
	d.b = append(d.b, 'l', sign)
	d.long(len(le) / 2)
	d.b = append(d.b, le...)
}

func (d *dumper) value(v any) error {
	switch x := v.(type) {
	case nil:
		d.b = append(d.b, '0')
	case bool:
		if x {
			d.b = append(d.b, 'T')
		} else {
			d.b = append(d.b, 'F')
		}
	case int:
		d.int(int64(x))
	case int32:
		d.int(int64(x))
	case int64:
		d.int(x)
	case float64:
		d.b = append(d.b, 'f')
		switch {
		case math.IsInf(x, 1):
			d.raw("inf")
		case math.IsInf(x, -1):
			d.raw("-inf")
		case math.IsNaN(x):
			d.raw("nan")
		default:
			d.raw(strconv.FormatFloat(x, 'g', -1, 64))
		}
	case string:
		if !utf8.ValidString(x) {
			return d.value([]byte(x))
		}
		d.b = append(d.b, 'I', '"')
		d.raw(x)
		d.long(1)
		if d.e {
			d.b = append(d.b, ';', 0)
		} else {
			d.b = append(d.b, ':')
			d.raw("E")
			d.e = true
		}
		d.b = append(d.b, 'T')
	case []byte:
		d.b = append(d.b, '"')
		d.raw(string(x))
	case []any:
		d.b = append(d.b, '[')
		d.long(len(x))
		for _, e := range x {
			if err := d.value(e); err != nil {
				return err
			}
		}
	case map[string]any:
		d.b = append(d.b, '{')
		d.long(len(x))
		keys := make([]string, 0, len(x))
		for k := range x {
			keys = append(keys, k)
		}
		slices.Sort(keys)
		for _, k := range keys {
			if err := d.value(k); err != nil {
				return err
			}
			if err := d.value(x[k]); err != nil {
				return err
			}
		}
	default:
		return fmt.Errorf("laneshift: cannot Marshal %T", v)
	}
	return nil
}
