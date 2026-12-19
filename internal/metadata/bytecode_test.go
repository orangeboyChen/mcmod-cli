// File: internal/metadata/bytecode_test.go
// Created: 2026-12-19
// Description: Tests bytecode.go using JVM constant pool and annotation records.

package metadata

import (
	"encoding/binary"

	ginkgo "github.com/onsi/ginkgo/v2"
	"github.com/onsi/gomega"
)

// classFixture includes a long, a class array, descriptors and two Mixin targets.
func classFixture() []byte {
	data := []byte{0xca, 0xfe, 0xba, 0xbe, 0, 0, 0, 65, 0, 22}
	for _, v := range []string{"pkg/Found", "[Lpkg/Array;", "run", "(Lpkg/Input;)V", "RuntimeInvisibleAnnotations", "Lorg/spongepowered/asm/mixin/Overwrite;", "Lorg/spongepowered/asm/mixin/Mixin;", "value", "Lpkg/Target;", "targets", "other.Target"} {
		length := len(v)
		if length < 0 || length > 255 {
			ginkgo.Fail("fixture string too long")
			return nil
		}
		data = append(data, 1, 0, byte(length))
		data = append(data, v...)
	}
	data = append(data,
		7, 0, 1, 7, 0, 2, 12, 0, 3, 0, 4, 16, 0, 4, 5, 0, 0, 0, 0, 0, 0, 0, 0,
		8, 0, 1, 15, 1, 0, 1, 3, 0, 0, 0, 0, 1, 0, 4, 'C', 'o', 'd', 'e',
		0, 1, 0, 12, 0, 0, 0, 0, 0, 0,
		0, 1, 0, 1, 0, 3, 0, 4, 0, 2,
		0, 21, 0, 0, 0, 0,
		0, 5, 0, 0, 0, 6, 0, 1, 0, 6, 0, 0,
		0, 1, 0, 5, 0, 0, 0, 19, 0, 1, 0, 7, 0, 2,
		0, 8, '[', 0, 1, 'c', 0, 9, 0, 10, 's', 0, 11)
	return data
}

var _ = ginkgo.Describe("JVM class analysis", func() {
	ginkgo.It("extracts symbolic references and exact overwrite targets", func() {
		refs := map[string]bool{}
		var methods []string
		ok := readClass(classFixture(), func(v string) { refs[v] = true }, func(v string) { methods = append(methods, v) })
		gomega.Expect(ok).To(gomega.BeTrue())
		gomega.Expect(refs).To(gomega.HaveKey("pkg/Found"))
		gomega.Expect(refs).To(gomega.HaveKey("pkg/Array"))
		gomega.Expect(refs).To(gomega.HaveKey("pkg/Input"))
		gomega.Expect(methods).To(gomega.ConsistOf("pkg/Target.run(Lpkg/Input;)V", "other/Target.run(Lpkg/Input;)V"))
	})
	ginkgo.It("handles invalid indices, unknown tags and truncated classes without panics", func() {
		ignore := func(string) {}
		data := classFixture()
		for n := range len(data) {
			readClass(data[:n], ignore, ignore)
		}
		for _, tag := range []byte{7, 16, 99} {
			invalid := []byte{0xca, 0xfe, 0xba, 0xbe, 0, 0, 0, 65, 0, 2, tag, 0, 99}
			gomega.Expect(readClass(invalid, ignore, ignore)).To(gomega.BeFalse())
		}
		r := classReader{valid: true, data: binary.BigEndian.AppendUint16(nil, 100)}
		gomega.Expect(r.text()).To(gomega.BeEmpty())
		gomega.Expect(r.valid).To(gomega.BeFalse())
		descriptorRefs("Lbroken", ignore)
	})
	ginkgo.It("skips unrelated nested, enum and scalar annotation values", func() {
		r := classReader{valid: true, data: []byte{'[', 0, 3, '@', 0, 1, 0, 0, 'e', 0, 1, 0, 1, 'I', 0, 1}}
		gomega.Expect(r.value(0)).To(gomega.BeEmpty())
		gomega.Expect(r.data).To(gomega.BeEmpty())
		gomega.Expect(r.value(100)).To(gomega.BeEmpty())
		gomega.Expect(r.valid).To(gomega.BeFalse())
	})
})
