// File: internal/metadata/bytecode.go
// Created: 2026-12-19
// Description: Reads JVM constant pool references and Mixin overwrite signatures.

package metadata

import (
	"encoding/binary"
	"strings"
)

type classReader struct {
	data  []byte
	pool  []string
	valid bool
}

func (r *classReader) take(n int) []byte {
	if n < 0 || len(r.data) < n {
		r.valid = false
		r.data = nil
		return nil
	}
	part := r.data[:n]
	r.data = r.data[n:]
	return part
}

func (r *classReader) number(n int) int {
	value := 0
	for _, b := range r.take(n) {
		value = value<<8 | int(b)
	}
	return value
}

func (r *classReader) text() string {
	index := r.number(2)
	if index >= len(r.pool) {
		r.valid = false
		return ""
	}
	return r.pool[index]
}

func readClass(data []byte, ref, overwrite func(string)) bool {
	if len(data) < 10 || binary.BigEndian.Uint32(data) != 0xcafebabe {
		return false
	}
	r := classReader{data: data[8:], valid: true}
	if !r.constants(ref) {
		return false
	}
	r.take(6)
	r.take(2 * r.number(2))
	r.members(ref, false)
	methods := r.members(ref, true)
	if len(methods) > 0 {
		for _, target := range r.annotations("Lorg/spongepowered/asm/mixin/Mixin;") {
			if target == "" {
				continue
			}
			for _, method := range methods {
				overwrite(target + "." + method)
			}
		}
	}
	return r.valid
}

// Constant pool tags and widths follow JVMS section 4.4.
func (r *classReader) constants(ref func(string)) bool {
	count := r.number(2)
	if count == 0 || count > len(r.data) {
		return false
	}
	r.pool = make([]string, count)
	var classes, descriptors []int
	for i := 1; i < count && r.valid; i++ {
		switch r.number(1) {
		case 1:
			r.pool[i] = string(r.take(r.number(2)))
		case 3, 4, 9, 10, 11, 17, 18:
			r.take(4)
		case 5, 6:
			r.take(8)
			i++
		case 7:
			classes = append(classes, r.number(2))
		case 8, 19, 20:
			r.take(2)
		case 12:
			r.take(2)
			descriptors = append(descriptors, r.number(2))
		case 15:
			r.take(3)
		case 16:
			descriptors = append(descriptors, r.number(2))
		default:
			return false
		}
	}
	return r.references(classes, descriptors, ref)
}

func (r *classReader) references(classes, descriptors []int, ref func(string)) bool {
	count := len(r.pool)
	for _, idx := range classes {
		if idx >= count {
			return false
		}
		name := r.pool[idx]
		if strings.HasPrefix(name, "[") {
			descriptorRefs(name, ref)
		} else {
			ref(name)
		}
	}
	for _, idx := range descriptors {
		if idx >= count {
			return false
		}
		descriptorRefs(r.pool[idx], ref)
	}
	return r.valid
}

func descriptorRefs(desc string, ref func(string)) {
	for {
		_, tail, found := strings.Cut(desc, "L")
		if !found {
			return
		}
		name, rest, ok := strings.Cut(tail, ";")
		if !ok {
			return
		}
		ref(name)
		desc = rest
	}
}

func (r *classReader) members(ref func(string), methods bool) []string {
	var overrides []string
	for n := r.number(2); n > 0 && r.valid; n-- {
		r.take(2)
		name, desc := r.text(), r.text()
		descriptorRefs(desc, ref)
		if marks := r.annotations("Lorg/spongepowered/asm/mixin/Overwrite;"); methods && len(marks) > 0 {
			overrides = append(overrides, name+desc)
		}
	}
	return overrides
}

func (r *classReader) annotations(want string) []string {
	var result []string
	for n := r.number(2); n > 0 && r.valid; n-- {
		kind := r.text()
		data := r.take(r.number(4))
		if kind != "RuntimeInvisibleAnnotations" && kind != "RuntimeVisibleAnnotations" {
			continue
		}
		a := classReader{data: data, pool: r.pool, valid: true}
		for i := a.number(2); i > 0 && a.valid; i-- {
			if a.text() == want {
				result = append(result, a.elements(0, true)...)
			} else {
				a.elements(0, false)
			}
		}
	}
	return result
}

func (r *classReader) elements(depth int, capture bool) []string {
	var values []string
	pairs := r.number(2)
	if capture && pairs == 0 {
		return []string{""}
	}
	for ; pairs > 0 && r.valid; pairs-- {
		key := r.text()
		items := r.value(depth)
		if capture && (key == "value" || key == "targets") {
			values = append(values, items...)
		}
	}
	if capture && len(values) == 0 {
		return []string{""}
	}
	return values
}

func (r *classReader) value(depth int) []string {
	if depth > 16 {
		r.valid = false
		return nil
	}
	switch r.number(1) {
	case 's', 'c':
		value := r.text()
		if strings.HasSuffix(value, ";") {
			value = strings.TrimSuffix(strings.TrimPrefix(value, "L"), ";")
		}
		return []string{strings.ReplaceAll(value, ".", "/")}
	case '[':
		var items []string
		for i := r.number(2); i > 0 && r.valid; i-- {
			items = append(items, r.value(depth+1)...)
		}
		return items
	case '@':
		r.take(2)
		r.elements(depth+1, false)
	case 'e':
		r.take(4)
	default:
		r.take(2)
	}
	return nil
}
